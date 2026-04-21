#include <Arduino.h>
#include <Preferences.h>
#include <WebSocketsClient.h>
#include <WiFi.h>
#include <esp_camera.h>

#include "cam_captive_portal.h"
#include "config_store.h"
#include "log.h"

// ── AI-Thinker ESP32-CAM pinout ───────────────────────────────────────────────
#define CAM_PIN_PWDN 32
#define CAM_PIN_RESET -1
#define CAM_PIN_XCLK 0
#define CAM_PIN_SIOD 26
#define CAM_PIN_SIOC 27
#define CAM_PIN_D7 35
#define CAM_PIN_D6 34
#define CAM_PIN_D5 39
#define CAM_PIN_D4 36
#define CAM_PIN_D3 21
#define CAM_PIN_D2 19
#define CAM_PIN_D1 18
#define CAM_PIN_D0 5
#define CAM_PIN_VSYNC 25
#define CAM_PIN_HREF 23
#define CAM_PIN_PCLK 22

// ── Timing ────────────────────────────────────────────────────────────────────
// Frame interval is loaded from NVS (camConfig.frameInterval), default 200 ms = 5 FPS

// WiFi connection timeout
#define WIFI_TIMEOUT_MS 10000

// ── Globals ───────────────────────────────────────────────────────────────────
static RobotConfig camConfig;
static WebSocketsClient wsClient;
static bool wsConnected = false;
static uint32_t lastFrameMs = 0;
static uint8_t camFailCount = 0;
#define CAM_FAIL_RESET 5  // reinit after this many consecutive failures

// ── Camera init ───────────────────────────────────────────────────────────────
static bool cameraInit() {
    camera_config_t config;
    config.ledc_channel = LEDC_CHANNEL_0;
    config.ledc_timer = LEDC_TIMER_0;
    config.pin_d0 = CAM_PIN_D0;
    config.pin_d1 = CAM_PIN_D1;
    config.pin_d2 = CAM_PIN_D2;
    config.pin_d3 = CAM_PIN_D3;
    config.pin_d4 = CAM_PIN_D4;
    config.pin_d5 = CAM_PIN_D5;
    config.pin_d6 = CAM_PIN_D6;
    config.pin_d7 = CAM_PIN_D7;
    config.pin_xclk = CAM_PIN_XCLK;
    config.pin_pclk = CAM_PIN_PCLK;
    config.pin_vsync = CAM_PIN_VSYNC;
    config.pin_href = CAM_PIN_HREF;
    config.pin_sccb_sda = CAM_PIN_SIOD;
    config.pin_sccb_scl = CAM_PIN_SIOC;
    config.pin_pwdn = CAM_PIN_PWDN;
    config.pin_reset = CAM_PIN_RESET;
    config.xclk_freq_hz = 20000000;
    config.pixel_format = PIXFORMAT_JPEG;
    config.frame_size = (camConfig.frameSize == 0) ? FRAMESIZE_QVGA : FRAMESIZE_VGA;
    config.jpeg_quality = camConfig.jpegQuality;
    config.fb_count = camConfig.fbCount;
    config.grab_mode = CAMERA_GRAB_LATEST;

    esp_err_t err = esp_camera_init(&config);
    if (err != ESP_OK) {
        logPrint("[Cam] Init failed: 0x%x", err);
        return false;
    }

    sensor_t* s = esp_camera_sensor_get();
    s->set_vflip(s, 1);

    logPrint("[Cam] Init OK");
    return true;
}

// ── WebSocket callbacks ───────────────────────────────────────────────────────
static void onWsEvent(WStype_t type, uint8_t* payload, size_t length) {
    switch (type) {
        case WStype_CONNECTED: {
            wsConnected = true;
            logPrint("[WS] Connected to server");
            // Send camera IP as first message so server can display it on frontend
            String info = String("{\"ip\":\"") + WiFi.localIP().toString() + "\"}";
            wsClient.sendTXT(info);
            break;
        }
        case WStype_DISCONNECTED:
            wsConnected = false;
            logPrint("[WS] Disconnected, will retry...");
            break;
        case WStype_ERROR:
            logPrint("[WS] Error");
            break;
        default:
            break;
    }
}

// ── WiFi connect ──────────────────────────────────────────────────────────────
static bool connectWiFi(const String& ssid, const String& pass) {
    logPrint("[WiFi] Connecting to %s", ssid.c_str());
    WiFi.mode(WIFI_STA);
    WiFi.begin(ssid.c_str(), pass.c_str());

    uint32_t start = millis();
    while (WiFi.status() != WL_CONNECTED) {
        if (millis() - start > WIFI_TIMEOUT_MS) {
            logPrint("[WiFi] Timeout");
            return false;
        }
        delay(250);
    }
    logPrint("[WiFi] Connected, IP: %s", WiFi.localIP().toString().c_str());
    return true;
}

// ── Domain parsing ────────────────────────────────────────────────────────────
struct ParsedUrl {
    String host;
    uint16_t port;
    bool useTls;
};

static ParsedUrl parseDomain(const String& domain) {
    String stripped = domain;
    bool forceNoTls = false;
    int schemeEnd = stripped.indexOf("://");
    if (schemeEnd >= 0) {
        forceNoTls = stripped.startsWith("http://") || stripped.startsWith("ws://");
        stripped = stripped.substring(schemeEnd + 3);
    }
    if (stripped.endsWith("/")) stripped = stripped.substring(0, stripped.length() - 1);

    String host = stripped;
    uint16_t port = 0;
    int colonIdx = stripped.indexOf(':');
    if (colonIdx > 0) {
        host = stripped.substring(0, colonIdx);
        port = (uint16_t)stripped.substring(colonIdx + 1).toInt();
    }

    bool isIp = host.charAt(0) >= '0' && host.charAt(0) <= '9';
    bool useTls = !forceNoTls && !isIp;
    if (port == 0) port = useTls ? 443 : 80;

    return {host, port, useTls};
}

// ── WS connect to server ──────────────────────────────────────────────────────
static void wsConnect(const String& domain) {
    ParsedUrl url = parseDomain(domain);
    const String& host = url.host;
    uint16_t port = url.port;
    bool useTls = url.useTls;

    if (useTls) {
        logPrint("[WS] Connecting to wss://%s:%d/cam/ws", host.c_str(), (int)port);
        wsClient.beginSSL(host.c_str(), port, "/cam/ws");
    } else {
        logPrint("[WS] Connecting to ws://%s:%d/cam/ws", host.c_str(), (int)port);
        wsClient.begin(host.c_str(), port, "/cam/ws");
    }
    wsClient.onEvent(onWsEvent);
    wsClient.setReconnectInterval(3000);
}

// ── Camera reinit ─────────────────────────────────────────────────────────────
static void cameraReinit() {
    logPrint("[Cam] Reinitializing...");
    esp_camera_deinit();
    delay(200);
    if (cameraInit()) {
        camFailCount = 0;
    } else {
        logPrint("[Cam] Reinit failed, will retry");
    }
}

// ── Capture and send one frame ────────────────────────────────────────────────
static void sendFrame() {
    uint32_t t0 = millis();
    camera_fb_t* fb = esp_camera_fb_get();
    uint32_t dt = millis() - t0;
    if (dt > 200) logPrint("[Cam] fb_get took %ums", dt);
    if (!fb) {
        logPrint("[Cam] Frame capture failed (%d/%d)", camFailCount + 1, CAM_FAIL_RESET);
        if (++camFailCount >= CAM_FAIL_RESET) cameraReinit();
        return;
    }
    camFailCount = 0;
    uint32_t t1 = millis();
    bool ok = wsClient.sendBIN(fb->buf, fb->len);
    uint32_t dtSend = millis() - t1;
    esp_camera_fb_return(fb);
    if (!ok) {
        logPrint("[WS] Send failed (len=%d), dropping frame", fb->len);
    } else if (dtSend > 200) {
        logPrint("[WS] sendBIN took %ums (len=%d)", dtSend, fb->len);
    }
}

// ── Arduino entry points ──────────────────────────────────────────────────────
void setup() {
    Serial.begin(115200);
    delay(100);

    bool hasConfig = configLoad(camConfig);

    if (!hasConfig || !connectWiFi(camConfig.ssid, camConfig.pass)) {
        logPrint("[Main] No config or WiFi failed — starting portal");
        runCamCaptivePortal(camConfig);  // blocks until reboot
    }

    if (!cameraInit()) {
        logPrint("[Main] Camera init failed — halting");
        while (true) delay(1000);
    }

    wsConnect(camConfig.srvDomain);
    camSettingsBegin(camConfig);
}

void loop() {
    uint32_t t0 = millis();
    wsClient.loop();
    uint32_t dtLoop = millis() - t0;
    if (dtLoop > 200) logPrint("[WS] loop() took %ums", dtLoop);
    camSettingsHandle();

    if (!wsConnected) return;

    uint32_t now = millis();
    if (now - lastFrameMs >= camConfig.frameInterval) {
        lastFrameMs = now;
        sendFrame();
    }
}

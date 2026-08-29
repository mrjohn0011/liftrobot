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

// ── Constants ─────────────────────────────────────────────────────────────────
#define WIFI_TIMEOUT_MS 10000
#define WS_RECONNECT_MS 3000
#define CAM_FAIL_RESET 5       // consecutive capture failures before reinit
#define SLOW_THRESHOLD_MS 200  // log warn when operation exceeds this

// ── State ─────────────────────────────────────────────────────────────────────
static RobotConfig cfg;
static WebSocketsClient ws;
static bool wsConnected = false;
static uint32_t lastFrameMs = 0;
static uint8_t camFailCount = 0;

// ── Frame send task (Core 0) ───────────────────────────────────────────────────
static TaskHandle_t sendTaskHandle;
static SemaphoreHandle_t wsMutex;

// ═════════════════════════════════════════════════════════════════════════════
// WiFi
// ═════════════════════════════════════════════════════════════════════════════

static const char* wifiStatusStr(wl_status_t status) {
    switch (status) {
        case WL_IDLE_STATUS: return "IDLE";
        case WL_NO_SSID_AVAIL: return "NO_SSID_AVAIL";
        case WL_SCAN_COMPLETED: return "SCAN_COMPLETED";
        case WL_CONNECTED: return "CONNECTED";
        case WL_CONNECT_FAILED: return "CONNECT_FAILED";
        case WL_CONNECTION_LOST: return "CONNECTION_LOST";
        case WL_DISCONNECTED: return "DISCONNECTED";
        default: return "UNKNOWN";
    }
}

static bool wifiConnect(const String& ssid, const String& pass) {
    logPrint("[WiFi] Connecting to '%s' (pass len=%d)", ssid.c_str(), pass.length());
    WiFi.mode(WIFI_STA);
    WiFi.begin(ssid.c_str(), pass.c_str());

    uint32_t start = millis();
    wl_status_t lastStatus = WiFi.status();
    logPrint("[WiFi] Initial status: %s", wifiStatusStr(lastStatus));
    while (WiFi.status() != WL_CONNECTED) {
        wl_status_t status = WiFi.status();
        if (status != lastStatus) {
            logPrint("[WiFi] Status changed: %s (%ums elapsed)", wifiStatusStr(status), millis() - start);
            lastStatus = status;
        }
        if (millis() - start > WIFI_TIMEOUT_MS) {
            logPrint("[WiFi] Timeout after %ums, last status: %s", millis() - start, wifiStatusStr(status));
            return false;
        }
        delay(250);
    }
    logPrint("[WiFi] Connected in %ums, IP: %s, RSSI: %ddBm", millis() - start, WiFi.localIP().toString().c_str(), WiFi.RSSI());
    return true;
}

// ═════════════════════════════════════════════════════════════════════════════
// Camera
// ═════════════════════════════════════════════════════════════════════════════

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
    config.frame_size = (cfg.frameSize == 0) ? FRAMESIZE_QVGA : FRAMESIZE_VGA;
    config.jpeg_quality = cfg.jpegQuality;
    config.fb_count = cfg.fbCount;
    config.grab_mode = CAMERA_GRAB_LATEST;

    if (esp_camera_init(&config) != ESP_OK) {
        logPrint("[Cam] Init failed");
        return false;
    }

    sensor_t* s = esp_camera_sensor_get();
    s->set_vflip(s, 1);

    logPrint("[Cam] Init OK (res=%s fb=%d q=%d)", cfg.frameSize == 0 ? "QVGA" : "VGA", cfg.fbCount, cfg.jpegQuality);
    return true;
}

static void cameraReinit() {
    logPrint("[Cam] Reinitializing...");
    esp_camera_deinit();
    delay(200);
    if (cameraInit()) {
        camFailCount = 0;
    } else {
        logPrint("[Cam] Reinit failed, will retry next failure");
    }
}

// ═════════════════════════════════════════════════════════════════════════════
// WebSocket
// ═════════════════════════════════════════════════════════════════════════════

static void onWsEvent(WStype_t type, uint8_t* payload, size_t length) {
    switch (type) {
        case WStype_CONNECTED:
            wsConnected = true;
            logPrint("[WS] Connected");
            {
                String info = String("{\"ip\":\"") + WiFi.localIP().toString() + "\"}";
                ws.sendTXT(info);
            }
            break;

        case WStype_DISCONNECTED:
            wsConnected = false;
            logPrint("[WS] Disconnected, retrying in %ds", WS_RECONNECT_MS / 1000);
            break;

        case WStype_ERROR:
            logPrint("[WS] Error");
            break;

        default:
            break;
    }
}

struct ParsedUrl {
    String host;
    uint16_t port;
    bool useTls;
};

static ParsedUrl parseUrl(const String& domain) {
    String s = domain;
    bool forceNoTls = false;

    int schemeEnd = s.indexOf("://");
    if (schemeEnd >= 0) {
        forceNoTls = s.startsWith("http://") || s.startsWith("ws://");
        s = s.substring(schemeEnd + 3);
    }
    if (s.endsWith("/")) s = s.substring(0, s.length() - 1);

    String host = s;
    uint16_t port = 0;
    int colonIdx = s.indexOf(':');
    if (colonIdx > 0) {
        host = s.substring(0, colonIdx);
        port = (uint16_t)s.substring(colonIdx + 1).toInt();
    }

    bool isIp = host.charAt(0) >= '0' && host.charAt(0) <= '9';
    bool useTls = !forceNoTls && !isIp;
    if (port == 0) port = useTls ? 443 : 80;

    return {host, port, useTls};
}

static void wsConnect(const String& domain) {
    ParsedUrl url = parseUrl(domain);

    if (url.useTls) {
        logPrint("[WS] Connecting to wss://%s:%d/cam/ws", url.host.c_str(), (int)url.port);
        ws.beginSSL(url.host.c_str(), url.port, "/cam/ws");
    } else {
        logPrint("[WS] Connecting to ws://%s:%d/cam/ws", url.host.c_str(), (int)url.port);
        ws.begin(url.host.c_str(), url.port, "/cam/ws");
    }

    ws.onEvent(onWsEvent);
    ws.setReconnectInterval(WS_RECONNECT_MS);
}

// ═════════════════════════════════════════════════════════════════════════════
// Frame capture and send
// ═════════════════════════════════════════════════════════════════════════════

static camera_fb_t* captureFrame() {
    uint32_t t0 = millis();
    camera_fb_t* fb = esp_camera_fb_get();
    uint32_t captureMs = millis() - t0;

    if (!fb) {
        camFailCount++;
        logPrint("[Cam] Capture failed (%d/%d)", camFailCount, CAM_FAIL_RESET);
        if (camFailCount >= CAM_FAIL_RESET) cameraReinit();
        return nullptr;
    }
    camFailCount = 0;

    if (captureMs > SLOW_THRESHOLD_MS)
        logPrint("[Cam] SLOW capture=%ums", captureMs);

    return fb;
}

static void transmitFrame(camera_fb_t* fb) {
    uint32_t t0 = millis();
    xSemaphoreTake(wsMutex, portMAX_DELAY);
    bool ok = ws.sendBIN(fb->buf, fb->len);
    xSemaphoreGive(wsMutex);

    uint32_t sendMs = millis() - t0;
    size_t len = fb->len;
    esp_camera_fb_return(fb);

    if (!ok) {
        logPrint("[Cam] Send failed (len=%d)", len);
    } else if (sendMs > SLOW_THRESHOLD_MS) {
        logPrint("[Cam] SLOW send=%ums len=%d", sendMs, len);
    }
}

static void sendTask(void*) {
    for (;;) {
        ulTaskNotifyTake(pdTRUE, portMAX_DELAY);
        camera_fb_t* fb = captureFrame();
        if (fb) transmitFrame(fb);
    }
}

// ═════════════════════════════════════════════════════════════════════════════
// Arduino entry points
// ═════════════════════════════════════════════════════════════════════════════

void setup() {
    Serial.begin(115200);
    delay(2000);  // give USB-serial time to enumerate before the first log line
    logPrint("[Main] Boot, millis=%u", millis());

    bool hasConfig = configLoad(cfg);
    logPrint("[Main] Config loaded=%d ssid='%s' srv='%s'", hasConfig, cfg.ssid.c_str(), cfg.srvDomain.c_str());

    if (!hasConfig || !wifiConnect(cfg.ssid, cfg.pass)) {
        logPrint("[Main] No config or WiFi failed — starting portal");
        runCamCaptivePortal(cfg);  // blocks until reboot
    }

    logPrint("[Main] Initializing camera...");
    if (!cameraInit()) {
        logPrint("[Main] Camera init failed — halting");
        while (true) delay(1000);
    }

    wsConnect(cfg.srvDomain);
    camSettingsBegin(cfg);

    wsMutex = xSemaphoreCreateMutex();
    xTaskCreatePinnedToCore(sendTask, "sendTask", 4096, nullptr, 1, &sendTaskHandle, 0);
    logPrint("[Main] Setup complete, entering loop");
}

void loop() {
    static uint32_t lastHeartbeatMs = 0;
    uint32_t nowHb = millis();
    if (nowHb - lastHeartbeatMs >= 5000) {
        lastHeartbeatMs = nowHb;
        logPrint("[Main] Alive, wifi=%s ws=%d heap=%u", wifiStatusStr(WiFi.status()), wsConnected, ESP.getFreeHeap());
    }

    uint32_t t0 = millis();
    xSemaphoreTake(wsMutex, portMAX_DELAY);
    ws.loop();
    xSemaphoreGive(wsMutex);
    uint32_t wsLoopMs = millis() - t0;
    if (wsLoopMs > SLOW_THRESHOLD_MS) logPrint("[WS] loop() took %ums", wsLoopMs);

    camSettingsHandle();

    if (!wsConnected) return;

    uint32_t now = millis();
    if (now - lastFrameMs >= cfg.frameInterval) {
        lastFrameMs = now;
        xTaskNotifyGive(sendTaskHandle);
    }
}

#pragma once
#include <WebServer.h>
#include <WiFi.h>

#include "config_store.h"
#include "log.h"

#define CAM_PORTAL_AP_SSID "CameraSetup"
#define CAM_PORTAL_AP_PASS ""

static WebServer _camServer(80);

static const char CAM_SETTINGS_HTML[] PROGMEM = R"rawhtml(
<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Camera Setup</title>
  <style>
    body { font-family: sans-serif; max-width: 480px; margin: 40px auto; padding: 0 16px; }
    h1 { font-size: 1.4rem; }
    label { display: block; margin-top: 14px; font-weight: bold; font-size: .9rem; }
    input, select { width: 100%; box-sizing: border-box; padding: 8px; margin-top: 4px;
            border: 1px solid #ccc; border-radius: 4px; font-size: 1rem; background: #fff; }
    .hint { font-size: .78rem; color: #666; margin-top: 3px; }
    button { margin-top: 20px; width: 100%; padding: 12px;
             background: #2a7ae2; color: #fff; border: none;
             border-radius: 4px; font-size: 1rem; cursor: pointer; }
    .ip { margin-top: 10px; font-size: .85rem; color: #444; }
    fieldset { border: 1px solid #ddd; border-radius: 6px; margin-top: 20px; padding: 12px 16px; }
    legend { font-weight: bold; font-size: .9rem; padding: 0 6px; }
  </style>
</head>
<body>
  <h1>Camera Setup</h1>
  <p class="ip">%IP_LINE%</p>
  <form method="POST" action="/save">
    <label>WiFi SSID</label>
    <input name="ssid" value="%SSID%" required>

    <label>WiFi Password</label>
    <input name="pass" type="text" value="%PASS%">

    <label>Server URL</label>
    <input name="srv_domain" value="%SRV_DOMAIN%" required placeholder="server.ts.net или 192.168.1.5:8000">

    <fieldset>
      <legend>Camera</legend>

      <label>Resolution</label>
      <select name="frame_size">
        <option value="0" %SEL_QVGA%>320&times;240 (QVGA) — меньше нагрузка, выше FPS</option>
        <option value="1" %SEL_VGA%>640&times;480 (VGA) — по умолчанию</option>
      </select>

      <label>Frame buffers</label>
      <select name="fb_count">
        <option value="1" %SEL_FB1%>1 — меньше RAM, чуть выше задержка</option>
        <option value="2" %SEL_FB2%>2 — двойная буферизация, по умолчанию</option>
      </select>
      <p class="hint">2 буфера снижают задержку захвата, но занимают вдвое больше памяти.</p>

      <label>JPEG quality (0–63, меньше = лучше)</label>
      <input name="jpeg_quality" type="number" min="0" max="63" value="%JPEG_QUALITY%"
             placeholder="по умолчанию: 12">
      <p class="hint">Рекомендуется 10–20. Значение 0 — максимальное качество, 63 — минимальное.</p>

      <label>Интервал между кадрами, мс</label>
      <input name="frame_interval" type="number" min="40" max="2000" value="%FRAME_INTERVAL%"
             placeholder="по умолчанию: 200">
      <p class="hint">200 = 5 FPS, 100 = 10 FPS, 67 = 15 FPS. Меньше — выше нагрузка на WiFi.</p>
    </fieldset>

    <button type="submit">Save &amp; Reboot</button>
  </form>
</body>
</html>
)rawhtml";

static String _camBuildPage(const RobotConfig& cfg, bool apMode) {
    String page = FPSTR(CAM_SETTINGS_HTML);
    String ipLine = apMode
        ? "Connect to your WiFi after saving"
        : String("Camera IP: ") + WiFi.localIP().toString();
    page.replace("%IP_LINE%", ipLine);
    page.replace("%SSID%", cfg.ssid);
    page.replace("%PASS%", cfg.pass);
    page.replace("%SRV_DOMAIN%", cfg.srvDomain);
    page.replace("%SEL_QVGA%", cfg.frameSize == 0 ? "selected" : "");
    page.replace("%SEL_VGA%",  cfg.frameSize == 1 ? "selected" : "");
    page.replace("%SEL_FB1%",  cfg.fbCount == 1   ? "selected" : "");
    page.replace("%SEL_FB2%",  cfg.fbCount == 2   ? "selected" : "");
    page.replace("%JPEG_QUALITY%", String(cfg.jpegQuality));
    page.replace("%FRAME_INTERVAL%", String(cfg.frameInterval));
    return page;
}

static String _camUrlDecode(const String& src) {
    String decoded;
    decoded.reserve(src.length());
    for (int i = 0; i < (int)src.length(); i++) {
        if (src[i] == '+') {
            decoded += ' ';
        } else if (src[i] == '%' && i + 2 < (int)src.length()) {
            char hi = src[i + 1];
            char lo = src[i + 2];
            auto hexVal = [](char c) -> int {
                if (c >= '0' && c <= '9') return c - '0';
                if (c >= 'A' && c <= 'F') return c - 'A' + 10;
                if (c >= 'a' && c <= 'f') return c - 'a' + 10;
                return 0;
            };
            decoded += (char)((hexVal(hi) << 4) | hexVal(lo));
            i += 2;
        } else {
            decoded += src[i];
        }
    }
    return decoded;
}

static void _camRegisterRoutes(RobotConfig& cfg, bool apMode) {
    _camServer.on("/", HTTP_GET, [&cfg, apMode]() {
        _camServer.send(200, "text/html", _camBuildPage(cfg, apMode));
    });

    _camServer.on("/save", HTTP_POST, [&cfg]() {
        // Empty fields keep stored values (never wipe settings, incl. GitHub ones)
        auto keep = [](const char* k, String& dst) {
            String v = _camUrlDecode(_camServer.arg(k));
            if (v.length() > 0) dst = v;
        };
        keep("ssid", cfg.ssid);
        keep("pass", cfg.pass);
        keep("srv_domain", cfg.srvDomain);
        if (_camServer.arg("frame_size").length())
            cfg.frameSize = (uint8_t)constrain(_camServer.arg("frame_size").toInt(), 0, 1);
        if (_camServer.arg("fb_count").length())
            cfg.fbCount = (uint8_t)constrain(_camServer.arg("fb_count").toInt(), 1, 2);
        if (_camServer.arg("jpeg_quality").length())
            cfg.jpegQuality = (uint8_t)constrain(_camServer.arg("jpeg_quality").toInt(), 0, 63);
        if (_camServer.arg("frame_interval").length())
            cfg.frameInterval = (uint16_t)constrain(_camServer.arg("frame_interval").toInt(), 40, 2000);

        configSave(cfg);
        logPrint("[CamSettings] Saved. Rebooting...");

        _camServer.send(200, "text/html",
            "<html><body><h2>Saved! Rebooting...</h2>"
            "<p>Camera will reconnect with new settings.</p></body></html>");
        delay(1500);
        ESP.restart();
    });
}

// ── AP mode: blocks until config saved ───────────────────────────────────────
inline void runCamCaptivePortal(RobotConfig& cfg) {
    logPrint("[CamPortal] Starting AP: %s", CAM_PORTAL_AP_SSID);
    WiFi.disconnect(true);
    WiFi.mode(WIFI_OFF);
    delay(100);
    WiFi.mode(WIFI_AP);
    WiFi.softAPConfig(IPAddress(192, 168, 4, 1), IPAddress(192, 168, 4, 1), IPAddress(255, 255, 255, 0));
    WiFi.softAP(CAM_PORTAL_AP_SSID, strlen(CAM_PORTAL_AP_PASS) ? CAM_PORTAL_AP_PASS : nullptr);
    delay(1000);
    logPrint("[CamPortal] AP IP: %s", WiFi.softAPIP().toString().c_str());

    _camRegisterRoutes(cfg, true);

    _camServer.onNotFound([]() {
        String url = String("http://") + WiFi.softAPIP().toString() + "/";
        _camServer.sendHeader("Location", url, true);
        _camServer.send(302, "text/plain", "");
    });

    _camServer.begin();
    logPrint("[CamPortal] Waiting for config...");
    while (true) {
        _camServer.handleClient();
        delay(2);
    }
}

// ── STA mode: non-blocking, call handle() in loop ────────────────────────────
inline void camSettingsBegin(RobotConfig& cfg) {
    _camRegisterRoutes(cfg, false);
    _camServer.begin();
    logPrint("[CamSettings] http://%s", WiFi.localIP().toString().c_str());
}

// Raise the setup AP alongside STA (used when the server stays unreachable).
inline void camStartApFallback() {
    static bool up = false;
    if (up) return;
    up = true;
    WiFi.mode(WIFI_AP_STA);
    WiFi.softAP(CAM_PORTAL_AP_SSID, strlen(CAM_PORTAL_AP_PASS) ? CAM_PORTAL_AP_PASS : nullptr);
    logPrint("[CamSettings] Fallback AP %s up, IP: %s", CAM_PORTAL_AP_SSID, WiFi.softAPIP().toString().c_str());
}

inline void camSettingsHandle() {
    _camServer.handleClient();
}

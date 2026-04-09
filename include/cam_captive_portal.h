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
    input { width: 100%; box-sizing: border-box; padding: 8px; margin-top: 4px;
            border: 1px solid #ccc; border-radius: 4px; font-size: 1rem; }
    button { margin-top: 20px; width: 100%; padding: 12px;
             background: #2a7ae2; color: #fff; border: none;
             border-radius: 4px; font-size: 1rem; cursor: pointer; }
    .ip { margin-top: 10px; font-size: .85rem; color: #444; }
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
    <input name="srv_domain" value="%SRV_DOMAIN%" required placeholder="example.ts.net">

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
        cfg.ssid      = _camUrlDecode(_camServer.arg("ssid"));
        cfg.pass      = _camUrlDecode(_camServer.arg("pass"));
        cfg.srvDomain = _camUrlDecode(_camServer.arg("srv_domain"));
        cfg.ghToken   = "";
        cfg.ghUrl     = "";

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

inline void camSettingsHandle() {
    _camServer.handleClient();
}

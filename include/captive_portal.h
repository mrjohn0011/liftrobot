#pragma once
#include <WebServer.h>
#include <WiFi.h>

#include "config_store.h"
#include "log.h"

// AP credentials for the config portal
#define PORTAL_AP_SSID "RobotSetup"
#define PORTAL_AP_PASS ""  // Open network

static WebServer _portalServer(80);

static const char PORTAL_HTML[] PROGMEM = R"rawhtml(
<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Robot Setup</title>
  <style>
    body { font-family: sans-serif; max-width: 480px; margin: 40px auto; padding: 0 16px; }
    h1 { font-size: 1.4rem; }
    label { display: block; margin-top: 14px; font-weight: bold; font-size: .9rem; }
    input { width: 100%; box-sizing: border-box; padding: 8px; margin-top: 4px;
            border: 1px solid #ccc; border-radius: 4px; font-size: 1rem; }
    button { margin-top: 20px; width: 100%; padding: 12px;
             background: #2a7ae2; color: #fff; border: none;
             border-radius: 4px; font-size: 1rem; cursor: pointer; }
    .note { margin-top: 12px; font-size: .8rem; color: #666; }
  </style>
</head>
<body>
  <h1>Robot Configuration</h1>
  <form method="POST" action="/save">
    <label>WiFi SSID</label>
    <input name="ssid" value="%SSID%" required>

    <label>WiFi Password</label>
    <input name="pass" type="text" value="%PASS%">

    <label>GitHub Token</label>
    <input name="gh_token" value="%GH_TOKEN%">

    <label>GitHub Latest Release URL</label>
    <input name="gh_url" value="%GH_URL%">

    <label>Server Domain</label>
    <input name="srv_domain" value="%SRV_DOMAIN%" required placeholder="server.ts.net или 192.168.1.5:8000">

    <button type="submit">Save &amp; Reboot</button>
  </form>
  <p class="note">After saving, the robot will reboot and connect to the specified WiFi network.</p>
</body>
</html>
)rawhtml";

// Fill HTML template with current config values
static String _portalBuildPage(const RobotConfig& cfg) {
    String page = FPSTR(PORTAL_HTML);
    page.replace("%SSID%", cfg.ssid);
    page.replace("%PASS%", cfg.pass);
    page.replace("%GH_TOKEN%", cfg.ghToken);
    page.replace("%GH_URL%", cfg.ghUrl);
    page.replace("%SRV_DOMAIN%", cfg.srvDomain);
    return page;
}

// Decode %XX URL-encoded string
static String _urlDecode(const String& src) {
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

static bool _portalStarted = false;
static bool _portalApUp = false;

// Register routes and start the HTTP server (idempotent). Reachable on the
// STA IP (if WiFi is up) and on the AP IP (if the AP was started).
inline void portalStart(RobotConfig& cfg) {
    if (_portalStarted) return;
    _portalStarted = true;

    _portalServer.on("/", HTTP_GET, [&cfg]() { _portalServer.send(200, "text/html", _portalBuildPage(cfg)); });

    _portalServer.on("/save", HTTP_POST, [&cfg]() {
        // Empty fields keep the stored value
        auto keep = [](const char* k, String& dst) {
            String v = _urlDecode(_portalServer.arg(k));
            if (v.length() > 0) dst = v;
        };
        keep("ssid", cfg.ssid);
        keep("pass", cfg.pass);
        keep("gh_token", cfg.ghToken);
        keep("gh_url", cfg.ghUrl);
        keep("srv_domain", cfg.srvDomain);

        configSave(cfg);
        logPrint("[Portal] Config saved. Rebooting...");

        _portalServer.send(200, "text/html",
                           "<html><body><h2>Saved! Rebooting...</h2>"
                           "<p>Connect back to your WiFi network.</p></body></html>");
        delay(1500);
        ESP.restart();
    });

    _portalServer.onNotFound([]() {
        String ip = _portalApUp ? WiFi.softAPIP().toString() : WiFi.localIP().toString();
        _portalServer.sendHeader("Location", String("http://") + ip + "/", true);
        _portalServer.send(302, "text/plain", "");
    });

    _portalServer.begin();
}

// Bring up the "RobotSetup" AP alongside the existing STA connection (if any).
inline void portalStartAp() {
    if (_portalApUp) return;
    _portalApUp = true;
    WiFi.mode(WIFI_AP_STA);
    WiFi.softAP(PORTAL_AP_SSID, strlen(PORTAL_AP_PASS) ? PORTAL_AP_PASS : nullptr);
    logPrint("[Portal] AP up: %s, IP: %s", PORTAL_AP_SSID, WiFi.softAPIP().toString().c_str());
}

inline void portalHandle() {
    if (_portalStarted) _portalServer.handleClient();
}

// WiFi failed: start AP and block until config is saved (triggers reboot)
inline void runCaptivePortal(RobotConfig& cfg) {
    portalStartAp();
    portalStart(cfg);
    logPrint("[Portal] Waiting for configuration...");
    while (true) {
        portalHandle();
        delay(2);
    }
}

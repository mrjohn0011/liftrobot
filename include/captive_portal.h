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
    <input name="srv_domain" value="%SRV_DOMAIN%" required>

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

// Start AP and block until config is saved (triggers reboot)
inline void runCaptivePortal(RobotConfig& cfg) {
    logPrint("[Portal] Starting AP: %s", PORTAL_AP_SSID);
    WiFi.softAP(PORTAL_AP_SSID, strlen(PORTAL_AP_PASS) ? PORTAL_AP_PASS : nullptr);
    logPrint("[Portal] AP IP: %s", WiFi.softAPIP().toString().c_str());

    _portalServer.on("/", HTTP_GET, [&cfg]() { _portalServer.send(200, "text/html", _portalBuildPage(cfg)); });

    _portalServer.on("/save", HTTP_POST, [&cfg]() {
        // WebServer parses application/x-www-form-urlencoded automatically via arg()
        cfg.ssid = _urlDecode(_portalServer.arg("ssid"));
        cfg.pass = _urlDecode(_portalServer.arg("pass"));
        cfg.ghToken = _urlDecode(_portalServer.arg("gh_token"));
        cfg.ghUrl = _urlDecode(_portalServer.arg("gh_url"));
        cfg.srvDomain = _urlDecode(_portalServer.arg("srv_domain"));

        configSave(cfg);
        logPrint("[Portal] Config saved. Rebooting...");

        _portalServer.send(200, "text/html",
                           "<html><body><h2>Saved! Rebooting...</h2>"
                           "<p>Connect back to your WiFi network.</p></body></html>");
        delay(1500);
        ESP.restart();
    });

    _portalServer.onNotFound([]() {
        // Redirect everything to root so captive portal opens automatically
        String url = String("http://") + WiFi.softAPIP().toString() + "/";
        _portalServer.sendHeader("Location", url, true);
        _portalServer.send(302, "text/plain", "");
    });

    _portalServer.begin();
    logPrint("[Portal] Waiting for configuration...");

    while (true) {
        _portalServer.handleClient();
        delay(2);
    }
}

#pragma once

#include <ArduinoJson.h>
#include <HTTPClient.h>
#include <Preferences.h>
#include <Update.h>

#include "config_store.h"
#include "constants.h"
#include "log.h"

// Get asset download URL by filename from the latest release.
// Returns empty string if not found.
String getAssetUrl(const JsonArray &assets, const char *name) {
    for (JsonObjectConst asset : assets) {
        if (strcmp(asset["name"], name) == 0) return asset["url"].as<String>();
    }
    return "";
}

// Resolve GitHub asset API URL to the actual CDN download URL.
// GitHub returns 302 to objects.githubusercontent.com — we follow it
// without the Authorization header, which the CDN does not accept.
String resolveDownloadUrl(const String &assetUrl) {
    HTTPClient http;
    http.begin(assetUrl);
    http.setFollowRedirects(HTTPC_DISABLE_FOLLOW_REDIRECTS);
    http.addHeader("Authorization", String("token ") + robotConfig.ghToken);
    http.addHeader("Accept", "application/octet-stream");

    int httpCode = http.GET();
    String location = "";
    if (httpCode == HTTP_CODE_FOUND || httpCode == 301 || httpCode == 307 || httpCode == 308)
        location = http.getLocation();
    else if (httpCode == HTTP_CODE_OK)
        location = assetUrl;
    else
        logPrint("Redirect failed, HTTP code: %d", httpCode);

    http.end();
    return location;
}

// Get firmware file size via Range request (bytes=0-0).
// Returns 0 if size could not be determined.
int getFirmwareSize(const String &downloadUrl) {
    HTTPClient http;
    http.begin(downloadUrl);
    http.setFollowRedirects(HTTPC_STRICT_FOLLOW_REDIRECTS);
    http.addHeader("Range", "bytes=0-0");
    const char *hdrs[] = {"Content-Range"};
    http.collectHeaders(hdrs, 1);
    int code = http.GET();
    int contentLength = 0;
    if (code == 206) {
        String cr = http.header("Content-Range");
        int slash = cr.lastIndexOf('/');
        if (slash >= 0) contentLength = cr.substring(slash + 1).toInt();
    }
    http.end();
    return contentLength;
}

// Flash firmware from downloadUrl into the OTA partition.
// Returns true on success.
bool flashFirmware(const String &downloadUrl, int contentLength) {
    if (!Update.begin(contentLength)) {
        logPrint("Not enough space for OTA");
        return false;
    }

    static uint8_t buf[1024];
    size_t written = 0;
    int lastPercent = -1;
    const int maxRetries = 10;
    int retries = 0;

    while (written < (size_t)contentLength && retries < maxRetries) {
        HTTPClient http;
        http.begin(downloadUrl);
        http.setFollowRedirects(HTTPC_STRICT_FOLLOW_REDIRECTS);
        http.addHeader("Range", String("bytes=") + written + "-");

        int code = http.GET();
        if (code != 206 && code != HTTP_CODE_OK) {
            logPrint("Range GET failed, HTTP %d, retry %d", code, retries + 1);
            http.end();
            retries++;
            delay(2000);
            continue;
        }

        WiFiClient *stream = http.getStreamPtr();
        stream->setTimeout(15000);
        bool gotData = false;

        while (written < (size_t)contentLength) {
            unsigned long waitStart = millis();
            while (!stream->available() && millis() - waitStart < 15000) delay(1);
            if (!stream->available()) {
                logPrint("Stream timeout at %d/%d, reconnecting...", written, contentLength);
                break;
            }

            size_t toRead = min(sizeof(buf), (size_t)contentLength - written);
            int bytes = stream->readBytes(buf, toRead);
            if (bytes <= 0) break;
            Update.write(buf, bytes);
            written += bytes;
            gotData = true;
            retries = 0;

            int percent = written * 100 / contentLength;
            if (percent != lastPercent) {
                logPrint("OTA progress: %d%% (%d/%d)", percent, written, contentLength);
                lastPercent = percent;
            }
        }

        http.end();
        if (!gotData) retries++;
    }

    if (written != (size_t)contentLength) {
        logPrint("OTA incomplete: %d/%d bytes", written, contentLength);
        Update.abort();
        return false;
    }

    if (!Update.end() || Update.hasError()) {
        logPrint("Update error: %d", Update.getError());
        return false;
    }

    return true;
}

// Save firmware version to Preferences and reboot the device.
void saveVersionAndReboot(const String &newVersion) {
    Preferences prefs;
    prefs.begin("ota", false);
    prefs.putString("version", newVersion);
    prefs.end();
    logPrint("Version saved: %s", newVersion.c_str());
    logPrint("OTA update complete! Rebooting...");
    delay(500);
    ESP.restart();
}

// Download and flash firmware.bin from assetUrl.
void performOTAUpdate(const String &assetUrl, const String &newVersion) {
    logPrint("Resolving download URL...");
    String downloadUrl = resolveDownloadUrl(assetUrl);
    if (downloadUrl.isEmpty()) {
        logPrint("Could not resolve firmware download URL");
        return;
    }
    logPrint("Downloading from: %s", downloadUrl.c_str());

    int contentLength = getFirmwareSize(downloadUrl);
    if (contentLength <= 0) {
        logPrint("Could not determine firmware size");
        return;
    }
    logPrint("Firmware size: %d bytes", contentLength);

    if (!flashFirmware(downloadUrl, contentLength)) return;

    saveVersionAndReboot(newVersion);
}

// Fetch the latest GitHub release and start OTA if a newer version is available.
void checkForUpdate() {
    Preferences prefs;
    prefs.begin("ota", true);
    String currentVersion = prefs.getString("version", defaultVersion);
    prefs.end();
    logPrint("Checking for firmware update...");

    HTTPClient http;
    http.begin(robotConfig.ghUrl);
    http.setFollowRedirects(HTTPC_STRICT_FOLLOW_REDIRECTS);
    http.addHeader("Authorization", String("token ") + robotConfig.ghToken);
    http.addHeader("Accept", "application/vnd.github+json");

    int httpCode = http.GET();
    if (httpCode != HTTP_CODE_OK) {
        logPrint("Release check failed, HTTP code: %d", httpCode);
        http.end();
        return;
    }

    JsonDocument doc;
    DeserializationError err = deserializeJson(doc, http.getStream());
    http.end();

    if (err) {
        logPrint("JSON parse error: %s", err.c_str());
        return;
    }

    String remoteVersion = doc["tag_name"].as<String>();
    remoteVersion.trim();
    logPrint("Current: %s, Remote: %s", currentVersion.c_str(), remoteVersion.c_str());

    if (remoteVersion == currentVersion) {
        logPrint("Firmware is up to date.");
        return;
    }

    logPrint("New version available: %s", remoteVersion.c_str());

    JsonArray assets = doc["assets"].as<JsonArray>();
    String firmwareAssetUrl = getAssetUrl(assets, "firmware.bin");

    if (firmwareAssetUrl.isEmpty()) {
        logPrint("firmware.bin not found in release assets");
        return;
    }

    performOTAUpdate(firmwareAssetUrl, remoteVersion);
}

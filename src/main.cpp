#include <ArduinoJson.h>
#include <HTTPClient.h>
#include <Preferences.h>
#include <Update.h>
#include <WiFi.h>

#define LED_PIN 2

const char *ssid = "John-VPN";
const char *password = "mrj3271100888";

const char *githubToken = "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";
const char *latestReleaseUrl = "https://api.github.com/repos/mrjohn0011/liftrobot/releases/latest";

const char *defaultVersion = "1.0.0";
Preferences prefs;
String currentVersion;

// Получить URL asset по имени файла из latest release.
// Возвращает пустую строку если не найден.
String getAssetUrl(const JsonArray &assets, const char *name)
{
  for (JsonObjectConst asset : assets)
  {
    if (strcmp(asset["name"], name) == 0)
      return asset["url"].as<String>();
  }
  return "";
}

// Resolve GitHub asset API URL to the actual CDN download URL.
// GitHub returns 302 to objects.githubusercontent.com — we follow it
// without the Authorization header, which the CDN does not accept.
String resolveDownloadUrl(const String &assetUrl)
{
  HTTPClient http;
  http.begin(assetUrl);
  http.setFollowRedirects(HTTPC_DISABLE_FOLLOW_REDIRECTS);
  http.addHeader("Authorization", String("token ") + githubToken);
  http.addHeader("Accept", "application/octet-stream");

  int httpCode = http.GET();
  String location = "";
  if (httpCode == HTTP_CODE_FOUND || httpCode == 301 || httpCode == 307 || httpCode == 308)
    location = http.getLocation();
  else if (httpCode == HTTP_CODE_OK)
    location = assetUrl; // no redirect, use as-is
  else
    Serial.printf("Redirect failed, HTTP code: %d\n", httpCode);

  http.end();
  return location;
}

void performOTAUpdate(const String &assetUrl, const String &newVersion)
{
  Serial.println("Resolving download URL...");
  String downloadUrl = resolveDownloadUrl(assetUrl);
  if (downloadUrl.isEmpty())
  {
    Serial.println("Could not resolve firmware download URL");
    return;
  }
  Serial.printf("Downloading from: %s\n", downloadUrl.c_str());

  // First request: get total content length via HEAD-like GET with Range: bytes=0-0
  int contentLength = 0;
  {
    HTTPClient http;
    http.begin(downloadUrl);
    http.setFollowRedirects(HTTPC_STRICT_FOLLOW_REDIRECTS);
    http.addHeader("Range", "bytes=0-0");
    const char *hdrs[] = {"Content-Range"};
    http.collectHeaders(hdrs, 1);
    int code = http.GET();
    // 206 Partial Content: Content-Range: bytes 0-0/TOTAL
    if (code == 206)
    {
      String cr = http.header("Content-Range");
      int slash = cr.lastIndexOf('/');
      if (slash >= 0)
        contentLength = cr.substring(slash + 1).toInt();
    }
    http.end();
  }

  if (contentLength <= 0)
  {
    Serial.println("Could not determine firmware size");
    return;
  }
  Serial.printf("Firmware size: %d bytes\n", contentLength);

  if (!Update.begin(contentLength))
  {
    Serial.println("Not enough space for OTA");
    return;
  }

  static uint8_t buf[1024];
  size_t written = 0;
  int lastPercent = -1;
  const int maxRetries = 10;
  int retries = 0;

  while (written < (size_t)contentLength && retries < maxRetries)
  {
    HTTPClient http;
    http.begin(downloadUrl);
    http.setFollowRedirects(HTTPC_STRICT_FOLLOW_REDIRECTS);
    http.addHeader("Range", String("bytes=") + written + "-");

    int code = http.GET();
    if (code != 206 && code != HTTP_CODE_OK)
    {
      Serial.printf("Range GET failed, HTTP %d, retry %d\n", code, retries + 1);
      http.end();
      retries++;
      delay(2000);
      continue;
    }

    WiFiClient *stream = http.getStreamPtr();
    stream->setTimeout(15000);
    bool gotData = false;

    while (written < (size_t)contentLength)
    {
      unsigned long waitStart = millis();
      while (!stream->available() && millis() - waitStart < 15000)
        delay(1);
      if (!stream->available())
      {
        Serial.printf("Stream timeout at %d/%d, reconnecting...\n", written, contentLength);
        break;
      }

      size_t toRead = min(sizeof(buf), (size_t)contentLength - written);
      int bytes = stream->readBytes(buf, toRead);
      if (bytes <= 0)
        break;
      Update.write(buf, bytes);
      written += bytes;
      gotData = true;
      retries = 0; // reset retries on progress

      int percent = written * 100 / contentLength;
      if (percent != lastPercent)
      {
        Serial.printf("OTA progress: %d%% (%d/%d)\n", percent, written, contentLength);
        lastPercent = percent;
      }
    }

    http.end();
    if (!gotData)
      retries++;
  }

  if (written != (size_t)contentLength)
  {
    Serial.printf("OTA incomplete: %d/%d bytes\n", written, contentLength);
    Update.abort();
    return;
  }

  if (!Update.end() || Update.hasError())
  {
    Serial.printf("Update error: %d\n", Update.getError());
    return;
  }

  prefs.begin("ota", false);
  prefs.putString("version", newVersion);
  prefs.end();
  Serial.printf("Version saved: %s\n", newVersion.c_str());
  Serial.println("OTA update complete! Rebooting...");
  delay(500);
  ESP.restart();
}

void checkForUpdate()
{
  Serial.println("Checking for firmware update...");

  // Шаг 1: получить JSON latest release
  HTTPClient http;
  http.begin(latestReleaseUrl);
  http.setFollowRedirects(HTTPC_STRICT_FOLLOW_REDIRECTS);
  http.addHeader("Authorization", String("token ") + githubToken);
  http.addHeader("Accept", "application/vnd.github+json");

  int httpCode = http.GET();
  if (httpCode != HTTP_CODE_OK)
  {
    Serial.printf("Release check failed, HTTP code: %d\n", httpCode);
    http.end();
    return;
  }

  JsonDocument doc;
  DeserializationError err = deserializeJson(doc, http.getStream());
  http.end();

  if (err)
  {
    Serial.printf("JSON parse error: %s\n", err.c_str());
    return;
  }

  String remoteVersion = doc["tag_name"].as<String>();
  remoteVersion.trim();
  Serial.printf("Current: %s, Remote: %s\n", currentVersion.c_str(), remoteVersion.c_str());

  if (remoteVersion == currentVersion)
  {
    Serial.println("Firmware is up to date.");
    return;
  }

  Serial.printf("New version available: %s\n", remoteVersion.c_str());

  JsonArray assets = doc["assets"].as<JsonArray>();
  String firmwareAssetUrl = getAssetUrl(assets, "firmware.bin");

  if (firmwareAssetUrl.isEmpty())
  {
    Serial.println("firmware.bin not found in release assets");
    return;
  }

  performOTAUpdate(firmwareAssetUrl, remoteVersion);
}

void setup()
{
  Serial.begin(115200);
  delay(500);
  Serial.println("\nBooting...");
  prefs.begin("ota", false);
  currentVersion = prefs.getString("version", defaultVersion);
  prefs.end();
  Serial.printf("Current version: %s\n", currentVersion.c_str());
  pinMode(LED_PIN, OUTPUT);

  WiFi.begin(ssid, password);
  Serial.print("Connecting to WiFi");
  while (WiFi.status() != WL_CONNECTED)
  {
    delay(500);
    Serial.print(".");
  }
  Serial.print("\nConnected. IP: ");
  Serial.println(WiFi.localIP());

  checkForUpdate();
}

void loop()
{
  static unsigned long lastToggle = 0;
  static bool ledState = false;
  if (millis() - lastToggle >= 5000)
  {
    lastToggle = millis();
    ledState = !ledState;
    digitalWrite(LED_PIN, ledState);
  }
}

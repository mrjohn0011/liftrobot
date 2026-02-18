#include <ArduinoOTA.h>
#include <HTTPClient.h>
#include <Update.h>
#include <WiFi.h>

#define LED_PIN 2

const char *ssid = "John-VPN";
const char *password = "mrj3271100888";

// --- Замените на свои ссылки из GitHub Releases ---
const char *versionUrl = "https://github.com/mrjohn0011/liftrobot/releases/latest/download/version.txt";
const char *firmwareUrl = "https://github.com/mrjohn0011/liftrobot/releases/latest/download/firmware.bin";
// --------------------------------------------------

const char *currentVersion = "1.0.0";

void performOTAUpdate()
{
  Serial.println("Starting HTTP OTA update...");
  HTTPClient http;
  http.begin(firmwareUrl);
  http.setFollowRedirects(HTTPC_STRICT_FOLLOW_REDIRECTS);
  int httpCode = http.GET();
  if (httpCode != HTTP_CODE_OK)
  {
    Serial.printf("Firmware download failed, HTTP code: %d\n", httpCode);
    http.end();
    return;
  }

  int contentLength = http.getSize();
  if (contentLength <= 0)
  {
    Serial.println("Invalid content length");
    http.end();
    return;
  }

  if (!Update.begin(contentLength))
  {
    Serial.println("Not enough space for OTA");
    http.end();
    return;
  }

  WiFiClient *stream = http.getStreamPtr();
  size_t written = Update.writeStream(*stream);
  if (written != (size_t)contentLength)
  {
    Serial.printf("Written %d of %d bytes\n", written, contentLength);
  }

  if (!Update.end() || Update.hasError())
  {
    Serial.printf("Update error: %d\n", Update.getError());
    http.end();
    return;
  }

  http.end();
  Serial.println("OTA update complete! Rebooting...");
  delay(500);
  ESP.restart();
}

void checkForUpdate()
{
  Serial.println("Checking for firmware update...");
  HTTPClient http;
  http.begin(versionUrl);
  http.setFollowRedirects(HTTPC_STRICT_FOLLOW_REDIRECTS);
  int httpCode = http.GET();
  if (httpCode != HTTP_CODE_OK)
  {
    Serial.printf("Version check failed, HTTP code: %d\n", httpCode);
    http.end();
    return;
  }

  String newVersion = http.getString();
  newVersion.trim();
  http.end();

  Serial.printf("Current version: %s, Remote version: %s\n", currentVersion, newVersion.c_str());
  if (newVersion == currentVersion)
  {
    Serial.println("Firmware is up to date.");
    return;
  }

  Serial.printf("New version available: %s\n", newVersion.c_str());
  performOTAUpdate();
}

void setup()
{
  Serial.begin(115200);
  delay(500);
  Serial.println("\nBooting...");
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
  if (millis() - lastToggle >= 400)
  {
    lastToggle = millis();
    ledState = !ledState;
    digitalWrite(LED_PIN, ledState);
  }
}

#include <Preferences.h>
#include <WiFi.h>

#include "constants.h"
#include "ota.h"

String currentVersion;

void setup()
{
  Serial.begin(115200);
  delay(500);
  Serial.println("\nBooting...");

  Preferences prefs;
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
  if (millis() - lastToggle >= 500)
  {
    lastToggle = millis();
    ledState = !ledState;
    digitalWrite(LED_PIN, ledState);
  }
}

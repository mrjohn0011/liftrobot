#include <Adafruit_PWMServoDriver.h>
#include <Preferences.h>
#include <WiFi.h>

#include "Wire.h"
#include "carriage.h"
#include "constants.h"
#include "log.h"
#include "motors.h"
#include "ota.h"

Adafruit_PWMServoDriver pwm = Adafruit_PWMServoDriver();

void systemDiagnostics() {
    logPrint("--- Test 1: Move forward ---");
    moveTracks(1000, DIR_FORWARD);
    delay(1000);

    logPrint("--- Test 2: Move backward ---");
    moveTracks(1000, DIR_BACKWARD);
    delay(1000);

    logPrint("--- Test 3: Turn left ---");
    turnTracks(DIR_LEFT);
    delay(1000);

    logPrint("--- Test 4: Turn right ---");
    turnTracks(DIR_RIGHT);
    delay(1000);

    logPrint("--- Test 5: Raise carriage 50 mm ---");
    moveCarriage(50);
    delay(1000);

    logPrint("--- Test 6: Lower carriage 50 mm ---");
    moveCarriage(-50);
    delay(1000);
}

void setup() {
    // Initialize serial
    Serial.begin(115200);
    delay(500);
    logPrint("\nBooting...");

    // Connect to WiFi
    WiFi.begin(ssid, password);
    logPrint("Connecting to WiFi...");
    while (WiFi.status() != WL_CONNECTED) {
        delay(500);
    }
    logPrint("Connected. IP: %s", WiFi.localIP().toString().c_str());

    // Check for updates
    checkForUpdate();

    // Initialize I2C
    Wire.begin(SDA_PIN, SCL_PIN);

    // Initialize PCA9685
    pwm.begin();
    pwm.setPWMFreq(1000);

    // Configure STEP pin for stepper motor
    pinMode(STEP_PIN, OUTPUT);
    digitalWrite(STEP_PIN, LOW);

    // Initial state: all motors off
    stopMotors();
    enableTracks(false);
    enableCarriage(false);
    pinMode(LED_PIN, OUTPUT);
}

void loop() {
    // Led blinking (main program)
    static unsigned long lastToggle = 0;
    static bool ledState = false;
    if (millis() - lastToggle >= 500) {
        lastToggle = millis();
        ledState = !ledState;
        digitalWrite(LED_PIN, ledState);
    }
}

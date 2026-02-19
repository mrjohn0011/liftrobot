#include <Adafruit_PWMServoDriver.h>
#include <TimerMs.h>
#include <WiFi.h>

#include "Wire.h"
#include "carriage.h"
#include "constants.h"
#include "log.h"
#include "motors.h"
#include "ota.h"
#include "servo_control.h"

Adafruit_PWMServoDriver pwm = Adafruit_PWMServoDriver();
TimerMs blinkTimer(500, 1, 0);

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

    logPrint("--- Test 7: Servo to 90 degrees ---");
    moveServo(90);
    delay(1000);

    logPrint("--- Test 8: Servo to 0 degrees ---");
    moveServo(0);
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
    pwm.setPWMFreq(PWM_FREQ_MOTORS);

    // Configure STEP pin for stepper motor
    pinMode(STEP_PIN, OUTPUT);
    digitalWrite(STEP_PIN, LOW);

    // Configure endstop pin (pin 34 is input-only on ESP32, no pull-up support)
    pinMode(ENDSTOP_PIN, INPUT);

    // Initial state: all motors off
    stopMotors();
    enableTracks(false);
    enableCarriage(false);
    pinMode(LED_PIN, OUTPUT);
}

void loop() { systemDiagnostics(); }

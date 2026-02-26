#include <Adafruit_PWMServoDriver.h>
#include <WiFi.h>

#include "Wire.h"
#include "carriage.h"
#include "constants.h"
#include "distance_sensor.h"
#include "led_status.h"
#include "log.h"
#include "motors.h"
#include "ota.h"
#include "servo_control.h"

Adafruit_PWMServoDriver pwm = Adafruit_PWMServoDriver();

void systemDiagnostics() {
    /*     logPrint("--- Test 1: Move forward ---");
        toggleTracks(true);

        moveTracks(1000, DIR_FORWARD, 40);
        delay(1000);

        logPrint("--- Test 2: Move backward ---");
        moveTracks(1000, DIR_BACKWARD, 40);
        delay(1000);

        logPrint("--- Test 3: Turn right ---");
        turnTracks(DIR_RIGHT, 40);
        delay(1000);

        logPrint("--- Test 4: Turn left ---");
        turnTracks(DIR_LEFT, 40);
        delay(1000);

        toggleTracks(false);
        toggleCarriage(true);

        logPrint("--- Test 5: Raise carriage 50 mm ---");
        moveCarriage(50);
        delay(1000);

        logPrint("--- Test 6: Lower carriage 50 mm ---");
        moveCarriage(-50);
        delay(1000);

        toggleCarriage(false);
        toggleServo(true);

        for (int degrees = 0; degrees <= 180; degrees += 10) {
            logPrint("--- Test: Servo to %d degrees ---", degrees);
            moveServo(degrees);
            delay(500);
        }

        moveServo(90);
        toggleServo(false);
        delay(1000); */

    logPrint("--- Test 7: Distance sensors ---");
    if (sensorsRead()) {
        // float angle = sensorsGetAngle();
        logPrint("Right: %u mm  Left: %u mm  Angle: %.1f deg", distanceRight, distanceLeft, 0.0f);
    }
}

void setup() {
    // Initialize serial
    Serial.begin(115200);
    delay(500);  // Extra time for monitor to connect before any I2C activity
    logPrint("\nBooting...");

    // Initialize I2C and PCA9685 early so LED works during WiFi/OTA
    Wire.begin(SDA_PIN, SCL_PIN);
    Wire1.begin(SDA1_PIN, SCL1_PIN);
    pwm.begin();
    pwm.setPWMFreq(PWM_FREQ_MOTORS);
    // ledInit();

    // Blue steady: connecting to WiFi
    // ledSetMode(LED_WIFI_CONNECTING);
    // WiFi.begin(ssid, password);
    // logPrint("Connecting to WiFi...");
    // while (WiFi.status() != WL_CONNECTED) {
    //     delay(50);
    // }
    // logPrint("Connected. IP: %s", WiFi.localIP().toString().c_str());

    // // Red steady: OTA update check
    // ledSetMode(LED_OTA_UPDATING);
    // checkForUpdate();

    // Configure STEP pin for stepper motor
    pinMode(STEP_PIN, OUTPUT);
    digitalWrite(STEP_PIN, LOW);

    // Configure endstop pin (pin 34 is input-only on ESP32, no pull-up support)
    pinMode(ENDSTOP_PIN, INPUT);

    // Initialize distance sensors
    sensorsInit();

    // Initial state: all motors off
    stopMotors();
    toggleTracks(false);
    toggleCarriage(false);

    // Green steady: main program running
    // ledSetMode(LED_RUNNING);
}

void loop() {
    systemDiagnostics();
    delay(1000);
}

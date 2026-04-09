#include <Adafruit_PWMServoDriver.h>
#include <TimerMs.h>
#include <WiFi.h>

#include "Wire.h"
#include "captive_portal.h"
#include "carriage.h"
#include "config_store.h"
#include "constants.h"
#include "distance_sensor.h"
#include "led_status.h"
#include "log.h"
#include "motors.h"
#include "ota.h"
#include "robot_state.h"
#include "servo_control.h"
#include "web_server.h"

Adafruit_PWMServoDriver pwm = Adafruit_PWMServoDriver();

// Global state
RobotAction currentAction = ACTION_IDLE;
int currentSpeed = 60;
int currentServoAngle = 90;
std::function<void()> onStateChanged = nullptr;

void connectWiFiOrPortal() {
    configLoad(robotConfig);
    ledSetMode(LED_WIFI_CONNECTING);

    bool wifiOk = false;
    if (robotConfig.ssid.length() > 0) {
        logPrint("Connecting to WiFi SSID: %s", robotConfig.ssid.c_str());
        WiFi.begin(robotConfig.ssid.c_str(), robotConfig.pass.c_str());
        uint32_t start = millis();
        while (WiFi.status() != WL_CONNECTED && millis() - start < 10000) delay(50);
        wifiOk = WiFi.status() == WL_CONNECTED;
    }

    if (!wifiOk) {
        logPrint("WiFi failed. Starting config portal...");
        runCaptivePortal(robotConfig);  // blocks until reboot
    }

    logPrint("Connected. IP: %s", WiFi.localIP().toString().c_str());
}

const char* actionToString(RobotAction a) {
    switch (a) {
        case ACTION_FORWARD:
            return "forward";
        case ACTION_BACKWARD:
            return "backward";
        case ACTION_TURNING_RIGHT:
            return "turning_right";
        case ACTION_TURNING_LEFT:
            return "turning_left";
        case ACTION_CARRIAGE_UP:
            return "carriage_up";
        case ACTION_CARRIAGE_DOWN:
            return "carriage_down";
        case ACTION_SERVO:
            return "servo";
        default:
            return "idle";
    }
}

void setup() {
    Serial.begin(115200);
    delay(500);
    logPrint("\nBooting...");

    Wire.begin(SDA_PIN, SCL_PIN);
    Wire1.begin(SDA1_PIN, SCL1_PIN);
    pwm.begin();
    pwm.setPWMFreq(PWM_FREQ_MOTORS);
    ledInit();

    connectWiFiOrPortal();

    // Red steady: OTA update check
    ledSetMode(LED_OTA_UPDATING);
    checkForUpdate();

    // Configure STEP pin for stepper motor
    pinMode(STEP_PIN, OUTPUT);
    digitalWrite(STEP_PIN, LOW);
    pinMode(ENDSTOP_PIN, INPUT);

    sensorsInit();

    stopMotors();
    toggleTracks(false);
    carriageInit();
    toggleCarriage(false);

    webServerInit();
    ledSetMode(LED_RUNNING);
}

void loop() {
    webServerHandle();
    sensorsUpdate();
    motorsUpdate();
    carriageUpdate();
    servoUpdate();
}

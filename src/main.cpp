#include <Adafruit_PWMServoDriver.h>
#include <HTTPClient.h>
#include <TimerMs.h>
#include <WiFi.h>

#include "Wire.h"
#include "carriage.h"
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

// Timers
TimerMs sensorTimer(500, 1, 0);  // 500 ms, started, period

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

    // Blue steady : connecting to WiFi
    ledSetMode(LED_WIFI_CONNECTING);
    WiFi.begin(ssid, password);
    logPrint("Connecting to WiFi...");
    while (WiFi.status() != WL_CONNECTED) {
        delay(50);
    }
    String ip = WiFi.localIP().toString();
    logPrint("Connected. IP: %s", ip.c_str());

    if (strlen(webhookUrl) > 0) {
        HTTPClient http;
        http.begin(webhookUrl);
        http.addHeader("Content-Type", "application/json");
        String body = "{\"ip\":\"" + ip + "\", \"name\":\"ESP32\"}";
        int code = http.POST(body);
        logPrint("[Webhook] POST %s → %d", webhookUrl, code);
        http.end();
    }

    // // Red steady: OTA update check
    // ledSetMode(LED_OTA_UPDATING);
    // checkForUpdate();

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
}

void loop() {
    webServerHandle();

    // Refresh sensor cache every 500 ms
    // if (sensorTimer.tick()) {
    //    sensorsRead();
    // }

    motorsUpdate();
    carriageUpdate();
}

#pragma once
#include <Adafruit_PWMServoDriver.h>

#include "constants.h"

extern Adafruit_PWMServoDriver pwm;

enum LedMode {
    LED_WIFI_CONNECTING,  // Blue steady
    LED_OTA_UPDATING,     // Red steady
    LED_RUNNING,          // Green steady
};

static LedMode _ledMode = LED_WIFI_CONNECTING;

// Set all RGB channels off
inline void _ledAllOff() {
    pwm.setPin(LED_R_CHANNEL, LED_PWM_OFF);
    pwm.setPin(LED_G_CHANNEL, LED_PWM_OFF);
    pwm.setPin(LED_B_CHANNEL, LED_PWM_OFF);
}

// Call once after PCA9685 is initialized to set initial LED state
inline void ledInit() { _ledAllOff(); }

// Set the active LED mode and apply immediately
inline void ledSetMode(LedMode mode) {
    _ledMode = mode;
    _ledAllOff();
    switch (_ledMode) {
        case LED_WIFI_CONNECTING:
            pwm.setPin(LED_B_CHANNEL, LED_PWM_FULL);
            break;
        case LED_OTA_UPDATING:
            pwm.setPin(LED_R_CHANNEL, LED_PWM_FULL);
            break;
        case LED_RUNNING:
            pwm.setPin(LED_G_CHANNEL, LED_PWM_FULL);
            break;
    }
}

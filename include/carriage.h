#pragma once
#include <Adafruit_PWMServoDriver.h>

#include "constants.h"
#include "log.h"

extern Adafruit_PWMServoDriver pwm;

void setCarriageDirection(bool up) {
    pwm.setPin(STEPPER_DIR_CHANNEL, up ? 0 : MOTOR_FULL_SPEED);
    delayMicroseconds(200);
}

void enableCarriage(bool enable) {
    // DRV8825 ENABLE is active LOW (0 = enabled, 4095 = disabled)
    pwm.setPin(STEPPER_ENABLE_CHANNEL, enable ? 0 : MOTOR_FULL_SPEED);
    delayMicroseconds(200);
}

bool makeSteps(int steps, bool ignoreEndstop = false) {
    for (int i = 0; i < steps; i++) {
        if (!ignoreEndstop && digitalRead(ENDSTOP_PIN) == LOW) {
            logPrint("Endstop triggered at step %d, stopping", i);
            return true;
        }
        digitalWrite(STEP_PIN, HIGH);
        delayMicroseconds(STEP_DELAY_US);
        digitalWrite(STEP_PIN, LOW);
        delayMicroseconds(STEP_DELAY_US);
    }
    return false;
}

void moveCarriage(int millimeters) {
    logPrint("Moving carriage %d mm", millimeters);

    enableCarriage(true);

    bool up = millimeters > 0;
    int steps = abs(millimeters) * STEPS_PER_MM;

    setCarriageDirection(up);
    bool endstopHit = makeSteps(steps);

    if (endstopHit) {
        logPrint("Endstop hit, backing off 1 mm");
        setCarriageDirection(!up);
        makeSteps(STEPS_PER_MM, true);
    }

    enableCarriage(false);

    logPrint("Carriage movement done");
}

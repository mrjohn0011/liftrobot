#pragma once
#include <Adafruit_PWMServoDriver.h>
#include <TimerMs.h>

#include "constants.h"
#include "log.h"
#include "motors.h"
#include "robot_state.h"

extern Adafruit_PWMServoDriver pwm;

// ── Internal state ────────────────────────────────────────────────────────────
// 500 ms hold timer: servo needs ~300 ms to reach position at full speed.
// After hold, PWM is cut and PCA9685 is switched back to motor frequency.
static TimerMs _servoHoldTimer(500, 0, 1);  // 500 ms, stopped, one-shot

// ── Public API ────────────────────────────────────────────────────────────────

// Move servo to angle (0-180°). Blocks motors for ~500 ms while servo travels.
// Switches PCA9685 to 50 Hz, sends pulse, returns immediately.
// servoUpdate() finishes the sequence non-blocking.
void servoMoveTo(int angle) {
    angle = constrain(angle, 0, 180);

    // Stop motors and switch PCA9685 to 50 Hz for servo
    motorsStop();
    pwm.setPWMFreq(PWM_FREQ_SERVO);

    int pulse = map(angle, 0, 180, SERVO_MIN_PULSE, SERVO_MAX_PULSE);
    pwm.setPWM(SERVO_CHANNEL, 0, pulse);

    currentServoAngle = angle;
    _servoHoldTimer.restart();
    setCurrentAction(ACTION_SERVO);
    logPrint("[Servo] Moving to %d deg (pulse %d)", angle, pulse);
}

// Call every loop() iteration.
void servoUpdate() {
    if (currentAction != ACTION_SERVO) return;
    if (!_servoHoldTimer.tick()) return;

    // Cut PWM and restore motor frequency
    pwm.setPin(SERVO_CHANNEL, 0);
    pwm.setPWMFreq(PWM_FREQ_MOTORS);
    setCurrentAction(ACTION_IDLE);
    logPrint("[Servo] Done");
}

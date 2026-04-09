#pragma once
#include <Adafruit_PWMServoDriver.h>
#include <TimerMs.h>

#include <climits>
#include <functional>

#include "constants.h"
#include "log.h"
#include "robot_state.h"

extern Adafruit_PWMServoDriver pwm;

// ── Internal state ────────────────────────────────────────────────────────────
static TimerMs _stepTimer(STEP_DELAY_US, 0, 0);  // one half-step per tick
static bool _stepPinHigh = false;
static int _stepsLeft = 0;
static bool _backoffMode = false;
static std::function<bool()> _stopCallback = nullptr;  // returns true → stop

// ── Low-level helpers ─────────────────────────────────────────────────────────
static void _carriageSetDir(bool up) {
    pwm.setPin(STEPPER_DIR_CHANNEL, up ? 0 : MOTOR_FULL_SPEED);
    delayMicroseconds(200);
}

void toggleCarriage(bool enable) {
    // DRV8825 ENABLE is active LOW (0 = enabled, 4095 = disabled)
    pwm.setPin(STEPPER_ENABLE_CHANNEL, enable ? 0 : MOTOR_FULL_SPEED);
}

// ── Internal: shared start logic ─────────────────────────────────────────────
static void _carriageBegin(bool up, int steps) {
    _stepsLeft = steps;
    _stepPinHigh = false;
    _backoffMode = false;
    _carriageSetDir(up);
    toggleCarriage(true);
    _stepTimer.restart();
    setCurrentAction(up ? ACTION_CARRIAGE_UP : ACTION_CARRIAGE_DOWN);
}

// ── Public API ────────────────────────────────────────────────────────────────

void carriageInit() { _stepTimer.setMicros(true); }

// Move by distance. mm > 0 = up, mm < 0 = down.
void carriageStart(int mm) {
    _stopCallback = nullptr;
    _carriageBegin(mm > 0, abs(mm) * STEPS_PER_MM * 2);
    logPrint("Carriage start %d mm (%d half-steps)", mm, _stepsLeft);
}

// Move until callback returns true or endstop is hit.
void carriageStartUntil(bool up, std::function<bool()> stopCallback) {
    _stopCallback = stopCallback;
    _carriageBegin(up, INT_MAX);
    logPrint("Carriage start until callback, dir=%s", up ? "up" : "down");
}

// Stop carriage immediately (e.g. from /stop handler)
void carriageStop() {
    _stepTimer.stop();
    digitalWrite(STEP_PIN, LOW);
    _stepPinHigh = false;
    _stepsLeft = 0;
    _backoffMode = false;
    _stopCallback = nullptr;
    toggleCarriage(false);
    setCurrentAction(ACTION_IDLE);
}

// Call every loop() iteration — drives the stepper non-blocking
void carriageUpdate() {
    if (currentAction != ACTION_CARRIAGE_UP && currentAction != ACTION_CARRIAGE_DOWN &&
        currentAction != ACTION_CARRIAGE_BACKOFF) {
        return;
    }

    if (!_stepTimer.tick()) return;

    if (_stepPinHigh) {
        // Falling edge
        digitalWrite(STEP_PIN, LOW);
        _stepPinHigh = false;
        _stepsLeft--;
        if (_stepsLeft == 0) {
            _stepTimer.stop();
            toggleCarriage(false);
            _stopCallback = nullptr;
            setCurrentAction(ACTION_IDLE);
            logPrint("Carriage move complete");
        }
    } else {
        // Check external stop condition
        if (!_backoffMode && _stopCallback && _stopCallback()) {
            logPrint("Carriage stop by callback");
            carriageStop();
            return;
        }
        // Check endstop
        if (!_backoffMode && digitalRead(ENDSTOP_PIN) == LOW) {
            logPrint("Endstop hit, backing off 1 mm");
            _carriageSetDir(currentAction != ACTION_CARRIAGE_UP);
            _stepsLeft = STEPS_PER_MM * 2;
            _backoffMode = true;
            _stopCallback = nullptr;
            setCurrentAction(ACTION_CARRIAGE_BACKOFF);
            return;
        }
        // Rising edge
        digitalWrite(STEP_PIN, HIGH);
        _stepPinHigh = true;
    }
}

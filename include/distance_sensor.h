#pragma once
#include <Arduino.h>
#include <TimerMs.h>

#include "constants.h"
#include "robot_state.h"

// Last measured value (mm). 0 = no valid reading / out of range.
volatile uint16_t distanceMm = 0;

static volatile uint32_t _echoStartUs = 0;
static volatile bool _echoPending = false;

static void IRAM_ATTR _onEchoChange() {
    if (digitalRead(HCSR04_ECHO_PIN) == HIGH) {
        _echoStartUs = micros();
    } else {
        uint32_t durationUs = micros() - _echoStartUs;
        uint32_t mm = durationUs / 5.8;  // speed of sound round-trip: ~58us/cm
        distanceMm = (mm > 0 && mm < HCSR04_MAX_DISTANCE_MM) ? mm : 0;
        _echoPending = false;
    }
}

// Trigger a new ping at most once per period, non-blocking.
static TimerMs _triggerTimer(60, 1, 0);  // 60 ms, started, period
static uint32_t _triggerStartUs = 0;

bool sensorsInit() {
    pinMode(HCSR04_TRIG_PIN, OUTPUT);
    digitalWrite(HCSR04_TRIG_PIN, LOW);
    pinMode(HCSR04_ECHO_PIN, INPUT);
    attachInterrupt(digitalPinToInterrupt(HCSR04_ECHO_PIN), _onEchoChange, CHANGE);
    return true;
}

void sensorsUpdate() {
    // Give up on a ping that never got an echo back (out of range / no obstacle).
    if (_echoPending && micros() - _triggerStartUs > HCSR04_TIMEOUT_US) {
        _echoPending = false;
        distanceMm = 0;
    }
    if (_echoPending) return;
    // Don't trigger while carriage is moving to avoid jitter on the step timer.
    if (currentAction == ACTION_CARRIAGE_UP || currentAction == ACTION_CARRIAGE_DOWN ||
        currentAction == ACTION_CARRIAGE_BACKOFF)
        return;
    if (!_triggerTimer.tick()) return;

    _echoPending = true;
    _triggerStartUs = micros();
    digitalWrite(HCSR04_TRIG_PIN, HIGH);
    delayMicroseconds(10);
    digitalWrite(HCSR04_TRIG_PIN, LOW);
}

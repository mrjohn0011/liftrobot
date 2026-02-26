#pragma once
#include <Adafruit_PWMServoDriver.h>
#include <TimerMs.h>

#include <functional>

#include "constants.h"
#include "log.h"
#include "robot_state.h"

extern Adafruit_PWMServoDriver pwm;

// ── Internal state ────────────────────────────────────────────────────────────
static std::function<bool()> _motorsStopCallback = nullptr;

// ── Low-level ─────────────────────────────────────────────────────────────────
void toggleTracks(bool enable) {
    if (!enable) pwm.setPWMFreq(PWM_FREQ_MOTORS);
    pwm.setPin(MOTOR_STBY_CHANNEL, enable ? 4096 : 0);
}

// Slow Decay mode for DRV8833:
// Both INx are HIGH by default; speed is controlled by PWM on one pin (inverted).
// Forward: IN1 = PWM(inverted), IN2 = HIGH
// Backward: IN1 = HIGH, IN2 = PWM(inverted)
// Stop: IN1 = HIGH, IN2 = HIGH (brake)
void setMotor(char motor, int speed) {
    int in1 = (motor == 'A') ? MOTOR_A_IN1_CHANNEL : MOTOR_B_IN1_CHANNEL;
    int in2 = (motor == 'A') ? MOTOR_A_IN2_CHANNEL : MOTOR_B_IN2_CHANNEL;

    int duty = constrain((int)(abs(speed) / 100.0f * MOTOR_FULL_SPEED), 0, MOTOR_FULL_SPEED);
    int pwm_inv = MOTOR_FULL_SPEED - duty;

    if (speed > 0) {
        pwm.setPWM(in1, 0, pwm_inv);
        pwm.setPWM(in2, 0, MOTOR_FULL_SPEED);
    } else if (speed < 0) {
        pwm.setPWM(in1, 0, MOTOR_FULL_SPEED);
        pwm.setPWM(in2, 0, pwm_inv);
    } else {
        pwm.setPWM(in1, 0, MOTOR_FULL_SPEED);  // Brake: both HIGH
        pwm.setPWM(in2, 0, MOTOR_FULL_SPEED);
    }
}

void stopMotors() {
    setMotor('A', 0);
    setMotor('B', 0);
}

// ── Internal: shared start logic ─────────────────────────────────────────────
static void _motorsBegin(int speedA, int speedB, RobotAction action) {
    toggleTracks(true);
    setMotor('A', speedA);
    setMotor('B', speedB);
    currentAction = action;
    currentSpeed = abs(speedA);
}

// ── Public API ────────────────────────────────────────────────────────────────

// Move until callback returns true.
void motorsStartMoveUntil(bool forward, std::function<bool()> stopCallback, int speed = 40) {
    _motorsStopCallback = stopCallback;
    int s = forward ? speed : -speed;
    _motorsBegin(s, s, forward ? ACTION_FORWARD : ACTION_BACKWARD);
    logPrint("[Motors] Move until callback, dir=%s %d%%", forward ? "forward" : "backward", speed);
}

// Turn until callback returns true.
void motorsStartTurnUntil(bool right, std::function<bool()> stopCallback, int speed = 40) {
    _motorsStopCallback = stopCallback;
    _motorsBegin(right ? -speed : speed, right ? speed : -speed, right ? ACTION_TURNING_RIGHT : ACTION_TURNING_LEFT);
    logPrint("[Motors] Turn until callback, dir=%s %d%%", right ? "right" : "left", speed);
}

// Stop tracks immediately.
void motorsStop() {
    stopMotors();
    toggleTracks(false);
    _motorsStopCallback = nullptr;
    currentAction = ACTION_IDLE;
}

// Call every loop() iteration.
void motorsUpdate() {
    if (currentAction != ACTION_FORWARD && currentAction != ACTION_BACKWARD && currentAction != ACTION_TURNING_RIGHT &&
        currentAction != ACTION_TURNING_LEFT) {
        return;
    }

    // Check external stop condition
    if (_motorsStopCallback && _motorsStopCallback()) {
        logPrint("[Motors] Stop by callback");
        motorsStop();
        return;
    }
}

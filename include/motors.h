#pragma once
#include <Adafruit_PWMServoDriver.h>

#include "constants.h"
#include "log.h"

extern Adafruit_PWMServoDriver pwm;

void toggleTracks(bool enable) {
    if (!enable) {
        pwm.setPWMFreq(PWM_FREQ_MOTORS);
    }
    pwm.setPin(MOTOR_STBY_CHANNEL, enable ? 4096 : 0);
}

// Slow Decay mode for DRV8833:
// Both INx are HIGH by default; speed is controlled by PWM on one pin (inverted).
// Forward: IN1 = PWM(inverted), IN2 = HIGH
// Backward: IN1 = HIGH, IN2 = PWM(inverted)
// Stop: IN1 = HIGH, IN2 = HIGH (brake)
void setMotor(char motor, int speed) {
    int in1_channel = (motor == 'A') ? MOTOR_A_IN1_CHANNEL : MOTOR_B_IN1_CHANNEL;
    int in2_channel = (motor == 'A') ? MOTOR_A_IN2_CHANNEL : MOTOR_B_IN2_CHANNEL;

    int duty = (int)(abs(speed) / 100.0f * MOTOR_FULL_SPEED);
    duty = constrain(duty, 0, MOTOR_FULL_SPEED);
    // In slow decay the PWM pin carries the complement of the desired duty
    int pwm_value = MOTOR_FULL_SPEED - duty;

    if (speed < 0) {
        pwm.setPWM(in1_channel, 0, MOTOR_FULL_SPEED);  // IN1 HIGH
        pwm.setPWM(in2_channel, 0, pwm_value);         // IN2 PWM (inverted)
    } else if (speed > 0) {
        pwm.setPWM(in1_channel, 0, pwm_value);         // IN1 PWM (inverted)
        pwm.setPWM(in2_channel, 0, MOTOR_FULL_SPEED);  // IN2 HIGH
    } else {
        pwm.setPWM(in1_channel, 0, MOTOR_FULL_SPEED);  // Brake: both HIGH
        pwm.setPWM(in2_channel, 0, MOTOR_FULL_SPEED);
    }
}

void stopMotors() {
    setMotor('A', 0);
    setMotor('B', 0);
}

void moveTracks(int time_ms, bool forward, int speed = 100) {
    logPrint("Moving %s for %d ms at %d%%", forward ? "forward" : "backward", time_ms, speed);

    setMotor('A', forward ? speed : -speed);
    setMotor('B', forward ? speed : -speed);

    delay(time_ms);

    stopMotors();

    logPrint("Movement done");
}

void turnTracks(bool right, int speed = 100) {
    logPrint("Turning %s at %d%%", right ? "right" : "left", speed);

    if (right) {
        setMotor('A', -speed);
        setMotor('B', speed);
    } else {
        setMotor('A', speed);
        setMotor('B', -speed);
    }

    // TODO: Turn for a fixed time (change when sensor feedback is implemented)
    delay(500);

    stopMotors();
    logPrint("Turn done");
}

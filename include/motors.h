#pragma once
#include <Adafruit_PWMServoDriver.h>

#include "constants.h"
#include "log.h"

extern Adafruit_PWMServoDriver pwm;

void enableTracks(bool active) { pwm.setPin(MOTOR_STBY_CHANNEL, active ? 4096 : 0); }

void setMotor(char motor, int speed) {
    int in1_channel = (motor == 'A') ? MOTOR_A_IN1_CHANNEL : MOTOR_B_IN1_CHANNEL;
    int in2_channel = (motor == 'A') ? MOTOR_A_IN2_CHANNEL : MOTOR_B_IN2_CHANNEL;

    int pwm_value = (int)(abs(speed) / 100.0f * MOTOR_FULL_SPEED);
    pwm_value = constrain(pwm_value, 0, MOTOR_FULL_SPEED);

    if (speed > 0) {
        pwm.setPWM(in1_channel, 0, pwm_value);
        pwm.setPin(in2_channel, 0);
    } else if (speed < 0) {
        pwm.setPin(in1_channel, 0);
        pwm.setPWM(in2_channel, 0, pwm_value);
    } else {
        pwm.setPin(in1_channel, 0);
        pwm.setPin(in2_channel, 0);
    }
}

void stopMotors() {
    setMotor('A', 0);
    setMotor('B', 0);
}

void moveTracks(int time_ms, bool forward, int speed = 100) {
    logPrint("Moving %s for %d ms at %d%%", forward ? "forward" : "backward", time_ms, speed);

    enableTracks(true);

    setMotor('A', forward ? speed : -speed);
    setMotor('B', forward ? speed : -speed);

    delay(time_ms);

    stopMotors();
    enableTracks(false);

    logPrint("Movement done");
}

void turnTracks(bool left, int speed = 100) {
    logPrint("Turning %s at %d%%", left ? "left" : "right", speed);

    enableTracks(true);

    if (left) {
        setMotor('A', -speed);
        setMotor('B', speed);
    } else {
        setMotor('A', speed);
        setMotor('B', -speed);
    }

    // TODO: Turn for a fixed time (change when sensor feedback is implemented)
    delay(500);

    stopMotors();
    enableTracks(false);

    logPrint("Turn done");
}

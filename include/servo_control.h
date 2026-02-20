#pragma once
#include <Adafruit_PWMServoDriver.h>

#include "constants.h"
#include "log.h"
#include "motors.h"

extern Adafruit_PWMServoDriver pwm;

void toggleServo(bool enable) {
    if (enable) {
        stopMotors();
        toggleTracks(false);
        pwm.setPWMFreq(PWM_FREQ_SERVO);
    }
    pwm.setPin(SERVO_CHANNEL, 0);
}

// Moves MG90S servo to a given angle (0-180 degrees).
// Stops all motors, switches PCA9685 to 50 Hz, moves servo,
// then switches back to 1000 Hz for motors.
void moveServo(int angle) {
    angle = constrain(angle, 0, 180);
    logPrint("Moving servo to %d degrees", angle);

    // Map angle to pulse count (SERVO_MIN_PULSE..SERVO_MAX_PULSE)
    int pulse = map(angle, 0, 180, SERVO_MIN_PULSE, SERVO_MAX_PULSE);
    pwm.setPWM(SERVO_CHANNEL, 0, pulse);

    // Hold position briefly so servo reaches target
    delay(500);

    logPrint("Servo move done");
}

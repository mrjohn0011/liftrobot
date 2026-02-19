#pragma once
#include <Adafruit_PWMServoDriver.h>

#include "constants.h"
#include "log.h"
#include "motors.h"

extern Adafruit_PWMServoDriver pwm;

// Releases servo PWM signal (channel set to 0) without disconnecting physically.
// Call this before switching back to motor frequency.
void releaseServo() {
    pwm.setPin(SERVO_CHANNEL, 0);
}

// Moves MG90S servo to a given angle (0-180 degrees).
// Stops all motors, switches PCA9685 to 50 Hz, moves servo,
// then switches back to 1000 Hz for motors.
void moveServo(int angle) {
    angle = constrain(angle, 0, 180);
    logPrint("Moving servo to %d degrees", angle);

    // Stop motors and disable tracks before frequency change
    stopMotors();
    enableTracks(false);

    // Switch PCA9685 to 50 Hz for servo control
    pwm.setPWMFreq(PWM_FREQ_SERVO);

    // Map angle to pulse count (SERVO_MIN_PULSE..SERVO_MAX_PULSE)
    int pulse = map(angle, 0, 180, SERVO_MIN_PULSE, SERVO_MAX_PULSE);
    pwm.setPWM(SERVO_CHANNEL, 0, pulse);

    // Hold position briefly so servo reaches target
    delay(500);

    // Release servo signal before frequency switch
    releaseServo();

    // Restore motor frequency
    pwm.setPWMFreq(PWM_FREQ_MOTORS);

    logPrint("Servo move done, motors frequency restored to %d Hz", PWM_FREQ_MOTORS);
}

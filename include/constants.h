#pragma once

#define LED_PIN 2

// Default firmware version (used when NVS has no saved version)
inline const char *defaultVersion = "1.0.0";

// Endstop switch pin
#define ENDSTOP_PIN 34

// HC-SR04 ultrasonic distance sensor
#define HCSR04_TRIG_PIN 32
#define HCSR04_ECHO_PIN 35
#define HCSR04_MAX_DISTANCE_MM 4000  // ~4m max reliable range for HC-SR04
#define HCSR04_TIMEOUT_US 25000      // echo timeout (~4.3m round trip), out-of-range guard

// PCA9685 channels for TB6612FNG (track motors)
// A = Left track, B = Right track (physical wiring)
// IN1/IN2 swapped per-motor to correct direction per physical wiring
#define MOTOR_A_IN1_CHANNEL 15  // AIN2 pin → acts as IN1 (Left track)
#define MOTOR_A_IN2_CHANNEL 14  // AIN1 pin → acts as IN2 (Left track)
#define MOTOR_STBY_CHANNEL 13   // STBY (Standby)
#define MOTOR_B_IN2_CHANNEL 12  // BIN1 pin → acts as IN2 (Right track)
#define MOTOR_B_IN1_CHANNEL 11  // BIN2 pin → acts as IN1 (Right track)
#define MOTOR_A_PWM_CHANNEL 5   // PWM for motor A (Left track)
#define MOTOR_B_PWM_CHANNEL 4   // PWM for motor B (Right track)

// DRV8825 (stepper motor)
#define STEPPER_DIR_CHANNEL 8      // DIR PCA9685 channel
#define STEPPER_ENABLE_CHANNEL 10  // ENABLE PCA9685 channel
#define STEP_PIN 23                // STEP (connected to GPIO23)

// NEMA17 stepper motor constants
#define STEPS_PER_MM 25    // Steps per millimeter (T8 axis with 8mm per rotation)
#define STEP_DELAY_US 700  // Delay between steps in microseconds

// DRV8833 PWM values
#define MOTOR_FULL_SPEED 4095  // Maximum value for 12-bit PWM

// Direction constants
#define DIR_FORWARD 1
#define DIR_BACKWARD 0
#define DIR_LEFT 0
#define DIR_RIGHT 1

// PCA9685 channel for MG90S servo
#define SERVO_CHANNEL 0

// PCA9685 PWM frequencies
#define PWM_FREQ_MOTORS 1000  // Hz for DC/stepper motors
#define PWM_FREQ_SERVO 50     // Hz for servo (MG90S standard)

// MG90S pulse widths at 50 Hz (pulse count out of 4096 for 20ms period)
// 1ms = 204, 1.5ms = 307, 2ms = 409
#define SERVO_MIN_PULSE 204  // ~0 degrees (1ms pulse)
#define SERVO_MAX_PULSE 409  // ~180 degrees (2ms pulse)

// PCA9685 channels for RGB LED (common cathode)
// Common cathode: 0 = ON (full brightness), 4096 = OFF
#define LED_R_CHANNEL 9
#define LED_G_CHANNEL 7
#define LED_B_CHANNEL 6

// RGB LED PWM brightness values (common cathode: inverted logic)
#define LED_PWM_OFF 4096
#define LED_PWM_FULL 0

// Speed constants
#define DEFAULT_SPEED 40
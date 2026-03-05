#pragma once

#define LED_PIN 2

// WiFi and OTA
inline const char *ssid = "John-WIFI-HS";
inline const char *password = "mrj3271100888";

inline const char *githubToken =
    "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";
inline const char *latestReleaseUrl = "https://api.github.com/repos/mrjohn0011/liftrobot/releases/latest";

inline const char *defaultVersion = "1.0.0";

inline const char *webhookUrl = "https://server.diplodocus-cobra.ts.net/";

// ESP32 STEP pin for DRV8825
#define STEP_PIN 23

// Endstop switch pin
#define ENDSTOP_PIN 34

// I2C bus 0 - right VL53L0X sensor
#define SDA_PIN 21
#define SCL_PIN 22

// I2C bus 1 - left VL53L0X sensor
#define SDA1_PIN 18
#define SCL1_PIN 19

// PCA9685 channels for DRV8833 (track motors)
#define MOTOR_A_IN2_CHANNEL 15  // AIN2 (Right track)
#define MOTOR_A_IN1_CHANNEL 14  // AIN1 (Right track)
#define MOTOR_STBY_CHANNEL 13   // STBY (Standby)
#define MOTOR_B_IN1_CHANNEL 12  // BIN1 (Left track)
#define MOTOR_B_IN2_CHANNEL 11  // BIN2 (Left track)
#define MOTOR_A_PWM_CHANNEL 5   // PWM for motor A (Right track)
#define MOTOR_B_PWM_CHANNEL 4   // PWM for motor B (Left track)

// PCA9685 channels for DRV8825 (stepper motor)
#define STEPPER_DIR_CHANNEL 8      // DIR
#define STEPPER_ENABLE_CHANNEL 10  // ENABLE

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

// VL53L0X distance sensors
#define SENSORS_USONIC_MM 155         // Distance between sensors and ultrasonic sensor in mm
#define SENSOR_BASELINE_MM 40         // Physical distance between sensors in mm
#define VL53L0X_I2C_ADDR 0x29         // Default VL53L0X address
#define VL53L0X_MAX_DISTANCE_MM 8190  // Out of range value from VL53L0X

// Speed constants
#define DEFAULT_SPEED 40
#define FULL_SPEED_MPS 1          // Full speed in meters per second (friction included)
#define FULL_TURN_DEG_PER_S 360   // Full turn speed in degrees per second (friction included)
#define FRICTION_COEFFICIENT 1.1  // Empirical friction coefficient for speed calculations
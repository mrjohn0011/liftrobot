#pragma once

#define LED_PIN 2

// WiFi and OTA
inline const char *ssid = "John-VPN";
inline const char *password = "mrj3271100888";

inline const char *githubToken =
    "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";
inline const char *latestReleaseUrl = "https://api.github.com/repos/mrjohn0011/liftrobot/releases/latest";

inline const char *defaultVersion = "1.0.0";

// ESP32 STEP pin for DRV8825
#define STEP_PIN 23

// Endstop switch pin
#define ENDSTOP_PIN 34

// I2C pins for ESP32 (default)
#define SDA_PIN 21
#define SCL_PIN 22

// PCA9685 channels for DRV8833 (track motors)
#define MOTOR_A_IN2_CHANNEL 15  // AIN2
#define MOTOR_A_IN1_CHANNEL 14  // AIN1
#define MOTOR_STBY_CHANNEL 13   // STBY (Standby)
#define MOTOR_B_IN1_CHANNEL 12  // BIN1
#define MOTOR_B_IN2_CHANNEL 11  // BIN2

// PCA9685 channels for DRV8825 (stepper motor)
#define STEPPER_DIR_CHANNEL 8      // DIR
#define STEPPER_ENABLE_CHANNEL 10  // ENABLE

// NEMA17 stepper motor constants
#define STEPS_PER_MM 25     // Steps per millimeter (T8 axis with 8mm per rotation)
#define STEP_DELAY_US 1000  // Delay between steps in microseconds

// DRV8833 PWM values
#define MOTOR_FULL_SPEED 4096  // Maximum value for 12-bit PWM

// Direction constants
#define DIR_FORWARD 1
#define DIR_BACKWARD 0
#define DIR_LEFT 0
#define DIR_RIGHT 1
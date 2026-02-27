#pragma once
#include <Adafruit_PWMServoDriver.h>
#include <Adafruit_VL53L0X.h>
#include <TimerMs.h>

#include "Wire.h"
#include "constants.h"
#include "log.h"

extern Adafruit_PWMServoDriver pwm;

// Sensor objects
// Right sensor: bus 0 (Wire,  SDA=21, SCL=22)
// Left sensor:  bus 1 (Wire1, SDA=18, SCL=19)
static Adafruit_VL53L0X sensorRight;
static Adafruit_VL53L0X sensorLeft;

// Last measured values (mm)
uint16_t distanceRight = 0;
uint16_t distanceLeft = 0;

// Flag: true after successful sensorsInit()
static bool sensorsReady = false;

bool sensorsInit() {
    if (!sensorRight.begin(VL53L0X_I2C_ADDR, false, &Wire)) {
        logPrint("[Sensor] ERROR: right VL53L0X init failed (SDA=%d SCL=%d)", SDA_PIN, SCL_PIN);
        return false;
    }

    if (!sensorLeft.begin(VL53L0X_I2C_ADDR, false, &Wire1)) {
        logPrint("[Sensor] ERROR: left VL53L0X init failed (SDA=%d SCL=%d)", SDA1_PIN, SCL1_PIN);
        return false;
    }

    // Start continuous measurement mode (~timingBudget interval)
    sensorRight.startRangeContinuous();
    sensorLeft.startRangeContinuous();

    sensorsReady = true;
    logPrint("[Sensor] Both sensors ready, continuous mode started");
    return true;
}

// Call every loop() — reads sensors at most once per 200 ms, non-blocking.
// Skipped entirely while carriage is moving to avoid I2C jitter on step timer.
static TimerMs _sensorTimer(200, 1, 0);  // 200 ms, started, period

void sensorsUpdate() {
    if (!sensorsReady) return;
    // Don't read sensors while carriage is moving to avoid I2C jitter on step timer
    if (currentAction == ACTION_CARRIAGE_UP || currentAction == ACTION_CARRIAGE_DOWN ||
        currentAction == ACTION_CARRIAGE_BACKOFF)
        return;
    if (!_sensorTimer.tick()) return;

    if (sensorRight.isRangeComplete()) {
        VL53L0X_RangingMeasurementData_t m;
        sensorRight.getRangingMeasurement(&m, false);
        if ((m.RangeStatus == 0 || m.RangeStatus == 2) && m.RangeMilliMeter < VL53L0X_MAX_DISTANCE_MM) {
            distanceRight = m.RangeMilliMeter;
        } else {
            distanceRight = 0;
        }
    }

    if (sensorLeft.isRangeComplete()) {
        VL53L0X_RangingMeasurementData_t m;
        sensorLeft.getRangingMeasurement(&m, false);
        if ((m.RangeStatus == 0 || m.RangeStatus == 2) && m.RangeMilliMeter < VL53L0X_MAX_DISTANCE_MM) {
            distanceLeft = m.RangeMilliMeter;
        } else {
            distanceLeft = 0;
        }
    }
}

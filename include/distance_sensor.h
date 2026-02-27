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

// Piecewise-linear calibration: corrected = raw * scale + offset
// Segments derived from measurements at 100, 150, 200, 300 mm
// raw breakpoints:  Right [85, 165, 211, 303]  Left [52, 183, 222, 284]
// real breakpoints: both  [100, 150, 200, 300]
struct CalibSegment {
    float rawLo;
    float scale;
    float offset;
};

static const CalibSegment calibRight[] = {
    {0, 0.417f, 64.6f},     // raw <  133: segment 100–120 mm
    {133, 0.938f, -4.8f},   // raw >= 133 && < 165: segment 120–150 mm
    {165, 1.087f, -29.4f},  // raw >= 165: segment 150–300 mm
};

static const CalibSegment calibLeft[] = {
    {0, 0.382f, 80.1f},      // raw <  183: segment 100–150 mm
    {183, 1.282f, -84.6f},   // raw >= 183 && < 222: segment 150–200 mm
    {222, 1.613f, -158.1f},  // raw >= 222: segment 200–300 mm
};

static uint16_t applyCalib(uint16_t raw, const CalibSegment* segs, uint8_t count) {
    const CalibSegment* seg = &segs[0];
    for (uint8_t i = count - 1; i > 0; i--) {
        if (raw >= segs[i].rawLo) {
            seg = &segs[i];
            break;
        }
    }
    int32_t result = (int32_t)(raw * seg->scale + seg->offset);
    return (result > 0) ? (uint16_t)result : 0;
}

bool sensorsInit() {
    if (!sensorRight.begin(VL53L0X_I2C_ADDR, false, &Wire)) {
        logPrint("[Sensor] ERROR: right VL53L0X init failed (SDA=%d SCL=%d)", SDA_PIN, SCL_PIN);
        return false;
    }
    logPrint("[Sensor] Right VL53L0X OK at 0x%02X", VL53L0X_I2C_ADDR);

    if (!sensorLeft.begin(VL53L0X_I2C_ADDR, false, &Wire1)) {
        logPrint("[Sensor] ERROR: left VL53L0X init failed (SDA=%d SCL=%d)", SDA1_PIN, SCL1_PIN);
        return false;
    }
    logPrint("[Sensor] Left VL53L0X OK at 0x%02X", VL53L0X_I2C_ADDR);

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
    if (currentAction == ACTION_CARRIAGE_UP || currentAction == ACTION_CARRIAGE_DOWN ||
        currentAction == ACTION_CARRIAGE_BACKOFF)
        return;
    if (!_sensorTimer.tick()) return;

    if (sensorRight.isRangeComplete()) {
        VL53L0X_RangingMeasurementData_t m;
        sensorRight.getRangingMeasurement(&m, false);
        if ((m.RangeStatus == 0 || m.RangeStatus == 2) && m.RangeMilliMeter < 8190) {
            distanceRight = applyCalib(m.RangeMilliMeter, calibRight, 3);
        }
    }

    if (sensorLeft.isRangeComplete()) {
        VL53L0X_RangingMeasurementData_t m;
        sensorLeft.getRangingMeasurement(&m, false);
        if ((m.RangeStatus == 0 || m.RangeStatus == 2) && m.RangeMilliMeter < 8190) {
            distanceLeft = applyCalib(m.RangeMilliMeter, calibLeft, 3);
        }
    }
}

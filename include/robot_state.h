#pragma once
#include <TimerMs.h>

enum RobotAction {
    ACTION_IDLE,
    ACTION_FORWARD,
    ACTION_BACKWARD,
    ACTION_TURNING_RIGHT,
    ACTION_TURNING_LEFT,
    ACTION_CARRIAGE_UP,
    ACTION_CARRIAGE_DOWN,
    ACTION_CARRIAGE_BACKOFF
};

extern RobotAction currentAction;
extern int currentSpeed;

extern TimerMs sensorTimer;

const char* actionToString(RobotAction a);

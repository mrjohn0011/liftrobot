#pragma once
#include <functional>

enum RobotAction {
    ACTION_IDLE,
    ACTION_FORWARD,
    ACTION_BACKWARD,
    ACTION_TURNING_RIGHT,
    ACTION_TURNING_LEFT,
    ACTION_CARRIAGE_UP,
    ACTION_CARRIAGE_DOWN,
    ACTION_CARRIAGE_BACKOFF,
    ACTION_SERVO
};

extern RobotAction currentAction;
extern int currentSpeed;
extern int currentServoAngle;
extern std::function<void()> onStateChanged;

inline void setCurrentAction(RobotAction a) {
    if (currentAction == a) return;
    currentAction = a;
    if (onStateChanged) onStateChanged();
}

const char* actionToString(RobotAction a);

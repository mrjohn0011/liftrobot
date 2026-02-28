#pragma once
#include <ArduinoJson.h>
#include <WebServer.h>

#include "carriage.h"
#include "distance_sensor.h"
#include "log.h"
#include "motors.h"
#include "robot_state.h"
#include "servo_control.h"

WebServer server(80);

static void sendJson(int code, const char* body) { server.send(code, "application/json", body); }

static void sendError(int code, const char* msg) {
    JsonDocument doc;
    doc["error"] = msg;
    String body;
    serializeJson(doc, body);
    server.send(code, "application/json", body);
}

static int parseSpeed() {
    if (server.hasArg("speed")) {
        return constrain(server.arg("speed").toInt(), 0, 100);
    }
    return DEFAULT_SPEED;
}

static int parseTimeout() {
    return server.hasArg("timeout") ? server.arg("timeout").toInt() : 0;
}

static int parseMinDistance() {
    return server.hasArg("minDistance") ? server.arg("minDistance").toInt() : 0;
}

// Build a combined stop condition from optional timeout (ms) and minDistance (mm).
// Returns nullptr if neither is specified (run indefinitely).
static std::function<bool()> makeStopCondition(bool forward, int timeoutMs, int minDist) {
    bool hasTimeout = timeoutMs > 0;
    bool hasDist = minDist > 0;

    if (!hasTimeout && !hasDist) return nullptr;

    uint32_t deadline = hasTimeout ? millis() + (uint32_t)timeoutMs : 0;

    return [deadline, minDist, hasTimeout, hasDist, forward]() -> bool {
        if (hasTimeout && millis() >= deadline) return true;
        if (hasDist) {
            int dR = distanceRight, dL = distanceLeft;
            if (dR == 0 && dL == 0) return false;  // no valid reading, don't stop
            if (forward) {
                // Stop when closest obstacle is nearer than minDist
                int d = min(dR, dL);
                if (d < minDist) return true;
            } else {
                // Stop when farthest sensor exceeds minDist (backing away)
                int d = max(dR, dL);
                if (d > minDist) return true;
            }
        }
        return false;
    };
}

// POST /forward
static void handleForward() {
    if (currentAction != ACTION_IDLE) {
        sendError(409, "Robot is busy");
        return;
    }
    int speed = parseSpeed(), ms = parseTimeout(), dist = parseMinDistance();
    motorsStartMoveUntil(true, makeStopCondition(true, ms, dist), speed);
    sendJson(200, "{\"action\":\"forward\"}");
}

// POST /backward
static void handleBackward() {
    if (currentAction != ACTION_IDLE) {
        sendError(409, "Robot is busy");
        return;
    }
    int speed = parseSpeed(), ms = parseTimeout(), dist = parseMinDistance();
    motorsStartMoveUntil(false, makeStopCondition(false, ms, dist), speed);
    sendJson(200, "{\"action\":\"backward\"}");
}

// POST /right
static void handleRight() {
    if (currentAction != ACTION_IDLE) {
        sendError(409, "Robot is busy");
        return;
    }
    int speed = parseSpeed(), ms = parseTimeout(), dist = parseMinDistance();
    motorsStartTurnUntil(true, makeStopCondition(true, ms, dist), speed);
    sendJson(200, "{\"action\":\"turning_right\"}");
}

// POST /left
static void handleLeft() {
    if (currentAction != ACTION_IDLE) {
        sendError(409, "Robot is busy");
        return;
    }
    int speed = parseSpeed(), ms = parseTimeout(), dist = parseMinDistance();
    motorsStartTurnUntil(false, makeStopCondition(true, ms, dist), speed);
    sendJson(200, "{\"action\":\"turning_left\"}");
}

// POST /carriage/up
static void handleCarriageUp() {
    if (currentAction != ACTION_IDLE) {
        sendError(409, "Robot is busy");
        return;
    }
    int mm = server.hasArg("mm") ? constrain(server.arg("mm").toInt(), 1, 200) : 200;
    carriageStart(mm);
    sendJson(200, "{\"action\":\"carriage_up\"}");
}

// POST /carriage/down
static void handleCarriageDown() {
    if (currentAction != ACTION_IDLE) {
        sendError(409, "Robot is busy");
        return;
    }
    int mm = server.hasArg("mm") ? constrain(server.arg("mm").toInt(), 1, 200) : 10;
    carriageStart(-mm);
    sendJson(200, "{\"action\":\"carriage_down\"}");
}

// POST /servo?angle=N
static void handleServo() {
    if (currentAction != ACTION_IDLE) {
        sendError(409, "Robot is busy");
        return;
    }
    if (!server.hasArg("angle")) {
        sendError(400, "Missing angle");
        return;
    }
    int angle = constrain(server.arg("angle").toInt(), 0, 180);
    servoMoveTo(angle);
    sendJson(200, "{\"action\":\"servo\"}");
}

// POST /stop
static void handleStop() {
    if (currentAction == ACTION_IDLE) {
        sendError(409, "Already stopped");
        return;
    }
    motorsStop();
    carriageStop();
    logPrint("[HTTP] Stop");
    sendJson(200, "{\"action\":\"idle\"}");
}

// GET /state
static void handleState() {
    JsonDocument doc;
    doc["action"] = actionToString(currentAction);
    doc["speed"] = currentSpeed;
    doc["servo_angle"] = currentServoAngle;
    doc["distance_right_mm"] = distanceRight;
    doc["distance_left_mm"] = distanceLeft;
    String body;
    serializeJson(doc, body);
    server.send(200, "application/json", body);
}

static void handleNotFound() { sendError(404, "Not found"); }

void webServerInit() {
    server.on("/forward", HTTP_POST, handleForward);
    server.on("/backward", HTTP_POST, handleBackward);
    server.on("/right", HTTP_POST, handleRight);
    server.on("/left", HTTP_POST, handleLeft);
    server.on("/carriage/up", HTTP_POST, handleCarriageUp);
    server.on("/carriage/down", HTTP_POST, handleCarriageDown);
    server.on("/servo", HTTP_POST, handleServo);
    server.on("/stop", HTTP_POST, handleStop);
    server.on("/state", HTTP_GET, handleState);
    server.onNotFound(handleNotFound);
    server.begin();
    logPrint("[HTTP] Server started on port 80");
}

void webServerHandle() { server.handleClient(); }

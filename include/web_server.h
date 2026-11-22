#pragma once
#include "ws_url.h"
#include <ArduinoJson.h>
#include <WebSocketsClient.h>

#include "carriage.h"
#include "config_store.h"
#include "distance_sensor.h"
#include "log.h"
#include "motors.h"
#include "robot_state.h"
#include "servo_control.h"

static WebSocketsClient wsClient;
static bool wsConnected = false;

static void wsSend(String s) {
    if (wsConnected) wsClient.sendTXT(s);
}

static void sendError(const char* error) {
    JsonDocument doc;
    doc["type"] = "ack";
    doc["ok"] = false;
    doc["error"] = error;
    String s;
    serializeJson(doc, s);
    wsSend(s);
}

static void pushState() {
    JsonDocument doc;
    doc["type"] = "state";
    doc["action"] = actionToString(currentAction);
    doc["speed"] = currentSpeed;
    doc["servo_angle"] = currentServoAngle;
    doc["distance_mm"] = distanceMm;
    String s;
    serializeJson(doc, s);
    wsSend(s);
}

// Build a combined stop condition from optional timeout (ms) and minDistance (mm).
// Returns nullptr if neither is specified (run indefinitely).
static std::function<bool()> makeStopCondition(bool forward, int timeoutMs, int minDist) {
    bool hasTimeout = timeoutMs > 0;
    bool hasDist = minDist > 0;

    if (!hasTimeout && !hasDist) return nullptr;

    uint32_t deadline = hasTimeout ? millis() + (uint32_t)timeoutMs : 0;

    return [deadline, minDist, hasTimeout, hasDist, forward]() -> bool {
        if (hasTimeout && millis() >= deadline) {
            logPrint("[Stop] timeout expired (deadline=%lu now=%lu)", deadline, millis());
            return true;
        }
        if (hasDist) {
            int d = distanceMm;
            if (d == 0) return false;
            if (forward) {
                if (d < minDist) return true;
            } else {
                if (d > minDist) return true;
            }
        }
        return false;
    };
}

static void dispatchCommand(JsonDocument& doc) {
    const char* cmd = doc["cmd"] | "";
    int speed = doc["speed"].is<int>() ? constrain((int)doc["speed"], 0, 100) : DEFAULT_SPEED;
    int ms = doc["timeout"] | 0;
    int dist = doc["minDistance"] | 0;
    logPrint("[WS] cmd=%s speed=%d timeout=%d minDistance=%d (millis=%lu)", cmd, speed, ms, dist, millis());

    if (strcmp(cmd, "get_config") == 0) {
        JsonDocument out;
        out["type"] = "config";
        out["ssid"] = robotConfig.ssid;
        out["pass"] = robotConfig.pass;
        out["gh_token"] = robotConfig.ghToken;
        out["gh_url"] = robotConfig.ghUrl;
        out["srv_domain"] = robotConfig.srvDomain;
        String json;
        serializeJson(out, json);
        wsSend(json);
    } else if (strcmp(cmd, "get_state") == 0) {
        pushState();

    } else if (strcmp(cmd, "forward") == 0) {
        if (currentAction != ACTION_IDLE) {
            sendError("Robot is busy");
            return;
        }
        motorsStartMoveUntil(true, makeStopCondition(true, ms, dist), speed);

    } else if (strcmp(cmd, "backward") == 0) {
        if (currentAction != ACTION_IDLE) {
            sendError("Robot is busy");
            return;
        }
        motorsStartMoveUntil(false, makeStopCondition(false, ms, dist), speed);

    } else if (strcmp(cmd, "right") == 0) {
        if (currentAction != ACTION_IDLE) {
            sendError("Robot is busy");
            return;
        }
        motorsStartTurnUntil(true, makeStopCondition(true, ms, dist), speed);

    } else if (strcmp(cmd, "left") == 0) {
        if (currentAction != ACTION_IDLE) {
            sendError("Robot is busy");
            return;
        }
        motorsStartTurnUntil(false, makeStopCondition(true, ms, dist), speed);

    } else if (strcmp(cmd, "stop") == 0) {
        if (currentAction == ACTION_IDLE) {
            sendError("Already stopped");
            return;
        }
        motorsStop();
        carriageStop();

    } else if (strcmp(cmd, "carriage_up") == 0) {
        if (currentAction != ACTION_IDLE) {
            sendError("Robot is busy");
            return;
        }
        int mm = doc["mm"].is<int>() ? constrain((int)doc["mm"], 1, 200) : 200;
        carriageStart(mm);

    } else if (strcmp(cmd, "carriage_down") == 0) {
        if (currentAction != ACTION_IDLE) {
            sendError("Robot is busy");
            return;
        }
        int mm = doc["mm"].is<int>() ? constrain((int)doc["mm"], 1, 200) : 10;
        carriageStart(-mm);

    } else if (strcmp(cmd, "servo") == 0) {
        if (currentAction != ACTION_IDLE) {
            sendError("Robot is busy");
            return;
        }
        if (!doc["angle"].is<int>()) {
            sendError("Missing angle");
            return;
        }
        int angle = constrain((int)doc["angle"], 0, 180);
        servoMoveTo(angle);

    } else if (strcmp(cmd, "save_config") == 0) {
        // Empty/missing fields never overwrite stored values
        auto keep = [&](const char* k, String& dst) {
            const char* v = doc[k] | "";
            if (v[0]) dst = v;
        };
        keep("ssid", robotConfig.ssid);
        keep("pass", robotConfig.pass);
        keep("gh_token", robotConfig.ghToken);
        keep("gh_url", robotConfig.ghUrl);
        keep("srv_domain", robotConfig.srvDomain);
        configSave(robotConfig);
        logPrint("[WS] Config saved. Rebooting...");
        wsSend(String("{\"type\":\"ack\",\"ok\":true}"));
        delay(500);
        ESP.restart();

    } else {
        sendError("Unknown command");
    }
}

static void onWsEvent(WStype_t type, uint8_t* payload, size_t length) {
    switch (type) {
        case WStype_CONNECTED:
            wsConnected = true;
            logPrint("[WS] Connected to server (millis=%lu)", millis());
            break;
        case WStype_DISCONNECTED:
            wsConnected = false;
            logPrint("[WS] Disconnected");
            break;
        case WStype_TEXT: {
            JsonDocument doc;
            DeserializationError err = deserializeJson(doc, payload, length);
            if (err) {
                logPrint("[WS] JSON parse error: %s", err.c_str());
                return;
            }
            dispatchCommand(doc);
            break;
        }
        default:
            break;
    }
}

void webServerInit() {
    onStateChanged = []() { pushState(); };
    ParsedUrl url = parseUrl(robotConfig.srvDomain);
    if (url.useTls) {
        wsClient.beginSSL(url.host.c_str(), url.port, "/robot");
    } else {
        wsClient.begin(url.host.c_str(), url.port, "/robot");
    }
    wsClient.onEvent(onWsEvent);
    wsClient.setReconnectInterval(5000);
    logPrint("[WS] Connecting to server...");
}

void webServerHandle() { wsClient.loop(); }

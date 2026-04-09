"""
Mock robot for testing — connects to the broker server as a robot client.

Mirrors the real robot behavior (web_server.h / motors.h / carriage.h):
  - Rejects commands with "Robot is busy" when not idle (except stop).
  - Applies optional timeout: reverts to idle after the given ms.
  - Stop command is always accepted and immediately sets idle.
  - Responds to commands with a state push (no periodic pushes).
  - Supports get_state command.

Usage:
    python mock_robot.py [--host HOST] [--port PORT]

Defaults: HOST=localhost, PORT=80
"""

import asyncio
import json
import argparse

import websockets

STATE = {
    "action": "idle",
    "speed": 0,
    "servo_angle": 90,
    "distance_right_mm": 500,
    "distance_left_mm": 500,
}

# Pending asyncio.Task that resets action to idle on timeout.
_timeout_task: asyncio.Task | None = None
_ws_ref = None


def _is_idle() -> bool:
    return STATE["action"] == "idle"


def _cancel_timeout():
    global _timeout_task
    if _timeout_task and not _timeout_task.done():
        _timeout_task.cancel()
    _timeout_task = None


def _schedule_timeout(ms: int):
    """Schedule an idle reset after *ms* milliseconds, then push state."""
    global _timeout_task

    _cancel_timeout()

    async def _reset():
        await asyncio.sleep(ms / 1000)
        STATE["action"] = "idle"
        STATE["speed"] = 0
        print(f"[timeout] action reset to idle after {ms} ms")
        if _ws_ref is not None:
            await _ws_ref.send(json.dumps({"type": "state", **STATE}))

    _timeout_task = asyncio.create_task(_reset())


def apply_command(msg: dict) -> dict | None:
    """Apply command and return state dict on success, or error ack dict on failure.
    Returns None for get_state (caller pushes state directly)."""
    cmd = msg.get("cmd", "")
    ms: int = msg.get("timeout", 0) or 0

    # ── get_state ─────────────────────────────────────────────────────────────
    if cmd == "get_state":
        return None  # caller sends state push

    # ── stop ──────────────────────────────────────────────────────────────────
    if cmd == "stop":
        if _is_idle():
            return {"type": "ack", "ok": False, "error": "Already stopped"}
        _cancel_timeout()
        STATE["action"] = "idle"
        STATE["speed"] = 0
        return None  # success → state push

    # ── all other commands require idle ───────────────────────────────────────
    if not _is_idle():
        return {"type": "ack", "ok": False, "error": "Robot is busy"}

    if cmd == "forward":
        STATE["action"] = "forward"
        STATE["speed"] = msg.get("speed", 40)
        if ms > 0:
            _schedule_timeout(ms)
        return None

    elif cmd == "backward":
        STATE["action"] = "backward"
        STATE["speed"] = msg.get("speed", 40)
        if ms > 0:
            _schedule_timeout(ms)
        return None

    elif cmd == "right":
        STATE["action"] = "turning_right"
        STATE["speed"] = msg.get("speed", 40)
        if ms > 0:
            _schedule_timeout(ms)
        return None

    elif cmd == "left":
        STATE["action"] = "turning_left"
        STATE["speed"] = msg.get("speed", 40)
        if ms > 0:
            _schedule_timeout(ms)
        return None

    elif cmd == "carriage_up":
        STATE["action"] = "carriage_up"
        mm = min(max(msg.get("mm", 200), 1), 200)
        travel_ms = mm * 25 * 700 * 2 // 1_000
        _schedule_timeout(travel_ms)
        return None

    elif cmd == "carriage_down":
        STATE["action"] = "carriage_down"
        mm = min(max(msg.get("mm", 10), 1), 200)
        travel_ms = mm * 25 * 700 * 2 // 1_000
        _schedule_timeout(travel_ms)
        return None

    elif cmd == "servo":
        angle = msg.get("angle")
        if angle is None:
            return {"type": "ack", "ok": False, "error": "Missing angle"}
        STATE["servo_angle"] = max(0, min(180, int(angle)))
        STATE["action"] = "servo"
        _schedule_timeout(200)
        return None

    elif cmd == "save_config":
        print(f"[config] save_config received: ssid={msg.get('ssid')} srv_domain={msg.get('srv_domain')}")
        return {"type": "ack", "ok": True}

    else:
        return {"type": "ack", "ok": False, "error": f"Unknown command: {cmd}"}


async def run(host: str, port: int):
    global _ws_ref
    url = f"ws://{host}:{port}/robot"
    print(f"Connecting to {url} ...")
    async with websockets.connect(url) as ws:
        _ws_ref = ws
        print("Mock robot connected.")
        async for raw in ws:
            try:
                msg = json.loads(raw)
            except json.JSONDecodeError:
                print(f"[warn] invalid JSON: {raw}")
                continue
            print(f"[cmd]  {msg}")
            result = apply_command(msg)
            if result is None:
                # Success: push current state
                payload = json.dumps({"type": "state", **STATE})
                print(f"[state] {STATE}")
                await ws.send(payload)
            else:
                # Error ack
                print(f"[error] {result}")
                await ws.send(json.dumps(result))


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--host", default="localhost")
    parser.add_argument("--port", type=int, default=80)
    args = parser.parse_args()
    asyncio.run(run(args.host, args.port))

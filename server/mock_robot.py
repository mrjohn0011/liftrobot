"""
Mock robot for testing — connects to the broker server as a robot client.

Mirrors the real robot behavior (web_server.h / motors.h / carriage.h):
  - Rejects commands with "Robot is busy" when not idle (except stop).
  - Applies optional timeout: reverts to idle after the given ms.
  - Stop command is always accepted and immediately sets idle.
  - Pushes state every 500 ms, same as the real robot.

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


def _is_idle() -> bool:
    return STATE["action"] == "idle"


def _cancel_timeout():
    global _timeout_task
    if _timeout_task and not _timeout_task.done():
        _timeout_task.cancel()
    _timeout_task = None


def _schedule_timeout(ms: int):
    """Schedule an idle reset after *ms* milliseconds."""
    global _timeout_task

    _cancel_timeout()

    async def _reset():
        await asyncio.sleep(ms / 1000)
        STATE["action"] = "idle"
        STATE["speed"] = 0
        print(f"[timeout] action reset to idle after {ms} ms")

    _timeout_task = asyncio.create_task(_reset())


def apply_command(msg: dict) -> dict:
    cmd = msg.get("cmd", "")
    ms: int = msg.get("timeout", 0) or 0

    # ── stop ──────────────────────────────────────────────────────────────────
    if cmd == "stop":
        if _is_idle():
            return {"type": "ack", "ok": False, "error": "Already stopped"}
        _cancel_timeout()
        STATE["action"] = "idle"
        STATE["speed"] = 0
        return {"type": "ack", "ok": True, "action": "idle"}

    # ── all other commands require idle ───────────────────────────────────────
    if not _is_idle():
        return {"type": "ack", "ok": False, "error": "Robot is busy"}

    if cmd == "forward":
        STATE["action"] = "forward"
        STATE["speed"] = msg.get("speed", 40)
        if ms > 0:
            _schedule_timeout(ms)
        return {"type": "ack", "ok": True, "action": "forward"}

    elif cmd == "backward":
        STATE["action"] = "backward"
        STATE["speed"] = msg.get("speed", 40)
        if ms > 0:
            _schedule_timeout(ms)
        return {"type": "ack", "ok": True, "action": "backward"}

    elif cmd == "right":
        STATE["action"] = "turning_right"
        STATE["speed"] = msg.get("speed", 40)
        if ms > 0:
            _schedule_timeout(ms)
        return {"type": "ack", "ok": True, "action": "turning_right"}

    elif cmd == "left":
        STATE["action"] = "turning_left"
        STATE["speed"] = msg.get("speed", 40)
        if ms > 0:
            _schedule_timeout(ms)
        return {"type": "ack", "ok": True, "action": "turning_left"}

    elif cmd == "carriage_up":
        STATE["action"] = "carriage_up"
        mm = min(max(msg.get("mm", 200), 1), 200)
        # Simulate carriage travel: ~25 steps/mm × 700 µs/step × 2 half-steps
        travel_ms = mm * 25 * 700 * 2 // 1_000
        _schedule_timeout(travel_ms)
        return {"type": "ack", "ok": True, "action": "carriage_up"}

    elif cmd == "carriage_down":
        STATE["action"] = "carriage_down"
        mm = min(max(msg.get("mm", 10), 1), 200)
        travel_ms = mm * 25 * 700 * 2 // 1_000
        _schedule_timeout(travel_ms)
        return {"type": "ack", "ok": True, "action": "carriage_down"}

    elif cmd == "servo":
        angle = msg.get("angle")
        if angle is None:
            return {"type": "ack", "ok": False, "error": "Missing angle"}
        STATE["servo_angle"] = max(0, min(180, int(angle)))
        STATE["action"] = "servo"
        # Servo move is nearly instant; reset to idle on next cycle
        _schedule_timeout(200)
        return {"type": "ack", "ok": True, "action": "servo"}

    else:
        return {"type": "ack", "ok": False, "error": f"Unknown command: {cmd}"}


async def state_loop(ws):
    """Push state every 500 ms — same cadence as the real robot."""
    while True:
        await asyncio.sleep(0.5)
        payload = json.dumps({"type": "state", **STATE})
        await ws.send(payload)


async def run(host: str, port: int):
    url = f"ws://{host}:{port}/robot"
    print(f"Connecting to {url} ...")
    async with websockets.connect(url) as ws:
        print("Mock robot connected.")
        asyncio.create_task(state_loop(ws))
        async for raw in ws:
            try:
                msg = json.loads(raw)
            except json.JSONDecodeError:
                print(f"[warn] invalid JSON: {raw}")
                continue
            print(f"[cmd]  {msg}")
            ack = apply_command(msg)
            print(f"[ack]  {ack}")
            await ws.send(json.dumps(ack))


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--host", default="localhost")
    parser.add_argument("--port", type=int, default=80)
    args = parser.parse_args()
    asyncio.run(run(args.host, args.port))

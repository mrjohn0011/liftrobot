"""
Mock robot for testing — connects to the broker server as a robot client.

Usage:
    python mock_robot.py [--host HOST] [--port PORT]

Defaults: HOST=localhost, PORT=8000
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

VALID_ACTIONS = {"forward", "backward", "left", "right", "stop", "carriage_up", "carriage_down", "servo"}


def apply_command(msg: dict) -> dict:
    cmd = msg.get("cmd")
    if cmd not in VALID_ACTIONS:
        return {"type": "ack", "ok": False, "error": f"unknown command: {cmd}"}

    if cmd == "stop":
        STATE["action"] = "idle"
        STATE["speed"] = 0
    elif cmd in {"forward", "backward", "left", "right"}:
        STATE["action"] = cmd
        STATE["speed"] = msg.get("speed", 150)
    elif cmd in {"carriage_up", "carriage_down"}:
        STATE["action"] = cmd
    elif cmd == "servo":
        angle = msg.get("angle", 90)
        STATE["servo_angle"] = max(0, min(180, angle))
        STATE["action"] = "servo"

    return {"type": "ack", "ok": True, "action": STATE["action"]}


async def state_loop(ws):
    """Send state every 500 ms."""
    while True:
        await asyncio.sleep(0.5)
        await ws.send(json.dumps({"type": "state", **STATE}))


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

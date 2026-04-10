import asyncio
import json
import os
from fastapi import FastAPI, WebSocket, WebSocketDisconnect
from fastapi.responses import HTMLResponse, FileResponse
from fastapi.staticfiles import StaticFiles
from pathlib import Path

from .aruco_detector import detect as detect_aruco


BASE_DIR = Path(__file__).parent
# In Docker the frontend/dist is copied next to the server/ package dir
FRONTEND_DIR = Path(os.environ.get("FRONTEND_DIR", str(BASE_DIR.parent / "frontend")))

app = FastAPI(title="ESP32 Robot Server")


@app.get("/health")
async def health():
    return {"ok": True}


_dist_assets = FRONTEND_DIR / "dist" / "assets"
if _dist_assets.exists():
    app.mount("/assets", StaticFiles(directory=str(_dist_assets)), name="assets")


# ── UI ────────────────────────────────────────────────────────────────────────

@app.get("/", response_class=HTMLResponse)
async def index():
    return FileResponse(str(FRONTEND_DIR / "dist" / "index.html"))


@app.get("/cam/view", response_class=HTMLResponse)
async def cam_view():
    return FileResponse(str(BASE_DIR / "cam_view.html"))


# ── WebSocket broker ──────────────────────────────────────────────────────────

robot_ws: WebSocket | None = None
ui_clients: set[WebSocket] = set()


async def _broadcast_robot_status(connected: bool):
    msg = json.dumps({"type": "robot_status", "connected": connected})
    for ui in list(ui_clients):
        try:
            await ui.send_text(msg)
        except Exception:
            ui_clients.discard(ui)


@app.websocket("/robot")
async def robot_endpoint(ws: WebSocket):
    global robot_ws
    await ws.accept()
    robot_ws = ws
    print("Robot connected")
    await _broadcast_robot_status(True)
    try:
        async for msg in ws.iter_text():
            # Forward state/ack messages from robot to all UI clients
            for ui in list(ui_clients):
                try:
                    await ui.send_text(msg)
                except Exception:
                    ui_clients.discard(ui)
    except WebSocketDisconnect:
        pass
    finally:
        robot_ws = None
        print("Robot disconnected")
        await _broadcast_robot_status(False)


@app.websocket("/ui")
async def ui_endpoint(ws: WebSocket):
    await ws.accept()
    ui_clients.add(ws)
    # Inform new client of current robot status immediately
    await ws.send_text(json.dumps({"type": "robot_status", "connected": robot_ws is not None}))
    print(f"UI client connected ({len(ui_clients)} total)")
    try:
        async for msg in ws.iter_text():
            # Forward commands from UI to robot
            if robot_ws is not None:
                await robot_ws.send_text(msg)
    except WebSocketDisconnect:
        pass
    finally:
        ui_clients.discard(ws)
        print(f"UI client disconnected ({len(ui_clients)} remaining)")


# ── Camera ────────────────────────────────────────────────────────────────────

# If no frame arrives within this many seconds, camera is declared offline.
CAM_FRAME_TIMEOUT = 5.0

cam_ws: WebSocket | None = None
cam_ip: str | None = None
cam_stream_clients: set[WebSocket] = set()


async def _broadcast_cam_status(connected: bool):
    msg = json.dumps({"type": "cam_status", "connected": connected, "ip": cam_ip})
    for client in list(cam_stream_clients):
        try:
            await client.send_text(msg)
        except Exception:
            cam_stream_clients.discard(client)


@app.websocket("/cam/ws")
async def cam_ws_endpoint(ws: WebSocket):
    """ESP32-CAM connects here and pushes raw JPEG frames as binary messages."""
    global cam_ws, cam_ip
    await ws.accept()
    cam_ws = ws
    print("Camera connected")
    cam_alive = True
    try:
        while True:
            try:
                msg = await asyncio.wait_for(ws.receive(), timeout=CAM_FRAME_TIMEOUT)
            except asyncio.TimeoutError:
                if cam_alive:
                    cam_alive = False
                    print("Camera frame timeout — declaring offline")
                    await _broadcast_cam_status(False)
                continue
            if msg["type"] == "websocket.disconnect":
                break
            frame = msg.get("bytes")
            if frame is None:
                # First text message from camera contains its IP
                text = msg.get("text", "")
                try:
                    data = json.loads(text)
                    if "ip" in data:
                        cam_ip = data["ip"]
                        print(f"Camera IP: {cam_ip}")
                except Exception:
                    pass
                await _broadcast_cam_status(True)
                continue
            if not cam_alive:
                cam_alive = True
                print("Camera frames resumed — declaring online")
                await _broadcast_cam_status(True)

            # Run ArUco detection and broadcast results
            markers = detect_aruco(frame)
            aruco_msg = json.dumps({"type": "aruco_data", "markers": markers})

            for client in list(cam_stream_clients):
                try:
                    await client.send_bytes(frame)
                    await client.send_text(aruco_msg)
                except Exception:
                    cam_stream_clients.discard(client)
    except WebSocketDisconnect:
        pass
    finally:
        # Only clean up if this connection is still the active one
        if cam_ws is ws:
            cam_ws = None
            cam_ip = None
            print("Camera disconnected")
            await _broadcast_cam_status(False)
        else:
            print("Camera disconnected (stale connection, ignored)")


@app.websocket("/cam/stream")
async def cam_stream_endpoint(ws: WebSocket):
    """Frontend connects here to receive JPEG frames and camera status events."""
    await ws.accept()
    cam_stream_clients.add(ws)
    # Inform new subscriber of current camera state immediately
    await ws.send_text(json.dumps({"type": "cam_status", "connected": cam_ws is not None, "ip": cam_ip}))
    try:
        await asyncio.Future()
    except (WebSocketDisconnect, asyncio.CancelledError):
        pass
    finally:
        cam_stream_clients.discard(ws)

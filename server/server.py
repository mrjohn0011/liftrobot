import asyncio
import json
from fastapi import FastAPI, WebSocket, WebSocketDisconnect
from fastapi.responses import HTMLResponse, FileResponse, StreamingResponse
from fastapi.staticfiles import StaticFiles
from pathlib import Path

BASE_DIR = Path(__file__).parent
FRONTEND_DIR = BASE_DIR.parent / "frontend"

app = FastAPI(title="ESP32 Robot Server")

_dist_assets = FRONTEND_DIR / "dist" / "assets"
if _dist_assets.exists():
    app.mount("/assets", StaticFiles(directory=str(_dist_assets)), name="assets")


# ── UI ────────────────────────────────────────────────────────────────────────

@app.get("/", response_class=HTMLResponse)
async def index():
    return FileResponse(str(FRONTEND_DIR / "dist" / "index.html"))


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
    # Inform new client of current robot and camera status immediately
    await ws.send_text(json.dumps({"type": "robot_status", "connected": robot_ws is not None}))
    await ws.send_text(json.dumps({"type": "camera_status", "connected": camera_ws is not None}))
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

camera_ws: WebSocket | None = None

# Per-subscriber queues for MJPEG fan-out. maxsize=2 drops frames for slow clients.
stream_queues: set[asyncio.Queue[bytes]] = set()


async def _broadcast_camera_status(connected: bool):
    msg = json.dumps({"type": "camera_status", "connected": connected})
    for ui in list(ui_clients):
        try:
            await ui.send_text(msg)
        except Exception:
            ui_clients.discard(ui)


@app.websocket("/camera")
async def camera_endpoint(ws: WebSocket):
    global camera_ws
    await ws.accept()
    camera_ws = ws
    print("Camera connected")
    await _broadcast_camera_status(True)
    try:
        async for frame_bytes in ws.iter_bytes():
            for q in list(stream_queues):
                try:
                    q.put_nowait(frame_bytes)
                except asyncio.QueueFull:
                    pass  # drop frame for slow subscriber
    except WebSocketDisconnect:
        pass
    finally:
        camera_ws = None
        print("Camera disconnected")
        await _broadcast_camera_status(False)


@app.get("/stream")
async def mjpeg_stream():
    """MJPEG stream — use as <img src="/stream"> in the browser."""
    q: asyncio.Queue[bytes] = asyncio.Queue(maxsize=2)
    stream_queues.add(q)

    async def generate():
        try:
            while True:
                frame = await q.get()
                yield (
                    b"--frame\r\n"
                    b"Content-Type: image/jpeg\r\n"
                    b"Content-Length: " + str(len(frame)).encode() + b"\r\n"
                    b"\r\n" + frame + b"\r\n"
                )
        except asyncio.CancelledError:
            pass
        finally:
            stream_queues.discard(q)

    return StreamingResponse(
        generate(),
        media_type="multipart/x-mixed-replace; boundary=frame",
    )

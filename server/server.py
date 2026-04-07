import json
import os
import httpx
from fastapi import FastAPI, WebSocket, WebSocketDisconnect
from fastapi.responses import HTMLResponse, FileResponse
from fastapi.staticfiles import StaticFiles
from pathlib import Path
from pydantic import BaseModel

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

GO2RTC_URL = os.environ.get("GO2RTC_URL", "http://localhost:1984")
STREAM_NAME = "esp32_cam"

camera_ip: str | None = None
camera_name: str = ""


class CameraRegistration(BaseModel):
    ip: str
    name: str = ""


@app.post("/register-camera/")
async def register_camera(body: CameraRegistration):
    global camera_ip, camera_name
    camera_ip = body.ip
    camera_name = body.name
    src = f"http://{body.ip}:81/stream"
    try:
        async with httpx.AsyncClient(timeout=5.0) as client:
            resp = await client.put(
                f"{GO2RTC_URL}/api/streams",
                params={"name": STREAM_NAME, "src": src},
            )
            resp.raise_for_status()
    except httpx.HTTPError as e:
        return {"ok": False, "error": str(e)}
    print(f"Camera registered: ip={camera_ip}, name={camera_name!r}")
    return {"ok": True}


@app.get("/camera-ip")
async def get_camera_ip():
    return {"ip": camera_ip, "name": camera_name}

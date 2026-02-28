from fastapi import FastAPI, HTTPException
from fastapi.responses import HTMLResponse, JSONResponse, FileResponse
from fastapi.staticfiles import StaticFiles
from pydantic import BaseModel
import httpx
from pathlib import Path

BASE_DIR = Path(__file__).parent
FRONTEND_DIR = BASE_DIR.parent / "frontend"

ROBOT_NAME = "ESP32"

app = FastAPI(title="ESP32 Robot Server")

_dist_assets = FRONTEND_DIR / "dist" / "assets"
if _dist_assets.exists():
    app.mount("/assets", StaticFiles(directory=str(_dist_assets)), name="assets")

# In-memory registry: name -> ip  (e.g. "ESP32" -> "192.168.1.10", "camera" -> "192.168.1.11")
registry: dict[str, str] = {}


class DeviceRegistration(BaseModel):
    ip: str
    name: str


# ── UI ────────────────────────────────────────────────────────────────────────

@app.get("/", response_class=HTMLResponse)
async def index():
    return FileResponse(str(FRONTEND_DIR / "dist" / "index.html"))


# ── Device registry ───────────────────────────────────────────────────────────

@app.post("/", status_code=200)
async def register_device(data: DeviceRegistration):
    registry[data.name] = data.ip
    return {"status": "ok", "name": data.name, "ip": data.ip}


@app.get("/registry")
async def list_registry():
    return registry


# ── Helpers ───────────────────────────────────────────────────────────────────

def _robot_ip() -> str:
    ip = registry.get(ROBOT_NAME)
    if ip is None:
        raise HTTPException(status_code=503, detail=f"Robot '{ROBOT_NAME}' is not registered yet")
    return ip


async def _proxy(path: str, method: str, query_params: dict | None = None):
    ip = _robot_ip()
    url = f"http://{ip}{path}"
    print(f"Proxying {method} {url} params={query_params}")
    try:
        async with httpx.AsyncClient(timeout=5.0) as client:
            if method == "GET":
                resp = await client.get(url, params=query_params)
            else:
                resp = await client.post(url, params=query_params)
    except httpx.TimeoutException:
        raise HTTPException(status_code=504, detail="Robot request timed out")
    except httpx.ConnectError:
        raise HTTPException(status_code=502, detail="Could not connect to robot")
    except httpx.HTTPError as e:
        raise HTTPException(status_code=502, detail=f"Robot request failed: {e}")
    return JSONResponse(status_code=resp.status_code, content=resp.json() if resp.content else {})


# ── Robot control endpoints ───────────────────────────────────────────────────

@app.get("/robot/state")
async def robot_state():
    return await _proxy("/state", "GET")


@app.post("/robot/forward")
async def robot_forward(speed: int | None = None, timeout: int | None = None, minDistance: int | None = None):
    params = {k: v for k, v in {"speed": speed, "timeout": timeout, "minDistance": minDistance}.items() if v is not None}
    return await _proxy("/forward", "POST", params or None)


@app.post("/robot/backward")
async def robot_backward(speed: int | None = None, timeout: int | None = None, minDistance: int | None = None):
    params = {k: v for k, v in {"speed": speed, "timeout": timeout, "minDistance": minDistance}.items() if v is not None}
    return await _proxy("/backward", "POST", params or None)


@app.post("/robot/left")
async def robot_left(speed: int | None = None, timeout: int | None = None, minDistance: int | None = None):
    params = {k: v for k, v in {"speed": speed, "timeout": timeout, "minDistance": minDistance}.items() if v is not None}
    return await _proxy("/left", "POST", params or None)


@app.post("/robot/right")
async def robot_right(speed: int | None = None, timeout: int | None = None, minDistance: int | None = None):
    params = {k: v for k, v in {"speed": speed, "timeout": timeout, "minDistance": minDistance}.items() if v is not None}
    return await _proxy("/right", "POST", params or None)


@app.post("/robot/stop")
async def robot_stop():
    return await _proxy("/stop", "POST")


@app.post("/robot/carriage/up")
async def robot_carriage_up(mm: int = 10):
    return await _proxy("/carriage/up", "POST", {"mm": mm})


@app.post("/robot/carriage/down")
async def robot_carriage_down(mm: int = 10):
    return await _proxy("/carriage/down", "POST", {"mm": mm})


@app.post("/robot/servo")
async def robot_servo(angle: int):
    return await _proxy("/servo", "POST", {"angle": angle})

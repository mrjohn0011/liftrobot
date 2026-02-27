# ESP32 Robot Server

A FastAPI server that:
- Serves a dashboard UI from `frontend/index.html`
- Keeps a dynamic IP registry for devices (robot, camera, etc.)
- Proxies REST commands to the robot (`ESP32` entry in the registry)

## Setup

```bash
# 1. Create and activate a virtual environment
python3 -m venv .venv
source .venv/bin/activate   # Windows: .venv\Scripts\activate

# 2. Install dependencies
pip install -r requirements.txt
```

## Running

```bash
# from the server/ directory, with .venv activated
uvicorn server:app --host 0.0.0.0 --port 80 --reload
```

Open [http://localhost](http://localhost) in your browser.

## How it works

The robot and camera have dynamic IPs (e.g. obtained via DHCP). On startup each
device sends a `POST /` with its name and current IP. The server stores this
mapping and uses the `ESP32` entry to proxy all control commands.

## API

### Register / update a device IP

```
POST /
Content-Type: application/json

{ "name": "ESP32",  "ip": "192.168.1.10" }
{ "name": "camera", "ip": "192.168.1.11" }
```

### List all registered devices

```
GET /registry
```

### Robot control (proxied to the ESP32)

```
GET  /robot/state
POST /robot/forward
POST /robot/backward
POST /robot/left
POST /robot/right
POST /robot/stop
POST /robot/carriage/up?mm=10
POST /robot/carriage/down?mm=10
```

Interactive API docs: [http://localhost/docs](http://localhost/docs)

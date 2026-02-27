// Requests go to the Python proxy server (same origin)
async function apiPost(path, params = {}) {
  const url = new URL(path, window.location.origin);
  for (const [key, value] of Object.entries(params)) {
    url.searchParams.set(key, value);
  }
  const res = await fetch(url.toString(), { method: "POST" });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ detail: res.statusText }));
    throw new Error(err.detail || err.error || res.statusText);
  }
  return res.json();
}

async function apiGet(path) {
  const res = await fetch(path);
  if (!res.ok) {
    const err = await res.json().catch(() => ({ detail: res.statusText }));
    throw new Error(err.detail || err.error || res.statusText);
  }
  return res.json();
}

// Movement: optional params — speed (0-100), timeout (ms), minDistance (mm)
export async function cmdForward(params)  { return apiPost("/robot/forward",  params); }
export async function cmdBackward(params) { return apiPost("/robot/backward", params); }
export async function cmdRight(params)    { return apiPost("/robot/right",    params); }
export async function cmdLeft(params)     { return apiPost("/robot/left",     params); }

export async function cmdStop() { return apiPost("/robot/stop"); }

export async function cmdCarriageUp(mm)   { return apiPost("/robot/carriage/up",   { mm }); }
export async function cmdCarriageDown(mm) { return apiPost("/robot/carriage/down", { mm }); }

export async function cmdServo(angle) { return apiPost("/robot/servo", { angle }); }

// GET /robot/state → { action, speed, servo_angle, distance_right_mm, distance_left_mm }
export async function getState() { return apiGet("/robot/state"); }

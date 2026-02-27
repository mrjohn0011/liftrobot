import { cmdForward, cmdBackward, cmdLeft, cmdRight, cmdStop, cmdCarriageUp, cmdCarriageDown, cmdServo } from "./api.js";
import { showToast } from "./ui.js";

const activeKeys = new Set();

// --- Read current movement parameters from UI ---
function getMovementParams() {
  const params = { speed: parseInt(document.getElementById("speed").value) };
  const timeoutInput   = document.getElementById("timeout");
  const distanceInput  = document.getElementById("distance");
  if (!timeoutInput.disabled)  params.timeout     = parseInt(timeoutInput.value);
  if (!distanceInput.disabled) params.minDistance = parseInt(distanceInput.value);
  return params;
}

// If timeout or minDistance is enabled, the robot stops itself — no need to send /stop on keyup
function robotStopsItself() {
  return !document.getElementById("timeout").disabled ||
         !document.getElementById("distance").disabled;
}

// --- Direction → API function map ---
const dirCmd = {
  w: (p) => cmdForward(p),
  s: (p) => cmdBackward(p),
  d: (p) => cmdRight(p),
  a: (p) => cmdLeft(p),
};

// --- Movement start/stop ---
async function handleMoveStart(dir) {
  const btn = document.getElementById(`btn-${dir}`);
  if (btn) btn.classList.add("btn-active");

  try {
    await dirCmd[dir](getMovementParams());
    showToast(`Движение: ${dir.toUpperCase()}`);
  } catch (err) {
    showToast(`Ошибка: ${err.message}`);
    if (btn) btn.classList.remove("btn-active");
  }
}

async function handleMoveStop(dir) {
  const btn = document.getElementById(`btn-${dir}`);
  if (btn) btn.classList.remove("btn-active");

  if (robotStopsItself()) return;

  try {
    await cmdStop();
  } catch (err) {
    // "Already stopped" (409) is not an error we need to show
    if (!err.message.includes("Already stopped")) {
      showToast(`Ошибка: ${err.message}`);
    }
  }
}

// --- Keyboard (WASD + ЦФЫВ) ---
const keyMap = { w: "w", ц: "w", a: "a", ф: "a", s: "s", ы: "s", d: "d", в: "d" };

window.addEventListener("keydown", (e) => {
  const key = keyMap[e.key.toLowerCase()];
  if (key && !activeKeys.has(key)) {
    activeKeys.add(key);
    handleMoveStart(key);
  }
});

window.addEventListener("keyup", (e) => {
  const key = keyMap[e.key.toLowerCase()];
  if (key) {
    activeKeys.delete(key);
    handleMoveStop(key);
  }
});

// --- Mouse + Touch for on-screen buttons ---
["w", "a", "s", "d"].forEach((dir) => {
  const btn = document.getElementById(`btn-${dir}`);

  btn.addEventListener("mousedown", () => handleMoveStart(dir));
  btn.addEventListener("mouseup",   () => handleMoveStop(dir));
  btn.addEventListener("mouseleave", () => {
    if (activeKeys.has(dir)) handleMoveStop(dir);
  });

  btn.addEventListener("touchstart", (e) => { e.preventDefault(); handleMoveStart(dir); });
  btn.addEventListener("touchend",   (e) => { e.preventDefault(); handleMoveStop(dir); });
});

// --- Carriage ---
export async function sendCarriageUp() {
  const mm = parseInt(document.getElementById("carriage-dist").value);
  try {
    await cmdCarriageUp(mm);
    showToast(`Каретка вверх ${mm} мм`);
  } catch (err) {
    showToast(`Ошибка: ${err.message}`);
  }
}

export async function sendCarriageDown() {
  const mm = parseInt(document.getElementById("carriage-dist").value);
  try {
    await cmdCarriageDown(mm);
    showToast(`Каретка вниз ${mm} мм`);
  } catch (err) {
    showToast(`Ошибка: ${err.message}`);
  }
}

// --- Servo ---
export async function sendServo() {
  const angle = parseInt(document.getElementById("servo").value);
  try {
    await cmdServo(angle);
    showToast(`Сервопривод: ${angle}°`);
  } catch (err) {
    showToast(`Ошибка: ${err.message}`);
  }
}

// Expose to global scope for onclick attributes
window.sendCarriageUp   = sendCarriageUp;
window.sendCarriageDown = sendCarriageDown;
window.sendServo        = sendServo;

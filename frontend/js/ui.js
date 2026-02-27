import { getState } from "./api.js";

// --- Toast ---
export function showToast(message) {
  const toast = document.getElementById("toast");
  toast.textContent = message;
  toast.classList.remove("translate-y-24");
  setTimeout(() => toast.classList.add("translate-y-24"), 2000);
}

// --- Toggle input enable/disable ---
export function toggleInput(id, checkbox) {
  const input = document.getElementById(id);
  input.disabled = !checkbox.checked;
  input.classList.toggle("text-gray-400", !checkbox.checked);
  input.classList.toggle("text-white", checkbox.checked);
}

// --- Status panel ---
export async function updateStatus() {
  const statusBox = document.getElementById("status-json");
  statusBox.textContent = "Обновление...";
  try {
    const state = await getState();
    statusBox.textContent = JSON.stringify(state, null, 2);
  } catch (err) {
    statusBox.textContent = `Ошибка: ${err.message}`;
  }
}

// --- Speed/servo range display ---
export function initSliders() {
  const speedInput = document.getElementById("speed");
  const speedVal   = document.getElementById("speed-val");
  const servoInput = document.getElementById("servo");
  const servoVal   = document.getElementById("servo-val");

  speedInput.addEventListener("input", (e) => (speedVal.textContent = e.target.value));
  servoInput.addEventListener("input", (e) => (servoVal.textContent = e.target.value));
}

// --- Expose toggleInput globally for inline onchange attributes ---
window.toggleInput = toggleInput;
window.updateStatus = updateStatus;

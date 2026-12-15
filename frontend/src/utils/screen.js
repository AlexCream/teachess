// screen.js — modos de pantalla de la ventana: ventana, maximizada y
// pantalla completa (sin bordes, cubre el monitor). Se guarda en los ajustes
// y se aplica al arrancar.
import { WindowFullscreen, WindowMaximise, WindowUnfullscreen, WindowUnmaximise } from "../../wailsjs/runtime/runtime";
import { getSettings, setSetting } from "./settings";

export const SCREEN_MODES = [
  { value: "window", label: "Ventana", help: "Tamaño libre" },
  { value: "maximized", label: "Maximizada", help: "Con barra de título" },
  { value: "fullscreen", label: "Pantalla completa", help: "F11 para salir" },
];

// Al salir de pantalla completa con F11/Esc se vuelve al último modo con ventana.
let lastWindowed = "window";

function safe(fn) {
  try {
    fn();
  } catch {
    // Fuera de la app de escritorio (navegador) no hay ventana que controlar.
  }
}

export function applyScreenMode(mode) {
  if (mode === "fullscreen") {
    safe(WindowFullscreen);
    return;
  }
  lastWindowed = mode;
  safe(WindowUnfullscreen);
  safe(mode === "maximized" ? WindowMaximise : WindowUnmaximise);
}

export function setScreenMode(mode) {
  setSetting("screenMode", mode);
  applyScreenMode(mode);
}

export function toggleFullscreen() {
  const cur = getSettings().screenMode;
  setScreenMode(cur === "fullscreen" ? lastWindowed : "fullscreen");
}

export function exitFullscreen() {
  if (getSettings().screenMode !== "fullscreen") return false;
  setScreenMode(lastWindowed);
  return true;
}

export function initScreenMode() {
  const mode = getSettings().screenMode;
  if (mode !== "fullscreen") lastWindowed = mode;
  if (mode !== "window") applyScreenMode(mode);
}

// Preferencias del usuario, guardadas en localStorage y compartidas entre
// vistas: al cambiar una, todas las que usan useSettings se actualizan.
import { useEffect, useState } from "react";

const KEY = "teachess.settings";
const EVENT = "teachess:settings";

export const BOARD_THEMES = {
  verde: { name: "Verde", light: "#ebecd0", dark: "#739552" },
  madera: { name: "Madera", light: "#f0d9b5", dark: "#b58863" },
  azul: { name: "Azul", light: "#dee3e6", dark: "#8ca2ad" },
  gris: { name: "Gris", light: "#d9d9d9", dark: "#8b8b8b" },
};

export const DEFAULTS = {
  sound: true,
  volume: 0.7,
  boardTheme: "verde",
  coords: true,
  animations: true,
};

export function getSettings() {
  try {
    return { ...DEFAULTS, ...JSON.parse(localStorage.getItem(KEY) || "{}") };
  } catch {
    return { ...DEFAULTS };
  }
}

export function setSetting(name, value) {
  const s = { ...getSettings(), [name]: value };
  localStorage.setItem(KEY, JSON.stringify(s));
  window.dispatchEvent(new CustomEvent(EVENT, { detail: s }));
}

export function useSettings() {
  const [s, setS] = useState(getSettings);
  useEffect(() => {
    const on = (e) => setS(e.detail);
    window.addEventListener(EVENT, on);
    return () => window.removeEventListener(EVENT, on);
  }, []);
  return s;
}

// Preferencia booleana suelta (por ejemplo, mostrar la barra de evaluación).
export function usePref(key, initial) {
  const [value, setValue] = useState(() => {
    const v = localStorage.getItem("teachess." + key);
    return v === null ? initial : v === "true";
  });
  useEffect(() => localStorage.setItem("teachess." + key, String(value)), [key, value]);
  return [value, setValue];
}

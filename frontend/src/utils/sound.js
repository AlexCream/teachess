// Sonidos de la app, sintetizados con Web Audio: no hay archivos de audio
// (ni licencias que revisar) y pesan cero.
import { getSettings } from "./settings";

let ctx = null;
let noise = null;

function audio() {
  if (!ctx) {
    const AC = window.AudioContext || window.webkitAudioContext;
    if (!AC) return null;
    ctx = new AC();
    // Ruido blanco reutilizable para los golpes de madera.
    noise = ctx.createBuffer(1, ctx.sampleRate * 0.25, ctx.sampleRate);
    const data = noise.getChannelData(0);
    for (let i = 0; i < data.length; i++) data[i] = Math.random() * 2 - 1;
  }
  if (ctx.state === "suspended") ctx.resume();
  return ctx;
}

// Golpe de pieza sobre el tablero: ruido filtrado + un "cuerpo" grave.
function knock(ac, out, t, { freq = 1700, body = 190, decay = 0.07, gain = 0.9 } = {}) {
  const src = ac.createBufferSource();
  src.buffer = noise;
  const bp = ac.createBiquadFilter();
  bp.type = "bandpass";
  bp.frequency.value = freq;
  bp.Q.value = 1.2;
  const g = ac.createGain();
  g.gain.setValueAtTime(0.0001, t);
  g.gain.exponentialRampToValueAtTime(gain, t + 0.002);
  g.gain.exponentialRampToValueAtTime(0.0001, t + decay);
  src.connect(bp).connect(g).connect(out);
  src.start(t);
  src.stop(t + decay + 0.02);

  const osc = ac.createOscillator();
  osc.type = "triangle";
  osc.frequency.setValueAtTime(body, t);
  osc.frequency.exponentialRampToValueAtTime(body * 0.6, t + decay);
  const og = ac.createGain();
  og.gain.setValueAtTime(0.0001, t);
  og.gain.exponentialRampToValueAtTime(gain * 0.6, t + 0.003);
  og.gain.exponentialRampToValueAtTime(0.0001, t + decay * 1.4);
  osc.connect(og).connect(out);
  osc.start(t);
  osc.stop(t + decay * 1.5 + 0.02);
}

// Nota suave tipo campanilla.
function tone(ac, out, t, freq, { dur = 0.35, gain = 0.25, type = "sine" } = {}) {
  const osc = ac.createOscillator();
  osc.type = type;
  osc.frequency.value = freq;
  const g = ac.createGain();
  g.gain.setValueAtTime(0.0001, t);
  g.gain.exponentialRampToValueAtTime(gain, t + 0.01);
  g.gain.exponentialRampToValueAtTime(0.0001, t + dur);
  osc.connect(g).connect(out);
  osc.start(t);
  osc.stop(t + dur + 0.02);
}

const SOUNDS = {
  move: (ac, out, t) => knock(ac, out, t),
  capture: (ac, out, t) => {
    knock(ac, out, t, { freq: 1100, body: 150, decay: 0.11, gain: 1 });
    knock(ac, out, t + 0.035, { freq: 2200, body: 210, decay: 0.05, gain: 0.5 });
  },
  castle: (ac, out, t) => {
    knock(ac, out, t);
    knock(ac, out, t + 0.1, { freq: 1500, body: 170 });
  },
  check: (ac, out, t) => {
    knock(ac, out, t);
    tone(ac, out, t + 0.03, 880, { dur: 0.3, gain: 0.18 });
    tone(ac, out, t + 0.03, 1320, { dur: 0.25, gain: 0.08 });
  },
  start: (ac, out, t) => {
    tone(ac, out, t, 523.25, { dur: 0.3 });
    tone(ac, out, t + 0.12, 783.99, { dur: 0.45 });
  },
  win: (ac, out, t) => [523.25, 659.25, 783.99, 1046.5].forEach((f, i) => tone(ac, out, t + i * 0.11, f, { dur: 0.5 })),
  loss: (ac, out, t) => [392, 329.63, 261.63].forEach((f, i) => tone(ac, out, t + i * 0.16, f, { dur: 0.5, gain: 0.2 })),
  draw: (ac, out, t) => {
    tone(ac, out, t, 440, { dur: 0.4 });
    tone(ac, out, t + 0.15, 440, { dur: 0.5 });
  },
  correct: (ac, out, t) => {
    tone(ac, out, t, 659.25, { dur: 0.25 });
    tone(ac, out, t + 0.09, 987.77, { dur: 0.4 });
  },
  wrong: (ac, out, t) => {
    tone(ac, out, t, 220, { dur: 0.22, gain: 0.18, type: "triangle" });
    tone(ac, out, t + 0.12, 185, { dur: 0.3, gain: 0.18, type: "triangle" });
  },
};

// play("move" | "capture" | …). delay en segundos, para encadenar con el
// golpe de la pieza.
export function play(name, delay = 0) {
  const s = getSettings();
  if (!s.sound || s.volume <= 0 || !SOUNDS[name]) return;
  const ac = audio();
  if (!ac) return;
  const out = ac.createGain();
  out.gain.value = s.volume * 0.8;
  out.connect(ac.destination);
  SOUNDS[name](ac, out, ac.currentTime + 0.005 + delay);
}

// --- Elegir el sonido de una jugada mirando el tablero antes y después ---

function squares(fen) {
  const map = {};
  const rows = fen.split(" ")[0].split("/");
  for (let r = 0; r < 8; r++) {
    let f = 0;
    for (const ch of rows[r]) {
      if (/\d/.test(ch)) f += Number(ch);
      else map["abcdefgh"[f++] + (8 - r)] = ch;
    }
  }
  return map;
}

// Devuelve el sonido de pasar de prevFen a fen con la jugada uci, o null si
// el cambio no es esa jugada hacia delante (deshacer, retroceder, cargar).
export function moveSound(prevFen, fen, uci, inCheck) {
  if (!prevFen || !fen || !uci || prevFen === fen) return null;
  const before = squares(prevFen);
  const after = squares(fen);
  const from = uci.slice(0, 2);
  const to = uci.slice(2, 4);
  if (!before[from] || after[from] || !after[to]) return null;
  if (inCheck) return "check";
  if (Object.keys(after).length < Object.keys(before).length) return "capture";
  const piece = after[to].toLowerCase();
  if (piece === "k" && Math.abs(from.charCodeAt(0) - to.charCodeAt(0)) === 2) return "castle";
  return "move";
}

// journey.js — el viaje del peón: unidades, títulos, progreso y puntos.
// Lo usan Aprender y el perfil.

// Cada unidad es una fila del tablero y da un título al completarla.
export const UNITS = [
  { name: "Fundamentos", title: "Aprendiz", piece: "wN", text: "Las reglas, cómo se mueven las piezas y cómo se gana." },
  { name: "Táctica", title: "Aficionado", piece: "wB", text: "Golpes que ganan material y patrones de mate." },
  { name: "Aperturas", title: "Jugador de club", piece: "wR", text: "Cómo empezar bien una partida." },
  { name: "Finales", title: "Experto", piece: "wQ", text: "Convertir la ventaja en victoria." },
];

// Progreso: { [lessonId]: { done: bool, solved: [índices de pasos] } }
export const PROGRESS_KEY = "teachess.lessons";
export function loadProgress() {
  try {
    return JSON.parse(localStorage.getItem(PROGRESS_KEY) || "{}");
  } catch {
    return {};
  }
}

// Agrupa las lecciones en unidades, en el orden en que aparecen.
export function unitsOf(lessons) {
  const units = [];
  for (const l of lessons) {
    let u = units.find((x) => x.name === l.group);
    if (!u) units.push((u = { ...(UNITS.find((x) => x.name === l.group) ?? { name: l.group, title: null, piece: "wP", text: "" }), lessons: [] }));
    u.lessons.push(l);
  }
  return units;
}

// Situación del alumno en el viaje.
export function journeyState(lessons, progress) {
  const isDone = (l) => !!progress[l.id]?.done;
  const units = unitsOf(lessons);
  const complete = (u) => u.lessons.every(isDone);
  const titled = units.filter((u) => u.title);
  const current = lessons.find((l) => !isDone(l));
  const nextUnit = titled.find((u) => !complete(u));
  return {
    units,
    titled,
    isDone,
    complete,
    current,
    crowned: lessons.length > 0 && !current,
    doneCount: lessons.filter(isDone).length,
    titleNow: titled.filter(complete).at(-1) ?? null,
    nextUnit,
    left: nextUnit ? nextUnit.lessons.filter((l) => !isDone(l)).length : 0,
  };
}

// Días con actividad en las lecciones (lo demás está en la base de datos).
const ACTIVITY_KEY = "teachess.activity";
export function today() {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}
export function loadActivity() {
  try {
    const a = JSON.parse(localStorage.getItem(ACTIVITY_KEY) || "[]");
    return Array.isArray(a) ? a : [];
  } catch {
    return [];
  }
}
export function recordActivity() {
  const days = loadActivity();
  const t = today();
  if (days.includes(t)) return;
  localStorage.setItem(ACTIVITY_KEY, JSON.stringify([t, ...days].slice(0, 400)));
}

// Racha: días seguidos con actividad, terminando hoy (o ayer, si hoy aún
// no se ha practicado).
export function streakOf(days) {
  const set = new Set(days);
  const d = new Date();
  const key = () => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
  if (!set.has(key())) d.setDate(d.getDate() - 1);
  let n = 0;
  while (set.has(key())) {
    n++;
    d.setDate(d.getDate() - 1);
  }
  return n;
}

// Puntos: todo lo que se practica suma.
export const POINTS = { step: 10, lesson: 50, puzzle: 15, win: 30, draw: 15, game: 5 };
export function pointsOf(progress, stats) {
  let p = 0;
  for (const v of Object.values(progress)) {
    p += (v.solved?.length ?? 0) * POINTS.step + (v.done ? POINTS.lesson : 0);
  }
  if (stats) {
    p += stats.puzzles.solved * POINTS.puzzle;
    p += stats.games.wins * POINTS.win + stats.games.draws * POINTS.draw + stats.games.botGames * POINTS.game;
  }
  return p;
}

// Nivel: cada nivel cuesta un poco más que el anterior (50·n² puntos).
export function levelOf(points) {
  const level = Math.floor(Math.sqrt(points / 50)) + 1;
  const from = 50 * (level - 1) ** 2;
  const to = 50 * level ** 2;
  return { level, from, to, pct: ((points - from) / (to - from)) * 100 };
}

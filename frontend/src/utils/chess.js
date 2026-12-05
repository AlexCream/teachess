// Utilidades compartidas por las vistas.

export const START_FEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1";

// Notación con figuras (♘f3): se entiende en cualquier idioma.
const FIGURINES = { K: "♔", Q: "♕", R: "♖", B: "♗", N: "♘" };
export function figurine(san) {
  if (!san) return "";
  return san.replace(/[KQRBN]/g, (p) => FIGURINES[p]);
}

// Calificaciones de jugada (coinciden con functions/analisis).
export const MOVE_CLASSES = {
  best: { label: "Mejor jugada", symbol: "★", color: "#5bc0de" },
  excellent: { label: "Excelente", symbol: "!", color: "#6fcf97" },
  good: { label: "Buena", symbol: "✓", color: "#9fb0c6" },
  inaccuracy: { label: "Imprecisión", symbol: "?!", color: "#f2c94c" },
  mistake: { label: "Error", symbol: "?", color: "#f2994a" },
  blunder: { label: "Error grave", symbol: "??", color: "#eb5757" },
};
export const CLASS_ORDER = ["best", "excellent", "good", "inaccuracy", "mistake", "blunder"];

// Resultado desde el punto de vista del jugador.
export function outcomeFor(result, playerColor) {
  if (result === "1/2-1/2") return { text: "Tablas", kind: "draw" };
  if (result === "1-0" || result === "0-1") {
    const won = (result === "1-0") === (playerColor === "w");
    return won ? { text: "Victoria", kind: "win" } : { text: "Derrota", kind: "loss" };
  }
  return { text: "Sin terminar", kind: "none" };
}

export function errorText(err) {
  return typeof err === "string" ? err : err?.message || String(err);
}

// SQLite guarda la fecha en UTC ("2026-12-04 20:25:00").
export function formatDate(sqlDate) {
  const d = new Date(String(sqlDate).replace(" ", "T") + (String(sqlDate).endsWith("Z") ? "" : "Z"));
  if (isNaN(d)) return sqlDate;
  return d.toLocaleString("es", { dateStyle: "medium", timeStyle: "short" });
}

// Hace visible el elemento dentro de su lista con scroll, sin mover la página.
export function scrollIntoList(list, el) {
  if (!list || !el) return;
  const top = el.offsetTop; // .moves tiene position: relative
  if (top < list.scrollTop) list.scrollTop = top;
  else if (top + el.offsetHeight > list.scrollTop + list.clientHeight) {
    list.scrollTop = top + el.offsetHeight - list.clientHeight;
  }
}

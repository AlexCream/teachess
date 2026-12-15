// PuzzleGallery.jsx — todos los puzzles en miniatura, con filtros y orden.
import { useEffect, useState } from "react";
import MiniBoard from "../assets/components/MiniBoard";
import Icon from "../assets/components/Icon";
import { ListPuzzles } from "../../wailsjs/go/main/App";
import { errorText, formatDate } from "../utils/chess";

const STATUSES = [
  { key: "", label: "Todos" },
  { key: "new", label: "Sin intentar" },
  { key: "solved", label: "Resueltos" },
  { key: "hinted", label: "Con pistas" },
  { key: "failed", label: "Fallados" },
];
const STATUS_BADGE = {
  solved: { text: "✓ Resuelto", kind: "win" },
  hinted: { text: "✓ Con pistas", kind: "draw" },
  failed: { text: "✗ Fallado", kind: "loss" },
};
const RANGES = [
  { key: "", label: "Cualquier dificultad", min: 0, max: 0 },
  { key: "easy", label: "Fácil (hasta 1200)", min: 0, max: 1200 },
  { key: "mid", label: "Media (1200–1700)", min: 1200, max: 1700 },
  { key: "hard", label: "Difícil (1700–2200)", min: 1700, max: 2200 },
  { key: "expert", label: "Experto (más de 2200)", min: 2200, max: 0 },
];
const SORTS = [
  { key: "rating-asc", label: "Más fáciles primero" },
  { key: "rating-desc", label: "Más difíciles primero" },
  { key: "recent", label: "Jugados recientemente" },
];

function useStored(key, initial) {
  const [v, setV] = useState(() => localStorage.getItem("teachess.gallery." + key) ?? initial);
  useEffect(() => localStorage.setItem("teachess.gallery." + key, v), [key, v]);
  return [v, setV];
}

function PuzzleGallery({ themes, active, refresh, onOpen }) {
  const [status, setStatus] = useStored("status", "");
  const [theme, setTheme] = useStored("theme", "");
  const [range, setRange] = useStored("range", "");
  const [sort, setSort] = useStored("sort", "rating-asc");
  const [page, setPage] = useState(0);
  const [data, setData] = useState(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!active) return;
    const r = RANGES.find((x) => x.key === range) ?? RANGES[0];
    let alive = true;
    ListPuzzles({ theme, status, sort, minRating: r.min, maxRating: r.max, page, pageSize: 24 })
      .then((d) => alive && (setData(d), setError("")))
      .catch((e) => alive && setError(errorText(e)));
    return () => {
      alive = false;
    };
  }, [active, refresh, theme, status, sort, range, page]);

  // Al cambiar un filtro, volver a la primera página.
  const reset = (fn) => (v) => {
    fn(v);
    setPage(0);
  };

  return (
    <div className="gallery">
      <div className="gallery-filters card">
        <div className="chips" role="radiogroup" aria-label="Estado">
          {STATUSES.map((s) => (
            <button
              key={s.key}
              role="radio"
              aria-checked={status === s.key}
              className={status === s.key ? "chip selected" : "chip"}
              onClick={() => reset(setStatus)(s.key)}
            >
              {s.label}
              {data?.counts && <span className="chip-count">{data.counts[s.key] ?? 0}</span>}
            </button>
          ))}
        </div>
        <div className="filter-selects">
          <label>
            <span className="sr-only">Tema</span>
            <select value={theme} onChange={(e) => reset(setTheme)(e.target.value)}>
              <option value="">Todos los temas</option>
              {themes.map((t) => <option key={t.key} value={t.key}>{t.name}</option>)}
            </select>
          </label>
          <label>
            <span className="sr-only">Dificultad</span>
            <select value={range} onChange={(e) => reset(setRange)(e.target.value)}>
              {RANGES.map((r) => <option key={r.key} value={r.key}>{r.label}</option>)}
            </select>
          </label>
          <label>
            <span className="sr-only">Orden</span>
            <select value={sort} onChange={(e) => reset(setSort)(e.target.value)}>
              {SORTS.map((s) => <option key={s.key} value={s.key}>{s.label}</option>)}
            </select>
          </label>
        </div>
      </div>

      {error && <p className="alert">{error}</p>}
      {!data && !error && <p className="muted">Cargando…</p>}
      {data && data.total === 0 && (
        <div className="card empty-state">
          <p className="empty-icon" aria-hidden="true"><Icon name="puzzle" size={56} /></p>
          <h2>No hay puzzles con estos filtros</h2>
          <p className="muted">
            {status === "failed" ? "¡No tienes puzzles fallados! " : ""}Prueba con otro tema, estado o dificultad.
          </p>
        </div>
      )}

      {data && data.total > 0 && (
        <>
          <p className="muted small">{data.total.toLocaleString("es")} puzzles</p>
          <ul className="puzzle-grid">
            {data.items.map((p) => {
              const badge = STATUS_BADGE[p.best];
              return (
                <li key={p.id}>
                  <button
                    className="puzzle-card"
                    onClick={() => onOpen(p.id)}
                    aria-label={`Puzzle de dificultad ${p.rating}${badge ? ", " + badge.text : ""}`}
                  >
                    <MiniBoard fen={p.fen} orientation={p.playerColor === "b" ? "black" : "white"} />
                    <span className="card-body">
                      <span className="card-top">
                        <strong className="card-rating">{p.rating}</strong>
                        {badge && <span className={`badge ${badge.kind}`}>{badge.text}</span>}
                      </span>
                      <span className="muted small card-themes">
                        {(p.themes ?? []).slice(0, 2).map((t) => t.name).join(" · ") || "Táctica"}
                      </span>
                      <span className="muted small">
                        <span className={`turn-dot ${p.playerColor === "b" ? "black" : "white"}`} aria-hidden="true" />{" "}
                        Juegan {p.playerColor === "b" ? "negras" : "blancas"}
                        {p.attempts > 0 && <> · {p.attempts}× · {formatDate(p.lastAt)}</>}
                      </span>
                    </span>
                  </button>
                </li>
              );
            })}
          </ul>
          {data.pages > 1 && (
            <nav className="pager" aria-label="Páginas">
              <button onClick={() => setPage(0)} disabled={data.page === 0} aria-label="Primera página"><Icon name="first" /></button>
              <button onClick={() => setPage(data.page - 1)} disabled={data.page === 0}><Icon name="prev" /> Anterior</button>
              <span className="muted">Página {data.page + 1} de {data.pages}</span>
              <button onClick={() => setPage(data.page + 1)} disabled={data.page >= data.pages - 1}>Siguiente <Icon name="next" /></button>
              <button onClick={() => setPage(data.pages - 1)} disabled={data.page >= data.pages - 1} aria-label="Última página"><Icon name="last" /></button>
            </nav>
          )}
        </>
      )}
    </div>
  );
}

export default PuzzleGallery;

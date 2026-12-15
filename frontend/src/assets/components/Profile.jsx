// Profile.jsx — miniperfil: nombre, título del viaje, nivel, puntos y
// métricas. Se abre desde el botón de la barra lateral.
import { useEffect, useRef, useState } from "react";
import { GetLessons, GetProfileStats } from "../../../wailsjs/go/main/App";
import { setSetting, useSettings } from "../../utils/settings";
import { journeyState, levelOf, loadActivity, loadProgress, pointsOf, streakOf } from "../../utils/journey";
import { errorText } from "../../utils/chess";
import Medal from "./Medal";
import Icon from "./Icon";

export function initialOf(name) {
  return (name.trim()[0] ?? "").toUpperCase();
}

function Profile({ onClose, onGo }) {
  const settings = useSettings();
  const name = settings.playerName.trim();
  const [data, setData] = useState(null);
  const [error, setError] = useState("");
  const [editing, setEditing] = useState(!name);
  const [draft, setDraft] = useState(name);
  const panel = useRef(null);

  useEffect(() => {
    Promise.all([GetLessons(), GetProfileStats()])
      .then(([lessons, stats]) => setData({ lessons, stats }))
      .catch((e) => setError(errorText(e)));
  }, []);

  // Cerrar con Esc o al hacer clic fuera.
  useEffect(() => {
    function onKey(e) {
      if (e.key === "Escape") {
        e.stopPropagation();
        onClose();
      }
    }
    function onDown(e) {
      if (panel.current && !panel.current.contains(e.target) && !e.target.closest(".profile-button")) onClose();
    }
    window.addEventListener("keydown", onKey, true);
    window.addEventListener("mousedown", onDown);
    return () => {
      window.removeEventListener("keydown", onKey, true);
      window.removeEventListener("mousedown", onDown);
    };
  }, [onClose]);

  function saveName(e) {
    e.preventDefault();
    const n = draft.trim().slice(0, 24);
    if (!n) return;
    setSetting("playerName", n);
    setEditing(false);
  }

  const progress = loadProgress();
  const j = data ? journeyState(data.lessons, progress) : null;
  let body = <p className="muted">Cargando…</p>;
  if (error) body = <p className="error">{error}</p>;
  else if (data) {
    const { stats, lessons } = data;
    const points = pointsOf(progress, stats);
    const lvl = levelOf(points);
    const streak = streakOf([...loadActivity(), ...stats.activeDays]);
    const g = stats.games;
    const metrics = [
      { icon: "fire", value: streak, label: streak === 1 ? "día seguido" : "días seguidos", go: null },
      { icon: "puzzle", value: stats.puzzles.rating, label: "rating de puzzles", go: "puzzles" },
      { icon: "check", value: stats.puzzles.solved, label: "puzzles resueltos", go: "puzzles" },
      { icon: "school", value: `${j.doneCount}/${lessons.length}`, label: "lecciones", go: "learn" },
      { icon: "trophy", value: `${g.wins}·${g.draws}·${g.losses}`, label: "victorias·tablas·derrotas", go: "saved-games" },
      { icon: "star", value: g.bestLevel || "—", label: "mejor nivel vencido", go: "new-game" },
    ];
    body = (
      <>
        <div className="profile-level">
          <div className="profile-level-row">
            <strong>Nivel {lvl.level}</strong>
            <span className="muted small">{points} puntos</span>
          </div>
          <div className="bar" role="progressbar" aria-valuemin={lvl.from} aria-valuemax={lvl.to} aria-valuenow={points} aria-label="Progreso hasta el siguiente nivel">
            <div style={{ width: `${lvl.pct}%` }} />
          </div>
          <span className="muted small">{lvl.to - points} puntos para el nivel {lvl.level + 1}</span>
        </div>
        <ul className="profile-metrics">
          {metrics.map((m) => (
            <li key={m.label}>
              <button disabled={!m.go} onClick={() => m.go && onGo(m.go)} title={m.go ? "Ir a la sección" : undefined}>
                <Icon name={m.icon} size={20} />
                <strong>{m.value}</strong>
                <span className="muted small">{m.label}</span>
              </button>
            </li>
          ))}
        </ul>
        <p className="muted small profile-help">
          Ganas puntos al resolver ejercicios de lecciones, terminar lecciones, resolver puzzles y jugar contra Stockfish.
        </p>
      </>
    );
  }

  return (
    <div className="profile-panel" ref={panel} role="dialog" aria-label="Mi perfil">
      <div className="profile-head">
        <Medal piece={j?.crowned ? "wQ" : j?.titleNow?.piece ?? "wP"} earned={!!j?.titleNow} size={64} />
        <div className="profile-id">
          {editing ? (
            <form onSubmit={saveName} className="profile-name-form">
              <input
                autoFocus
                value={draft}
                maxLength={24}
                placeholder="Tu nombre"
                aria-label="Tu nombre de usuario"
                onChange={(e) => setDraft(e.target.value)}
              />
              <button className="primary" type="submit" disabled={!draft.trim()} aria-label="Guardar nombre"><Icon name="check" size={18} /></button>
            </form>
          ) : (
            <h2>
              {name}
              <button className="icon-button" onClick={() => { setDraft(name); setEditing(true); }} aria-label="Cambiar nombre" title="Cambiar nombre">
                <Icon name="edit" size={16} />
              </button>
            </h2>
          )}
          <p className="rank-kicker">{j?.titleNow?.title ?? "Sin título todavía"}</p>
        </div>
        <button className="icon-button profile-close" onClick={onClose} aria-label="Cerrar perfil"><Icon name="close" size={18} /></button>
      </div>
      {body}
    </div>
  );
}

export default Profile;

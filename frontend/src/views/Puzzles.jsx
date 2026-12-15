// Puzzles.jsx — ejercicios tácticos con rating propio.
import { useEffect, useRef, useState } from "react";
import GameBoard from "../assets/components/GameBoard";
import CoachText from "../assets/components/CoachText";
import PuzzleGallery from "./PuzzleGallery";
import Icon from "../assets/components/Icon";
import {
  ExplainPuzzleMistake, GetPuzzleStats, GetPuzzleThemes, NextPuzzle,
  PuzzleHint, PuzzleMove, PuzzleReply, PuzzleSolution, StartPuzzle,
} from "../../wailsjs/go/main/App";
import { START_FEN, errorText, figurine } from "../utils/chess";
import { play } from "../utils/sound";

const SETUP_DELAY_MS = 700; // tiempo para ver la jugada del rival
const REPLY_DELAY_MS = 450;
const WRONG_FLASH_MS = 900;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

function Puzzles({ active }) {
  const [themes, setThemes] = useState([]);
  const [theme, setTheme] = useState(() => localStorage.getItem("teachess.puzzleTheme") ?? "");
  const [stats, setStats] = useState(null);
  const [view, setView] = useState(null); // PuzzleView del backend
  const [display, setDisplay] = useState(null); // { fen, lastMove, wrong } mientras se anima
  const [busy, setBusy] = useState(false);
  const [feedback, setFeedback] = useState(null); // { kind: "wrong"|"correct", san, lines, loading }
  const [hint, setHint] = useState(null); // { level, bestUci, bestSan, fen }
  const [error, setError] = useState("");
  const seq = useRef(0); // para ignorar animaciones de un puzzle anterior
  const [mode, setMode] = useState(() => localStorage.getItem("teachess.puzzleMode") ?? "train");
  const [fromGallery, setFromGallery] = useState(false);
  const [galleryRefresh, setGalleryRefresh] = useState(0);

  useEffect(() => localStorage.setItem("teachess.puzzleMode", mode), [mode]);
  // Al terminar un puzzle, la galería tiene que reflejar el nuevo estado.
  useEffect(() => {
    if (view?.done) setGalleryRefresh((n) => n + 1);
  }, [view?.done, view?.id]);

  useEffect(() => {
    GetPuzzleThemes().then(setThemes).catch((e) => setError(errorText(e)));
    GetPuzzleStats().then(setStats).catch((e) => setError(errorText(e)));
  }, []);

  useEffect(() => localStorage.setItem("teachess.puzzleTheme", theme), [theme]);

  // Primer puzzle al entrenar por primera vez.
  useEffect(() => {
    if (active && mode === "train" && !view && !busy) load(theme);
  }, [active, mode]); // eslint-disable-line react-hooks/exhaustive-deps

  function load(th) {
    setFromGallery(false);
    return run(() => NextPuzzle(th));
  }

  // Abre un puzzle concreto: desde la galería o para repetirlo.
  function openPuzzle(id, gallery = fromGallery) {
    setMode("train");
    setFromGallery(gallery);
    return run(() => StartPuzzle(id));
  }

  async function run(fetch) {
    const id = ++seq.current;
    setError("");
    setFeedback(null);
    setHint(null);
    setBusy(true);
    try {
      const v = await fetch();
      if (seq.current !== id) return;
      setView(v);
      setStats(v.user);
      setDisplay({ fen: v.setupFen, lastMove: "" });
      await sleep(SETUP_DELAY_MS);
      if (seq.current !== id) return;
      setDisplay(null);
    } catch (e) {
      setError(errorText(e));
    } finally {
      if (seq.current === id) setBusy(false);
    }
  }

  function changeTheme(th) {
    setTheme(th);
    load(th);
  }

  async function handleMove(uci) {
    const id = seq.current;
    setError("");
    setHint(null);
    setBusy(true);
    try {
      const v = await PuzzleMove(uci);
      if (seq.current !== id) return;
      if (v.result === "wrong") {
        setView(v);
        setDisplay({ fen: v.wrongFen, lastMove: "", wrong: uci });
        setFeedback({ kind: "wrong", san: v.wrongSan, lines: null, loading: true });
        play("wrong", 0.12);
        ExplainPuzzleMistake()
          .then((lines) => setFeedback((f) => (f?.san === v.wrongSan ? { ...f, lines, loading: false } : f)))
          .catch(() => setFeedback((f) => (f?.san === v.wrongSan ? { ...f, loading: false } : f)));
        await sleep(WRONG_FLASH_MS);
        if (seq.current === id) setDisplay(null);
        return;
      }
      setView(v);
      setStats(v.user);
      setFeedback({ kind: "correct" });
      if (v.result === "solved") play("correct", 0.12);
      if (v.result === "correct") {
        await sleep(REPLY_DELAY_MS);
        if (seq.current !== id) return;
        const r = await PuzzleReply();
        if (seq.current !== id) return;
        setView(r);
      }
    } catch (e) {
      setError(errorText(e));
    } finally {
      if (seq.current === id) setBusy(false);
    }
  }

  async function handleHint() {
    if (hint && hint.fen === view?.fen) {
      setHint({ ...hint, level: 2 });
      return;
    }
    try {
      const ins = await PuzzleHint();
      setHint({ level: 1, bestUci: ins.bestUci, bestSan: ins.bestSan, fen: ins.fen });
      setView((v) => (v ? { ...v, hints: v.hints + 1 } : v));
    } catch (e) {
      setError(errorText(e));
    }
  }

  async function handleSolution() {
    const id = ++seq.current;
    setHint(null);
    setDisplay(null);
    setBusy(false);
    try {
      const v = await PuzzleSolution();
      if (seq.current !== id) return;
      setView(v);
      setStats(v.user);
    } catch (e) {
      setError(errorText(e));
    }
  }

  const playing = view && !view.done;
  const myTurn = playing && !busy && !display && view.turn === view.playerColor;
  const orientation = view?.playerColor === "b" ? "black" : "white";
  const fen = display?.fen ?? view?.fen ?? START_FEN;
  const activeHint = hint && myTurn && hint.fen === view.fen ? hint : null;
  const arrows =
    activeHint?.level === 2
      ? [{ startSquare: activeHint.bestUci.slice(0, 2), endSquare: activeHint.bestUci.slice(2, 4), color: "rgba(80, 200, 120, 0.85)" }]
      : [];

  // Atajos: H = pista, N o Intro = siguiente puzzle.
  const keys = useRef({});
  keys.current = {
    hint: myTurn ? handleHint : null,
    next: view?.done ? () => load(theme) : null,
    repeat: view?.done ? () => openPuzzle(view.id) : null,
  };
  useEffect(() => {
    if (!active || mode !== "train") return;
    function onKey(e) {
      if (e.ctrlKey || e.altKey || e.target.closest?.("input, select, textarea, dialog, button")) return;
      const k = e.key.toLowerCase();
      if (k === "h" && keys.current.hint) keys.current.hint();
      else if (k === "r" && keys.current.repeat) keys.current.repeat();
      else if ((k === "n" || k === "enter") && keys.current.next) keys.current.next();
      else return;
      e.preventDefault();
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [active, mode]);

  const side = view?.playerColor === "b" ? "negras" : "blancas";
  // La instrucción no cambia; el aviso de fallo o acierto va debajo.
  const status = view ? `Juegas con ${side}: encuentra la mejor jugada.` : "Cargando puzzle…";
  let note = null; // { tone, text }
  if (view && !view.done) {
    if (feedback?.kind === "wrong") note = { tone: "wrong", text: "No es esa jugada. Inténtalo de nuevo." };
    else if (display && !display.wrong) note = { tone: "progress", text: "El rival mueve…" };
    else if (feedback?.kind === "correct") note = { tone: "progress", text: busy ? "¡Bien! El rival responde…" : "¡Bien! Sigue: ¿cuál es la siguiente?" };
  }

  return (
    <div className="puzzles">
      <div className="subnav segmented-tabs" role="tablist" aria-label="Modo de puzzles">
        <button role="tab" aria-selected={mode === "train"} className={mode === "train" ? "selected" : ""} onClick={() => setMode("train")}>
          <Icon name="target" size={18} /> Entrenar
        </button>
        <button role="tab" aria-selected={mode === "gallery"} className={mode === "gallery" ? "selected" : ""} onClick={() => setMode("gallery")}>
          <Icon name="grid" size={18} /> Galería
        </button>
      </div>

      <div hidden={mode !== "gallery"}>
        <PuzzleGallery themes={themes} active={active && mode === "gallery"} refresh={galleryRefresh} onOpen={(id) => openPuzzle(id, true)} />
      </div>

    <div className="game-layout" hidden={mode !== "train"}>
      <div className="board-row">
        <GameBoard
          boardId="puzzle-board"
          fen={fen}
          orientation={orientation}
          legalMoves={myTurn ? view.legalMoves : []}
          lastMove={display ? display.lastMove : view?.lastMove ?? ""}
          wrongMove={display?.wrong ?? ""}
          inCheck={!display && (view?.inCheck ?? false)}
          turn={view?.turn ?? "w"}
          interactive={!!myTurn}
          onMove={handleMove}
          hintSquare={activeHint ? activeHint.bestUci.slice(0, 2) : null}
          arrows={arrows}
        />
      </div>

      <aside className="side-panel">
        <section className="card puzzle-rating">
          <div>
            <p className="muted small">Tu rating de puzzles</p>
            <p className="rating-number">{stats?.rating ?? "—"}</p>
          </div>
          {stats && stats.played > 0 && (
            <p className="muted small">
              Resueltos {stats.solved} de {stats.played}
              {stats.streak > 1 && <> · <span className="streak"><Icon name="fire" size={14} /> Racha {stats.streak}</span></>}
            </p>
          )}
          <label className="theme-select">
            Practicar
            <select value={theme} onChange={(e) => changeTheme(e.target.value)} disabled={busy && !view}>
              <option value="">Todos los temas</option>
              {themes.map((t) => (
                <option key={t.key} value={t.key}>{t.name}</option>
              ))}
            </select>
          </label>
        </section>

        <section className="card info">
          {view && <p className="level">Puzzle {view.id} · dificultad {view.done || view.replay ? view.rating : "?"}</p>}
          {view?.replay && !view.done && <p className="replay-note small"><Icon name="refresh" size={14} /> Repetición: no cuenta para el rating.</p>}
          {!view?.done && (
            <>
              <p className="status turn">
                {view && <span className={`turn-dot ${view.playerColor === "b" ? "black" : "white"}`} aria-hidden="true" />}
                {status}
              </p>
              <p className={`task-feedback ${note?.tone ?? ""}`} role="status" aria-live="polite">
                {note && (
                  <>
                    <Icon name={note.tone === "wrong" ? "close" : "check"} size={18} />
                    <span>{note.text}</span>
                  </>
                )}
              </p>
            </>
          )}
          {error && <p className="error">{error}</p>}

          {view?.done && <PuzzleResult view={view} />}

          {playing && (
            <div className="actions">
              <button onClick={handleHint} disabled={!myTurn} title="1ª vez: qué pieza mover. 2ª vez: la jugada. (H)">
                <Icon name="bulb" size={18} /> {activeHint?.level === 1 ? "Ver jugada" : "Pista"}
              </button>
              <button onClick={handleSolution} disabled={!view || (busy && !display?.wrong)}><Icon name="eye" size={18} /> Ver solución</button>
            </div>
          )}
          {activeHint && (
            <p className="hint-text">
              <Icon name="bulb" size={16} />{" "}
              {activeHint.level === 1
                ? "Mueve la pieza marcada en verde."
                : <>La jugada es <strong>{figurine(activeHint.bestSan)}</strong>.</>}
            </p>
          )}
          {view?.done && (
            <div className="actions">
              <button onClick={() => openPuzzle(view.id)} title="Volver a intentarlo (R)"><Icon name="refresh" size={18} /> Repetir</button>
              <button className="primary large" autoFocus onClick={() => load(theme)} title="Siguiente puzzle (N)">Siguiente puzzle <Icon name="next" size={18} /></button>
            </div>
          )}
          {view?.done && fromGallery && (
            <div className="actions">
              <button onClick={() => setMode("gallery")}><Icon name="grid" size={18} /> Volver a la galería</button>
            </div>
          )}
        </section>

        {feedback?.kind === "wrong" && !view?.done && (
          <section className="card coach" style={{ borderLeftColor: "var(--danger)" }} aria-live="polite">
            <p className="coach-head">
              <Icon name="school" size={20} /> <strong className="coach-move">{figurine(feedback.san)}</strong>
              <span className="coach-badge" style={{ color: "var(--danger-text)", borderColor: "var(--danger)" }}>✗ No es la solución</span>
            </p>
            <div className="coach-body">
              {feedback.loading && <p className="muted">Mirando tu jugada…</p>}
              {feedback.lines?.map((t, i) => (
                <p key={i}><CoachText text={t} /></p>
              ))}
            </div>
          </section>
        )}
      </aside>
    </div>
    </div>
  );
}

function PuzzleResult({ view }) {
  let title, color;
  if (!view.failed && view.hints === 0) {
    title = "✓ ¡Resuelto!";
    color = "var(--success)";
  } else if (!view.failed) {
    title = "✓ Resuelto con pistas";
    color = "var(--warning)";
  } else {
    title = "✗ Puzzle fallado";
    color = "var(--danger)";
  }
  const delta = view.ratingDelta;

  // Solución en pares, empezando por el bando del jugador.
  const sol = view.solution ?? [];
  return (
    <div className="puzzle-result">
      <p className="status" style={{ color }}>
        {title}{" "}
        {view.rated && delta !== 0 && (
          <span className={delta > 0 ? "delta up" : "delta down"}>{delta > 0 ? `+${delta}` : delta}</span>
        )}
      </p>
      {!view.rated && (
        <p className="muted small">
          {view.replay ? "Era una repetición: no cuenta para el rating." : "Con pistas no cuenta para el rating."}
        </p>
      )}
      {sol.length > 0 && (
        <p className="small">
          Solución:{" "}
          {sol.map((s, i) => (
            <span key={i} className={i % 2 === 0 ? "sol-move mine" : "sol-move"}>{figurine(s)} </span>
          ))}
        </p>
      )}
      {view.themes?.length > 0 && (
        <ul className="puzzle-themes">
          {view.themes.map((t) => (
            <li key={t.key}>
              <strong>{t.name}:</strong> <span className="muted">{t.description}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

export default Puzzles;

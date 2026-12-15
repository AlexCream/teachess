// NewGame.jsx — partida contra Stockfish o entre dos personas, desde el
// principio o desde una posición del editor. Es dueño del estado; el tablero solo dibuja.
import { useEffect, useRef, useState } from "react";
import GameBoard from "../assets/components/GameBoard";
import EvalBar from "../assets/components/EvalBar";
import CoachText from "../assets/components/CoachText";
import Icon from "../assets/components/Icon";
import { useConfirm } from "../assets/components/ConfirmDialog";
import {
  BotMove, CoachLastMove, EngineStatus, GetInsight, GetLevels, Hint,
  NewGameWith, PlayerMove, Resign, Undo,
} from "../../wailsjs/go/main/App";
import { MOVE_CLASSES, START_FEN, errorText, figurine } from "../utils/chess";
import { getSettings, usePref } from "../utils/settings";
import { play } from "../utils/sound";

const MIN_BOT_DELAY_MS = 400; // que el bot no responda "instantáneamente"
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

const MODES = [
  { value: "bot", label: "Contra Stockfish", help: "La máquina, a tu nivel" },
  { value: "human", label: "Dos jugadores", help: "En este mismo equipo" },
];

const COLORS = [
  { value: "w", label: "Blancas", icon: "♔" },
  { value: "b", label: "Negras", icon: "♚" },
  { value: "random", label: "Al azar", icon: <Icon name="dice" size={26} /> },
];

function NewGame({ active, onReview, startPosition, onClearStart }) {
  const [confirmDialog, ask] = useConfirm();
  const [levels, setLevels] = useState([]);
  const [level, setLevel] = useState(3);
  const [color, setColor] = useState("w");
  const [mode, setMode] = useState(() => localStorage.getItem("teachess.playMode") || "bot");
  const [autoFlip, setAutoFlip] = usePref("autoFlip", false);
  const [forceSetup, setForceSetup] = useState(false);
  useEffect(() => localStorage.setItem("teachess.playMode", mode), [mode]);
  // Al llegar una posición desde el editor, mostrar la configuración aunque haya una partida.
  useEffect(() => {
    if (startPosition) setForceSetup(true);
  }, [startPosition]);
  const [state, setState] = useState(null);
  const [thinking, setThinking] = useState(false);
  const [error, setError] = useState("");
  const [engineError, setEngineError] = useState("");
  const movesEndRef = useRef(null);

  // Maestro
  const [showEval, setShowEval] = usePref("showEval", false);
  const [showCoach, setShowCoach] = usePref("showCoach", true);
  const [insight, setInsight] = useState(null); // evaluación de la posición actual
  const [hint, setHint] = useState(null); // { level: 1|2, bestUci, bestSan, fen }
  const [coach, setCoach] = useState(null); // { move, loading }
  const fenRef = useRef(START_FEN);
  const wasOver = useRef(true);

  // Sonido al terminar la partida.
  useEffect(() => {
    if (!state) return;
    if (state.over && !wasOver.current) {
      play(state.winner === "draw" ? "draw" : state.winner === "bot" ? "loss" : "win", 0.25);
    }
    wasOver.current = state.over;
  }, [state?.over]); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    GetLevels().then(setLevels).catch((e) => setError(errorText(e)));
    EngineStatus().then(setEngineError).catch((e) => setEngineError(errorText(e)));
  }, []);

  useEffect(() => {
    const list = movesEndRef.current?.parentElement;
    if (list) list.scrollTop = list.scrollHeight;
  }, [state?.history?.length]);

  // Al cambiar la posición: quitar la pista y, si hace falta, evaluar.
  const fen = state?.fen ?? START_FEN;
  useEffect(() => {
    fenRef.current = fen;
    setHint(null);
    if (!showEval || !state || thinking) return;
    GetInsight()
      .then((ins) => ins.fen === fenRef.current && setInsight(ins))
      .catch(() => {});
  }, [fen, showEval, thinking]); // eslint-disable-line react-hooks/exhaustive-deps

  async function botTurn() {
    setThinking(true);
    try {
      const [st] = await Promise.all([BotMove(), sleep(MIN_BOT_DELAY_MS)]);
      setState(st);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setThinking(false);
    }
  }

  async function start() {
    setError("");
    setCoach(null);
    setInsight(null);
    try {
      const st = await NewGameWith({ mode, color, level: Number(level), fen: startPosition?.fen ?? "", name: getSettings().playerName ?? "" });
      wasOver.current = false;
      play("start");
      setState(st);
      setForceSetup(false);
      if (mode === "bot") setEngineError("");
      if (st.mode !== "human" && st.turn !== st.playerColor) await botTurn();
    } catch (e) {
      setEngineError(errorText(e));
    }
  }

  // El maestro comenta la jugada mientras el bot piensa la suya.
  function coachMove(ply) {
    setCoach({ move: null, loading: true, ply });
    CoachLastMove()
      .then((mv) => setCoach((c) => (c && c.ply === ply ? { move: mv, loading: false, ply } : c)))
      .catch(() => setCoach(null));
  }

  async function handleMove(uci) {
    setError("");
    try {
      const st = await PlayerMove(uci);
      setState(st);
      if (showCoach) coachMove(st.history.length - 1);
      if (!st.over && st.mode !== "human" && st.turn !== st.playerColor) await botTurn();
    } catch (e) {
      setError(errorText(e));
    }
  }

  async function handleHint() {
    // 1ª vez: qué pieza mover. 2ª vez: la jugada completa.
    if (hint && hint.fen === fen) {
      setHint({ ...hint, level: 2 });
      return;
    }
    try {
      const ins = await Hint();
      if (ins.fen !== fenRef.current || !ins.bestUci) return;
      setHint({ level: 1, bestUci: ins.bestUci, bestSan: ins.bestSan, fen: ins.fen });
      setState((s) => (s ? { ...s, hints: (s.hints ?? 0) + 1 } : s));
    } catch (e) {
      setError(errorText(e));
    }
  }

  async function handleUndo() {
    setError("");
    setCoach(null);
    try {
      setState(await Undo());
    } catch (e) {
      setError(errorText(e));
    }
  }

  async function handleResign() {
    const side = state?.turn === "b" ? "negras" : "blancas";
    const other = state?.turn === "b" ? "blancas" : "negras";
    const ok = await ask(
      human
        ? {
            title: `¿Abandonan las ${side}?`,
            message: `Ganarán las ${other} y la partida se guardará en Mis partidas.`,
            confirmLabel: "Abandonar",
            danger: true,
          }
        : {
            title: "¿Rendirte?",
            message: "La partida terminará como derrota y se guardará en Mis partidas.",
            confirmLabel: "Rendirme",
            danger: true,
          }
    );
    if (!ok) return;
    try {
      setState(await Resign());
    } catch (e) {
      setError(errorText(e));
    }
  }

  const playing = state && !state.over;
  const human = state?.mode === "human";
  const myTurn = playing && !thinking && (human || state.turn === state.playerColor);
  const showSetup = !playing || forceSetup;

  // Atajos: H = pista, Ctrl+Z = deshacer.
  const keys = useRef({});
  keys.current = { hint: myTurn ? handleHint : null, undo: playing && !thinking ? handleUndo : null };
  useEffect(() => {
    if (!active) return;
    function onKey(e) {
      if (e.target.closest?.("input, select, textarea, dialog")) return;
      if (e.key.toLowerCase() === "h" && !e.ctrlKey && !e.altKey && keys.current.hint) keys.current.hint();
      else if (e.key.toLowerCase() === "z" && e.ctrlKey && keys.current.undo) keys.current.undo();
      else return;
      e.preventDefault();
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [active]);
  let orientation = (state?.playerColor ?? color) === "b" ? "black" : "white";
  if (state ? human : mode === "human") orientation = autoFlip && state?.turn === "b" ? "black" : "white";
  const levelInfo = levels.find((l) => l.number === (state?.level ?? Number(level)));

  let status = "Elige color y nivel, y pulsa «Empezar».";
  let statusKind = "idle";
  if (state && human) {
    const side = state.turn === "w" ? "blancas" : "negras";
    if (state.over) {
      const who = state.winner === "white" ? "Ganan las blancas." : state.winner === "black" ? "Ganan las negras." : "Tablas.";
      status = `${who} ${state.reason} (${state.result})`;
      statusKind = state.winner === "draw" ? "draw" : "win";
    } else {
      status = state.inCheck ? `¡Jaque! Mueven las ${side}.` : `Mueven las ${side}.`;
      statusKind = state.inCheck ? "check" : "turn";
    }
  } else if (state) {
    if (state.over) {
      const who = state.winner === "player" ? "¡Has ganado!" : state.winner === "bot" ? "Has perdido." : "Tablas.";
      status = `${who} ${state.reason} (${state.result})`;
      statusKind = state.winner === "player" ? "win" : state.winner === "bot" ? "loss" : "draw";
    } else if (thinking) {
      status = "Stockfish está pensando…";
      statusKind = "thinking";
    } else if (myTurn) {
      status = state.inCheck ? "¡Jaque! Te toca mover." : "Te toca mover.";
      statusKind = state.inCheck ? "check" : "turn";
    }
  }

  // Historial en pares: 1. e4 e5
  const pairs = [];
  const hist = state?.history ?? [];
  for (let i = 0; i < hist.length; i += 2) pairs.push([i / 2 + 1, hist[i], hist[i + 1]]);

  const activeHint = hint && hint.fen === fen && myTurn ? hint : null;
  const hintArrows =
    activeHint?.level === 2
      ? [{ startSquare: activeHint.bestUci.slice(0, 2), endSquare: activeHint.bestUci.slice(2, 4), color: "rgba(80, 200, 120, 0.85)" }]
      : [];

  return (
    <div className="game-layout">
      <div className="board-row">
        {showEval && state && <EvalBar evaluation={insight?.fen === fen ? insight.eval : null} orientation={orientation} loading={insight?.fen !== fen} />}
        <GameBoard
          fen={fen}
          orientation={orientation}
          legalMoves={myTurn ? state.legalMoves : []}
          lastMove={state?.lastMove ?? ""}
          inCheck={state?.inCheck ?? false}
          turn={state?.turn ?? "w"}
          interactive={!!myTurn}
          onMove={handleMove}
          hintSquare={activeHint ? activeHint.bestUci.slice(0, 2) : null}
          arrows={hintArrows}
        />
      </div>

      <aside className="side-panel">
        {engineError && <div className="alert"><Icon name="warning" size={18} /> {engineError}</div>}

        {showSetup && (
          <section className="card setup">
            <h2>{state && !forceSetup ? "¿Otra partida?" : "Nueva partida"}</h2>
            {startPosition && (
              <div className="custom-start">
                <span>
                  <span className="muted small">Desde la posición</span>
                  <strong>{startPosition.name || "Posición personalizada"}</strong>
                </span>
                <button className="icon-button" onClick={onClearStart} title="Empezar desde la posición inicial" aria-label="Quitar la posición personalizada">
                  <Icon name="close" size={18} />
                </button>
              </div>
            )}
            <fieldset className="field">
              <legend>Rival</legend>
              <div className="segmented two" role="radiogroup" aria-label="Rival">
                {MODES.map((m) => (
                  <button
                    key={m.value}
                    role="radio"
                    aria-checked={mode === m.value}
                    className={mode === m.value ? "selected" : ""}
                    onClick={() => setMode(m.value)}
                  >
                    <strong>{m.label}</strong>
                    <span className="small muted">{m.help}</span>
                  </button>
                ))}
              </div>
            </fieldset>
            {mode === "human" ? (
              <label className="field switch-field">
                <span>
                  Girar el tablero en cada turno
                  <span className="setting-help">Cada jugador ve sus piezas abajo.</span>
                </span>
                <input type="checkbox" className="switch" checked={autoFlip} onChange={(e) => setAutoFlip(e.target.checked)} />
              </label>
            ) : (
            <>
            <fieldset className="field">
              <legend>Juegas con</legend>
              <div className="segmented" role="radiogroup" aria-label="Color">
                {COLORS.map((c) => (
                  <button
                    key={c.value}
                    role="radio"
                    aria-checked={color === c.value}
                    className={color === c.value ? "selected" : ""}
                    onClick={() => setColor(c.value)}
                  >
                    <span className="seg-icon" aria-hidden="true">{c.icon}</span>
                    {c.label}
                  </button>
                ))}
              </div>
            </fieldset>
            <label className="field">
              <span className="field-label">
                Nivel <strong>{level}</strong>
                {levels.length > 0 && (
                  <span className="muted"> · {levels.find((l) => l.number === Number(level))?.name} ({levels.find((l) => l.number === Number(level))?.approxElo})</span>
                )}
              </span>
              <input
                type="range"
                min={levels[0]?.number ?? 1}
                max={levels[levels.length - 1]?.number ?? 10}
                value={level}
                onChange={(e) => setLevel(Number(e.target.value))}
                aria-valuetext={levels.find((l) => l.number === Number(level))?.name}
              />
              <span className="range-ends muted small"><span>Principiante</span><span>Máximo</span></span>
            </label>
            </>
            )}
            <button className="primary large" onClick={start}>
              {state && !forceSetup ? "Jugar otra" : "Empezar"}
            </button>
            {forceSetup && playing && (
              <button className="link cancel-setup" onClick={() => setForceSetup(false)}>Volver a la partida en curso</button>
            )}
          </section>
        )}

        {state && (
          <section className="card info">
            <p className="level">
              {human ? (
                "Dos jugadores"
              ) : (
                <>
                  Nivel {state.level}{levelInfo ? ` · ${levelInfo.name} (${levelInfo.approxElo})` : ""} · Juegas con{" "}
                  {state.playerColor === "w" ? "blancas" : "negras"}
                </>
              )}
              {state.startFen ? " · posición personalizada" : ""}
            </p>
            {state.opening && (
              <p className="opening" title={state.opening.nameEn}><Icon name="book" size={16} /> {state.opening.eco} · {state.opening.name}</p>
            )}
            <p className={`status ${statusKind}`} role="status">
              <span className={`turn-dot ${state.turn === "w" ? "white" : "black"}`} aria-hidden="true" />
              {status}
            </p>
            {error && <p className="error">{error}</p>}
          </section>
        )}

        {state && showCoach && <CoachPanel coach={coach} ply={hist.length} over={state.over} fen={fen} custom={!!state.startFen} />}

        {state && (
          <section className="card">
            {state.over && state.savedId > 0 && (
              <div className="actions top">
                <button className="primary large" onClick={() => onReview(state.savedId)}><Icon name="search" size={18} /> Revisar con Stockfish</button>
              </div>
            )}
            {playing && (
              <div className="actions top">
                <button onClick={handleHint} disabled={!myTurn} title="1ª vez: qué pieza mover. 2ª vez: la jugada. (H)">
                  <Icon name="bulb" size={18} /> {activeHint?.level === 1 ? "Ver jugada" : "Pista"}
                </button>
                <button onClick={handleUndo} disabled={thinking} title="Deshacer (Ctrl+Z)"><Icon name="undo" size={18} /> Deshacer</button>
                <button className="subtle-danger" onClick={handleResign} disabled={thinking}><Icon name="flag" size={18} /> {human ? "Abandonar" : "Rendirse"}</button>
              </div>
            )}
            {activeHint && (
              <p className="hint-text">
                <Icon name="bulb" size={16} />{" "}
                {activeHint.level === 1
                  ? "Mueve la pieza marcada en verde."
                  : <>La mejor jugada es <strong>{figurine(activeHint.bestSan)}</strong>.</>}
              </p>
            )}
            {state.hints > 0 && <p className="muted small hints-used">Pistas usadas: {state.hints}</p>}

            <ol className="moves">
              {pairs.map(([n, w, b]) => (
                <li key={n}>
                  <span className="num">{n}.</span>
                  <span className={!b && w ? "last" : ""}>{figurine(w)}</span>
                  <span className={b && n * 2 === hist.length ? "last" : ""}>{figurine(b)}</span>
                </li>
              ))}
              {hist.length === 0 && <li className="moves-empty muted small">Aún no hay jugadas.</li>}
              <li ref={movesEndRef} className="moves-end" />
            </ol>
          </section>
        )}

        {state && (
          <section className="card toggles">
            <label>
              Comentarios del maestro
              <input type="checkbox" className="switch" checked={showCoach} onChange={(e) => setShowCoach(e.target.checked)} />
            </label>
            {human && (
              <label>
                Girar el tablero en cada turno
                <input type="checkbox" className="switch" checked={autoFlip} onChange={(e) => setAutoFlip(e.target.checked)} />
              </label>
            )}
            <label>
              Barra de evaluación
              <input type="checkbox" className="switch" checked={showEval} onChange={(e) => setShowEval(e.target.checked)} />
            </label>
          </section>
        )}
      </aside>
      {confirmDialog}
    </div>
  );
}

const DEFAULT_COMMENT = {
  best: "¡Muy bien! Es justo lo que habría jugado Stockfish.",
  excellent: "Casi tan buena como la mejor.",
  good: "Jugada correcta.",
  inaccuracy: "No está mal, pero había algo mejor.",
  mistake: "Esta jugada empeora tu posición.",
  blunder: "Cuidado: esta jugada es un error grave.",
};

// Consejos generales para cuando no hay nada que comentar (según la fase).
const TIPS_OPENING = [
  "Ocupa el centro con peones y desarrolla caballos y alfiles antes de mover la dama.",
  "Enroca pronto: el rey en el centro corre peligro cuando se abren columnas.",
  "No muevas la misma pieza dos veces en la apertura sin un buen motivo.",
];
const TIPS_GAME = [
  "Antes de mover, revisa los jaques, capturas y amenazas del rival.",
  "Pregúntate qué quiere hacer el rival con su última jugada.",
  "Busca piezas sin defender: las tuyas y las del rival.",
  "Si vas ganando material, cambia piezas; si vas perdiendo, evita los cambios.",
];
const TIPS_END = [
  "En el final, el rey es una pieza de ataque: llévalo al centro.",
  "Los peones pasados deben avanzar: empújalos con el apoyo del rey.",
];
// El consejo depende de la fase: por material en el tablero y por jugadas hechas.
function tipFor(ply, fen, custom) {
  const pieces = (fen.split(" ")[0].match(/[qrbnQRBN]/g) || []).length;
  let list = TIPS_GAME;
  if (pieces <= 4) list = TIPS_END;
  else if (!custom && ply < 16) list = TIPS_OPENING;
  return list[Math.floor(ply / 2) % list.length];
}

function CoachPanel({ coach, ply, over, fen, custom }) {
  const tip = !over && <p className="coach-tip"><Icon name="bulb" size={16} /> <span>{tipFor(ply, fen, custom)}</span></p>;
  if (!coach || coach.loading || !coach.move) {
    return (
      <section className="card coach" aria-live="polite">
        <p className="coach-head"><Icon name="school" size={20} /> <strong>Maestro</strong></p>
        <p className="coach-body muted">{coach ? "Mirando tu jugada…" : "Haz una jugada y te diré qué tal ha estado."}</p>
        {tip}
      </section>
    );
  }
  const mv = coach.move;
  const info = MOVE_CLASSES[mv.class];
  return (
    <section className={`card coach coach-${mv.class}`} style={{ borderLeftColor: info.color }} aria-live="polite">
      <p className="coach-head">
        <Icon name="school" size={20} /> <strong className="coach-move">{figurine(mv.san)}</strong>
        <span className="coach-badge" style={{ color: info.color, borderColor: info.color }}>
          {info.symbol} {info.label}
        </span>
      </p>
      <div className="coach-body">
        {!mv.explanation?.length && <p>{DEFAULT_COMMENT[mv.class]}</p>}
        {mv.explanation?.map((t, i) => (
          <p key={i}>
            <CoachText text={t} />
          </p>
        ))}
        {mv.class !== "best" && mv.bestSan && ["inaccuracy", "mistake", "blunder"].includes(mv.class) &&
          !mv.explanation?.some((t) => t.includes("{{" + mv.bestSan + "}}")) && (
          <p className="muted">
            Mejor era <strong>{figurine(mv.bestSan)}</strong>.
          </p>
        )}
      </div>
      {tip}
    </section>
  );
}

export default NewGame;

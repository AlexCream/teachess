// Learn.jsx — lecciones de teoría con ejercicios sobre el tablero.
import { useEffect, useRef, useState } from "react";
import GameBoard from "../assets/components/GameBoard";
import CoachText from "../assets/components/CoachText";
import { GetLessons, LessonBoard, LessonPlay } from "../../wailsjs/go/main/App";
import { errorText } from "../utils/chess";
import { play } from "../utils/sound";
import Icon from "../assets/components/Icon";
import { defaultPieces } from "react-chessboard";
import { BOARD_THEMES, useSettings } from "../utils/settings";
import Medal from "../assets/components/Medal";
import { PROGRESS_KEY, journeyState, loadProgress, recordActivity, unitsOf } from "../utils/journey";

const REPLY_DELAY_MS = 500;
const WRONG_FLASH_MS = 900;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

function Learn({ active }) {
  const [lessons, setLessons] = useState(null);
  const [error, setError] = useState("");
  const [openId, setOpenId] = useState(null);
  const [progress, setProgress] = useState(loadProgress);

  useEffect(() => {
    if (!active || lessons) return;
    GetLessons().then(setLessons).catch((e) => setError(errorText(e)));
  }, [active, lessons]);

  useEffect(() => localStorage.setItem(PROGRESS_KEY, JSON.stringify(progress)), [progress]);

  function markStep(id, step) {
    recordActivity();
    setProgress((p) => {
      const cur = p[id] ?? { done: false, solved: [] };
      if (cur.solved.includes(step)) return p;
      return { ...p, [id]: { ...cur, solved: [...cur.solved, step] } };
    });
  }
  function markDone(id) {
    recordActivity();
    setProgress((p) => ({ ...p, [id]: { solved: [], ...p[id], done: true } }));
  }

  if (error) return <div className="page"><p className="alert">{error}</p></div>;
  if (!lessons) return <div className="page"><p className="muted">Cargando…</p></div>;

  const index = lessons.findIndex((l) => l.id === openId);
  if (index >= 0) {
    return (
      <LessonView
        key={openId}
        lesson={lessons[index]}
        number={index + 1}
        total={lessons.length}
        active={active}
        next={lessons[index + 1]}
        solved={progress[openId]?.solved ?? []}
        onSolved={(step) => markStep(openId, step)}
        onDone={() => markDone(openId)}
        onBack={() => setOpenId(null)}
        onOpen={setOpenId}
        reward={unitTitle(lessons, progress, lessons[index])}
      />
    );
  }

  return <LessonJourney lessons={lessons} progress={progress} onOpen={setOpenId} />;
}

// Título que da la unidad de esta lección si ya está completa (o null).
function unitTitle(lessons, progress, lesson) {
  const u = unitsOf(lessons).find((x) => x.name === lesson.group);
  return u?.title && u.lessons.every((l) => progress[l.id]?.done) ? u : null;
}

function LessonJourney({ lessons, progress, onOpen }) {
  const settings = useSettings();
  const theme = BOARD_THEMES[settings.boardTheme] ?? BOARD_THEMES.indigo;
  const { units, titled, isDone, complete, current, crowned, doneCount, titleNow, nextUnit, left } = journeyState(lessons, progress);
  const currentUnit = units.findIndex((u) => u.lessons.includes(current));
  const number = new Map(lessons.map((l, i) => [l.id, i + 1]));
  const Pawn = defaultPieces.wP;
  const Queen = defaultPieces.wQ;

  // Al abrir, centrar la vista en la casilla del peón.
  const currentRef = useRef(null);
  useEffect(() => {
    currentRef.current?.scrollIntoView({ block: "center" });
  }, []);

  return (
    <div className="journey-page" style={{ "--sq-light": theme.light, "--sq-dark": theme.dark }}>
      <div className="journey">
        <header>
          <h1 className="page-title">Aprender</h1>
          <p className="muted journey-intro">El viaje del peón: cada lección es una casilla. Completa cada fila para ganar un título y llega al final para coronar.</p>
        </header>

        <section className={`rank crown${crowned ? " reached" : ""}`}>
          <div className="rank-head">
            <Medal piece="wQ" earned={crowned} />
            <div className="rank-info">
              <p className="rank-kicker">Última fila</p>
              <h2>Coronación</h2>
              <p className="muted small">{crowned ? "¡Tu peón ha llegado al final y se ha convertido en dama!" : "Termina todas las unidades y tu peón se convertirá en dama."}</p>
            </div>
          </div>
          <div className="crown-row" aria-hidden="true">
            {Array.from({ length: 8 }, (_, i) => (
              <span key={i} className={`sq ${i % 2 ? "dark" : "light"}`}>
                {i === 3 && <span className={crowned ? "sq-piece" : "sq-piece ghost"}><Queen /></span>}
              </span>
            ))}
          </div>
        </section>

        {units.map((u, ui) => ({ u, ui })).reverse().map(({ u, ui }) => {
          const doneHere = u.lessons.filter(isDone).length;
          const reached = crowned || ui <= currentUnit;
          return (
            <section key={u.name} className={`rank${reached ? " reached" : ""}`}>
              <div className="rank-head">
                <Medal piece={u.piece} earned={complete(u)} />
                <div className="rank-info">
                  <p className="rank-kicker">Unidad {ui + 1}{u.title && <> · Título: {u.title}</>}</p>
                  <h2>{u.name}</h2>
                  {u.text && <p className="muted small">{u.text}</p>}
                </div>
                <span className={`rank-count${complete(u) ? " complete" : ""}`}>
                  {complete(u) && <Icon name="check" size={16} />} {doneHere}/{u.lessons.length}
                </span>
              </div>
              <ol className="squares">
                {Array.from({ length: Math.ceil(u.lessons.length / 8) * 8 }, (_, i) => {
                  const l = u.lessons[i];
                  // Color de la casilla con 8 columnas (pantalla ancha) y con 4.
                  const shade = { "data-d8": (ui + i) % 2, "data-d4": (ui + Math.floor(i / 4) + (i % 4)) % 2 };
                  if (!l) {
                    const hide4 = i >= Math.ceil(u.lessons.length / 4) * 4;
                    return <li key={i} aria-hidden="true" className={hide4 ? "pad hide4" : "pad"}><span className="sq" {...shade} /></li>;
                  }
                  const done = isDone(l);
                  const isCurrent = l === current;
                  const n = number.get(l.id);
                  return (
                    <li key={l.id}>
                      <button
                        ref={isCurrent ? currentRef : null}
                        {...shade}
                        className={["sq", done && "done", isCurrent && "current"].filter(Boolean).join(" ")}
                        onClick={() => onOpen(l.id)}
                        title={l.summary}
                        aria-label={`Lección ${n}: ${l.title}${done ? " (completada)" : isCurrent ? " (siguiente)" : ""}`}
                        aria-current={isCurrent ? "step" : undefined}
                      >
                        <span className="sq-num">{n}</span>
                        {done && <span className="sq-done"><Icon name="check" size={14} /></span>}
                        {isCurrent && <span className="sq-piece"><Pawn /></span>}
                        <span className="sq-title">{l.title}</span>
                      </button>
                    </li>
                  );
                })}
              </ol>
            </section>
          );
        })}
      </div>

      <aside className="journey-side">
        <section className="card title-card">
          <Medal piece={crowned ? "wQ" : titleNow?.piece ?? "wP"} earned={!!titleNow} size={88} />
          <p className="rank-kicker">Tu título</p>
          <h2>{titleNow?.title ?? "Sin título todavía"}</h2>
          <p className="muted small">
            {nextUnit
              ? <>Siguiente: <strong>{nextUnit.title}</strong>. {left === 1 ? "Te falta 1 lección" : `Te faltan ${left} lecciones`} de {nextUnit.name}.</>
              : "Has conseguido todos los títulos."}
          </p>
          <div className="journey-progress" aria-label={`${doneCount} de ${lessons.length} lecciones completadas`}>
            <div className="bar"><div style={{ width: `${(doneCount / lessons.length) * 100}%` }} /></div>
            <span className="muted small">{doneCount} de {lessons.length} lecciones</span>
          </div>
          {current && (
            <button className="primary large" onClick={() => onOpen(current.id)}>
              <Icon name="play" size={18} /> {doneCount === 0 ? "Empezar" : "Continuar"}
            </button>
          )}
          {current && <p className="muted small next-lesson">Lección {number.get(current.id)}: {current.title}</p>}
        </section>

        <section className="card">
          <h3 className="ladder-head">Títulos</h3>
          <ol className="title-ladder">
            {[...titled].reverse().map((u) => (
              <li key={u.name} className={complete(u) ? "earned" : ""}>
                <Medal piece={u.piece} earned={complete(u)} size={40} />
                <span>
                  <strong>{u.title}</strong>
                  <span className="muted small">{complete(u) ? "Conseguido" : `Completa ${u.name}`}</span>
                </span>
              </li>
            ))}
          </ol>
        </section>
      </aside>
    </div>
  );
}

function LessonView({ lesson, number, total, active, next, solved, onSolved, onDone, onBack, onOpen, reward }) {
  // Título nuevo: solo si la unidad no estaba completa al abrir la lección.
  const [hadReward] = useState(!!reward);
  const newTitle = !hadReward && reward;
  const [stepIndex, setStepIndex] = useState(0);
  const step = lesson.steps[stepIndex]; // undefined en la pantalla final
  const task = step?.task;
  const last = stepIndex === lesson.steps.length - 1;

  const [board, setBoard] = useState(null);
  const [moveIdx, setMoveIdx] = useState(0); // posición en task.moves
  const [status, setStatus] = useState("idle"); // idle, wrong, busy, done
  const [flash, setFlash] = useState(null); // { fen, wrong }
  const [showHint, setShowHint] = useState(false);
  const [error, setError] = useState("");
  const [found, setFound] = useState([]); // ejercicio de casillas: las ya tocadas
  const [wrongSquare, setWrongSquare] = useState(null);
  const [wrongOptions, setWrongOptions] = useState([]); // pregunta: respuestas falladas
  const seq = useRef(0);
  const kind = task?.kind ?? "";

  // Cargar la posición del paso.
  function reset() {
    const id = ++seq.current;
    if (!step) return;
    setMoveIdx(0);
    setStatus("idle");
    setFlash(null);
    setShowHint(false);
    setError("");
    setFound([]);
    setWrongSquare(null);
    setWrongOptions([]);
    LessonBoard(step.fen)
      .then((b) => seq.current === id && setBoard(b))
      .catch((e) => setError(errorText(e)));
  }
  useEffect(reset, [stepIndex]); // eslint-disable-line react-hooks/exhaustive-deps

  const alreadySolved = solved.includes(stepIndex);
  const solvedNow = status === "done";

  function solve() {
    setStatus("done");
    play("correct", 0.15);
    onSolved(stepIndex);
  }

  // Ejercicio de tocar casillas.
  async function handlePick(square) {
    if (status === "done") return;
    if (found.includes(square)) return;
    if (task.squares.includes(square)) {
      const next = [...found, square];
      setFound(next);
      setWrongSquare(null);
      if (next.length === task.squares.length) solve();
      else setStatus("idle");
      return;
    }
    const id = seq.current;
    setStatus("wrong");
    setWrongSquare(square);
    play("wrong", 0.12);
    await sleep(WRONG_FLASH_MS);
    if (seq.current === id) setWrongSquare((w) => (w === square ? null : w));
  }

  // Pregunta con varias respuestas.
  function handleChoice(i) {
    if (status === "done" || wrongOptions.includes(i)) return;
    if (i === (task.answer ?? 0)) {
      solve();
      return;
    }
    setWrongOptions((w) => [...w, i]);
    setStatus("wrong");
    play("wrong", 0.12);
  }

  async function handleMove(uci) {
    if (!task || !board) return;
    const id = seq.current;
    setError("");
    try {
      const after = await LessonPlay(board.fen, uci);
      if (seq.current !== id) return;
      let ok;
      if (task.goal === "mate") ok = after.checkmate;
      else ok = (task.moves[moveIdx] ?? "").split("|").includes(uci);

      if (!ok) {
        setStatus("wrong");
        setFlash({ fen: after.fen, wrong: uci });
        play("wrong", 0.12);
        await sleep(WRONG_FLASH_MS);
        if (seq.current === id) setFlash(null);
        return;
      }

      setBoard(after);
      setShowHint(false);
      let idx = moveIdx + 1;
      if (task.goal !== "mate" && idx < task.moves.length) {
        // Responde el rival.
        setStatus("busy");
        setMoveIdx(idx);
        await sleep(REPLY_DELAY_MS);
        if (seq.current !== id) return;
        const reply = await LessonPlay(after.fen, task.moves[idx].split("|")[0]);
        if (seq.current !== id) return;
        setBoard(reply);
        idx++;
      }
      setMoveIdx(idx);
      if (task.goal === "mate" || idx >= task.moves.length) {
        setStatus("done");
        play("correct", 0.15);
        onSolved(stepIndex);
      } else {
        setStatus("idle");
      }
    } catch (e) {
      setError(errorText(e));
    }
  }

  function goNext() {
    if (!step) return; // ya en la pantalla final
    if (!task) onSolved(stepIndex); // paso solo de lectura: cuenta como hecho
    if (last) {
      onDone();
      setStepIndex(lesson.steps.length); // pantalla final
    } else {
      setStepIndex((i) => i + 1);
    }
  }

  // Atajos: ← → para cambiar de paso.
  const keys = useRef({});
  keys.current = { back: onBack, next: goNext, prev: () => setStepIndex((i) => Math.max(0, i - 1)) };
  useEffect(() => {
    if (!active) return;
    function onKey(e) {
      if (e.ctrlKey || e.altKey || e.target.closest?.("input, select, textarea, dialog")) return;
      if (e.key === "Escape" && !document.querySelector("dialog[open], .promo-overlay")) keys.current.back();
      else if (e.key === "ArrowRight") keys.current.next();
      else if (e.key === "ArrowLeft") keys.current.prev();
      else return;
      e.preventDefault();
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [active]);

  // Pantalla final de la lección.
  if (!step) {
    return (
      <div className="page">
        <div className="card empty-state">
          {newTitle ? (
            <div className="new-title">
              <Medal piece={newTitle.piece} earned size={96} />
              <p className="rank-kicker">¡Nuevo título!</p>
              <h2>{newTitle.title}</h2>
              <p className="muted">Has completado la unidad {newTitle.name}: tu peón avanza una fila.</p>
            </div>
          ) : (
            <>
              <p className="empty-icon" aria-hidden="true"><Icon name="trophy" size={56} /></p>
              <h2>¡Lección completada!</h2>
              <p className="muted">Has terminado «{lesson.title}».</p>
            </>
          )}
          {lesson.keyPoints?.length > 0 && (
            <div className="key-points">
              <h3>Lo que has aprendido</h3>
              <ul>
                {lesson.keyPoints.map((k, i) => (
                  <li key={i}><Icon name="check" size={18} /> <span><CoachText text={k} /></span></li>
                ))}
              </ul>
            </div>
          )}
          <div className="actions centered">
            <button onClick={() => setStepIndex(0)}><Icon name="refresh" size={18} /> Repasar</button>
            <button onClick={onBack}><Icon name="back" size={18} /> Volver al viaje</button>
            {next && <button className="primary large" autoFocus onClick={() => onOpen(next.id)}>Siguiente: {next.title} →</button>}
          </div>
        </div>
      </div>
    );
  }

  const playerTurn = step.fen.split(" ")[1]; // el alumno juega con el bando que mueve
  const interactive = !!task && !kind && !!board && !flash && status !== "busy" && status !== "done" && board.turn === playerTurn;
  const orientation = (task ? playerTurn : "w") === "b" ? "black" : "white";
  const arrows = (step.arrows ?? []).map(([a, b]) => ({ startSquare: a, endSquare: b, color: "rgba(96, 165, 250, 0.85)" }));
  const hintMove = task && !kind && task.goal !== "mate" ? (task.moves[moveIdx] ?? "").split("|")[0] : "";
  if (showHint && hintMove && interactive) {
    arrows.push({ startSquare: hintMove.slice(0, 2), endSquare: hintMove.slice(2, 4), color: "rgba(80, 200, 120, 0.85)" });
  }

  const squareMarks = {};
  if (kind === "squares") {
    for (const sq of found) squareMarks[sq] = { backgroundColor: "rgba(34, 197, 94, 0.55)", boxShadow: "inset 0 0 0 4px #15803d" };
    if (wrongSquare) squareMarks[wrongSquare] = { backgroundColor: "rgba(235, 87, 87, 0.6)" };
  }

  // El enunciado siempre se ve; los avisos (fallo, progreso, acierto) van
  // aparte, debajo, para no tener que recordar qué se pedía.
  let feedback = null; // { tone: "wrong" | "progress" | "success", text }
  if (status === "done") feedback = { tone: "success", text: task.success };
  else if (status === "wrong") feedback = { tone: "wrong", text: kind === "choice" ? "No es esa respuesta. Prueba otra." : kind === "squares" ? "Esa casilla no es. Inténtalo de nuevo." : "No es esa jugada. Inténtalo de nuevo." };
  else if (status === "busy") feedback = { tone: "progress", text: "¡Bien! El rival responde…" };
  else if (kind === "squares" && found.length > 0) feedback = { tone: "progress", text: `¡Bien! Llevas ${found.length} de ${task.squares.length}.` };
  else if (!kind && moveIdx > 0) feedback = { tone: "progress", text: "¡Bien! Sigue: ¿cuál es la siguiente?" };

  return (
    <div className="game-layout">
      <div className="board-row">
        <GameBoard
          boardId="lesson-board"
          fen={flash?.fen ?? board?.fen ?? step.fen}
          orientation={orientation}
          legalMoves={interactive ? board.legalMoves : []}
          lastMove={flash ? "" : board?.lastMove ?? ""}
          wrongMove={flash?.wrong ?? ""}
          inCheck={!flash && (board?.inCheck ?? false)}
          turn={board?.turn ?? "w"}
          interactive={interactive}
          onMove={handleMove}
          arrows={status === "done" ? [] : arrows}
          highlights={step.highlights ?? []}
          onSquarePick={kind === "squares" ? handlePick : null}
          squareMarks={squareMarks}
        />
      </div>

      <aside className="side-panel">
        <button className="back-button" onClick={onBack} title="Volver al viaje del peón (Esc)">
          <Icon name="back" size={20} /> Volver al viaje
        </button>
        <section className="card lesson-panel">
          <p className="muted small lesson-meta">Lección {number} de {total} · {lesson.group}</p>
          <p className="lesson-title">{lesson.title}</p>
          <div className="step-dots" aria-label={`Paso ${stepIndex + 1} de ${lesson.steps.length}`}>
            {lesson.steps.map((s, i) => (
              <button
                key={i}
                className={["dot", i === stepIndex && "current", solved.includes(i) && "solved"].filter(Boolean).join(" ")}
                onClick={() => setStepIndex(i)}
                aria-label={`Paso ${i + 1}: ${s.title}`}
                aria-current={i === stepIndex ? "step" : undefined}
              />
            ))}
          </div>
          <h2>{step.title}</h2>
          {step.text.map((t, i) => (
            <p key={i}><CoachText text={t} /></p>
          ))}
        </section>

        {task && (
          <section className={`card task ${status}`}>
            <p className="task-label small">{alreadySolved && !solvedNow ? "Ejercicio ✓ (ya resuelto)" : "Ejercicio"}</p>
            <p className="task-prompt"><CoachText text={task.prompt} /></p>
            <p className={`task-feedback ${feedback?.tone ?? ""}`} role="status" aria-live="polite">
              {feedback && (
                <>
                  <Icon name={feedback.tone === "wrong" ? "close" : "check"} size={18} />
                  <span><CoachText text={feedback.text} /></span>
                </>
              )}
            </p>
            {kind === "choice" && (
              <div className="choices" role="group" aria-label="Respuestas">
                {task.options.map((o, i) => {
                  const state = solvedNow && i === (task.answer ?? 0) ? "right" : wrongOptions.includes(i) ? "wrong" : "";
                  return (
                    <button key={i} className={`choice ${state}`} onClick={() => handleChoice(i)} disabled={solvedNow || wrongOptions.includes(i)}>
                      <span className="choice-letter">{"ABCD"[i]}</span>
                      <span><CoachText text={o} /></span>
                      {state === "right" && <Icon name="check" size={18} />}
                      {state === "wrong" && <Icon name="close" size={18} />}
                    </button>
                  );
                })}
              </div>
            )}
            {showHint && !solvedNow && <p className="hint-text"><Icon name="bulb" size={16} /> <span>{task.hint}</span></p>}
            {error && <p className="error">{error}</p>}
            <div className="actions">
              {!solvedNow && (
                <button onClick={() => setShowHint(true)} disabled={showHint || status === "busy"}><Icon name="bulb" size={18} /> Pista</button>
              )}
              {(moveIdx > 0 || found.length > 0 || wrongOptions.length > 0 || solvedNow) && <button onClick={reset}><Icon name="refresh" size={18} /> Otra vez</button>}
            </div>
          </section>
        )}

        <div className="step-nav">
          <button onClick={() => setStepIndex((i) => i - 1)} disabled={stepIndex === 0} title="Paso anterior (←)"><Icon name="prev" size={18} /> Anterior</button>
          <span className="muted small">{stepIndex + 1} / {lesson.steps.length}</span>
          <button
            className={!task || solvedNow || alreadySolved ? "primary" : ""}
            onClick={goNext}
            title="Paso siguiente (→)"
          >
            {last ? <>Terminar <Icon name="check" size={18} /></> : <>{task && !solvedNow && !alreadySolved ? "Saltar" : "Siguiente"} <Icon name="next" size={18} /></>}
          </button>
        </div>
      </aside>
    </div>
  );
}

export default Learn;

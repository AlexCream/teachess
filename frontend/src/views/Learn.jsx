// Learn.jsx — lecciones de teoría con ejercicios sobre el tablero.
import { useEffect, useRef, useState } from "react";
import GameBoard from "../assets/components/GameBoard";
import MiniBoard from "../assets/components/MiniBoard";
import CoachText from "../assets/components/CoachText";
import { GetLessons, LessonBoard, LessonPlay } from "../../wailsjs/go/main/App";
import { errorText } from "../utils/chess";
import { play } from "../utils/sound";

const REPLY_DELAY_MS = 500;
const WRONG_FLASH_MS = 900;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// Progreso: { [lessonId]: { done: bool, solved: [índices de pasos] } }
const PROGRESS_KEY = "teachess.lessons";
function loadProgress() {
  try {
    return JSON.parse(localStorage.getItem(PROGRESS_KEY) || "{}");
  } catch {
    return {};
  }
}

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
    setProgress((p) => {
      const cur = p[id] ?? { done: false, solved: [] };
      if (cur.solved.includes(step)) return p;
      return { ...p, [id]: { ...cur, solved: [...cur.solved, step] } };
    });
  }
  function markDone(id) {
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
        active={active}
        next={lessons[index + 1]}
        solved={progress[openId]?.solved ?? []}
        onSolved={(step) => markStep(openId, step)}
        onDone={() => markDone(openId)}
        onBack={() => setOpenId(null)}
        onOpen={setOpenId}
      />
    );
  }

  const groups = [];
  for (const l of lessons) {
    let g = groups.find((x) => x.name === l.group);
    if (!g) groups.push((g = { name: l.group, lessons: [] }));
    g.lessons.push(l);
  }
  const doneCount = lessons.filter((l) => progress[l.id]?.done).length;

  return (
    <div className="page learn">
      <div className="page-head">
        <h1 className="page-title">Aprender</h1>
        <div className="learn-progress" aria-label={`${doneCount} de ${lessons.length} lecciones completadas`}>
          <span className="muted small">{doneCount} de {lessons.length} completadas</span>
          <div className="bar"><div style={{ width: `${(doneCount / lessons.length) * 100}%` }} /></div>
        </div>
      </div>
      {groups.map((g) => (
        <section key={g.name} className="lesson-group">
          <h2>{g.name}</h2>
          <ul className="lesson-grid">
            {g.lessons.map((l) => {
              const done = progress[l.id]?.done;
              const tasks = l.steps.filter((s) => s.task).length;
              return (
                <li key={l.id}>
                  <button className={done ? "lesson-card done" : "lesson-card"} onClick={() => setOpenId(l.id)}>
                    <MiniBoard fen={(l.steps.find((s) => s.task) ?? l.steps[0]).fen} />
                    <span className="card-body">
                      <strong>{l.title}</strong>
                      <span className="muted small">{l.summary}</span>
                      <span className="muted small">
                        {l.steps.length} pasos · {tasks} {tasks === 1 ? "ejercicio" : "ejercicios"}
                        {done && <span className="badge win lesson-done">✓ Completada</span>}
                      </span>
                    </span>
                  </button>
                </li>
              );
            })}
          </ul>
        </section>
      ))}
    </div>
  );
}

function LessonView({ lesson, active, next, solved, onSolved, onDone, onBack, onOpen }) {
  const [stepIndex, setStepIndex] = useState(0);
  const step = lesson.steps[stepIndex];
  const task = step.task;
  const last = stepIndex === lesson.steps.length - 1;

  const [board, setBoard] = useState(null);
  const [moveIdx, setMoveIdx] = useState(0); // posición en task.moves
  const [status, setStatus] = useState("idle"); // idle, wrong, busy, done
  const [flash, setFlash] = useState(null); // { fen, wrong }
  const [showHint, setShowHint] = useState(false);
  const [error, setError] = useState("");
  const seq = useRef(0);

  // Cargar la posición del paso.
  function reset() {
    const id = ++seq.current;
    setMoveIdx(0);
    setStatus("idle");
    setFlash(null);
    setShowHint(false);
    setError("");
    LessonBoard(step.fen)
      .then((b) => seq.current === id && setBoard(b))
      .catch((e) => setError(errorText(e)));
  }
  useEffect(reset, [stepIndex]); // eslint-disable-line react-hooks/exhaustive-deps

  const alreadySolved = solved.includes(stepIndex);
  const solvedNow = status === "done";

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
    if (last) {
      onDone();
      setStepIndex(lesson.steps.length); // pantalla final
    } else {
      setStepIndex((i) => i + 1);
    }
  }

  // Atajos: ← → para cambiar de paso.
  const keys = useRef({});
  keys.current = { next: goNext, prev: () => setStepIndex((i) => Math.max(0, i - 1)) };
  useEffect(() => {
    if (!active) return;
    function onKey(e) {
      if (e.ctrlKey || e.altKey || e.target.closest?.("input, select, textarea, dialog")) return;
      if (e.key === "ArrowRight") keys.current.next();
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
          <p className="empty-icon" aria-hidden="true">🏆</p>
          <h2>¡Lección completada!</h2>
          <p className="muted">Has terminado «{lesson.title}».</p>
          <div className="actions centered">
            <button onClick={() => setStepIndex(0)}>↻ Repasar</button>
            <button onClick={onBack}>Todas las lecciones</button>
            {next && <button className="primary large" autoFocus onClick={() => onOpen(next.id)}>Siguiente: {next.title} →</button>}
          </div>
        </div>
      </div>
    );
  }

  const playerTurn = step.fen.split(" ")[1]; // el alumno juega con el bando que mueve
  const interactive = !!task && !!board && !flash && status !== "busy" && status !== "done" && board.turn === playerTurn;
  const orientation = (task ? playerTurn : "w") === "b" ? "black" : "white";
  const arrows = (step.arrows ?? []).map(([a, b]) => ({ startSquare: a, endSquare: b, color: "rgba(90, 160, 255, 0.8)" }));
  const hintMove = task && task.goal !== "mate" ? (task.moves[moveIdx] ?? "").split("|")[0] : "";
  if (showHint && hintMove && interactive) {
    arrows.push({ startSquare: hintMove.slice(0, 2), endSquare: hintMove.slice(2, 4), color: "rgba(80, 200, 120, 0.85)" });
  }

  let taskStatus = task?.prompt;
  if (status === "wrong") taskStatus = "No es esa. Inténtalo otra vez.";
  if (status === "busy") taskStatus = "¡Bien! El rival responde…";
  if (status === "idle" && moveIdx > 0) taskStatus = "¡Bien! Sigue: ¿cuál es la siguiente?";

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
        />
      </div>

      <aside className="side-panel">
        <section className="card lesson-panel">
          <button className="link back" onClick={onBack}>← Todas las lecciones</button>
          <p className="muted small lesson-meta">{lesson.group} · {lesson.title}</p>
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
            {solvedNow ? (
              <p className="task-status success" role="status">✓ {task.success}</p>
            ) : (
              <p className="task-status" role="status">{taskStatus}</p>
            )}
            {showHint && !solvedNow && <p className="hint-text">💡 {task.hint}</p>}
            {error && <p className="error">{error}</p>}
            <div className="actions">
              {!solvedNow && (
                <button onClick={() => setShowHint(true)} disabled={showHint || status === "busy"}>💡 Pista</button>
              )}
              {(moveIdx > 0 || solvedNow) && <button onClick={reset}>↻ Otra vez</button>}
            </div>
          </section>
        )}

        <div className="step-nav">
          <button onClick={() => setStepIndex((i) => i - 1)} disabled={stepIndex === 0} title="Paso anterior (←)">◀ Anterior</button>
          <span className="muted small">{stepIndex + 1} / {lesson.steps.length}</span>
          <button
            className={!task || solvedNow || alreadySolved ? "primary" : ""}
            onClick={goNext}
            title="Paso siguiente (→)"
          >
            {last ? "Terminar ✓" : task && !solvedNow && !alreadySolved ? "Saltar ▶" : "Siguiente ▶"}
          </button>
        </div>
      </aside>
    </div>
  );
}

export default Learn;

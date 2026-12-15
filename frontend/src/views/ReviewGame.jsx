// ReviewGame.jsx — recorrer una partida guardada y ver el análisis de Stockfish.
import { useCallback, useEffect, useRef, useState } from "react";
import GameBoard from "../assets/components/GameBoard";
import EvalGraph from "../assets/components/EvalGraph";
import CoachText from "../assets/components/CoachText";
import Icon from "../assets/components/Icon";
import { AnalyzeGame, CancelAnalysis, GetGame } from "../../wailsjs/go/main/App";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import { CLASS_ORDER, MOVE_CLASSES, errorText, figurine, formatDate, outcomeFor, scrollIntoList } from "../utils/chess";

function moveNumber(ply) {
  return Math.floor(ply / 2) + 1 + (ply % 2 === 0 ? ". " : "... ");
}

function ReviewGame({ gameId, onOpenList }) {
  const [game, setGame] = useState(null);
  const [analysis, setAnalysis] = useState(null);
  const [current, setCurrent] = useState(-1); // -1 = posición inicial
  const [progress, setProgress] = useState(null); // { done, total }
  const [error, setError] = useState("");
  const listRef = useRef(null);

  const runAnalysis = useCallback(async (id) => {
    setError("");
    setProgress({ done: 0, total: 1 });
    try {
      setAnalysis(await AnalyzeGame(id));
    } catch (e) {
      if (!String(errorText(e)).includes("cancelado")) setError(errorText(e));
    } finally {
      setProgress(null);
    }
  }, []);

  // Cargar la partida y analizarla si aún no lo está.
  useEffect(() => {
    if (!gameId) return;
    let alive = true;
    setGame(null);
    setAnalysis(null);
    setCurrent(-1);
    const off = EventsOn("analysis:progress", (p) => {
      if (alive && p.gameId === gameId) setProgress({ done: p.done, total: p.total });
    });
    GetGame(gameId)
      .then((g) => {
        if (!alive) return;
        setGame(g);
        setCurrent(g.moves.length - 1);
        if (g.analysis) setAnalysis(g.analysis);
        else runAnalysis(gameId);
      })
      .catch((e) => alive && setError(errorText(e)));
    return () => {
      alive = false;
      off();
      CancelAnalysis();
    };
  }, [gameId, runAnalysis]);

  // Navegación con el teclado.
  useEffect(() => {
    if (!game) return;
    const last = game.moves.length - 1;
    function onKey(e) {
      if (e.key === "ArrowLeft") setCurrent((c) => Math.max(-1, c - 1));
      else if (e.key === "ArrowRight") setCurrent((c) => Math.min(last, c + 1));
      else if (e.key === "Home") setCurrent(-1);
      else if (e.key === "End") setCurrent(last);
      else return;
      e.preventDefault();
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [game]);

  // Mantener visible la jugada actual en la lista.
  useEffect(() => {
    scrollIntoList(listRef.current, listRef.current?.querySelector(".current"));
  }, [current]);

  if (!gameId) {
    return (
      <div className="page">
        <h1 className="page-title">Revisar</h1>
        <div className="card empty-state">
          <p className="empty-icon" aria-hidden="true"><Icon name="search" size={56} /></p>
          <h2>Elige una partida para revisarla</h2>
          <p className="muted">Stockfish analiza cada jugada y el maestro te explica tus errores y aciertos.</p>
          <button className="primary large" onClick={onOpenList}>Ver mis partidas</button>
        </div>
      </div>
    );
  }
  if (error && !game) return <div className="page"><p className="alert">{error}</p></div>;
  if (!game) return <div className="page"><p className="muted">Cargando…</p></div>;

  const moves = game.moves;
  const last = moves.length - 1;
  const mv = current >= 0 ? moves[current] : null;
  const am = mv && analysis ? analysis.moves[current] : null;
  const fen = mv ? mv.fen : game.startFen;
  const orientation = game.playerColor === "b" ? "black" : "white";
  const outcome = outcomeFor(game.result, game.playerColor, game.kind);
  const mine = !game.kind || game.kind === "bot";
  const evalNow = analysis ? analysis.evals[current + 1] : null;

  const moveColor = am ? MOVE_CLASSES[am.class].color + "88" : null;
  // Flecha verde: la mejor jugada que había en esa posición (si no se jugó).
  const arrows = [];
  if (am && am.bestUci && am.bestUci !== am.uci && am.bestUci !== "(none)") {
    arrows.push({ startSquare: am.bestUci.slice(0, 2), endSquare: am.bestUci.slice(2, 4), color: "rgba(80, 200, 120, 0.85)" });
  }

  const pairs = [];
  for (let i = 0; i < moves.length; i += 2) pairs.push(i);

  function MoveCell({ ply }) {
    const m = moves[ply];
    if (!m) return <span />;
    const cls = analysis?.moves[ply]?.class;
    const info = cls ? MOVE_CLASSES[cls] : null;
    const showSymbol = info && ["inaccuracy", "mistake", "blunder", "best"].includes(cls);
    return (
      <button className={ply === current ? "move current" : "move"} onClick={() => setCurrent(ply)}>
        {figurine(m.san)}
        {showSymbol && (
          <span className="cls" style={{ color: info.color }}>
            {info.symbol}
          </span>
        )}
      </button>
    );
  }

  return (
    <div className="game-layout">
      <div className="review-board">
        <GameBoard
          boardId="review-board"
          fen={fen}
          orientation={orientation}
          lastMove={mv ? mv.uci : ""}
          lastMoveColor={moveColor}
          inCheck={!!mv?.san?.match(/[+#]$/)}
          turn={fen.split(" ")[1]}
          interactive={false}
          arrows={arrows}
        />
        <div className="nav" role="toolbar" aria-label="Recorrer la partida">
          <button onClick={() => setCurrent(-1)} disabled={current < 0} title="Inicio (Inicio)" aria-label="Ir al inicio"><Icon name="first" /></button>
          <button onClick={() => setCurrent((c) => Math.max(-1, c - 1))} disabled={current < 0} title="Anterior (←)" aria-label="Jugada anterior"><Icon name="prev" /></button>
          <span className="nav-pos muted small">{current + 1} / {moves.length}</span>
          <button onClick={() => setCurrent((c) => Math.min(last, c + 1))} disabled={current >= last} title="Siguiente (→)" aria-label="Jugada siguiente"><Icon name="next" /></button>
          <button onClick={() => setCurrent(last)} disabled={current >= last} title="Final (Fin)" aria-label="Ir al final"><Icon name="last" /></button>
        </div>
      </div>

      <aside className="side-panel">
        <section className="card info">
          <p className="level">
            {formatDate(game.createdAt)} · {game.level ? `Stockfish nivel ${game.level}` : game.name}
            {mine && <> · Jugaste con {game.playerColor === "b" ? "negras" : "blancas"}</>}
          </p>
          {game.opening && (
            <p className="opening" title={game.opening.nameEn}><Icon name="book" size={16} /> {game.opening.eco} · {game.opening.name}</p>
          )}
          <p className="status">
            <span className={`badge ${outcome.kind}`}>{outcome.text}</span> {game.reason} ({game.result})
          </p>

          {progress && (
            <div className="progress">
              <p>Stockfish está analizando… {Math.round((progress.done / Math.max(1, progress.total)) * 100)}%</p>
              <div className="bar"><div style={{ width: `${(progress.done / Math.max(1, progress.total)) * 100}%` }} /></div>
            </div>
          )}
          {error && (
            <p className="error">
              {error} <button className="link" onClick={() => runAnalysis(gameId)}>Reintentar</button>
            </p>
          )}

          {analysis && (
            <>
              <EvalGraph evals={analysis.evals} moves={analysis.moves} current={current} onSelect={setCurrent} />
              <Summary analysis={analysis} playerColor={mine ? game.playerColor : ""} />
            </>
          )}
        </section>

        <section className="card comment">
          {!mv && <p className="muted">Posición inicial. Usa ← → para recorrer la partida.</p>}
          {mv && (
            <>
              <p className="comment-title">
                {moveNumber(current)}
                <strong>{figurine(mv.san)}</strong>
                {am && (
                  <span className="cls-label" style={{ color: MOVE_CLASSES[am.class].color }}>
                    {" "}— {MOVE_CLASSES[am.class].label}
                  </span>
                )}
                {evalNow && <span className="eval-chip">{evalNow.text}</span>}
              </p>
              {am?.explanation?.map((t, i) => (
                <p key={i} className="explanation">
                  <CoachText text={t} />
                </p>
              ))}
              {am && am.class !== "best" && am.bestSan && !mentions(am, am.bestSan) && (
                <p>
                  La mejor era <strong>{figurine(am.bestSan)}</strong> ({am.evalBefore.text}).
                  {am.winLoss >= 5 && ` Con esta jugada perdiste ${Math.round(am.winLoss)}% de probabilidad de ganar.`}
                </p>
              )}
              {am && am.bestLine?.length > 1 && am.class !== "best" && (
                <p className="muted small">Línea: {am.bestLine.map(figurine).join(" ")}</p>
              )}
            </>
          )}
        </section>

        <section className="card">
          <ol className="moves review" ref={listRef}>
            {pairs.map((i) => (
              <li key={i}>
                <span className="num">{i / 2 + 1}.</span>
                <MoveCell ply={i} />
                <MoveCell ply={i + 1} />
              </li>
            ))}
          </ol>
        </section>
      </aside>
    </div>
  );
}

function Summary({ analysis, playerColor }) {
  const sides = [
    { key: "white", name: "Blancas", data: analysis.white, me: playerColor === "w" },
    { key: "black", name: "Negras", data: analysis.black, me: playerColor === "b" },
  ];
  return (
    <table className="summary">
      <thead>
        <tr>
          <th></th>
          {sides.map((s) => (
            <th key={s.key}>{s.name}{s.me ? " (tú)" : ""}</th>
          ))}
        </tr>
      </thead>
      <tbody>
        <tr>
          <td>Precisión</td>
          {sides.map((s) => (
            <td key={s.key}><strong>{s.data.accuracy.toFixed(1)}%</strong></td>
          ))}
        </tr>
        {CLASS_ORDER.map((c) => (
          <tr key={c}>
            <td style={{ color: MOVE_CLASSES[c].color }}>
              {MOVE_CLASSES[c].symbol} {MOVE_CLASSES[c].label}
            </td>
            {sides.map((s) => (
              <td key={s.key}>{s.data.counts?.[c] ?? 0}</td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

export default ReviewGame;

// ¿La explicación ya nombra esta jugada? (para no repetir "la mejor era …")
function mentions(mv, san) {
  return (mv.explanation ?? []).some((t) => t.includes("{{" + san + "}}"));
}

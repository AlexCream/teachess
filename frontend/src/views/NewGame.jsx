// NewGame.jsx — partida contra Stockfish. Es dueño del estado; el tablero solo dibuja.
import { useEffect, useRef, useState } from "react";
import GameBoard from "../assets/components/GameBoard";
import { BotMove, EngineStatus, GetLevels, NewGame as StartGame, PlayerMove, Resign, Undo } from "../../wailsjs/go/main/App";
import { START_FEN, errorText, figurine } from "../utils/chess";
const MIN_BOT_DELAY_MS = 400; // que el bot no responda "instantáneamente"

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

function NewGame({ onReview }) {
  const [levels, setLevels] = useState([]);
  const [level, setLevel] = useState(3);
  const [color, setColor] = useState("w");
  const [state, setState] = useState(null);
  const [thinking, setThinking] = useState(false);
  const [error, setError] = useState("");
  const [engineError, setEngineError] = useState("");
  const movesEndRef = useRef(null);

  useEffect(() => {
    GetLevels().then(setLevels).catch((e) => setError(errorText(e)));
    EngineStatus().then(setEngineError).catch((e) => setEngineError(errorText(e)));
  }, []);

  useEffect(() => {
    const list = movesEndRef.current?.parentElement;
    if (list) list.scrollTop = list.scrollHeight;
  }, [state?.history?.length]);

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
    try {
      const st = await StartGame(color, Number(level));
      setState(st);
      setEngineError("");
      if (st.turn !== st.playerColor) await botTurn();
    } catch (e) {
      setEngineError(errorText(e));
    }
  }

  async function handleMove(uci) {
    setError("");
    try {
      const st = await PlayerMove(uci);
      setState(st);
      if (!st.over && st.turn !== st.playerColor) await botTurn();
    } catch (e) {
      setError(errorText(e));
    }
  }

  async function handleUndo() {
    setError("");
    try {
      setState(await Undo());
    } catch (e) {
      setError(errorText(e));
    }
  }

  async function handleResign() {
    if (!confirm("¿Seguro que quieres rendirte?")) return;
    try {
      setState(await Resign());
    } catch (e) {
      setError(errorText(e));
    }
  }

  const playing = state && !state.over;
  const myTurn = playing && state.turn === state.playerColor && !thinking;
  const orientation = (state?.playerColor ?? color) === "b" ? "black" : "white";
  const levelInfo = levels.find((l) => l.number === (state?.level ?? Number(level)));

  let status = "Configura la partida y pulsa «Empezar».";
  if (state) {
    if (state.over) {
      const who = state.winner === "player" ? "¡Has ganado!" : state.winner === "bot" ? "Has perdido." : "Tablas.";
      status = `${who} ${state.reason} (${state.result})`;
    } else if (thinking) {
      status = "Stockfish está pensando…";
    } else if (myTurn) {
      status = state.inCheck ? "¡Jaque! Te toca mover." : "Te toca mover.";
    }
  }

  // Historial en pares: 1. e4 e5
  const pairs = [];
  const hist = state?.history ?? [];
  for (let i = 0; i < hist.length; i += 2) pairs.push([i / 2 + 1, hist[i], hist[i + 1]]);

  return (
    <div className="game-layout">
      <GameBoard
        fen={state?.fen ?? START_FEN}
        orientation={orientation}
        legalMoves={myTurn ? state.legalMoves : []}
        lastMove={state?.lastMove ?? ""}
        inCheck={state?.inCheck ?? false}
        turn={state?.turn ?? "w"}
        interactive={!!myTurn}
        onMove={handleMove}
      />

      <aside className="side-panel">
        {engineError && <div className="alert">⚠ {engineError}</div>}

        {!playing && (
          <section className="setup">
            <h2>Nueva partida</h2>
            <label>
              Juegas con
              <select value={color} onChange={(e) => setColor(e.target.value)}>
                <option value="w">Blancas</option>
                <option value="b">Negras</option>
                <option value="random">Al azar</option>
              </select>
            </label>
            <label>
              Nivel
              <select value={level} onChange={(e) => setLevel(e.target.value)}>
                {levels.map((l) => (
                  <option key={l.number} value={l.number}>
                    {l.number}. {l.name} ({l.approxElo})
                  </option>
                ))}
              </select>
            </label>
            <button className="primary" onClick={start}>
              {state ? "Jugar otra" : "Empezar"}
            </button>
          </section>
        )}

        {state && (
          <section className="info">
            <p className="level">
              Nivel {state.level}{levelInfo ? ` · ${levelInfo.name} (${levelInfo.approxElo})` : ""} · Juegas con{" "}
              {state.playerColor === "w" ? "blancas" : "negras"}
            </p>
            <p className={state.over ? "status over" : "status"}>{status}</p>
            {error && <p className="error">{error}</p>}

            <ol className="moves">
              {pairs.map(([n, w, b]) => (
                <li key={n}>
                  <span className="num">{n}.</span>
                  <span>{figurine(w)}</span>
                  <span>{figurine(b)}</span>
                </li>
              ))}
              <li ref={movesEndRef} className="moves-end" />
            </ol>

            {state.over && state.savedId > 0 && (
              <div className="actions">
                <button className="primary" onClick={() => onReview(state.savedId)}>🔍 Revisar con Stockfish</button>
              </div>
            )}

            {playing && (
              <div className="actions">
                <button onClick={handleUndo} disabled={thinking}>↶ Deshacer</button>
                <button onClick={handleResign} disabled={thinking}>⚑ Rendirse</button>
              </div>
            )}
          </section>
        )}
      </aside>
    </div>
  );
}

export default NewGame;

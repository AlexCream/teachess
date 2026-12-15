// GameBoard.jsx — dibuja el tablero y detecta jugadas (arrastrar o clic).
// No conoce las reglas: usa la lista de jugadas legales que manda el backend.
import { useEffect, useMemo, useRef, useState } from "react";
import { Chessboard } from "react-chessboard";
import { BOARD_THEMES, useSettings } from "../../utils/settings";
import { moveSound, play } from "../../utils/sound";

const PROMO_PIECES = [
  { code: "q", name: "Dama" },
  { code: "r", name: "Torre" },
  { code: "b", name: "Alfil" },
  { code: "n", name: "Caballo" },
];
const PIECE_SYMBOLS = {
  w: { q: "♕", r: "♖", b: "♗", n: "♘" },
  b: { q: "♛", r: "♜", b: "♝", n: "♞" },
};

// Casilla del rey del bando indicado, leyendo el FEN.
function findKing(fen, color) {
  const target = color === "w" ? "K" : "k";
  const rows = fen.split(" ")[0].split("/");
  for (let r = 0; r < 8; r++) {
    let file = 0;
    for (const ch of rows[r]) {
      if (/\d/.test(ch)) {
        file += Number(ch);
      } else {
        if (ch === target) return "abcdefgh"[file] + (8 - r);
        file++;
      }
    }
  }
  return null;
}

function GameBoard({ boardId = "play-board", fen, orientation = "white", legalMoves = [], lastMove = "", inCheck = false, turn = "w", interactive = true, onMove, hintSquare = null, arrows = [], wrongMove = "", lastMoveColor = null, highlights = [], onSquarePick = null, squareMarks = {} }) {
  const settings = useSettings();
  const theme = BOARD_THEMES[settings.boardTheme] ?? BOARD_THEMES.verde;
  const [selected, setSelected] = useState(null);

  // Sonido al cambiar la posición, solo si es una jugada hacia delante.
  const prevFen = useRef(fen);
  useEffect(() => {
    const name = moveSound(prevFen.current, fen, wrongMove || lastMove, inCheck);
    prevFen.current = fen;
    if (name) play(name);
  }, [fen]); // eslint-disable-line react-hooks/exhaustive-deps
  const [pendingPromo, setPendingPromo] = useState(null); // { from, to }

  // Agrupar jugadas legales por casilla de origen: { e2: ["e3","e4"], ... }
  const movesFrom = useMemo(() => {
    const map = {};
    for (const m of legalMoves) {
      const from = m.slice(0, 2);
      const to = m.slice(2, 4);
      (map[from] ||= new Set()).add(to);
    }
    return map;
  }, [legalMoves]);

  function isPromotion(from, to) {
    return legalMoves.includes(from + to + "q");
  }

  function tryMove(from, to) {
    if (!interactive || !movesFrom[from]?.has(to)) return false;
    setSelected(null);
    if (isPromotion(from, to)) {
      setPendingPromo({ from, to });
      return false; // la pieza vuelve a su sitio hasta elegir la promoción
    }
    onMove(from + to);
    return true;
  }

  function choosePromotion(code) {
    const { from, to } = pendingPromo;
    setPendingPromo(null);
    onMove(from + to + code);
  }

  function handleSquareClick({ square }) {
    if (onSquarePick) {
      onSquarePick(square); // ejercicios de tocar casillas
      return;
    }
    if (!interactive) return;
    if (selected && movesFrom[selected]?.has(square)) {
      tryMove(selected, square);
      return;
    }
    setSelected(movesFrom[square] ? square : null);
  }

  // Estilos de casillas: última jugada, selección, destinos y jaque.
  const squareStyles = {};
  for (const sq of highlights) {
    squareStyles[sq] = { boxShadow: "inset 0 0 0 4px rgba(90, 160, 255, 0.9)", backgroundColor: "rgba(90, 160, 255, 0.25)" };
  }
  if (lastMove) {
    squareStyles[lastMove.slice(0, 2)] = { backgroundColor: lastMoveColor ?? "rgba(255, 213, 0, 0.35)" };
    squareStyles[lastMove.slice(2, 4)] = { backgroundColor: lastMoveColor ?? "rgba(255, 213, 0, 0.45)" };
  }
  if (wrongMove) {
    squareStyles[wrongMove.slice(0, 2)] = { backgroundColor: "rgba(235, 87, 87, 0.45)" };
    squareStyles[wrongMove.slice(2, 4)] = { backgroundColor: "rgba(235, 87, 87, 0.6)" };
  }
  if (inCheck) {
    const k = findKing(fen, turn);
    if (k) squareStyles[k] = { background: "radial-gradient(circle, rgba(255,0,0,0.85) 0%, rgba(255,0,0,0.35) 60%, transparent 75%)" };
  }
  if (hintSquare) {
    squareStyles[hintSquare] = { ...squareStyles[hintSquare], boxShadow: "inset 0 0 0 4px rgba(80, 200, 120, 0.95)" };
  }
  if (selected) {
    squareStyles[selected] = { ...squareStyles[selected], backgroundColor: "rgba(80, 160, 255, 0.5)" };
    for (const to of movesFrom[selected] || []) {
      squareStyles[to] = {
        ...squareStyles[to],
        backgroundImage: "radial-gradient(circle, rgba(0,0,0,0.3) 22%, transparent 24%)",
      };
    }
  }

  for (const [sq, style] of Object.entries(squareMarks)) {
    squareStyles[sq] = { ...squareStyles[sq], ...style };
  }

  const options = {
    position: fen,
    boardOrientation: orientation,
    allowDragging: interactive && !pendingPromo,
    canDragPiece: ({ square }) => interactive && !!movesFrom[square],
    onPieceDrag: ({ square }) => setSelected(square),
    onPieceDrop: ({ sourceSquare, targetSquare }) => {
      if (!targetSquare) return false;
      const ok = tryMove(sourceSquare, targetSquare);
      if (!ok) setSelected(null);
      return ok;
    },
    onSquareClick: handleSquareClick,
    squareStyles,
    arrows,
    showNotation: settings.coords,
    showAnimations: settings.animations,
    animationDurationInMs: 200,
    lightSquareStyle: { backgroundColor: theme.light },
    darkSquareStyle: { backgroundColor: theme.dark },
    lightSquareNotationStyle: { color: theme.dark, fontWeight: 700 },
    darkSquareNotationStyle: { color: theme.light, fontWeight: 700 },
    boardStyle: settings.view3d
      ? { borderRadius: 10, overflow: "visible" }
      : { borderRadius: 14, overflow: "hidden", boxShadow: "0 0 0 4px #c7d2fe, 0 10px 28px rgba(79,70,229,0.18)" },
  };

  return (
    <div className={settings.view3d ? "board-wrap board-3d" : "board-wrap"}>
      <Chessboard options={{ id: boardId, ...options }} />
      {pendingPromo && (
        <div className="promo-overlay" onClick={() => setPendingPromo(null)}>
          <div className="promo-box" role="dialog" aria-label="Elegir pieza de coronación" onClick={(e) => e.stopPropagation()}>
            <p>Coronar como:</p>
            <div className="promo-choices">
              {PROMO_PIECES.map((p) => (
                <button key={p.code} title={p.name} aria-label={p.name} autoFocus={p.code === "q"} onClick={() => choosePromotion(p.code)}>
                  {PIECE_SYMBOLS[turn][p.code]}
                </button>
              ))}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default GameBoard;

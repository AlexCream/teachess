// GameBoard.jsx — dibuja el tablero y detecta jugadas (arrastrar o clic).
// No conoce las reglas: usa la lista de jugadas legales que manda el backend.
import { useMemo, useState } from "react";
import { Chessboard } from "react-chessboard";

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

function GameBoard({ boardId = "play-board", fen, orientation = "white", legalMoves = [], lastMove = "", inCheck = false, turn = "w", interactive = true, onMove, hintSquare = null, arrows = [], wrongMove = "" }) {
  const [selected, setSelected] = useState(null);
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
    if (!interactive) return;
    if (selected && movesFrom[selected]?.has(square)) {
      tryMove(selected, square);
      return;
    }
    setSelected(movesFrom[square] ? square : null);
  }

  // Estilos de casillas: última jugada, selección, destinos y jaque.
  const squareStyles = {};
  if (lastMove) {
    squareStyles[lastMove.slice(0, 2)] = { backgroundColor: "rgba(255, 213, 0, 0.35)" };
    squareStyles[lastMove.slice(2, 4)] = { backgroundColor: "rgba(255, 213, 0, 0.45)" };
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
    showNotation: true,
    animationDurationInMs: 200,
  };

  return (
    <div className="board-wrap">
      <Chessboard options={{ id: boardId, ...options }} />
      {pendingPromo && (
        <div className="promo-overlay" onClick={() => setPendingPromo(null)}>
          <div className="promo-box" onClick={(e) => e.stopPropagation()}>
            <p>Coronar como:</p>
            <div className="promo-choices">
              {PROMO_PIECES.map((p) => (
                <button key={p.code} title={p.name} onClick={() => choosePromotion(p.code)}>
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

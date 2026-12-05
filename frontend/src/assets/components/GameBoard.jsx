// GameBoard.jsx — el hijo, solo dibuja y detecta el drop
import { useState } from "react";
import { Chessboard } from "react-chessboard";

function GameBoard({ fen, turnColor, onAttemptMove }) {
  const [errorSquare, setErrorSquare] = useState(null);

  async function handlePieceDrop(sourceSquare, targetSquare, piece) {
    const pieceColor = piece[0];
    if (pieceColor !== turnColor) return false;

    const result = await onAttemptMove(sourceSquare, targetSquare);

    if (!result.valid) {
      setErrorSquare(sourceSquare);
      setTimeout(() => setErrorSquare(null), 500);
      return false;
    }

    return true;
  }

  return (
    <Chessboard
      position={fen}
      onPieceDrop={handlePieceDrop}
      customSquareStyles={
        errorSquare ? { [errorSquare]: { backgroundColor: "rgba(255,0,0,0.4)" } } : {}
      }
    />
  );
}

export default GameBoard;
// Medal.jsx — una pieza dentro de un círculo: dorada si se ha conseguido.
import { defaultPieces } from "react-chessboard";

function Medal({ piece, earned, size = 56 }) {
  const Piece = defaultPieces[piece] ?? defaultPieces.wP;
  return (
    <span className={`medal${earned ? " earned" : ""}`} style={{ "--size": `${size}px` }} aria-hidden="true">
      <Piece />
    </span>
  );
}

export default Medal;

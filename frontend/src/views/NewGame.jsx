import GameBoard from "../assets/components/GameBoard";

currentFen = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
turn = "w"
// NewGame.jsx — el padre, dueño del estado
import { useState } from "react";
import GameBoard from "./GameBoard";
import { MakeMove } from "../../wailsjs/go/main/App";

function NewGame() {
  const [fen, setFen] = useState("start"); // o el FEN inicial que uses
  const [turnColor, setTurnColor] = useState("w");
  const [gameId, setGameId] = useState(null); // el id de la partida en curso

  async function handleMove(from, to) {
    try {
      const response = await MakeMove(gameId, from, to);
      setFen(response.fen);
      setTurnColor(response.turn); // asumiendo que Go regresa de quién es el turno
      return { valid: true };
    } catch (err) {
      return { valid: false };
    }
  }

  return (
    <div className="app">
      <GameBoard fen={fen} turnColor={turnColor} onAttemptMove={handleMove} />
    </div>
  );
}

export default NewGame;
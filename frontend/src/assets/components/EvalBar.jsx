// EvalBar.jsx — barra vertical de evaluación (blancas abajo si juegas con blancas).
const CLAMP = 800;

function EvalBar({ evaluation, orientation = "white", loading }) {
  const cp = evaluation?.cp ?? 0;
  // % de la barra que ocupa el blanco, con curva suave para que ±1 peón se note.
  const white = 50 + 50 * Math.tanh(Math.max(-CLAMP, Math.min(CLAMP, cp)) / 400);
  const flipped = orientation === "black";
  const text = evaluation?.text ?? "";
  const whiteAhead = cp >= 0;

  return (
    <div className={`eval-bar${flipped ? " flipped" : ""}${loading ? " loading" : ""}`} title="Evaluación de Stockfish">
      <div className="eval-white" style={{ height: `${white}%` }} />
      <span className={`eval-text ${whiteAhead ? "on-white" : "on-black"}`}>{text.replace(/^\+/, "")}</span>
    </div>
  );
}

export default EvalBar;

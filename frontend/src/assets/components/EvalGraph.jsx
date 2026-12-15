// EvalGraph.jsx — gráfica de evaluación (blancas arriba, negras abajo).
// Clic en la gráfica para ir a esa jugada.
import { MOVE_CLASSES } from "../../utils/chess";

const W = 300;
const H = 90;
const CLAMP = 800; // centipeones mostrados como "ventaja máxima"

function y(cp) {
  const c = Math.max(-CLAMP, Math.min(CLAMP, cp));
  return H / 2 - (c / CLAMP) * (H / 2 - 2);
}

function EvalGraph({ evals, moves, current, onSelect }) {
  if (!evals?.length) return null;
  const n = evals.length - 1; // nº de jugadas
  const x = (i) => (n === 0 ? 0 : (i / n) * W);

  const line = evals.map((e, i) => `${x(i).toFixed(1)},${y(e.cp).toFixed(1)}`).join(" ");
  const area = `0,${H} ${line} ${W},${H}`;
  const curX = x(current + 1);

  function handleClick(ev) {
    const rect = ev.currentTarget.getBoundingClientRect();
    const i = Math.round(((ev.clientX - rect.left) / rect.width) * n);
    onSelect(Math.max(0, Math.min(n, i)) - 1);
  }

  return (
    <svg className="eval-graph" viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none" onClick={handleClick}>
      <rect x="0" y="0" width={W} height={H} fill="#2b2b2b" />
      <polygon points={area} fill="#e8e8e8" />
      <line x1="0" x2={W} y1={H / 2} y2={H / 2} stroke="#888" strokeWidth="0.5" />
      {moves?.map((m, i) =>
        ["mistake", "blunder", "inaccuracy"].includes(m.class) ? (
          <circle key={i} cx={x(i + 1)} cy={y(evals[i + 1].cp)} r="2.6" fill={MOVE_CLASSES[m.class].color} />
        ) : null
      )}
      <line x1={curX} x2={curX} y1="0" y2={H} stroke="#4f46e5" strokeWidth="1.5" />
    </svg>
  );
}

export default EvalGraph;

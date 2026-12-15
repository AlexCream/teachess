// MiniBoard.jsx — tablero pequeño de solo lectura para las miniaturas.
// Mucho más ligero que el tablero completo: basta con un grid y figuras.
import { memo } from "react";
import { BOARD_THEMES, useSettings } from "../../utils/settings";

const GLYPH = { k: "♚", q: "♛", r: "♜", b: "♝", n: "♞", p: "♟" };

function parse(fen) {
  const cells = [];
  for (const row of fen.split(" ")[0].split("/")) {
    for (const ch of row) {
      if (/\d/.test(ch)) for (let i = 0; i < Number(ch); i++) cells.push(null);
      else cells.push(ch);
    }
  }
  return cells;
}

function MiniBoard({ fen, orientation = "white" }) {
  const { boardTheme } = useSettings();
  const theme = BOARD_THEMES[boardTheme] ?? BOARD_THEMES.verde;
  let cells = parse(fen).map((p, i) => ({ p, i }));
  if (orientation === "black") cells = cells.reverse();
  return (
    <div className="mini-board" aria-hidden="true">
      {cells.map(({ p, i }) => {
        const dark = (Math.floor(i / 8) + (i % 8)) % 2 === 1;
        return (
          <span key={i} style={{ background: dark ? theme.dark : theme.light }}>
            {p && <span className={p === p.toUpperCase() ? "mp white" : "mp black"}>{GLYPH[p.toLowerCase()]}</span>}
          </span>
        );
      })}
    </div>
  );
}

export default memo(MiniBoard);

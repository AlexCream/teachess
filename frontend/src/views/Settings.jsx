// Settings.jsx — preferencias: sonido y tablero.
import { BOARD_THEMES, setSetting, useSettings } from "../utils/settings";
import { play } from "../utils/sound";

function Settings() {
  const s = useSettings();

  return (
    <div className="page">
      <h1 className="page-title">Ajustes</h1>

      <section className="card settings-group">
        <h2>Sonido</h2>
        <label className="setting-row">
          <span>
            Sonidos
            <span className="setting-help">Al mover, capturar, dar jaque y terminar la partida.</span>
          </span>
          <input type="checkbox" className="switch" checked={s.sound} onChange={(e) => setSetting("sound", e.target.checked)} />
        </label>
        <label className="setting-row">
          <span>Volumen</span>
          <span className="volume">
            <input
              type="range" min="0" max="1" step="0.05" value={s.volume} disabled={!s.sound}
              aria-valuetext={`${Math.round(s.volume * 100)}%`}
              onChange={(e) => setSetting("volume", Number(e.target.value))}
              onPointerUp={() => play("move")}
              onKeyUp={() => play("move")}
            />
            <span className="muted small">{Math.round(s.volume * 100)}%</span>
          </span>
        </label>
        <div className="setting-row">
          <span>Probar</span>
          <span className="sound-test">
            {[["move", "Mover"], ["capture", "Capturar"], ["check", "Jaque"], ["win", "Victoria"]].map(([k, label]) => (
              <button key={k} disabled={!s.sound} onClick={() => play(k)}>{label}</button>
            ))}
          </span>
        </div>
      </section>

      <section className="card settings-group">
        <h2>Tablero</h2>
        <div className="setting-row">
          <span>Colores</span>
          <div className="theme-picker" role="radiogroup" aria-label="Colores del tablero">
            {Object.entries(BOARD_THEMES).map(([key, t]) => (
              <button
                key={key}
                role="radio"
                aria-checked={s.boardTheme === key}
                className={s.boardTheme === key ? "theme-swatch selected" : "theme-swatch"}
                onClick={() => setSetting("boardTheme", key)}
              >
                <span className="swatch" style={{ background: `linear-gradient(135deg, ${t.light} 50%, ${t.dark} 50%)` }} />
                {t.name}
              </button>
            ))}
          </div>
        </div>
        <label className="setting-row">
          <span>Coordenadas (a–h, 1–8)</span>
          <input type="checkbox" className="switch" checked={s.coords} onChange={(e) => setSetting("coords", e.target.checked)} />
        </label>
        <label className="setting-row">
          <span>
            Animar las piezas
            <span className="setting-help">Desactívalo si prefieres menos movimiento en pantalla.</span>
          </span>
          <input type="checkbox" className="switch" checked={s.animations} onChange={(e) => setSetting("animations", e.target.checked)} />
        </label>
      </section>

      <section className="card settings-group">
        <h2>Atajos de teclado</h2>
        <dl className="shortcuts">
          <dt><kbd>Ctrl</kbd> + <kbd>1</kbd>…<kbd>6</kbd></dt><dd>Cambiar de sección</dd>
          <dt><kbd>H</kbd></dt><dd>Pista (en partida y puzzles)</dd>
          <dt><kbd>Ctrl</kbd> + <kbd>Z</kbd></dt><dd>Deshacer jugada</dd>
          <dt><kbd>N</kbd> o <kbd>Intro</kbd></dt><dd>Siguiente puzzle</dd>
          <dt><kbd>R</kbd></dt><dd>Repetir el puzzle terminado</dd>
          <dt><kbd>←</kbd> <kbd>→</kbd> <kbd>Inicio</kbd> <kbd>Fin</kbd></dt><dd>Recorrer una partida al revisarla (y los pasos de una lección)</dd>
        </dl>
      </section>
    </div>
  );
}

export default Settings;

// SavedGames.jsx — lista de partidas guardadas.
import { useEffect, useState } from "react";
import { DeleteGame, ExportGamePGN, GetGamePGN, ImportPGNFile, ListGames } from "../../wailsjs/go/main/App";
import { ClipboardSetText } from "../../wailsjs/runtime/runtime";
import { errorText, formatDate, outcomeFor } from "../utils/chess";
import { useConfirm } from "../assets/components/ConfirmDialog";
import Icon from "../assets/components/Icon";
import MiniBoard from "../assets/components/MiniBoard";

const KIND_LABEL = { human: "Dos jugadores", import: "Importada" };

function SavedGames({ onReview, onPlay }) {
  const [confirmDialog, ask] = useConfirm();
  const [games, setGames] = useState(null);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  function flash(text) {
    setNotice(text);
    setTimeout(() => setNotice((n) => (n === text ? "" : n)), 4000);
  }

  async function importFile() {
    try {
      const r = await ImportPGNFile();
      if (r.canceled) return;
      const failed = r.errors?.length ? ` (${r.errors.length} no se pudieron leer)` : "";
      flash(`${r.imported} ${r.imported === 1 ? "partida importada" : "partidas importadas"}${failed}.`);
      load();
    } catch (e) {
      setError(errorText(e));
    }
  }

  async function exportGame(g) {
    try {
      const path = await ExportGamePGN(g.id);
      if (path) flash(`Guardada en ${path}`);
    } catch (e) {
      setError(errorText(e));
    }
  }

  async function copyGame(g) {
    try {
      const pgn = await GetGamePGN(g.id);
      const ok = await ClipboardSetText(pgn).catch(() => false);
      if (!ok) await navigator.clipboard?.writeText(pgn);
      flash("PGN copiado al portapapeles.");
    } catch (e) {
      setError(errorText(e));
    }
  }

  async function load() {
    try {
      setGames(await ListGames());
    } catch (e) {
      setError(errorText(e));
    }
  }

  useEffect(() => {
    load();
  }, []);

  async function remove(g) {
    const ok = await ask({
      title: "¿Borrar esta partida?",
      message: `La partida del ${formatDate(g.createdAt)} y su análisis se borrarán. No se puede deshacer.`,
      confirmLabel: "Borrar",
      danger: true,
    });
    if (!ok) return;
    try {
      await DeleteGame(g.id);
      load();
    } catch (e) {
      setError(errorText(e));
    }
  }

  const errorBox = error && (
    <p className="alert">
      <Icon name="warning" size={18} /> {error}
      <button className="link" onClick={() => setError("")}>Cerrar</button>
    </p>
  );
  if (error && !games) return <div className="page">{errorBox}</div>;
  if (!games) return <div className="page"><p className="muted">Cargando…</p></div>;
  if (games.length === 0) {
    return (
      <div className="page">
        <h1 className="page-title">Mis partidas</h1>
        <div className="card empty-state">
          <p className="empty-icon" aria-hidden="true">♟</p>
          <h2>Todavía no hay partidas</h2>
          <p className="muted">Cuando termines una partida se guardará aquí para que puedas revisarla con Stockfish. También puedes traer partidas en PGN.</p>
          <div className="actions centered">
            <button className="primary large" onClick={onPlay}>Jugar una partida</button>
            <button className="large" onClick={importFile}><Icon name="upload" size={18} /> Importar PGN</button>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="page saved-games">
      <div className="page-head">
        <h1 className="page-title">Mis partidas <span className="muted count">{games.length}</span></h1>
        <button onClick={importFile}><Icon name="upload" size={18} /> Importar PGN</button>
      </div>
      {errorBox}
      {notice && <p className="validity ok" role="status"><Icon name="check" size={18} /> <span>{notice}</span></p>}
      <table className="card">
        <thead>
          <tr>
            <th><span className="sr-only">Posición final</span></th>
            <th>Fecha</th>
            <th>Rival</th>
            <th>Color</th>
            <th>Resultado</th>
            <th>Jugadas</th>
            <th><span className="sr-only">Acciones</span></th>
          </tr>
        </thead>
        <tbody>
          {games.map((g) => {
            const o = outcomeFor(g.result, g.playerColor, g.kind);
            const vsBot = !g.kind || g.kind === "bot";
            return (
              <tr key={g.id}>
                <td className="thumb-cell">
                  {g.finalFen && (
                    <button
                      className="game-thumb"
                      onClick={() => onReview(g.id)}
                      title="Posición final · clic para revisar la partida"
                      aria-label={`Revisar la partida del ${formatDate(g.createdAt)}`}
                    >
                      <MiniBoard fen={g.finalFen} orientation={vsBot && g.playerColor === "b" ? "black" : "white"} />
                      <span className="thumb-large" aria-hidden="true">
                        <MiniBoard fen={g.finalFen} orientation={vsBot && g.playerColor === "b" ? "black" : "white"} />
                        <span className="small">Posición final</span>
                      </span>
                    </button>
                  )}
                </td>
                <td>{formatDate(g.createdAt)}</td>
                <td>
                  {vsBot ? `Stockfish nivel ${g.level}` : g.name}
                  {!vsBot && <span className="muted small kind-tag"> · {KIND_LABEL[g.kind] ?? g.kind}</span>}
                </td>
                <td>{vsBot ? (g.playerColor === "b" ? "Negras" : "Blancas") : "—"}</td>
                <td>
                  <span className={`badge ${o.kind}`}>{o.text}</span>
                  {g.reason && <span className="muted small"> · {g.reason}</span>}
                </td>
                <td>{Math.ceil(g.plyCount / 2)}</td>
                <td className="row-actions">
                  <button className="primary" onClick={() => onReview(g.id)}>
                    {g.analyzed ? "Revisar" : "Analizar"}
                  </button>
                  <button className="icon-button" onClick={() => exportGame(g)} title="Exportar como archivo .pgn" aria-label="Exportar PGN"><Icon name="download" size={18} /></button>
                  <button className="icon-button" onClick={() => copyGame(g)} title="Copiar PGN" aria-label="Copiar PGN"><Icon name="copy" size={18} /></button>
                  <button className="icon-button" onClick={() => remove(g)} title="Borrar partida" aria-label="Borrar partida"><Icon name="trash" size={18} /></button>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
      {confirmDialog}
    </div>
  );
}

export default SavedGames;

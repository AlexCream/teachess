// SavedGames.jsx — lista de partidas guardadas.
import { useEffect, useState } from "react";
import { DeleteGame, ListGames } from "../../wailsjs/go/main/App";
import { errorText, formatDate, outcomeFor } from "../utils/chess";
import { useConfirm } from "../assets/components/ConfirmDialog";

function SavedGames({ onReview, onPlay }) {
  const [confirmDialog, ask] = useConfirm();
  const [games, setGames] = useState(null);
  const [error, setError] = useState("");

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

  if (error) return <div className="page"><p className="alert">{error}</p></div>;
  if (!games) return <div className="page"><p className="muted">Cargando…</p></div>;
  if (games.length === 0) {
    return (
      <div className="page">
        <h1 className="page-title">Mis partidas</h1>
        <div className="card empty-state">
          <p className="empty-icon" aria-hidden="true">♟</p>
          <h2>Todavía no hay partidas</h2>
          <p className="muted">Cuando termines una partida se guardará aquí para que puedas revisarla con Stockfish.</p>
          <button className="primary large" onClick={onPlay}>Jugar una partida</button>
        </div>
      </div>
    );
  }

  return (
    <div className="page saved-games">
      <h1 className="page-title">Mis partidas <span className="muted count">{games.length}</span></h1>
      <table className="card">
        <thead>
          <tr>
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
            const o = outcomeFor(g.result, g.playerColor);
            return (
              <tr key={g.id}>
                <td>{formatDate(g.createdAt)}</td>
                <td>{g.level ? `Stockfish nivel ${g.level}` : g.name}</td>
                <td>{g.playerColor === "b" ? "Negras" : "Blancas"}</td>
                <td>
                  <span className={`badge ${o.kind}`}>{o.text}</span>
                  {g.reason && <span className="muted small"> · {g.reason}</span>}
                </td>
                <td>{Math.ceil(g.plyCount / 2)}</td>
                <td className="row-actions">
                  <button className="primary" onClick={() => onReview(g.id)}>
                    {g.analyzed ? "Revisar" : "Analizar"}
                  </button>
                  <button className="icon-button" onClick={() => remove(g)} title="Borrar partida" aria-label="Borrar partida">🗑</button>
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

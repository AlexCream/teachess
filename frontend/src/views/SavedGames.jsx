// SavedGames.jsx — lista de partidas guardadas.
import { useEffect, useState } from "react";
import { DeleteGame, ListGames } from "../../wailsjs/go/main/App";
import { errorText, formatDate, outcomeFor } from "../utils/chess";

function SavedGames({ onReview }) {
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
    if (!confirm(`¿Borrar la partida del ${formatDate(g.createdAt)}? No se puede deshacer.`)) return;
    try {
      await DeleteGame(g.id);
      load();
    } catch (e) {
      setError(errorText(e));
    }
  }

  if (error) return <p className="error">{error}</p>;
  if (!games) return <p className="muted">Cargando…</p>;
  if (games.length === 0) {
    return <p className="muted">Todavía no hay partidas. Termina una partida y aparecerá aquí.</p>;
  }

  return (
    <div className="saved-games">
      <table>
        <thead>
          <tr>
            <th>Fecha</th>
            <th>Rival</th>
            <th>Color</th>
            <th>Resultado</th>
            <th>Jugadas</th>
            <th></th>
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
                  <button onClick={() => remove(g)} title="Borrar">🗑</button>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

export default SavedGames;

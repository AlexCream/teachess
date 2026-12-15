// Boards.jsx — editor de posiciones: colocar piezas, elegir turno y enroques,
// guardar tableros y empezar una partida desde ellos. Aquí también se
// importan partidas en PGN.
import { useEffect, useMemo, useRef, useState } from "react";
import { Chessboard, defaultPieces } from "react-chessboard";
import MiniBoard from "../assets/components/MiniBoard";
import Icon from "../assets/components/Icon";
import { useConfirm } from "../assets/components/ConfirmDialog";
import { CheckPosition, DeleteBoard, ImportPGN, ImportPGNFile, ListBoards, SaveBoard } from "../../wailsjs/go/main/App";
import { ClipboardSetText } from "../../wailsjs/runtime/runtime";
import { START_FEN, errorText, formatDate } from "../utils/chess";
import { BOARD_THEMES, useSettings } from "../utils/settings";

const PALETTE = ["wK", "wQ", "wR", "wB", "wN", "wP", "bK", "bQ", "bR", "bB", "bN", "bP"];
const PIECE_NAMES = { K: "rey", Q: "dama", R: "torre", B: "alfil", N: "caballo", P: "peón" };
const FILES = "abcdefgh";
const CASTLING = [
  { key: "K", label: "Blancas 0-0", king: ["e1", "wK"], rook: ["h1", "wR"] },
  { key: "Q", label: "Blancas 0-0-0", king: ["e1", "wK"], rook: ["a1", "wR"] },
  { key: "k", label: "Negras 0-0", king: ["e8", "bK"], rook: ["h8", "bR"] },
  { key: "q", label: "Negras 0-0-0", king: ["e8", "bK"], rook: ["a8", "bR"] },
];

// FEN → { e4: "wP", ... }
function parseFen(fen) {
  const pieces = {};
  const rows = (fen.trim().split(/\s+/)[0] || "").split("/");
  if (rows.length !== 8) return null;
  for (let i = 0; i < 8; i++) {
    let file = 0;
    for (const ch of rows[i]) {
      if (/[1-8]/.test(ch)) file += Number(ch);
      else if (/[kqrbnp]/i.test(ch)) {
        if (file > 7) return null;
        const color = ch === ch.toUpperCase() ? "w" : "b";
        pieces[FILES[file] + (8 - i)] = color + ch.toUpperCase();
        file++;
      } else return null;
    }
    if (file !== 8) return null;
  }
  return pieces;
}

function placement(pieces) {
  const rows = [];
  for (let rank = 8; rank >= 1; rank--) {
    let row = "";
    let empty = 0;
    for (const f of FILES) {
      const p = pieces[f + rank];
      if (!p) {
        empty++;
        continue;
      }
      if (empty) row += empty;
      empty = 0;
      row += p[0] === "w" ? p[1] : p[1].toLowerCase();
    }
    rows.push(row + (empty || ""));
  }
  return rows.join("/");
}

function castlingPossible(pieces, c) {
  return pieces[c.king[0]] === c.king[1] && pieces[c.rook[0]] === c.rook[1];
}

function buildFen(pieces, turn, castling) {
  const rights = CASTLING.filter((c) => castling.includes(c.key) && castlingPossible(pieces, c)).map((c) => c.key).join("");
  return `${placement(pieces)} ${turn} ${rights || "-"} - 0 1`;
}

function Boards({ active, onPlay, onOpenGames }) {
  const [confirmDialog, ask] = useConfirm();
  const settings = useSettings();
  const theme = BOARD_THEMES[settings.boardTheme] ?? BOARD_THEMES.verde;
  const [tab, setTab] = useState("edit");

  const [pieces, setPieces] = useState(() => parseFen(START_FEN));
  const [turn, setTurn] = useState("w");
  const [castling, setCastling] = useState("KQkq");
  const [tool, setTool] = useState("wP"); // pieza a colocar o "erase"
  const [flipped, setFlipped] = useState(false);
  const [check, setCheck] = useState({ fen: "", error: "" });
  const [fenText, setFenText] = useState(START_FEN);
  const [fenError, setFenError] = useState("");
  const [copied, setCopied] = useState(false);

  const [loaded, setLoaded] = useState(null); // tablero guardado abierto { id, name }
  const [name, setName] = useState("");
  const [boards, setBoards] = useState(null);
  const [message, setMessage] = useState(null); // { kind: "ok"|"error", text }
  // Vista previa en el tablero grande: el elegido (clic) o el que está bajo el ratón.
  const [selectedId, setSelectedId] = useState(null);
  const [hoverId, setHoverId] = useState(null);
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState("recent");

  const fen = useMemo(() => buildFen(pieces, turn, castling), [pieces, turn, castling]);

  // Validar la posición en cada cambio.
  const seq = useRef(0);
  useEffect(() => {
    const id = ++seq.current;
    setFenText(fen);
    setFenError("");
    CheckPosition(fen)
      .then((c) => id === seq.current && setCheck(c))
      .catch((e) => id === seq.current && setCheck({ fen: "", error: errorText(e) }));
  }, [fen]);

  function refreshBoards() {
    ListBoards().then(setBoards).catch((e) => setMessage({ kind: "error", text: errorText(e) }));
  }
  useEffect(() => {
    if (active && boards === null) refreshBoards();
  }, [active]); // eslint-disable-line react-hooks/exhaustive-deps

  function edit(fn) {
    setPieces((p) => {
      const next = { ...p };
      fn(next);
      return next;
    });
    setMessage(null);
  }

  function place(square) {
    if (tool === "erase") {
      edit((p) => delete p[square]);
      return;
    }
    edit((p) => {
      if (p[square] === tool) {
        delete p[square]; // clic sobre la misma pieza: quitarla
        return;
      }
      if (tool[1] === "K") {
        // Solo un rey por bando: moverlo en vez de duplicarlo.
        for (const sq of Object.keys(p)) if (p[sq] === tool) delete p[sq];
      }
      p[square] = tool;
    });
  }

  function loadFen(text, meta = null) {
    const parsed = parseFen(text);
    if (!parsed) {
      setFenError("No es un FEN válido: revisa que tenga 8 filas separadas por «/».");
      return false;
    }
    const parts = text.trim().split(/\s+/);
    setPieces(parsed);
    setTurn(parts[1] === "b" ? "b" : "w");
    setCastling(parts[2] && parts[2] !== "-" ? parts[2] : "");
    setLoaded(meta);
    setName(meta?.name ?? "");
    setMessage(null);
    return true;
  }

  async function copy(text) {
    try {
      const ok = await ClipboardSetText(text);
      if (!ok) throw new Error();
    } catch {
      await navigator.clipboard?.writeText(text);
    }
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  async function save(asNew) {
    try {
      const b = await SaveBoard(asNew ? 0 : loaded?.id ?? 0, name, fen);
      setLoaded({ id: b.id, name: b.name });
      setName(b.name);
      setMessage({ kind: "ok", text: asNew || !loaded ? `Guardado como «${b.name}».` : `«${b.name}» actualizado.` });
      refreshBoards();
    } catch (e) {
      setMessage({ kind: "error", text: errorText(e) });
    }
  }

  async function remove(b) {
    const ok = await ask({
      title: "¿Borrar el tablero?",
      message: `«${b.name}» se borrará. No se puede deshacer.`,
      confirmLabel: "Borrar",
      danger: true,
    });
    if (!ok) return;
    try {
      await DeleteBoard(b.id);
      if (loaded?.id === b.id) setLoaded(null);
      if (selectedId === b.id) setSelectedId(null);
      refreshBoards();
    } catch (e) {
      setMessage({ kind: "error", text: errorText(e) });
    }
  }

  const valid = !!check.fen && check.fen.split(" ")[0] === fen.split(" ")[0];

  const inGallery = tab === "saved";
  const previewBoard = inGallery ? boards?.find((b) => b.id === (hoverId ?? selectedId)) ?? null : null;
  const shownPieces = useMemo(() => (previewBoard ? parseFen(previewBoard.fen) ?? {} : pieces), [previewBoard, pieces]);
  const position = useMemo(() => Object.fromEntries(Object.entries(shownPieces).map(([sq, p]) => [sq, { pieceType: p }])), [shownPieces]);
  const selectedBoard = boards?.find((b) => b.id === selectedId) ?? null;

  function openInEditor(b) {
    loadFen(b.fen, { id: b.id, name: b.name });
    setSelectedId(null);
    setHoverId(null);
    setTab("edit");
  }

  const visibleBoards = useMemo(() => {
    const q = query.trim().toLowerCase();
    const list = (boards ?? []).filter((b) => !q || b.name.toLowerCase().includes(q));
    if (sort === "name") list.sort((a, b) => a.name.localeCompare(b.name, "es"));
    else if (sort === "old") list.sort((a, b) => a.id - b.id);
    return list;
  }, [boards, query, sort]);

  const options = {
    id: "editor-board",
    position,
    boardOrientation: flipped ? "black" : "white",
    allowDragOffBoard: true,
    allowDragging: !inGallery,
    // Sin animación: la vista previa al pasar el ratón tiene que ser
    // instantánea, y cortar una animación a medias deja piezas descolocadas.
    showAnimations: false,
    onSquareClick: ({ square }) => !inGallery && place(square),
    onSquareRightClick: ({ square }) => !inGallery && edit((p) => delete p[square]),
    onPieceDrop: ({ sourceSquare, targetSquare }) => {
      if (inGallery) return false;
      if (!targetSquare) {
        edit((p) => delete p[sourceSquare]); // fuera del tablero: quitar
        return true;
      }
      if (targetSquare === sourceSquare) return false;
      edit((p) => {
        p[targetSquare] = p[sourceSquare];
        delete p[sourceSquare];
      });
      return true;
    },
    showNotation: settings.coords,
    lightSquareStyle: { backgroundColor: theme.light },
    darkSquareStyle: { backgroundColor: theme.dark },
    lightSquareNotationStyle: { color: theme.dark, fontWeight: 700 },
    darkSquareNotationStyle: { color: theme.light, fontWeight: 700 },
    boardStyle: { borderRadius: 14, overflow: "hidden", boxShadow: "0 0 0 4px #c7d2fe, 0 10px 28px rgba(79,70,229,0.18)" },
  };

  return (
    <div className={inGallery ? "game-layout boards gallery-mode" : "game-layout boards"}>
      <div className="board-column">
        <div className={previewBoard ? "board-wrap previewing" : "board-wrap"} onContextMenu={(e) => e.preventDefault()}>
          <Chessboard options={options} />
        </div>
        {inGallery && (
          <div className="preview-bar card" aria-live="polite">
            {previewBoard ? (
              <>
                <span className="preview-info">
                  <span className="muted small">{hoverId && hoverId !== selectedId ? "Vista previa" : "Seleccionado"}</span>
                  <strong>{previewBoard.name}</strong>
                  <span className="muted small">
                    <span className={`turn-dot ${previewBoard.fen.split(" ")[1] === "b" ? "black" : "white"}`} aria-hidden="true" />{" "}
                    {previewBoard.fen.split(" ")[1] === "b" ? "Mueven negras" : "Mueven blancas"}
                  </span>
                </span>
                {selectedBoard && (
                  <span className="preview-actions">
                    <button onClick={() => openInEditor(selectedBoard)}><Icon name="edit" size={18} /> Abrir en el editor</button>
                    <button className="primary" onClick={() => onPlay({ fen: selectedBoard.fen, name: selectedBoard.name })}><Icon name="play" size={18} /> Jugar</button>
                  </span>
                )}
              </>
            ) : (
              <span className="muted">Pasa el ratón por un tablero para verlo aquí en grande; haz clic para elegirlo.</span>
            )}
          </div>
        )}
      </div>

      <aside className="side-panel">
        <div className="segmented-tabs" role="tablist" aria-label="Tableros">
          {[["edit", "Editar"], ["saved", "Mis tableros"], ["import", "Importar"]].map(([k, label]) => (
            <button key={k} role="tab" aria-selected={tab === k} className={tab === k ? "selected" : ""} onClick={() => setTab(k)}>
              {label}
            </button>
          ))}
        </div>

        {tab === "edit" && (
          <>
            <section className="card">
              <h2>Piezas</h2>
              <div className="palette" role="radiogroup" aria-label="Pieza a colocar">
                {PALETTE.map((p) => {
                  const Piece = defaultPieces[p];
                  const label = `${PIECE_NAMES[p[1]]} ${p[0] === "w" ? "blanco" : "negro"}`.replace("dama blanco", "dama blanca").replace("dama negro", "dama negra").replace("torre blanco", "torre blanca").replace("torre negro", "torre negra");
                  return (
                    <button key={p} role="radio" aria-checked={tool === p} aria-label={label} title={label} className={tool === p ? "selected" : ""} onClick={() => setTool(p)}>
                      <Piece />
                    </button>
                  );
                })}
                <button role="radio" aria-checked={tool === "erase"} className={tool === "erase" ? "selected erase" : "erase"} onClick={() => setTool("erase")} title="Borrar piezas">
                  <Icon name="trash" size={20} /> Borrar
                </button>
              </div>
              <p className="muted small editor-help">
                Clic en una casilla para poner la pieza elegida. Arrastra para mover. Para quitar: clic derecho o arrástrala fuera del tablero.
              </p>
              <div className="actions">
                <button onClick={() => loadFen(START_FEN)}>Inicial</button>
                <button onClick={() => { setPieces({}); setCastling(""); setLoaded(null); }}>Vaciar</button>
                <button onClick={() => setFlipped((f) => !f)} title="Girar el tablero"><Icon name="flip" size={18} /> Girar</button>
              </div>
            </section>

            <section className="card">
              <h2>Posición</h2>
              <div className="segmented two compact-seg" role="radiogroup" aria-label="Turno">
                {[["w", "Mueven blancas"], ["b", "Mueven negras"]].map(([v, label]) => (
                  <button key={v} role="radio" aria-checked={turn === v} className={turn === v ? "selected" : ""} onClick={() => setTurn(v)}>
                    <span className={`turn-dot ${v === "w" ? "white" : "black"}`} aria-hidden="true" /> {label}
                  </button>
                ))}
              </div>
              <fieldset className="castling">
                <legend className="muted small">Enroques permitidos</legend>
                {CASTLING.map((c) => {
                  const possible = castlingPossible(pieces, c);
                  return (
                    <label key={c.key} className={possible ? "" : "disabled"} title={possible ? "" : "El rey o la torre no están en su casilla inicial"}>
                      <input
                        type="checkbox"
                        disabled={!possible}
                        checked={possible && castling.includes(c.key)}
                        onChange={(e) => setCastling((s) => (e.target.checked ? s + c.key : s.replace(c.key, "")))}
                      />
                      {c.label}
                    </label>
                  );
                })}
              </fieldset>
              <label className="fen-field">
                <span className="muted small">FEN</span>
                <span className="fen-row">
                  <input
                    value={fenText}
                    spellCheck={false}
                    onChange={(e) => setFenText(e.target.value)}
                    onKeyDown={(e) => e.key === "Enter" && loadFen(fenText, loaded)}
                    onBlur={() => fenText !== fen && loadFen(fenText, loaded)}
                    aria-invalid={!!fenError}
                  />
                  <button className="icon-button" onClick={() => copy(fen)} title="Copiar FEN" aria-label="Copiar FEN">
                    <Icon name={copied ? "check" : "copy"} size={18} />
                  </button>
                </span>
              </label>
              {fenError && <p className="field-error">{fenError}</p>}
              <p className={valid ? "validity ok" : "validity bad"} role="status">
                <Icon name={valid ? "check" : "warning"} size={18} />
                <span>{valid ? "Posición válida: se puede jugar." : check.error ? capitalize(check.error) + "." : "Comprobando…"}</span>
              </p>
            </section>

            <section className="card">
              <h2>{loaded ? `Tablero «${loaded.name}»` : "Guardar tablero"}</h2>
              <label className="name-field">
                <span className="muted small">Nombre</span>
                <input value={name} maxLength={80} placeholder="Ej.: Final de torre y peón" onChange={(e) => setName(e.target.value)} onKeyDown={(e) => e.key === "Enter" && valid && save(false)} />
              </label>
              <div className="actions">
                <button onClick={() => save(false)} disabled={!valid || !name.trim()}>
                  <Icon name="save" size={18} /> {loaded ? "Guardar cambios" : "Guardar"}
                </button>
                {loaded && <button onClick={() => save(true)} disabled={!valid || !name.trim()}>Guardar como nuevo</button>}
              </div>
              {message && <p className={message.kind === "ok" ? "validity ok" : "validity bad"}>{message.text}</p>}
              <button className="primary large play-from" disabled={!valid} onClick={() => onPlay({ fen: check.fen, name: name.trim() || loaded?.name || "" })}>
                <Icon name="play" size={20} /> Jugar desde esta posición
              </button>
            </section>
          </>
        )}

        {tab === "saved" && (
          <section className="card saved-boards">
            <div className="saved-head">
              <h2>Mis tableros {boards?.length > 0 && <span className="muted count">{boards.length}</span>}</h2>
            </div>
            {boards?.length > 0 && (
              <div className="saved-filters">
                <input type="search" placeholder="Buscar por nombre" value={query} onChange={(e) => setQuery(e.target.value)} aria-label="Buscar tableros" />
                <select value={sort} onChange={(e) => setSort(e.target.value)} aria-label="Ordenar">
                  <option value="recent">Más recientes</option>
                  <option value="old">Más antiguos</option>
                  <option value="name">Por nombre</option>
                </select>
              </div>
            )}
            {boards === null && <p className="muted">Cargando…</p>}
            {boards?.length === 0 && (
              <div className="empty-state compact">
                <p className="empty-icon" aria-hidden="true"><Icon name="grid" size={44} /></p>
                <p className="muted">Aún no has guardado ningún tablero. Prepara una posición en «Editar» y pulsa «Guardar».</p>
                <button onClick={() => setTab("edit")}><Icon name="edit" size={18} /> Ir al editor</button>
              </div>
            )}
            {boards?.length > 0 && visibleBoards.length === 0 && <p className="muted">Ningún tablero se llama así.</p>}
            <ul className="board-gallery" onMouseLeave={() => setHoverId(null)}>
              {visibleBoards.map((b) => {
                const turn = b.fen.split(" ")[1] === "b" ? "b" : "w";
                const cls = ["board-card", selectedId === b.id && "selected", loaded?.id === b.id && "open"].filter(Boolean).join(" ");
                return (
                  <li key={b.id} className={cls} onMouseEnter={() => setHoverId(b.id)}>
                    <button
                      className="board-card-main"
                      onClick={() => setSelectedId((id) => (id === b.id ? null : b.id))}
                      onDoubleClick={() => openInEditor(b)}
                      onFocus={() => setHoverId(b.id)}
                      aria-pressed={selectedId === b.id}
                      title="Clic: ver en grande · Doble clic: abrir en el editor"
                    >
                      <MiniBoard fen={b.fen} />
                      <span className="board-card-body">
                        <strong>{b.name}</strong>
                        <span className="muted small">
                          <span className={`turn-dot ${turn === "b" ? "black" : "white"}`} aria-hidden="true" /> {turn === "b" ? "Negras" : "Blancas"} · {formatDate(b.createdAt)}
                        </span>
                      </span>
                    </button>
                    <span className="board-card-actions">
                      <button className="icon-button" onClick={() => onPlay({ fen: b.fen, name: b.name })} title="Jugar desde aquí" aria-label={`Jugar desde ${b.name}`}><Icon name="play" size={18} /></button>
                      <button className="icon-button" onClick={() => openInEditor(b)} title="Abrir en el editor" aria-label={`Editar ${b.name}`}><Icon name="edit" size={18} /></button>
                      <button className="icon-button" onClick={() => remove(b)} title="Borrar" aria-label={`Borrar ${b.name}`}><Icon name="trash" size={18} /></button>
                    </span>
                  </li>
                );
              })}
            </ul>
          </section>
        )}

        {tab === "import" && <ImportPanel onOpenGames={onOpenGames} copy={copy} copied={copied} fen={fen} />}
      </aside>
      {confirmDialog}
    </div>
  );
}

function ImportPanel({ onOpenGames, copy, copied, fen }) {
  const [text, setText] = useState("");
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState(null); // { kind, text, errors }

  async function run(fn) {
    setBusy(true);
    setResult(null);
    try {
      const r = await fn();
      if (r.canceled) return;
      const n = r.imported;
      setResult({
        kind: "ok",
        text: `${n} ${n === 1 ? "partida importada" : "partidas importadas"} a Mis partidas.`,
        errors: r.errors ?? [],
      });
      setText("");
    } catch (e) {
      setResult({ kind: "error", text: errorText(e), errors: [] });
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <section className="card import-panel">
        <h2>Importar partidas</h2>
        <p className="muted small">
          Trae partidas en formato PGN (el estándar que usan todas las webs y programas de ajedrez). Se guardan en Mis partidas para revisarlas con Stockfish.
        </p>
        <button className="primary large" disabled={busy} onClick={() => run(ImportPGNFile)}>
          <Icon name="upload" size={20} /> Elegir archivo .pgn
        </button>
        <label className="pgn-field">
          <span className="muted small">…o pega el PGN aquí</span>
          <textarea rows={7} value={text} spellCheck={false} placeholder={'[Event "Mi partida"]\n\n1. e4 e5 2. Nf3 Nc6 …'} onChange={(e) => setText(e.target.value)} />
        </label>
        <button disabled={busy || !text.trim()} onClick={() => run(() => ImportPGN(text))}>Importar el texto pegado</button>
        {result && (
          <div className={result.kind === "ok" ? "validity ok" : "validity bad"} role="status">
            <Icon name={result.kind === "ok" ? "check" : "warning"} size={18} />
            <span>
              {result.text}
              {result.kind === "ok" && <> <button className="link" onClick={onOpenGames}>Ver mis partidas</button></>}
              {result.errors.length > 0 && (
                <span className="import-errors small">
                  {result.errors.length} no se {result.errors.length === 1 ? "pudo" : "pudieron"} leer: {result.errors.slice(0, 3).join("; ")}
                  {result.errors.length > 3 ? "…" : ""}
                </span>
              )}
            </span>
          </div>
        )}
      </section>
      <section className="card">
        <h2>Exportar</h2>
        <p className="muted small">Cada partida de Mis partidas tiene un botón para guardarla como archivo .pgn o copiarla.</p>
        <div className="actions">
          <button onClick={onOpenGames}><Icon name="folder" size={18} /> Ir a Mis partidas</button>
          <button onClick={() => copy(fen)}><Icon name={copied ? "check" : "copy"} size={18} /> Copiar FEN del editor</button>
        </div>
      </section>
    </>
  );
}

function capitalize(s) {
  return s ? s[0].toUpperCase() + s.slice(1) : s;
}

export default Boards;

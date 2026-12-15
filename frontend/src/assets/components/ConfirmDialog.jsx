// ConfirmDialog.jsx — confirmación propia en lugar de window.confirm.
// Usa <dialog> nativo: atrapa el foco, Escape cancela y lo devuelve al cerrar.
import { useCallback, useEffect, useRef, useState } from "react";

function ConfirmDialog({ open, title, message, confirmLabel = "Aceptar", cancelLabel = "Cancelar", danger = false, onConfirm, onCancel }) {
  const ref = useRef(null);

  useEffect(() => {
    const d = ref.current;
    if (!d) return;
    if (open && !d.open) d.showModal();
    if (!open && d.open) d.close();
  }, [open]);

  return (
    <dialog
      ref={ref}
      className="dialog"
      aria-labelledby="dialog-title"
      onCancel={(e) => {
        e.preventDefault();
        onCancel();
      }}
      onClick={(e) => e.target === ref.current && onCancel()}
    >
      <h2 id="dialog-title">{title}</h2>
      {message && <p>{message}</p>}
      <div className="dialog-actions">
        {/* El foco empieza en la opción segura. */}
        <button autoFocus onClick={onCancel}>{cancelLabel}</button>
        <button className={danger ? "danger" : "primary"} onClick={onConfirm}>{confirmLabel}</button>
      </div>
    </dialog>
  );
}

// useConfirm: const [dialog, ask] = useConfirm(); if (await ask({...})) …
export function useConfirm() {
  const [req, setReq] = useState(null);
  const ask = useCallback((opts) => new Promise((resolve) => setReq({ ...opts, resolve })), []);
  const close = (v) => {
    req?.resolve(v);
    setReq(null);
  };
  const dialog = (
    <ConfirmDialog
      open={!!req}
      {...(req ?? {})}
      onConfirm={() => close(true)}
      onCancel={() => close(false)}
    />
  );
  return [dialog, ask];
}

export default ConfirmDialog;

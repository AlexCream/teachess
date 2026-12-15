// CoachText.jsx — muestra una frase del maestro. Las jugadas vienen entre
// {{ }} en SAN y se pintan en negrita con figuras.
import { figurine } from "../../utils/chess";

function CoachText({ text }) {
  const parts = String(text).split(/(\{\{[^}]+\}\})/g);
  return (
    <>
      {parts.map((p, i) =>
        p.startsWith("{{") ? <strong key={i} className="san">{figurine(p.slice(2, -2))}</strong> : <span key={i}>{p}</span>
      )}
    </>
  );
}

export default CoachText;

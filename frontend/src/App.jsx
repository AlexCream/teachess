// App.jsx — estructura: barra de navegación a la izquierda y la vista activa.
import { useEffect, useState } from "react";
import NewGame from "./views/NewGame";
import SavedGames from "./views/SavedGames";
import ReviewGame from "./views/ReviewGame";
import Puzzles from "./views/Puzzles";
import Settings from "./views/Settings";
import Learn from "./views/Learn";
import Boards from "./views/Boards";
import ErrorBoundary from "./assets/components/ErrorBoundary";
import Icon from "./assets/components/Icon";
import Profile, { initialOf } from "./assets/components/Profile";
import { useSettings } from "./utils/settings";
import { exitFullscreen, initScreenMode, toggleFullscreen } from "./utils/screen";

const TABS = [
  { id: "new-game", label: "Jugar", icon: "play" },
  { id: "learn", label: "Aprender", icon: "school" },
  { id: "puzzles", label: "Puzzles", icon: "puzzle" },
  { id: "saved-games", label: "Mis partidas", icon: "folder" },
  { id: "review", label: "Revisar", icon: "search" },
  { id: "boards", label: "Tableros", icon: "edit" },
  { id: "settings", label: "Ajustes", icon: "settings" },
];

function App() {
  const [activeTab, setActiveTab] = useState("new-game");
  const [profileOpen, setProfileOpen] = useState(false);
  const settings = useSettings();
  const [reviewId, setReviewId] = useState(null);
  const [startPosition, setStartPosition] = useState(null); // { fen, name } desde el editor

  function playFrom(pos) {
    setStartPosition(pos);
    setActiveTab("new-game");
  }

  function review(id) {
    setReviewId(id);
    setActiveTab("review");
  }

  // Modo de pantalla guardado (ventana, maximizada o pantalla completa).
  useEffect(initScreenMode, []);

  // F11: pantalla completa. Esc: salir de ella (si no hay un diálogo abierto).
  useEffect(() => {
    function onKey(e) {
      if (e.key === "F11") {
        e.preventDefault();
        toggleFullscreen();
      } else if (e.key === "Escape" && !e.defaultPrevented && !document.querySelector("dialog[open], .promo-overlay")) {
        if (exitFullscreen()) e.preventDefault();
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  // Ctrl+1…7 cambia de sección.
  useEffect(() => {
    function onKey(e) {
      if (!e.ctrlKey || e.altKey || e.shiftKey) return;
      const tab = TABS[Number(e.key) - 1];
      if (tab) {
        e.preventDefault();
        setActiveTab(tab.id);
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  return (
    <div className="app">
      <nav className="sidebar" aria-label="Secciones">
        <div className="brand" aria-hidden="true" title="Teachess">
          <span className="brand-mark">♞</span>
        </div>
        {TABS.map((tab, i) => [
          tab.id === "settings" && <div key="spacer" className="nav-spacer" />,
          tab.id === "settings" && (
            <button
              key="profile"
              className={profileOpen ? "nav-item profile-button active" : "nav-item profile-button"}
              aria-expanded={profileOpen}
              title="Mi perfil"
              onClick={() => setProfileOpen((o) => !o)}
            >
              <span className="avatar" aria-hidden="true">{initialOf(settings.playerName) || <Icon name="people" size={18} />}</span>
              <span>Perfil</span>
            </button>
          ),
          <button
            key={tab.id}
            className={activeTab === tab.id ? "nav-item active" : "nav-item"}
            aria-current={activeTab === tab.id ? "page" : undefined}
            title={`${tab.label} (Ctrl+${i + 1})`}
            onClick={() => setActiveTab(tab.id)}
          >
            <Icon name={tab.icon} />
            <span>{tab.label}</span>
          </button>,
        ])}
      </nav>
      {profileOpen && (
        <Profile
          onClose={() => setProfileOpen(false)}
          onGo={(tab) => {
            setActiveTab(tab);
            setProfileOpen(false);
          }}
        />
      )}

      <main className="content">
        {/* La partida y el puzzle se mantienen montados para no perderlos al cambiar de sección. */}
        <div hidden={activeTab !== "new-game"}>
          <ErrorBoundary>
            <NewGame
              active={activeTab === "new-game"}
              onReview={review}
              startPosition={startPosition}
              onClearStart={() => setStartPosition(null)}
            />
          </ErrorBoundary>
        </div>
        <div hidden={activeTab !== "learn"}>
          <ErrorBoundary>
            <Learn active={activeTab === "learn"} />
          </ErrorBoundary>
        </div>
        <div hidden={activeTab !== "puzzles"}>
          <ErrorBoundary>
            <Puzzles active={activeTab === "puzzles"} />
          </ErrorBoundary>
        </div>
        <div hidden={activeTab !== "boards"}>
          <ErrorBoundary>
            <Boards active={activeTab === "boards"} onPlay={playFrom} onOpenGames={() => setActiveTab("saved-games")} />
          </ErrorBoundary>
        </div>
        <ErrorBoundary key={activeTab}>
          {activeTab === "saved-games" && <SavedGames onReview={review} onPlay={() => setActiveTab("new-game")} />}
          {activeTab === "review" && <ReviewGame gameId={reviewId} onOpenList={() => setActiveTab("saved-games")} />}
          {activeTab === "settings" && <Settings />}
        </ErrorBoundary>
      </main>
    </div>
  );
}

export default App;

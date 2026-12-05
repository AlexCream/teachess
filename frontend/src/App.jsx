// App.jsx — estructura: barra de navegación a la izquierda y la vista activa.
import { useEffect, useState } from "react";
import NewGame from "./views/NewGame";
import SavedGames from "./views/SavedGames";
import ReviewGame from "./views/ReviewGame";
import Puzzles from "./views/Puzzles";
import Settings from "./views/Settings";
import Learn from "./views/Learn";
import ErrorBoundary from "./assets/components/ErrorBoundary";
import Icon from "./assets/components/Icon";

const TABS = [
  { id: "new-game", label: "Jugar", icon: "play" },
  { id: "learn", label: "Aprender", icon: "school" },
  { id: "puzzles", label: "Puzzles", icon: "puzzle" },
  { id: "saved-games", label: "Mis partidas", icon: "folder" },
  { id: "review", label: "Revisar", icon: "search" },
  { id: "settings", label: "Ajustes", icon: "settings" },
];

function App() {
  const [activeTab, setActiveTab] = useState("new-game");
  const [reviewId, setReviewId] = useState(null);

  function review(id) {
    setReviewId(id);
    setActiveTab("review");
  }

  // Ctrl+1…6 cambia de sección.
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
        <div className="brand" aria-hidden="true">
          <span className="brand-mark">♞</span>
          <span className="brand-name">Teachess</span>
        </div>
        {TABS.map((tab, i) => (
          <button
            key={tab.id}
            className={activeTab === tab.id ? "nav-item active" : "nav-item"}
            aria-current={activeTab === tab.id ? "page" : undefined}
            title={`${tab.label} (Ctrl+${i + 1})`}
            onClick={() => setActiveTab(tab.id)}
          >
            <Icon name={tab.icon} />
            <span>{tab.label}</span>
          </button>
        ))}
      </nav>

      <main className="content">
        {/* La partida y el puzzle se mantienen montados para no perderlos al cambiar de sección. */}
        <div hidden={activeTab !== "new-game"}>
          <ErrorBoundary>
            <NewGame active={activeTab === "new-game"} onReview={review} />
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

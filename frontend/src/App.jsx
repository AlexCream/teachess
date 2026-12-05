// App.jsx
import { useState } from "react";
import NewGame from "./views/NewGame";
import SavedGames from "./views/SavedGames";
import ReviewGame from "./views/ReviewGame";
import Puzzles from "./views/Puzzles";
import Settings from "./views/Settings";
import ErrorBoundary from "./assets/components/ErrorBoundary";

const TABS = [
  { id: "new-game", label: "Nueva Partida" },
  { id: "puzzles", label: "Puzzles" },
  { id: "saved-games", label: "Partidas Guardadas" },
  { id: "review", label: "Revisar Partida" },
  { id: "settings", label: "Ajustes" },
];

function App() {
  const [activeTab, setActiveTab] = useState("new-game");
  const [reviewId, setReviewId] = useState(null);

  function review(id) {
    setReviewId(id);
    setActiveTab("review");
  }

  return (
    <div className="app">
      <nav className="tabs">
        {TABS.map((tab) => (
          <button
            key={tab.id}
            className={activeTab === tab.id ? "tab active" : "tab"}
            onClick={() => setActiveTab(tab.id)}
          >
            {tab.label}
          </button>
        ))}
      </nav>

      <main className="content">
        {/* La partida se mantiene montada para no perderla al cambiar de pestaña. */}
        <div hidden={activeTab !== "new-game"}>
          <ErrorBoundary>
            <NewGame onReview={review} />
          </ErrorBoundary>
        </div>
        <div hidden={activeTab !== "puzzles"}>
          <ErrorBoundary>
            <Puzzles active={activeTab === "puzzles"} />
          </ErrorBoundary>
        </div>
        <ErrorBoundary key={activeTab}>
          {activeTab === "saved-games" && <SavedGames onReview={review} />}
          {activeTab === "review" && <ReviewGame gameId={reviewId} onOpenList={() => setActiveTab("saved-games")} />}
          {activeTab === "settings" && <Settings />}
        </ErrorBoundary>
      </main>
    </div>
  );
}

export default App;

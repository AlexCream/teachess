// App.jsx
import { useState } from "react";
import NewGame from "./views/NewGame";
import SavedGames from "./views/SavedGames";
import ReviewGame from "./views/ReviewGame";
import Settings from "./views/Settings";

const TABS = [
  { id: "new-game", label: "Nueva Partida" },
  { id: "saved-games", label: "Partidas Guardadas" },
  { id: "review", label: "Revisar Partida" },
  { id: "settings", label: "Ajustes" },
];

function App() {
  const [activeTab, setActiveTab] = useState("new-game");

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
        {activeTab === "new-game" && <NewGame />}
        {activeTab === "saved-games" && <SavedGames />}
        {activeTab === "review" && <ReviewGame />}
        {activeTab === "settings" && <Settings />}
      </main>
    </div>
  );
}

export default App;
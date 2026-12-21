import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import App from "./App";
import { stripLegacyToken } from "./lib/api/legacy-link";
import { applyStoredThemeBeforePaint } from "./lib/theme/applyTheme";
import "./index.css";

stripLegacyToken();
applyStoredThemeBeforePaint();

const rootEl = document.getElementById("root");
if (!rootEl) {
  throw new Error("root element missing");
}

createRoot(rootEl).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
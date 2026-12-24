import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import App from "./App";
import { takeActionCode } from "./lib/api/actions";
import { stripLegacyToken } from "./lib/api/legacy-link";
import { applyStoredThemeBeforePaint } from "./lib/theme/applyTheme";
import "./index.css";

stripLegacyToken();
takeActionCode();
window.addEventListener("hashchange", () => {
  if (takeActionCode()) window.location.reload();
});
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
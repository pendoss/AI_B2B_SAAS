import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./app/styles.css"; // сначала общее: стили компонентов — после него
import "./shared/ui/ui.module.css";
import { App } from "./app/App";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);

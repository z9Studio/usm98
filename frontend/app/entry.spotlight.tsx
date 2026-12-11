// Entry for spotlight.html — the floating ⌘⇧Space window. Built separately
// (vite.spotlight.config.ts) without React Router or the app shell, so the
// panel's webview loads only what it renders.
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { ExternalLinkGuard } from "@/components/ExternalLinkGuard";
import { SpotlightWindow } from "@/components/spotlight/SpotlightWindow";
import "./index.css";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <ExternalLinkGuard />
    <SpotlightWindow />
  </StrictMode>,
);

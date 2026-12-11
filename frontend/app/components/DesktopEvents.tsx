import { useEffect } from "react";
import { useNavigate } from "react-router";
import { wailsBridge } from "@/context/wailsBridge";
import { useSettingsStore } from "@/stores/settingsStore";

/** Main window: reacts to events pushed by Go (tray / spotlight / other windows). */
export function DesktopEvents() {
  const navigate = useNavigate();

  useEffect(() => wailsBridge.onNavigate((path) => navigate(path)), [navigate]);
  useEffect(() => wailsBridge.onSettingsChanged((s) => useSettingsStore.getState().receive(s)), []);

  return null;
}

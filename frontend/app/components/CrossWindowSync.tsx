import { useEffect } from "react";
import { useI18nStore } from "@/context/I18nContext";
import { syncAcrossWindows } from "@/lib/syncAcrossWindows";
import { useNotificationStore } from "@/stores/notificationStore";

/** Keeps locale and notifications in step between the main and spotlight windows. */
export function CrossWindowSync() {
  useEffect(() => syncAcrossWindows(useI18nStore), []);
  useEffect(() => syncAcrossWindows(useNotificationStore), []);
  return null;
}

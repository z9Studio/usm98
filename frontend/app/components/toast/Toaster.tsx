import { useEffect } from "react";
import { IconAlertCircle, IconCircleCheck, IconInfoCircle, IconX } from "@tabler/icons-react";
import { useI18n } from "@/context/I18nContext";
import { cn } from "@/lib/utils";
import { TOAST_DURATION_MS, useToastStore, type Toast } from "./toastStore";

const ICONS = { success: IconCircleCheck, error: IconAlertCircle, info: IconInfoCircle };
const TONES = { success: "text-emerald-500", error: "text-destructive", info: "text-sky-500" };

/** Bottom-right toast stack; mount once per window. */
export function Toaster() {
  const toasts = useToastStore((s) => s.toasts);
  return (
    <div className="pointer-events-none fixed right-4 bottom-4 z-[100] flex w-80 flex-col gap-2">
      {toasts.map((t) => (
        <ToastItem key={t.id} toast={t} />
      ))}
    </div>
  );
}

function ToastItem({ toast }: { toast: Toast }) {
  const { t } = useI18n();
  const dismiss = useToastStore((s) => s.dismiss);
  const Icon = ICONS[toast.kind];

  useEffect(() => {
    const timer = setTimeout(() => dismiss(toast.id), TOAST_DURATION_MS);
    return () => clearTimeout(timer);
  }, [toast.id, dismiss]);

  return (
    <div
      role={toast.kind === "error" ? "alert" : "status"}
      className="pointer-events-auto flex items-start gap-3 rounded-xl border bg-popover p-3 text-sm text-popover-foreground shadow-lg animate-in fade-in-0 slide-in-from-bottom-2"
    >
      <Icon size={18} className={cn("mt-0.5 shrink-0", TONES[toast.kind])} aria-hidden />
      <p className="flex-1">{toast.message}</p>
      {toast.action && (
        <button
          type="button"
          className="shrink-0 text-xs font-semibold text-sky-600 hover:underline dark:text-sky-400"
          onClick={() => {
            toast.action?.onClick();
            dismiss(toast.id);
          }}
        >
          {toast.action.label}
        </button>
      )}
      <button type="button" aria-label={t("Dismiss")} className="shrink-0 text-muted-foreground hover:text-foreground" onClick={() => dismiss(toast.id)}>
        <IconX size={14} />
      </button>
    </div>
  );
}

import { create } from "zustand";

export type ToastKind = "success" | "error" | "info";

export interface ToastAction {
  label: string;
  onClick: () => void;
}

export interface Toast {
  id: string;
  kind: ToastKind;
  message: string;
  action?: ToastAction;
}

interface ToastState {
  toasts: Toast[];
  push: (kind: ToastKind, message: string, options?: { action?: ToastAction }) => string;
  dismiss: (id: string) => void;
}

const MAX_VISIBLE = 3;
export const TOAST_DURATION_MS = 4000;

export const useToastStore = create<ToastState>()((set) => ({
  toasts: [],
  push: (kind, message, options) => {
    const id = crypto.randomUUID();
    set((s) => ({ toasts: [{ id, kind, message, action: options?.action }, ...s.toasts].slice(0, MAX_VISIBLE) }));
    return id;
  },
  dismiss: (id) => set((s) => ({ toasts: s.toasts.filter((t) => t.id !== id) })),
}));

/** Fire-and-forget feedback from anywhere (stores, event handlers). */
export const toast = {
  success: (message: string, options?: { action?: ToastAction }) => useToastStore.getState().push("success", message, options),
  error: (message: string, options?: { action?: ToastAction }) => useToastStore.getState().push("error", message, options),
  info: (message: string, options?: { action?: ToastAction }) => useToastStore.getState().push("info", message, options),
  dismiss: (id: string) => useToastStore.getState().dismiss(id),
};

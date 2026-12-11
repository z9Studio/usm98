import { Component, type ErrorInfo, type ReactNode } from "react";
import { IconAlertTriangle, IconRefresh } from "@tabler/icons-react";
import { useI18n } from "@/context/I18nContext";

interface Props {
  children: ReactNode;
  /** Changing it clears the error (pass the route path to recover on navigation). */
  resetKey?: unknown;
}

interface State {
  error: Error | null;
  resetKey: unknown;
}

/** Keeps a crash inside one section; the rest of the window stays usable. */
export class SectionErrorBoundary extends Component<Props, State> {
  state: State = { error: null, resetKey: this.props.resetKey };

  static getDerivedStateFromError(error: Error): Partial<State> {
    return { error };
  }

  static getDerivedStateFromProps(props: Props, state: State): Partial<State> | null {
    return props.resetKey !== state.resetKey ? { error: null, resetKey: props.resetKey } : null;
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error("Section crashed:", error, info.componentStack);
  }

  render() {
    if (!this.state.error) return this.props.children;
    return <SectionError error={this.state.error} onRetry={() => this.setState({ error: null })} />;
  }
}

// A function component so the fallback re-renders on language change.
function SectionError({ error, onRetry }: { error: Error; onRetry: () => void }) {
  const { t } = useI18n();
  return (
    <div role="alert" className="flex flex-col items-center justify-center gap-3 p-10 text-center">
      <div className="flex size-12 items-center justify-center rounded-2xl border border-amber-500/20 bg-amber-500/10 text-amber-500">
        <IconAlertTriangle size={26} />
      </div>
      <h2 className="text-lg font-semibold">{t("This section failed to load")}</h2>
      <p className="max-w-md font-mono text-xs break-words text-muted-foreground">{error.message}</p>
      <button
        type="button"
        onClick={onRetry}
        className="inline-flex items-center gap-2 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:opacity-90"
      >
        <IconRefresh size={16} aria-hidden />
        {t("Try again")}
      </button>
    </div>
  );
}

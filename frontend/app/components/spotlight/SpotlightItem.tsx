import { memo, type Ref } from "react";
import { IconSettings } from "@tabler/icons-react";
import { Switch } from "@/components/ui/switch";
import { useI18n } from "@/context/I18nContext";
import { cn } from "@/lib/utils";
import { normalize } from "./filterCommands";
import type { SpotlightCommand, SpotlightTone } from "./spotlightTypes";

const TONES: Record<SpotlightTone, string> = {
  sky: "bg-sky-500/15 text-sky-600 dark:text-sky-400",
  cyan: "bg-cyan-500/15 text-cyan-600 dark:text-cyan-400",
  indigo: "bg-indigo-500/15 text-indigo-600 dark:text-indigo-400",
  purple: "bg-purple-500/15 text-purple-600 dark:text-purple-400",
  emerald: "bg-emerald-500/15 text-emerald-600 dark:text-emerald-400",
  amber: "bg-amber-500/15 text-amber-600 dark:text-amber-400",
  yellow: "bg-yellow-500/15 text-yellow-600 dark:text-yellow-400",
  zinc: "bg-zinc-500/15 text-zinc-700 dark:text-zinc-300",
};

interface Props {
  id: string;
  command: SpotlightCommand;
  query: string;
  selected: boolean;
  itemRef?: Ref<HTMLLIElement>;
  onHover: () => void;
  onSelect: (command: SpotlightCommand) => void;
}

/** One row of the palette (kora-os KoraSpotlightItem look). */
export const SpotlightItem = memo(function SpotlightItem({ id, command, query, selected, itemRef, onHover, onSelect }: Props) {
  const { t } = useI18n();
  const Icon = command.icon ?? IconSettings;

  return (
    <li
      id={id}
      ref={itemRef}
      role="option"
      aria-selected={selected}
      onMouseMove={onHover}
      onClick={() => onSelect(command)}
      className={cn(
        "group flex w-full cursor-pointer items-center justify-between rounded-xl border px-3 py-2 text-left transition-colors",
        selected
          ? "border-sky-500/30 bg-sky-500/15 text-zinc-900 dark:border-sky-500/40 dark:bg-sky-500/20 dark:text-zinc-50"
          : "border-transparent text-zinc-800 hover:bg-zinc-100 dark:text-zinc-200 dark:hover:bg-white/[0.06]",
      )}
    >
      <div className="flex min-w-0 flex-1 items-center gap-3">
        <div className={cn("flex size-8.5 shrink-0 items-center justify-center rounded-xl shadow-2xs", TONES[command.tone ?? "zinc"])}>
          <Icon size={16} stroke={2} />
        </div>
        <div className="min-w-0 flex-1">
          <div className="truncate text-[13.5px] font-semibold group-hover:text-sky-600 dark:group-hover:text-sky-400">
            <Highlight text={command.title} query={query} />
          </div>
          {command.description && (
            <div className="mt-0.5 truncate text-[12px] text-zinc-500 dark:text-zinc-400">{command.description}</div>
          )}
        </div>
      </div>

      <div className="flex shrink-0 items-center gap-2 pl-2">
        {command.toggle ? (
          // The row already toggles on click; keep the switch from double-firing.
          <span onClick={(e) => e.stopPropagation()}>
            <Switch
              checked={command.toggle.checked}
              onCheckedChange={(checked) => void command.toggle?.onToggle(checked)}
              aria-label={command.title}
            />
          </span>
        ) : (
          <>
            {command.badge && (
              <span className="rounded-md bg-zinc-200/80 px-1.5 py-0.5 text-[10px] font-bold tracking-wider text-zinc-700 uppercase dark:bg-white/10 dark:text-zinc-300">
                {command.badge}
              </span>
            )}
            {selected && (
              <span className="inline-flex items-center rounded border border-sky-500/30 bg-sky-500/20 px-1 py-0.5 text-[10px] font-bold text-sky-600 dark:text-sky-300">
                ↵ {t("Open")}
              </span>
            )}
          </>
        )}
      </div>
    </li>
  );
});

/** Marks the first match of query in text, ignoring case and diacritics. */
function Highlight({ text, query }: { text: string; query: string }) {
  const q = normalize(query.trim());
  if (!q) return <>{text}</>;
  const chars = [...text];
  const folded = chars.map((c) => normalize(c));
  // Only highlight when folding kept a 1:1 character mapping.
  if (folded.some((c) => c.length !== 1)) return <>{text}</>;
  const at = folded.join("").indexOf(q);
  if (at < 0) return <>{text}</>;
  const end = at + [...q].length;
  return (
    <>
      {chars.slice(0, at).join("")}
      <mark className="rounded bg-sky-500/20 px-0.5 text-sky-600 dark:text-sky-300">{chars.slice(at, end).join("")}</mark>
      {chars.slice(end).join("")}
    </>
  );
}

import { useEffect, useId, useMemo, useRef, useState, type KeyboardEvent } from "react";
import { IconArrowsUpDown, IconCornerDownLeft, IconSearch, IconSearchOff, IconX } from "@tabler/icons-react";
import { useI18n } from "@/context/I18nContext";
import { cn } from "@/lib/utils";
import { filterCommands } from "./filterCommands";
import { SpotlightItem } from "./SpotlightItem";
import type { SpotlightCommand, SpotlightHost } from "./spotlightTypes";

const ALL = "__all__";

interface Props {
  host: SpotlightHost;
  commands: SpotlightCommand[];
  /** Footer label, e.g. "<App> Spotlight". */
  title: string;
  /** Shortcut hint shown in the search bar. */
  shortcutHint?: string;
  className?: string;
}

/** Search + category chips + keyboard-driven command list (kora-os layout, ARIA combobox/listbox). */
export function SpotlightPalette({ host, commands, title, shortcutHint, className }: Props) {
  const { t } = useI18n();
  const listId = useId();
  const inputRef = useRef<HTMLInputElement>(null);
  const activeRef = useRef<HTMLLIElement>(null);
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState(ALL);
  const [active, setActive] = useState(0);

  const matches = useMemo(() => filterCommands(commands, query), [commands, query]);
  const categories = useMemo(() => [...new Set(commands.map((c) => c.group))], [commands]);
  const counts = useMemo(() => {
    const byGroup = new Map<string, number>();
    for (const c of matches) byGroup.set(c.group, (byGroup.get(c.group) ?? 0) + 1);
    return byGroup;
  }, [matches]);
  const results = useMemo(
    () => (category === ALL ? matches : matches.filter((c) => c.group === category)),
    [matches, category],
  );
  const groups = useMemo(() => {
    const byGroup = new Map<string, { cmd: SpotlightCommand; index: number }[]>();
    results.forEach((cmd, index) => byGroup.set(cmd.group, [...(byGroup.get(cmd.group) ?? []), { cmd, index }]));
    return [...byGroup];
  }, [results]);

  const selectedIndex = Math.min(active, Math.max(results.length - 1, 0));
  useEffect(() => activeRef.current?.scrollIntoView?.({ block: "nearest" }), [selectedIndex]);

  const execute = async (cmd: SpotlightCommand | undefined) => {
    if (!cmd) return;
    if (cmd.toggle) {
      await cmd.run(); // switches flip in place, like kora
      return;
    }
    try {
      await cmd.run();
    } finally {
      host.close();
    }
  };

  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    const n = results.length;
    if (e.key === "ArrowDown" && n) {
      e.preventDefault();
      setActive((selectedIndex + 1) % n);
    } else if (e.key === "ArrowUp" && n) {
      e.preventDefault();
      setActive((selectedIndex - 1 + n) % n);
    } else if (e.key === "Enter") {
      e.preventDefault();
      void execute(results[selectedIndex]);
    } else if (e.key === "Escape") {
      e.preventDefault();
      host.close();
    }
  };

  const chip = (id: string, label: string, count: number) => {
    const isActive = category === id;
    return (
      <button
        key={id}
        type="button"
        aria-pressed={isActive}
        onClick={() => {
          setCategory(id);
          setActive(0);
          inputRef.current?.focus();
        }}
        className={cn(
          "flex shrink-0 cursor-pointer items-center gap-1.5 rounded-lg px-2.5 py-1 text-xs font-semibold transition-all",
          isActive
            ? "bg-sky-500 text-white shadow-xs"
            : "bg-zinc-200/60 text-zinc-600 hover:bg-zinc-200 dark:bg-white/5 dark:text-zinc-300 dark:hover:bg-white/10",
        )}
      >
        <span>{label}</span>{" "}
        {count > 0 && (
          <span
            className={cn(
              "rounded-full px-1.5 text-[10px] font-bold",
              isActive ? "bg-white/20 text-white" : "bg-zinc-300 text-zinc-600 dark:bg-zinc-800 dark:text-zinc-400",
            )}
          >
            {count}
          </span>
        )}
      </button>
    );
  };

  return (
    <div className={cn("flex min-h-0 flex-col", className)}>
      <div className="relative border-b border-zinc-200 bg-zinc-50/50 dark:border-white/10 dark:bg-white/[0.02]">
        <div className="flex h-14 items-center px-4">
          <IconSearch size={19} className="mr-3 shrink-0 text-zinc-500 dark:text-zinc-400" aria-hidden />
          <input
            ref={inputRef}
            autoFocus
            role="combobox"
            aria-expanded
            aria-controls={listId}
            aria-activedescendant={results.length ? `${listId}-${selectedIndex}` : undefined}
            aria-label={t("Search")}
            placeholder={t("Search commands…")}
            value={query}
            onChange={(e) => {
              setQuery(e.target.value);
              setActive(0);
            }}
            onKeyDown={onKeyDown}
            className="w-full bg-transparent text-[15px] font-medium text-zinc-900 placeholder:text-zinc-500 focus:outline-none dark:text-zinc-100 dark:placeholder:text-zinc-400"
          />
          <div className="flex shrink-0 items-center gap-1.5 pl-2">
            {query && (
              <button
                type="button"
                aria-label={t("Clear search")}
                onClick={() => {
                  setQuery("");
                  setActive(0);
                  inputRef.current?.focus();
                }}
                className="rounded-full p-1.5 text-zinc-500 transition hover:bg-zinc-200/60 hover:text-zinc-800 dark:text-zinc-400 dark:hover:bg-white/10 dark:hover:text-zinc-100"
              >
                <IconX size={14} />
              </button>
            )}
            {shortcutHint && (
              <kbd className="rounded bg-zinc-200/80 px-1.5 py-0.5 text-[11px] font-bold text-zinc-600 dark:bg-white/10 dark:text-zinc-300">
                {shortcutHint}
              </kbd>
            )}
          </div>
        </div>
        <div className="no-scrollbar flex items-center gap-1.5 overflow-x-auto px-3 pb-3">
          {chip(ALL, t("All"), matches.length)}
          {categories.map((g) => chip(g, g, counts.get(g) ?? 0))}
        </div>
      </div>

      <ul id={listId} role="listbox" aria-label={t("Search")} className="min-h-0 flex-1 overflow-y-auto p-2">
        {results.length === 0 && (
          <li className="flex flex-col items-center justify-center px-4 py-10 text-center">
            <div className="mb-3 flex size-12 items-center justify-center rounded-2xl bg-zinc-100 text-zinc-400 dark:bg-white/5">
              <IconSearchOff size={24} />
            </div>
            <p className="text-[14px] font-bold text-zinc-900 dark:text-zinc-100">
              {t("No results found for")} &ldquo;{query}&rdquo;
            </p>
            <p className="mt-1 max-w-xs text-[12px] text-zinc-500">{t("Try another keyword or command.")}</p>
          </li>
        )}
        {groups.map(([group, items]) => (
          <li key={group} role="presentation" className="mb-2">
            <div className="px-3 py-1 text-[11px] font-bold tracking-wider text-zinc-400 uppercase">{group}</div>
            <ul role="group" aria-label={group}>
              {items.map(({ cmd, index }) => (
                <SpotlightItem
                  key={cmd.id}
                  id={`${listId}-${index}`}
                  command={cmd}
                  query={query}
                  selected={index === selectedIndex}
                  itemRef={index === selectedIndex ? activeRef : undefined}
                  onHover={() => setActive(index)}
                  onSelect={(c) => void execute(c)}
                />
              ))}
            </ul>
          </li>
        ))}
      </ul>

      <div className="flex items-center justify-between border-t border-zinc-200 bg-zinc-50/80 px-4 py-2.5 text-xs text-zinc-500 dark:border-white/10 dark:bg-white/[0.02]">
        <div className="flex items-center gap-3">
          <span className="flex items-center gap-1">
            <IconArrowsUpDown size={13} />
            <span>{t("Navigate")}</span>
          </span>
          <span className="flex items-center gap-1">
            <kbd className="rounded border border-zinc-200 bg-white px-1.5 py-0.5 text-[10px] font-bold shadow-2xs dark:border-white/10 dark:bg-white/10">
              <IconCornerDownLeft size={10} className="mr-0.5 inline" />
              Enter
            </kbd>
            <span>{t("Open")}</span>
          </span>
          <span className="flex items-center gap-1">
            <kbd className="rounded border border-zinc-200 bg-white px-1.5 py-0.5 text-[10px] font-bold shadow-2xs dark:border-white/10 dark:bg-white/10">
              Esc
            </kbd>
            <span>{t("Close")}</span>
          </span>
        </div>
        <div className="flex items-center gap-2">
          <span className="font-bold text-zinc-700 dark:text-zinc-300">
            {results.length} {results.length === 1 ? t("result") : t("results")}
          </span>
          <span>•</span>
          <span className="text-[11px] font-semibold text-sky-500">{title}</span>
        </div>
      </div>
    </div>
  );
}

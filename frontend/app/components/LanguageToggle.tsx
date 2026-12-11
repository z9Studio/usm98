import { IconCheck } from "@tabler/icons-react";
import { SimpleTooltip } from "@/components/SimpleTooltip";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { useI18n } from "@/context/I18nContext";
import { LOCALE_OPTIONS } from "@/lib/locales";
import { cn } from "@/lib/utils";

export function LanguageToggle({ className }: { className?: string }) {
  const { locale, setLocale, t } = useI18n();
  const active = LOCALE_OPTIONS.find((o) => o.value === locale) ?? LOCALE_OPTIONS[0];

  return (
    <DropdownMenu>
      <SimpleTooltip content={`${t("Language")}: ${active.label}`}>
        <DropdownMenuTrigger
          aria-label={t("Select language")}
          className={cn(
            "flex h-7 min-w-7 items-center justify-center rounded-lg px-1 text-[11px] font-bold tracking-wider text-muted-foreground transition hover:bg-accent hover:text-foreground active:scale-95",
            locale !== "en" && "text-amber-600 dark:text-amber-400",
            className,
          )}
        >
          {active.badge}
        </DropdownMenuTrigger>
      </SimpleTooltip>
      <DropdownMenuContent align="end" className="w-44">
        {LOCALE_OPTIONS.map((opt) => (
          <DropdownMenuItem key={opt.value} onClick={() => setLocale(opt.value)} className="justify-between">
            <span className="flex items-center gap-2">
              <span className="w-6 rounded bg-muted px-1 text-center text-[10px] font-bold">{opt.badge}</span>
              {opt.label}
            </span>
            {opt.value === locale && <IconCheck size={14} />}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

import { Theme } from "@bindings/settings";
import { useI18n } from "@/context/I18nContext";
import { Label } from "@/components/ui/label";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { useSettingsStore } from "@/stores/settingsStore";

const THEME_OPTIONS = [
  { value: Theme.ThemeSystem, label: "System" },
  { value: Theme.ThemeLight, label: "Light" },
  { value: Theme.ThemeDark, label: "Dark" },
];

export function ThemeSection() {
  const { t } = useI18n();
  const theme = useSettingsStore((s) => s.settings.theme);
  const error = useSettingsStore((s) => s.error);
  const setTheme = useSettingsStore((s) => s.setTheme);

  return (
    <fieldset className="grid gap-3">
      <legend className="mb-3 text-sm font-medium">{t("Theme")}</legend>
      <RadioGroup value={theme} onValueChange={(value) => void setTheme(value as Theme)}>
        {THEME_OPTIONS.map(({ value, label }) => (
          <Label key={value} className="flex items-center gap-3 font-normal">
            <RadioGroupItem value={value} />
            {t(label)}
          </Label>
        ))}
      </RadioGroup>
      {error && (
        <p role="alert" className="text-sm text-destructive">
          {t("Could not save")}: {error}
        </p>
      )}
    </fieldset>
  );
}

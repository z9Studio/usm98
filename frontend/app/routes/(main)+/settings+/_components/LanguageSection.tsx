import { Label } from "@/components/ui/label";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import { useI18n } from "@/context/I18nContext";
import { LOCALE_OPTIONS, type Locale } from "@/lib/locales";

export function LanguageSection() {
  const { locale, setLocale, t } = useI18n();

  return (
    <fieldset className="grid gap-3">
      <legend className="mb-3 text-sm font-medium">{t("Language")}</legend>
      <RadioGroup value={locale} onValueChange={(value) => setLocale(value as Locale)}>
        {LOCALE_OPTIONS.map(({ value, label }) => (
          <Label key={value} className="flex items-center gap-3 font-normal">
            <RadioGroupItem value={value} />
            {label}
          </Label>
        ))}
      </RadioGroup>
    </fieldset>
  );
}

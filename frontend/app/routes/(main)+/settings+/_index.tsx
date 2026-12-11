import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useI18n } from "@/context/I18nContext";
import { isEnabled } from "@/lib/features";
import { isDesktop } from "@/lib/runtime";
import { DockSection } from "./_components/DockSection";
import { LanguageSection } from "./_components/LanguageSection";
import { ShortcutsSection } from "./_components/ShortcutsSection";
import { SignOutSection } from "./_components/SignOutSection";
import { StartupSection } from "./_components/StartupSection";
import { UpdatesSection } from "./_components/UpdatesSection";
import { ThemeSection } from "./_components/ThemeSection";

export default function SettingsRoute() {
  const { t } = useI18n();
  const desktop = isDesktop(); // the headless server has no login items, Dock or global shortcuts

  return (
    <Card className="max-w-md">
      <CardHeader>
        <CardTitle>
          <h1 className="text-xl">{t("Settings")}</h1>
        </CardTitle>
        <CardDescription>{t("Saved to your user config directory by the Go backend.")}</CardDescription>
      </CardHeader>
      <CardContent className="grid gap-6">
        <ThemeSection />
        <LanguageSection />
        {desktop && isEnabled("launchAtLogin") && <StartupSection />}
        {desktop && <DockSection />}
        {desktop && <ShortcutsSection />}
        {isEnabled("updates") && <UpdatesSection />}
        {!desktop && <SignOutSection />}
      </CardContent>
    </Card>
  );
}

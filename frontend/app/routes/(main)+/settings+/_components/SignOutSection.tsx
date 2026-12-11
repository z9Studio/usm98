import { IconLogout } from "@tabler/icons-react";
import { Button } from "@/components/ui/button";
import { useI18n } from "@/context/I18nContext";

/** Browser (headless server) only: ends the session; the server redirects to its sign-in page. */
export function SignOutSection() {
  const { t } = useI18n();

  return (
    <form method="post" action="/api/auth/logout" className="flex items-center justify-between gap-4">
      <div className="grid gap-0.5">
        <span className="text-sm font-medium">{t("Session")}</span>
        <span className="text-xs text-muted-foreground">{t("Signed in to this server with its access token")}</span>
      </div>
      <Button type="submit" variant="outline" size="sm">
        <IconLogout size={14} />
        {t("Sign out")}
      </Button>
    </form>
  );
}

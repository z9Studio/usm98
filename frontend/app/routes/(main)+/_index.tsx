import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { useI18n } from "@/context/I18nContext";
import { useSystemStore } from "@/stores/systemStore";

// Loaders only prime stores; components read state from the store.
export async function clientLoader() {
  await useSystemStore.getState().load();
  return null;
}

export default function IndexRoute() {
  const { t } = useI18n();
  const info = useSystemStore((s) => s.info);
  if (!info) return null;

  return (
    <Card className="max-w-md">
      <CardHeader>
        <CardTitle>
          <h1 className="text-xl">{info.name}</h1>
        </CardTitle>
        <CardDescription>Wails 3 · React Router · shadcn/ui · zustand</CardDescription>
      </CardHeader>
      <CardContent>
        <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-2 text-sm">
          <dt className="text-muted-foreground">{t("Version")}</dt>
          <dd>v{info.version}</dd>
          <dt className="text-muted-foreground">{t("Platform")}</dt>
          <dd>
            {info.os}/{info.arch}
          </dd>
        </dl>
      </CardContent>
    </Card>
  );
}

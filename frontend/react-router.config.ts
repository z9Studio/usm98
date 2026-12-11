import type { Config } from "@react-router/dev/config";

// Desktop app: render client-side only. Output lands in dist/client,
// which main.go embeds into the binary.
export default {
  ssr: false,
  buildDirectory: "dist",
} satisfies Config;

import flags from "@features";

/** Flag names from internal/features/features.json (also embedded in every Go binary). */
export type FeatureName = keyof typeof flags;

/** Compile-time feature switch; unknown names are off. */
export function isEnabled(name: FeatureName): boolean {
  return (flags as Record<string, boolean>)[name] === true;
}

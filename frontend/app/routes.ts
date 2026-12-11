import { remixRoutesOptionAdapter } from "@react-router/remix-routes-option-adapter";
import { flatRoutes } from "remix-flat-routes";

// File-based routing (same convention as kora-os):
//   routes/(main)+/_layout.tsx        → shared shell for every page
//   routes/(main)+/<feature>+/_index  → /<feature>
//   _components/, __tests__/          → colocated, never routes
export default remixRoutesOptionAdapter((defineRoutes) =>
  flatRoutes("routes", defineRoutes, {
    ignoredRouteFiles: ["**/.*", "**/__tests__/**", "**/*.test.{ts,tsx}"],
  }),
);

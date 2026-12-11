/**
 * Content-Security-Policy for production builds (dev needs Vite's HMR websocket).
 * Everything ships inside the binary, so only same-origin resources are allowed.
 * 'unsafe-inline' scripts: React Router SPA mode and lib/themeBootstrap.ts inject
 * inline <script>s; there is no remote content to inject into, and no 'unsafe-eval'.
 */
export const CONTENT_SECURITY_POLICY = [
  "default-src 'self'",
  "script-src 'self' 'unsafe-inline'",
  "style-src 'self' 'unsafe-inline'",
  "img-src 'self' data: blob:",
  "font-src 'self' data:",
  "connect-src 'self'",
  "object-src 'none'",
  "base-uri 'self'",
  "form-action 'self'",
].join("; ");

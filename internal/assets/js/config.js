// config.js: Runtime configuration shared by the portable live-agent modules.

const injected = typeof window !== "undefined" && window.__LIVE_CONFIG__
  ? window.__LIVE_CONFIG__
  : {};
const dataset = typeof document !== "undefined" && document.body
  ? document.body.dataset
  : {};

function normaliseBasePath(path) {
  if (!path || path === "/") {
    return "/";
  }
  const withLeading = path.startsWith("/") ? path : "/" + path;
  return withLeading.endsWith("/") ? withLeading : withLeading + "/";
}

function generateId(prefix) {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return prefix + "-" + crypto.randomUUID();
  }
  return prefix + "-" + Math.random().toString(36).substring(2);
}

function required(name, value) {
  if (!value) {
    throw new Error(`config: missing ${name}`);
  }
  return value;
}

export const config = {
  appName: required("appName", injected.appName ?? dataset.appName),
  basePath: normaliseBasePath(injected.basePath ?? dataset.basePath ?? "/"),
  userId: injected.userId ?? dataset.userId ?? "demo-user",
  sessionId: injected.sessionId ?? dataset.sessionId ?? generateId("demo-session"),
};

export function getSessionId() {
  return config.sessionId;
}

export function generateNewSessionId() {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return "demo-session-" + crypto.randomUUID();
  }
  return "demo-session-" + Math.random().toString(36).substring(2);
}

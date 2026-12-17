import { describe, it, expect } from "vitest";

globalThis.window = {
  __LIVE_CONFIG__: {
    appName: "app",
    basePath: "demo",
    userId: "u",
    sessionId: "s",
  },
  location: { protocol: "https:", host: "example.com" },
};

const { getWebSocketUrl } = await import("../assets/js/websocket.js");

describe("getWebSocketUrl", () => {
  it("builds a wss URL with config and extra params", () => {
    const url = getWebSocketUrl({ foo: "bar" });
    expect(url).toBe(
      "wss://example.com/demo/run_live?appName=app&userId=u&sessionId=s&foo=bar"
    );
  });
});

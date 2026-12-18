import { describe, it, expect, beforeAll, vi } from "vitest";

const m = vi.hoisted(() => ({
  initUI: vi.fn(),
  addConsoleEntry: vi.fn(),
  addSystemMessage: vi.fn(),
  updateConnectionStatus: vi.fn(),
  setStatusConnecting: vi.fn(),
  config: { userId: "u", sessionId: "s", basePath: "/" },
  getSessionId: vi.fn(() => "s"),
  generateNewSessionId: vi.fn(() => "s2"),
  connectWebsocket: vi.fn((_url, opts) => {
    m.connectOpts = opts;
    return { readyState: 1 };
  }),
  getWebSocketUrl: vi.fn(() => "ws://example.com/run_live"),
  toggleAudioStreaming: vi.fn(() => Promise.resolve(true)),
  setWebsocket: vi.fn(),
  createLiveClient: vi.fn(() => ({ handleIncomingMessage: vi.fn(), sendMessage: vi.fn() })),
  sendJson: vi.fn(),
}));

vi.mock("./ui.js", () => ({
  initUI: m.initUI,
  addConsoleEntry: m.addConsoleEntry,
  addSystemMessage: m.addSystemMessage,
  updateConnectionStatus: m.updateConnectionStatus,
  setStatusConnecting: m.setStatusConnecting,
}));
vi.mock("./config.js", () => ({
  config: m.config,
  getSessionId: m.getSessionId,
  generateNewSessionId: m.generateNewSessionId,
}));
vi.mock("./websocket.js", () => ({
  connectWebsocket: m.connectWebsocket,
  getWebSocketUrl: m.getWebSocketUrl,
  sendJson: m.sendJson,
}));
vi.mock("./audio.js", () => ({
  toggleAudioStreaming: m.toggleAudioStreaming,
  setWebsocket: m.setWebsocket,
}));
vi.mock("./live-client.js", () => ({
  createLiveClient: m.createLiveClient,
}));

function makeEl(tag) {
  const el = {
    tagName: tag.toUpperCase(),
    children: [],
    attributes: {},
    style: {},
    setAttribute(k, v) {
      this.attributes[k] = String(v);
    },
    getAttribute(k) {
      return this.attributes[k] ?? null;
    },
    appendChild(c) {
      this.children.push(c);
      return c;
    },
    remove() {
      this.removed = true;
    },
    addEventListener() {},
    querySelector() {
      return null;
    },
  };
  return el;
}

// DOM mock must be in place before app.js is evaluated (its top-level code reads document).
globalThis.document = {
  getElementById: () => {
    const el = makeEl("div");
    el.style = { display: "none" };
    return el;
  },
  createElement: makeEl,
};

let clientConfig;
describe("app wiring", () => {
  beforeAll(async () => {
    await import("../app.js");
    const onOpen = m.connectOpts?.onOpen;
    if (typeof onOpen === "function") onOpen();
    await new Promise((resolve) => setTimeout(resolve, 600));
    clientConfig = m.createLiveClient.mock.calls[0]?.[0];
  });

  it("initializes UI, creates the live client, and connects the websocket", () => {
    expect(m.initUI).toHaveBeenCalledTimes(1);
    expect(m.createLiveClient).toHaveBeenCalledTimes(1);
    expect(m.connectWebsocket).toHaveBeenCalledTimes(1);
    expect(m.setWebsocket).toHaveBeenCalledTimes(1);
  });

  it("wires onFunctionResponse to a function", () => {
    expect(clientConfig).toBeDefined();
    expect(typeof clientConfig.onFunctionResponse).toBe("function");
  });

  it("sends an introduction prompt silently on open", () => {
    expect(m.sendJson).toHaveBeenCalledTimes(1);
    expect(m.sendJson).toHaveBeenCalledWith(
      { readyState: 1 },
      {
        content: {
          role: "user",
          parts: [{ text: "Briefly introduce yourself in one short sentence." }],
        },
      }
    );
  });
});

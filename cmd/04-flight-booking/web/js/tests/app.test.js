import { describe, it, expect, beforeEach, afterEach, vi } from "vitest";

const m = vi.hoisted(() => ({
  initUI: vi.fn(),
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

let handleFlightDetailsResponse;

function resetDocument() {
  globalThis.document = {
    getElementById: () => makeEl("div"),
    createElement: makeEl,
  };
}

beforeEach(async () => {
  m.addSystemMessage.mockClear();
  resetDocument();
  if (!handleFlightDetailsResponse) {
    const mod = await import("../app.js");
    handleFlightDetailsResponse = mod.handleFlightDetailsResponse;
  }
});

afterEach(() => {
  delete globalThis.document;
});

describe("handleFlightDetailsResponse", () => {
  it("ignores responses from other tools", () => {
    handleFlightDetailsResponse({ name: "tavily_search", response: { result: "x" } });
    expect(m.addSystemMessage).not.toHaveBeenCalled();
  });

  it("renders flights from a JSON string response", () => {
    const payload = {
      count: 2,
      message: "Found 2 flights from Singapore to London on Monday.",
      flights: [
        {
          flight_number: "SQ102",
          origin_code: "SIN",
          destination_code: "LHR",
          origin: "Singapore",
          destination: "London",
          departure_time: "23:55",
          arrival_time: "05:30",
          days_of_week: ["Monday", "Wednesday", "Friday", "Sunday"],
          price_economy_usd: 1798,
          price_business_usd: 6998,
        },
        {
          flight_number: "SQ318",
          origin_code: "SIN",
          destination_code: "LHR",
          origin: "Singapore",
          destination: "London",
          departure_time: "01:20",
          arrival_time: "07:00",
          days_of_week: ["Tuesday", "Thursday", "Saturday"],
          price_economy_usd: 1698,
          price_business_usd: 6598,
        },
      ],
    };
    handleFlightDetailsResponse({ name: "flightBookingTool", response: JSON.stringify(payload) });
    expect(m.addSystemMessage).toHaveBeenCalledTimes(1);
    const text = m.addSystemMessage.mock.calls[0][0];
    expect(text).toContain("SQ102");
    expect(text).toContain("SQ318");
    expect(text).toContain("Singapore → London");
    expect(text).toContain("$1798");
    expect(text).toContain("$6998");
  });

  it("unwraps .result wrapper", () => {
    const payload = {
      count: 1,
      message: "Found 1 flight.",
      flights: [
        {
          flight_number: "BA11",
          origin: "London",
          destination: "New York",
          departure_time: "21:00",
          arrival_time: "23:45",
          price_economy_usd: 549,
          price_business_usd: 2499,
        },
      ],
    };
    handleFlightDetailsResponse({ name: "flightBookingTool", response: { result: payload } });
    expect(m.addSystemMessage).toHaveBeenCalledTimes(1);
    const text = m.addSystemMessage.mock.calls[0][0];
    expect(text).toContain("BA11");
    expect(text).toContain("$549");
    expect(text).toContain("$2499");
  });

  it("handles object response directly", () => {
    const payload = {
      count: 1,
      message: "Found 1 flight.",
      flights: [
        {
          flight_number: "BA177",
          origin: "London",
          destination: "New York",
          departure_time: "14:30",
          arrival_time: "17:15",
          price_economy_usd: 599,
          price_business_usd: 2599,
        },
      ],
    };
    handleFlightDetailsResponse({ name: "flightBookingTool", response: payload });
    expect(m.addSystemMessage).toHaveBeenCalledTimes(1);
    const text = m.addSystemMessage.mock.calls[0][0];
    expect(text).toContain("BA177");
    expect(text).toContain("$599");
  });

  it("shows 'no flights found' message when count is 0", () => {
    const payload = {
      count: 0,
      message: "No flights found from Singapore to New York on Saturday.",
      flights: [],
    };
    handleFlightDetailsResponse({ name: "flightBookingTool", response: JSON.stringify(payload) });
    expect(m.addSystemMessage).toHaveBeenCalledTimes(1);
    expect(m.addSystemMessage.mock.calls[0][0]).toBe(
      "No flights found from Singapore to New York on Saturday."
    );
  });

  it("handles empty flights array", () => {
    const payload = { count: 0, message: "No flights found.", flights: [] };
    handleFlightDetailsResponse({ name: "flightBookingTool", response: payload });
    expect(m.addSystemMessage).toHaveBeenCalledTimes(1);
    expect(m.addSystemMessage.mock.calls[0][0]).toBe("No flights found.");
  });

  it("does not throw on invalid JSON", () => {
    expect(() => {
      handleFlightDetailsResponse({ name: "flightBookingTool", response: "not json" });
    }).not.toThrow();
    expect(m.addSystemMessage).not.toHaveBeenCalled();
  });

  it("ignores confirm responses from other tools", () => {
    handleFlightDetailsResponse({ name: "tavily_search", response: { booking_status: "flight confirmed", confirmation_code: "ADK-XK9M2P" } });
    expect(m.addSystemMessage).not.toHaveBeenCalled();
  });

  it("renders confirm success with confirmation code", () => {
    handleFlightDetailsResponse({
      name: "confirmFlightBookingTool",
      response: {
        booking_status: "flight confirmed",
        confirmation_code: "ADK-XK9M2P",
        flight_number: "SQ102",
        passengers: 2,
      },
    });
    expect(m.addSystemMessage).toHaveBeenCalledTimes(1);
    const text = m.addSystemMessage.mock.calls[0][0];
    expect(text).toContain("flight confirmed");
    expect(text).toContain("ADK-XK9M2P");
  });

  it("renders confirm error message", () => {
    handleFlightDetailsResponse({
      name: "confirmFlightBookingTool",
      response: {
        booking_status: "error: flight ZZ99 not found",
        confirmation_code: "",
        flight_number: "ZZ99",
        passengers: 1,
      },
    });
    expect(m.addSystemMessage).toHaveBeenCalledTimes(1);
    const text = m.addSystemMessage.mock.calls[0][0];
    expect(text).toContain("error: flight ZZ99 not found");
  });

  it("renders confirm from JSON string response", () => {
    handleFlightDetailsResponse({
      name: "confirmFlightBookingTool",
      response: JSON.stringify({
        booking_status: "flight confirmed",
        confirmation_code: "ADK-AB12CD",
        flight_number: "BA11",
        passengers: 1,
      }),
    });
    expect(m.addSystemMessage).toHaveBeenCalledTimes(1);
    const text = m.addSystemMessage.mock.calls[0][0];
    expect(text).toContain("flight confirmed");
    expect(text).toContain("ADK-AB12CD");
  });

  it("does not throw on invalid confirm JSON", () => {
    expect(() => {
      handleFlightDetailsResponse({ name: "confirmFlightBookingTool", response: "not json" });
    }).not.toThrow();
    expect(m.addSystemMessage).not.toHaveBeenCalled();
  });

  it("unwraps .result wrapper for confirm response", () => {
    handleFlightDetailsResponse({
      name: "confirmFlightBookingTool",
      response: {
        result: {
          booking_status: "flight confirmed",
          confirmation_code: "ADK-RESULT",
          flight_number: "SQ101",
          passengers: 3,
        },
      },
    });
    expect(m.addSystemMessage).toHaveBeenCalledTimes(1);
    const text = m.addSystemMessage.mock.calls[0][0];
    expect(text).toContain("flight confirmed");
    expect(text).toContain("ADK-RESULT");
  });
});

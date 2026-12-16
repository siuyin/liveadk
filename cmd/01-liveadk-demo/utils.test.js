import { describe, it, expect } from "vitest";
import { cleanCJKSpaces, formatTimestamp, sanitizeEventForDisplay } from "./static/js/utils.js";

describe("cleanCJKSpaces", () => {
  it("removes spaces between two CJK characters", () => {
    expect(cleanCJKSpaces("あ い")).toBe("あい");
  });

  it("preserves spaces around Latin text", () => {
    expect(cleanCJKSpaces("hello world")).toBe("hello world");
  });

  it("preserves spaces between CJK and Latin", () => {
    expect(cleanCJKSpaces("あ hello")).toBe("あ hello");
    expect(cleanCJKSpaces("hello あ")).toBe("hello あ");
  });

  it("handles multiple CJK characters", () => {
    expect(cleanCJKSpaces("あ い う")).toBe("あいう");
  });

  it("returns empty string for empty input", () => {
    expect(cleanCJKSpaces("")).toBe("");
  });
});

describe("formatTimestamp", () => {
  it("returns a string matching HH:MM:SS.mmm format", () => {
    const ts = formatTimestamp();
    expect(/^\d{2}:\d{2}:\d{2}\.\d{3}$/.test(ts)).toBe(true);
  });
});

describe("sanitizeEventForDisplay", () => {
  it("returns a deep clone without mutating the original", () => {
    const event = {
      content: {
        parts: [
          { text: "hello" },
          { inlineData: { mimeType: "audio/pcm", data: "AAAA" } },
        ],
      },
    };
    const sanitized = sanitizeEventForDisplay(event);
    expect(sanitized).not.toBe(event);
    expect(sanitized.content.parts[0]).toEqual({ text: "hello" });
    expect(event.content.parts[1].inlineData.data).toBe("AAAA");
  });

  it("replaces base64 audio data with byte-size summary", () => {
    const event = {
      content: {
        parts: [
          { inlineData: { mimeType: "audio/pcm", data: "AAAA" } },
        ],
      },
    };
    const sanitized = sanitizeEventForDisplay(event);
    expect(sanitized.content.parts[0].inlineData.data).toBe("(3 bytes)");
  });

  it("leaves non-audio parts unchanged", () => {
    const event = {
      content: {
        parts: [{ text: "hello" }],
      },
    };
    const sanitized = sanitizeEventForDisplay(event);
    expect(sanitized.content.parts[0]).toEqual({ text: "hello" });
  });

  it("handles events without content", () => {
    const event = { foo: "bar" };
    const sanitized = sanitizeEventForDisplay(event);
    expect(sanitized).toEqual({ foo: "bar" });
  });
});

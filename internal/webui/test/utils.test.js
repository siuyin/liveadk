import { describe, it, expect } from "vitest";
import { cleanCJKSpaces, sanitizeEventForDisplay, base64ToArray } from "../assets/js/utils.js";

describe("cleanCJKSpaces", () => {
  it("removes spaces between CJK characters", () => {
    expect(cleanCJKSpaces("あ い")).toBe("あい");
  });

  it("preserves spaces around Latin text", () => {
    expect(cleanCJKSpaces("hello world")).toBe("hello world");
    expect(cleanCJKSpaces("あ hello")).toBe("あ hello");
  });
});

describe("sanitizeEventForDisplay", () => {
  it("replaces base64 audio data with a byte-size summary", () => {
    const event = {
      content: { parts: [{ inlineData: { mimeType: "audio/pcm", data: "AAAA" } }] },
    };
    const sanitized = sanitizeEventForDisplay(event);
    expect(sanitized.content.parts[0].inlineData.data).toBe("(3 bytes)");
    expect(event.content.parts[0].inlineData.data).toBe("AAAA");
  });
});

describe("base64ToArray", () => {
  it("decodes base64 into bytes", () => {
    const bytes = new Uint8Array(base64ToArray("AQID"));
    expect(Array.from(bytes)).toEqual([1, 2, 3]);
  });
});

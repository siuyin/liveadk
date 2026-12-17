import { describe, it, expect } from "vitest";
import { summarizeEvent } from "../assets/js/events.js";

describe("summarizeEvent", () => {
  it("marks turn complete", () => {
    const meta = summarizeEvent({ turnComplete: true });
    expect(meta.summary).toBe("Turn Complete");
    expect(meta.emoji).toBe("✅");
    expect(meta.isAudioOnly).toBe(false);
  });

  it("describes text content", () => {
    const meta = summarizeEvent({
      content: { parts: [{ text: "hello" }] },
      author: "agent",
    });
    expect(meta.summary).toBe('Text: "hello"');
    expect(meta.emoji).toBe("💭");
    expect(meta.author).toBe("agent");
    expect(meta.hasAudio).toBe(false);
  });

  it("describes audio-only content", () => {
    const data = "A".repeat(4);
    const meta = summarizeEvent({
      content: { parts: [{ inlineData: { mimeType: "audio/pcm", data } }] },
    });
    expect(meta.hasAudio).toBe(true);
    expect(meta.isAudioOnly).toBe(true);
    expect(meta.summary).toBe("Audio Response: audio/pcm (3 bytes)");
    expect(meta.emoji).toBe("🔊");
  });

  it("describes usage metadata", () => {
    const meta = summarizeEvent({
      usageMetadata: { promptTokenCount: 1, candidatesTokenCount: 2, totalTokenCount: 3 },
    });
    expect(meta.summary).toContain("3 total");
    expect(meta.emoji).toBe("📊");
  });
});

// utils.js: Shared pure helpers for the ADK demo UI.

// CJK Unicode ranges: Hiragana, Katakana, Kanji, CJK Unified Ideographs, Fullwidth forms
const cjkPattern = /[\u3000-\u303f\u3040-\u309f\u30a0-\u30ff\u4e00-\u9faf\uff00-\uffef]/;

// Removes spaces between two CJK characters while preserving spaces around Latin text.
export function cleanCJKSpaces(text) {
  return text.replace(/(\S)\s+(?=\S)/g, (match, char1) => {
    const nextCharMatch = text.match(new RegExp(char1 + '\\s+(.)', 'g'));
    if (nextCharMatch && nextCharMatch.length > 0) {
      const char2 = nextCharMatch[0].slice(-1);
      if (cjkPattern.test(char1) && cjkPattern.test(char2)) {
        return char1;
      }
    }
    return match;
  });
}

// Returns a localized timestamp string for console entries.
export function formatTimestamp() {
  const now = new Date();
  return now.toLocaleTimeString('en-US', { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit', fractionalSecondDigits: 3 });
}

// Deep-clones an event and replaces large base64 audio data with a byte-size summary.
export function sanitizeEventForDisplay(event) {
  const sanitized = JSON.parse(JSON.stringify(event));

  if (sanitized.content && sanitized.content.parts) {
    sanitized.content.parts = sanitized.content.parts.map((part) => {
      if (part.inlineData && part.inlineData.data) {
        const byteSize = Math.floor(part.inlineData.data.length * 0.75);
        return {
          ...part,
          inlineData: {
            ...part.inlineData,
            data: `(${byteSize.toLocaleString()} bytes)`,
          },
        };
      }
      return part;
    });
  }

  return sanitized;
}

// Decodes a base64 string into an ArrayBuffer of raw bytes.
export function base64ToArray(base64) {
  const binary = atob(base64);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i);
  }
  return bytes.buffer;
}

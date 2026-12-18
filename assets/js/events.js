// events.js: Pure classification of incoming ADK events for the event console.

function truncate(text, max) {
  if (text.length > max) {
    return text.substring(0, max) + "...";
  }
  return text;
}

// Summarizes an ADK event into console display metadata.
export function summarizeEvent(adkEvent) {
  let summary = "Event";
  let emoji = "📨";
  let hasAudio = false;
  const author = adkEvent.author || "system";

  if (adkEvent.turnComplete) {
    summary = "Turn Complete";
    emoji = "✅";
  } else if (adkEvent.interrupted) {
    summary = "Interrupted";
    emoji = "⏸️";
  } else if (adkEvent.inputTranscription) {
    const text = adkEvent.inputTranscription.text || "";
    summary = `Input Transcription: "${truncate(text, 60)}"`;
    emoji = "📝";
  } else if (adkEvent.outputTranscription) {
    const text = adkEvent.outputTranscription.text || "";
    summary = `Output Transcription: "${truncate(text, 60)}"`;
    emoji = "📝";
  } else if (adkEvent.usageMetadata) {
    const usage = adkEvent.usageMetadata;
    const promptTokens = usage.promptTokenCount || 0;
    const responseTokens = usage.candidatesTokenCount || 0;
    const totalTokens = usage.totalTokenCount || 0;
    summary = `Token Usage: ${totalTokens.toLocaleString()} total (${promptTokens.toLocaleString()} prompt + ${responseTokens.toLocaleString()} response)`;
    emoji = "📊";
  } else if (adkEvent.content && adkEvent.content.parts) {
    const parts = adkEvent.content.parts;
    const hasText = parts.some((p) => p.text);
    hasAudio = parts.some((p) => p.inlineData);
    const hasExecutableCode = parts.some((p) => p.executableCode);
    const hasCodeExecutionResult = parts.some((p) => p.codeExecutionResult);

    if (hasExecutableCode) {
      const codePart = parts.find((p) => p.executableCode);
      if (codePart && codePart.executableCode) {
        const code = codePart.executableCode.code || "";
        const language = codePart.executableCode.language || "unknown";
        const truncated = truncate(code.replace(/\n/g, " "), 60);
        summary = `Executable Code (${language}): ${truncated}`;
        emoji = "💻";
      }
    }

    if (hasCodeExecutionResult) {
      const resultPart = parts.find((p) => p.codeExecutionResult);
      if (resultPart && resultPart.codeExecutionResult) {
        const outcome = resultPart.codeExecutionResult.outcome || "UNKNOWN";
        const output = resultPart.codeExecutionResult.output || "";
        const truncatedOutput = truncate(output.replace(/\n/g, " "), 60);
        summary = `Code Execution Result (${outcome}): ${truncatedOutput}`;
        emoji = outcome === "OUTCOME_OK" ? "✅" : "❌";
      }
    }

    if (hasText) {
      const textPart = parts.find((p) => p.text);
      if (textPart && textPart.text) {
        summary = `Text: "${truncate(textPart.text, 80)}"`;
        emoji = "💭";
      } else {
        summary = "Text Response";
        emoji = "💭";
      }
    }

    if (hasAudio) {
      const audioPart = parts.find((p) => p.inlineData);
      if (audioPart && audioPart.inlineData) {
        const mimeType = audioPart.inlineData.mimeType || "unknown";
        const dataLength = audioPart.inlineData.data ? audioPart.inlineData.data.length : 0;
        const byteSize = Math.floor(dataLength * 0.75);
        summary = `Audio Response: ${mimeType} (${byteSize.toLocaleString()} bytes)`;
        emoji = "🔊";
      } else {
        summary = "Audio Response";
        emoji = "🔊";
      }
    }
  }

  const parts = adkEvent.content && adkEvent.content.parts;
  const isAudioOnly = Boolean(
    parts &&
    parts.some((p) => p.inlineData) &&
    !parts.some((p) => p.text)
  );

  return { summary, emoji, author, hasAudio, isAudioOnly };
}

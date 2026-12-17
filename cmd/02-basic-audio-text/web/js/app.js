// app.js: Application orchestration for the LiveAgent demo.

import { initUI, addConsoleEntry, addSystemMessage, updateConnectionStatus, createMessageBubble, updateMessageBubble, appendMessage, scrollToBottom, setStatusConnecting } from "./ui.js";
import { sanitizeEventForDisplay, base64ToArray } from "./utils.js";
import { config } from "./config.js";
import { connectWebsocket, getWebSocketUrl, sendJson } from "./websocket.js";
import { handleInputTranscription, handleOutputTranscription, resetTranscriptionState, finalizeInputTranscription, getHasOutputTranscriptionInTurn } from "./transcription.js";
import { toggleAudioStreaming, setWebsocket as setAudioWebsocket, ensureAudioPlayerStarted, queueAudio, clearAudioBuffer } from "./audio.js";

const startBtn = document.getElementById("startBtn");
const textInput = document.getElementById("textInput");

initUI({
  messages: document.getElementById("messages"),
  badge: document.getElementById("badge"),
  consoleContent: document.getElementById("consoleContent"),
  showAudioEvents: document.getElementById("showAudioEvents"),
});

let websocket = null;
let currentMessageId = null;
let currentBubbleElement = null;
let lastAgentBubbleElement = null;
const RECONNECT_DELAY_MS = 5000;
let reconnectTimer = null;
let reconnectCountdown = null;

function clearReconnectTimers() {
  if (reconnectTimer) {
    clearTimeout(reconnectTimer);
    reconnectTimer = null;
  }
  if (reconnectCountdown) {
    clearInterval(reconnectCountdown);
    reconnectCountdown = null;
  }
}

// Connect WebSocket
function connect() {
  console.log("Running connect.");
  clearReconnectTimers();
  const wsUrl = getWebSocketUrl();
  setStatusConnecting();
  websocket = connectWebsocket(wsUrl, {
    onOpen: () => {
      clearReconnectTimers();
      updateConnectionStatus(true, "Connected");
      startBtn.disabled = false;
      startBtn.textContent = "🎤 Start Voice Session";
      addConsoleEntry("incoming", "WebSocket Connected", {
        userId: config.userId,
        sessionId: config.sessionId,
        url: wsUrl,
      }, "🔌", "system");
    },
    onMessage: (event) => {
      handleIncomingMessage(event.data);
    },
    onClose: (e) => {
      clearReconnectTimers();
      startBtn.disabled = true;
      let secondsRemaining = Math.round(RECONNECT_DELAY_MS / 1000);
      updateConnectionStatus(false, `Reconnecting in ${secondsRemaining}s…`);
      reconnectCountdown = setInterval(() => {
        secondsRemaining -= 1;
        if (secondsRemaining <= 0) {
          clearInterval(reconnectCountdown);
          reconnectCountdown = null;
          updateConnectionStatus(false, "Reconnecting…");
          return;
        }
        updateConnectionStatus(false, `Reconnecting in ${secondsRemaining}s…`);
      }, 1000);
      addConsoleEntry("error", "WebSocket Disconnected", {
        status: e.reason || "Connection closed",
        code: e.code,
        reconnecting: true,
        reconnectDelay: `${secondsRemaining} seconds`,
      }, "🔌", "system");
      reconnectTimer = setTimeout(connect, RECONNECT_DELAY_MS);
    },
    onError: (e) => {
      updateConnectionStatus(false, "Error");
      addConsoleEntry("error", "WebSocket Error", {
        error: e.type,
        message: "Connection error occurred",
      }, "⚠️", "system");
    },
  });
  setAudioWebsocket(websocket);
}

function handleIncomingMessage(data) {
  let adkEvent;
  try {
    adkEvent = JSON.parse(data);
  } catch (e) {
    console.error("Failed to parse ADK event:", e);
    return;
  }

  console.log("[AGENT TO CLIENT]", adkEvent);

  let eventSummary = "Event";
  let eventEmoji = "📨";
  const author = adkEvent.author || "system";

  if (adkEvent.turnComplete) {
    eventSummary = "Turn Complete";
    eventEmoji = "✅";
  } else if (adkEvent.interrupted) {
    eventSummary = "Interrupted";
    eventEmoji = "⏸️";
  } else if (adkEvent.inputTranscription) {
    const transcriptionText = adkEvent.inputTranscription.text || "";
    const truncated = transcriptionText.length > 60
      ? transcriptionText.substring(0, 60) + "..."
      : transcriptionText;
    eventSummary = `Input Transcription: "${truncated}"`;
    eventEmoji = "📝";
  } else if (adkEvent.outputTranscription) {
    const transcriptionText = adkEvent.outputTranscription.text || "";
    const truncated = transcriptionText.length > 60
      ? transcriptionText.substring(0, 60) + "..."
      : transcriptionText;
    eventSummary = `Output Transcription: "${truncated}"`;
    eventEmoji = "📝";
  } else if (adkEvent.usageMetadata) {
    const usage = adkEvent.usageMetadata;
    const promptTokens = usage.promptTokenCount || 0;
    const responseTokens = usage.candidatesTokenCount || 0;
    const totalTokens = usage.totalTokenCount || 0;
    eventSummary = `Token Usage: ${totalTokens.toLocaleString()} total (${promptTokens.toLocaleString()} prompt + ${responseTokens.toLocaleString()} response)`;
    eventEmoji = "📊";
  } else if (adkEvent.content && adkEvent.content.parts) {
    const hasText = adkEvent.content.parts.some((p) => p.text);
    const hasAudio = adkEvent.content.parts.some((p) => p.inlineData);
    const hasExecutableCode = adkEvent.content.parts.some((p) => p.executableCode);
    const hasCodeExecutionResult = adkEvent.content.parts.some((p) => p.codeExecutionResult);

    if (hasExecutableCode) {
      const codePart = adkEvent.content.parts.find((p) => p.executableCode);
      if (codePart && codePart.executableCode) {
        const code = codePart.executableCode.code || "";
        const language = codePart.executableCode.language || "unknown";
        const truncated = code.length > 60
          ? code.substring(0, 60).replace(/\n/g, " ") + "..."
          : code.replace(/\n/g, " ");
        eventSummary = `Executable Code (${language}): ${truncated}`;
        eventEmoji = "💻";
      }
    }

    if (hasCodeExecutionResult) {
      const resultPart = adkEvent.content.parts.find((p) => p.codeExecutionResult);
      if (resultPart && resultPart.codeExecutionResult) {
        const outcome = resultPart.codeExecutionResult.outcome || "UNKNOWN";
        const output = resultPart.codeExecutionResult.output || "";
        const truncatedOutput = output.length > 60
          ? output.substring(0, 60).replace(/\n/g, " ") + "..."
          : output.replace(/\n/g, " ");
        eventSummary = `Code Execution Result (${outcome}): ${truncatedOutput}`;
        eventEmoji = outcome === "OUTCOME_OK" ? "✅" : "❌";
      }
    }

    if (hasText) {
      const textPart = adkEvent.content.parts.find((p) => p.text);
      if (textPart && textPart.text) {
        const text = textPart.text;
        const truncated = text.length > 80
          ? text.substring(0, 80) + "..."
          : text;
        eventSummary = `Text: "${truncated}"`;
        eventEmoji = "💭";
      } else {
        eventSummary = "Text Response";
        eventEmoji = "💭";
      }
    }

    if (hasAudio) {
      const audioPart = adkEvent.content.parts.find((p) => p.inlineData);
      if (audioPart && audioPart.inlineData) {
        const mimeType = audioPart.inlineData.mimeType || "unknown";
        const dataLength = audioPart.inlineData.data ? audioPart.inlineData.data.length : 0;
        const byteSize = Math.floor(dataLength * 0.75);
        eventSummary = `Audio Response: ${mimeType} (${byteSize.toLocaleString()} bytes)`;
        eventEmoji = "🔊";
      } else {
        eventSummary = "Audio Response";
        eventEmoji = "🔊";
      }

      addConsoleEntry("incoming", eventSummary, sanitizeEventForDisplay(adkEvent), eventEmoji, author, true);
    }
  }

  const isAudioOnlyEvent = adkEvent.content && adkEvent.content.parts &&
    adkEvent.content.parts.some((p) => p.inlineData) &&
    !adkEvent.content.parts.some((p) => p.text);
  if (!isAudioOnlyEvent) {
    addConsoleEntry("incoming", eventSummary, sanitizeEventForDisplay(adkEvent), eventEmoji, author);
  }

  if (adkEvent.turnComplete === true) {
    resetTranscriptionState();
    updateConnectionStatus(true, "Connected");
    return;
  }

  if (adkEvent.interrupted === true) {
    clearAudioBuffer();
    resetTranscriptionState();
    return;
  }

  if (adkEvent.inputTranscription && adkEvent.inputTranscription.text) {
    handleInputTranscription(adkEvent);
  }

  if (adkEvent.outputTranscription && adkEvent.outputTranscription.text) {
    handleOutputTranscription(adkEvent);
  }

  if (adkEvent.content && adkEvent.content.parts) {
    const parts = adkEvent.content.parts;

    finalizeInputTranscription();

    for (const part of parts) {
      if (part.functionResponse) {
        console.log("Received function response:", part.functionResponse);
      }

      if (part.inlineData) {
        const mimeType = part.inlineData.mimeType;
        const data = part.inlineData.data;
        if (mimeType && mimeType.startsWith("audio/pcm")) {
          const arrayBuffer = base64ToArray(data);
          ensureAudioPlayerStarted();
          queueAudio(arrayBuffer);
        }
      }

      if (part.text) {
        if (part.thought) {
          continue;
        }

        if (!adkEvent.partial && getHasOutputTranscriptionInTurn()) {
          continue;
        }

        if (adkEvent.author === "system") {
          addSystemMessage(part.text);
          continue;
        }

        const isUser = (adkEvent.content.role === "user" || adkEvent.author === "user");

        if (currentMessageId == null || currentBubbleElement == null || currentBubbleElement.classList.contains("user") !== isUser) {
          currentMessageId = Math.random().toString(36).substring(7);
          currentBubbleElement = createMessageBubble(part.text, isUser, true);
          currentBubbleElement.id = currentMessageId;
          appendMessage(currentBubbleElement);
          if (!isUser) {
            lastAgentBubbleElement = currentBubbleElement;
          }
        } else {
          const existingText = currentBubbleElement.querySelector(".bubble-text").textContent;
          const cleanText = existingText.replace(/\.\.\.$/, "");
          updateMessageBubble(currentBubbleElement, cleanText + part.text, true);
        }

        scrollToBottom();
      }
    }
  }
}

// Send a text message
function sendMessage(message) {
  ensureAudioPlayerStarted();
  if (websocket && websocket.readyState === WebSocket.OPEN) {
    lastAgentBubbleElement = null;
    sendJson(websocket, {
      content: {
        role: "user",
        parts: [{ text: message }],
      },
    });
    addConsoleEntry("outgoing", "User Message: " + message, null, "💬", "user");

    const userBubble = createMessageBubble(message, true, false);
    appendMessage(userBubble);
    scrollToBottom();
    console.log("[CLIENT TO AGENT] " + message);
  }
}

// Text input handler
textInput.addEventListener("change", (e) => {
  const message = e.target.value.trim();
  if (message) {
    sendMessage(message);
    textInput.value = "";
  }
});

// Allow Enter key to send
textInput.addEventListener("keydown", (e) => {
  if (e.key === "Enter") {
    const message = e.target.value.trim();
    if (message) {
      sendMessage(message);
      textInput.value = "";
    }
  }
});

// Start / stop voice session
startBtn.addEventListener("click", async () => {
  if (startBtn.classList.contains("active")) {
    await toggleAudioStreaming();
    startBtn.classList.remove("active");
    startBtn.textContent = "🎤 Start Voice Session";
    updateConnectionStatus(true, "Connected");
    addSystemMessage("Audio streaming stopped");
    return;
  }

  try {
    const started = await toggleAudioStreaming();
    if (!started) {
      return;
    }
    startBtn.classList.add("active");
    startBtn.textContent = "⏹️ Stop Voice Session";
    updateConnectionStatus(true, "Listening...");
  } catch (error) {
    console.error("Failed to start audio:", error);
    addSystemMessage(`Failed to start audio: ${error.message}`);
  }
});

connect();

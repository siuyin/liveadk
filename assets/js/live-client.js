// live-client.js: Dispatches incoming ADK events and sends user messages.

import {
  addConsoleEntry,
  addSystemMessage,
  createMessageBubble,
  updateMessageBubble,
  updateConnectionStatus,
  appendMessage,
  scrollToBottom,
} from "./ui.js";
import { sanitizeEventForDisplay, base64ToArray } from "./utils.js";
import {
  handleInputTranscription,
  handleOutputTranscription,
  resetTranscriptionState,
  finalizeInputTranscription,
  getHasOutputTranscriptionInTurn,
} from "./transcription.js";
import { ensureAudioPlayerStarted, queueAudio, clearAudioBuffer } from "./audio.js";
import { sendJson } from "./websocket.js";
import { summarizeEvent } from "./events.js";

export function createLiveClient({ onFunctionResponse } = {}) {
  let currentMessageId = null;
  let currentBubbleElement = null;

  function addEventConsoleEntries(adkEvent, meta) {
    if (meta.hasAudio) {
      addConsoleEntry("incoming", meta.summary, sanitizeEventForDisplay(adkEvent), meta.emoji, meta.author, true);
    }
    if (!meta.isAudioOnly) {
      addConsoleEntry("incoming", meta.summary, sanitizeEventForDisplay(adkEvent), meta.emoji, meta.author);
    }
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

    addEventConsoleEntries(adkEvent, summarizeEvent(adkEvent));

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

    if (!adkEvent.content || !adkEvent.content.parts) {
      return;
    }

    finalizeInputTranscription();

    for (const part of adkEvent.content.parts) {
      if (part.functionResponse) {
        console.log("Received function response:", part.functionResponse);
        if (onFunctionResponse) {
          onFunctionResponse(part.functionResponse);
        }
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
        } else {
          const existingText = currentBubbleElement.querySelector(".bubble-text").textContent;
          const cleanText = existingText.replace(/\.\.\.$/, "");
          updateMessageBubble(currentBubbleElement, cleanText + part.text, true);
        }

        scrollToBottom();
      }
    }
  }

  function sendMessage(websocket, message) {
    ensureAudioPlayerStarted();
    if (!websocket || websocket.readyState !== WebSocket.OPEN) {
      return;
    }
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

  return { handleIncomingMessage, sendMessage };
}

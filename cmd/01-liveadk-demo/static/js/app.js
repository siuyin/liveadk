// app.js: Application orchestration for the ADK demo UI.

import { addConsoleEntry, addSystemMessage, updateConnectionStatus, createMessageBubble, createImageBubble, updateMessageBubble, appendMessage, scrollToBottom } from "./ui.js";
import { sanitizeEventForDisplay, base64ToArray } from "./utils.js";
import { connectWebsocket, getWebSocketUrl, sendJson, setWebsocket, audioBuffer } from "./websocket.js";
import { handleInputTranscription, handleOutputTranscription, resetTranscriptionState, finalizeInputTranscription, getHasOutputTranscriptionInTurn } from "./transcription.js";
import { toggleAudioStreaming, setWebsocket as setAudioWebsocket, ensureAudioPlayerStarted, getAudioPlayerNode } from "./audio.js";

const enableProactivityCheckbox = document.getElementById("enableProactivity");
const enableAffectiveDialogCheckbox = document.getElementById("enableAffectiveDialog");
const messageForm = document.getElementById("messageForm");
const messageInput = document.getElementById("message");
const startAudioButton = document.getElementById("startAudioButton");
const cameraButton = document.getElementById("cameraButton");
const streamVideoButton = document.getElementById("streamVideoButton");
const sendFileButton = document.getElementById("sendFileButton");
const fileInput = document.getElementById("fileInput");

let websocket = null;
let cameraStream = null;
let isVideoStreaming = false;
let videoStreamInterval = null;
let currentMessageId = null;
let currentBubbleElement = null;
let lastAgentBubbleElement = null;

// Wire RunConfig change listeners to reconnect
function handleRunConfigChange() {
  if (websocket && websocket.readyState === WebSocket.OPEN) {
    addSystemMessage("Reconnecting with updated settings...");
    addConsoleEntry("outgoing", "Reconnecting due to settings change", {
      proactivity: enableProactivityCheckbox.checked,
      affective_dialog: enableAffectiveDialogCheckbox.checked,
    }, "🔄", "system");
    websocket.close();
  }
}

if (enableProactivityCheckbox) {
  enableProactivityCheckbox.addEventListener("change", handleRunConfigChange);
}
if (enableAffectiveDialogCheckbox) {
  enableAffectiveDialogCheckbox.addEventListener("change", handleRunConfigChange);
}

// Connect WebSocket
function connect() {
  const wsUrl = getWebSocketUrl(
    enableProactivityCheckbox && enableProactivityCheckbox.checked,
    enableAffectiveDialogCheckbox && enableAffectiveDialogCheckbox.checked
  );
  websocket = connectWebsocket(wsUrl, {
    onOpen: () => {
      addSubmitHandler();
    },
    onMessage: (event) => {
      handleIncomingMessage(event.data);
    },
    onClose: () => {
      setTimeout(connect, 5000);
    },
  });
  setWebsocket(websocket);
  setAudioWebsocket(websocket);
}

function handleIncomingMessage(data) {
  const adkEvent = JSON.parse(data);
  console.log("[AGENT TO CLIENT] ", adkEvent);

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
    return;
  }

  if (adkEvent.interrupted === true) {
    if (websocket) {
      websocket.close();
    }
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
        if (part.functionResponse.name === "camera_toggle") {
          toggleVideoStreaming();
        }
      }

      if (part.inlineData) {
        const mimeType = part.inlineData.mimeType;
        const data = part.inlineData.data;
        if (mimeType && mimeType.startsWith("audio/pcm")) {
          const arrayBuffer = base64ToArray(data);
          ensureAudioPlayerStarted();
          const playerNode = getAudioPlayerNode();
          if (playerNode) {
            playerNode.port.postMessage(arrayBuffer);
          } else {
            audioBuffer.push(arrayBuffer);
          }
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
  }
}

function addSubmitHandler() {
  messageForm.onsubmit = (e) => {
    e.preventDefault();
    const message = messageInput.value.trim();
    if (message) {
      const userBubble = createMessageBubble(message, true, false);
      appendMessage(userBubble);
      scrollToBottom();
      messageInput.value = "";
      sendMessage(message);
      console.log("[CLIENT TO AGENT] " + message);
    }
    return false;
  };
}

// Camera handling

async function openCameraPreview() {
  try {
    cameraStream = await navigator.mediaDevices.getUserMedia({
      video: { width: { ideal: 768 }, height: { ideal: 768 }, facingMode: "user" },
    });
    const cameraPreview = document.getElementById("cameraPreview");
    cameraPreview.srcObject = cameraStream;
    document.getElementById("cameraModal").classList.add("show");
  } catch (error) {
    console.error("Error accessing camera:", error);
    addSystemMessage(`Failed to access camera: ${error.message}`);
    addConsoleEntry("error", "Camera access failed", { error: error.message, name: error.name }, "⚠️", "system");
  }
}

async function startVideoStream(videoElement) {
  try {
    cameraStream = await navigator.mediaDevices.getUserMedia({
      video: { width: { ideal: 768 }, height: { ideal: 768 }, facingMode: "user" },
    });
    videoElement.srcObject = cameraStream;
  } catch (error) {
    console.error("Error accessing camera for stream:", error);
    addSystemMessage(`Failed to access camera: ${error.message}`);
    addConsoleEntry("error", "Camera access failed", { error: error.message, name: error.name }, "⚠️", "system");
  }
}

function closeCameraPreview() {
  if (cameraStream) {
    cameraStream.getTracks().forEach((track) => track.stop());
    cameraStream = null;
  }
  if (isVideoStreaming) {
    clearInterval(videoStreamInterval);
    isVideoStreaming = false;
    streamVideoButton.textContent = "📹 Stream Video";
    streamVideoButton.classList.remove("active");
    addSystemMessage("Video streaming stopped");
  }
  const cameraPreview = document.getElementById("cameraPreview");
  cameraPreview.srcObject = null;
  document.getElementById("cameraModal").classList.remove("show");
}

function captureImageFromPreview() {
  if (!cameraStream) {
    addSystemMessage("No camera stream available");
    return;
  }
  try {
    const canvas = document.createElement("canvas");
    const cameraPreview = document.getElementById("cameraPreview");
    canvas.width = cameraPreview.videoWidth;
    canvas.height = cameraPreview.videoHeight;
    const context = canvas.getContext("2d");
    context.drawImage(cameraPreview, 0, 0, canvas.width, canvas.height);
    const imageDataUrl = canvas.toDataURL("image/jpeg", 0.85);
    const imageBubble = createImageBubble(imageDataUrl, true);
    appendMessage(imageBubble);
    scrollToBottom();
    canvas.toBlob((blob) => {
      const reader = new FileReader();
      reader.onloadend = () => {
        const base64data = reader.result.split(",")[1];
        sendImage(base64data);
      };
      reader.readAsDataURL(blob);
      addConsoleEntry("outgoing", `Image captured: ${blob.size} bytes (JPEG)`, {
        size: blob.size,
        type: "image/jpeg",
        dimensions: `${canvas.width}x${canvas.height}`,
      }, "📷", "user");
    }, "image/jpeg", 0.85);
    closeCameraPreview();
  } catch (error) {
    console.error("Error capturing image:", error);
    addSystemMessage(`Failed to capture image: ${error.message}`);
    addConsoleEntry("error", "Image capture failed", { error: error.message, name: error.name }, "⚠️", "system");
  }
}

function sendImage(base64Image, mimeType = "image/jpeg") {
  if (websocket && websocket.readyState === WebSocket.OPEN) {
    sendJson(websocket, {
      blob: { mime_type: mimeType, data: base64Image },
    });
    console.log(`[CLIENT TO AGENT] Sent image (${mimeType})`);
  }
}

function captureAndSendFrame() {
  if (!cameraStream) return;
  try {
    const canvas = document.createElement("canvas");
    const streamBubble = document.getElementById("streamPreviewBubble");
    const videoElement = streamBubble ? streamBubble.querySelector("video") : document.getElementById("cameraPreview");
    canvas.width = videoElement.videoWidth;
    canvas.height = videoElement.videoHeight;
    const context = canvas.getContext("2d");
    context.drawImage(videoElement, 0, 0, canvas.width, canvas.height);
    canvas.toBlob((blob) => {
      const reader = new FileReader();
      reader.onloadend = () => {
        const base64data = reader.result.split(",")[1];
        sendImage(base64data);
      };
      reader.readAsDataURL(blob);
    }, "image/jpeg", 0.6);
  } catch (error) {
    console.error("Error capturing video frame:", error);
  }
}

function toggleVideoStreaming() {
  if (isVideoStreaming) {
    clearInterval(videoStreamInterval);
    isVideoStreaming = false;
    streamVideoButton.textContent = "📹 Stream Video";
    streamVideoButton.classList.remove("active");
    addSystemMessage("Video streaming stopped");
    const streamBubble = document.getElementById("streamPreviewBubble");
    if (streamBubble) {
      streamBubble.removeAttribute("id");
    }
    if (cameraStream) {
      cameraStream.getTracks().forEach((track) => track.stop());
      cameraStream = null;
    }
  } else {
    const messageDiv = document.createElement("div");
    messageDiv.className = "message user";
    messageDiv.id = "streamPreviewBubble";
    const bubbleDiv = document.createElement("div");
    bubbleDiv.className = "bubble video-bubble";
    const video = document.createElement("video");
    video.className = "bubble-video";
    video.autoplay = true;
    video.playsInline = true;
    bubbleDiv.appendChild(video);
    messageDiv.appendChild(bubbleDiv);
    const messagesDiv = document.getElementById("messages");
    messagesDiv.appendChild(messageDiv);
    scrollToBottom();
    if (!cameraStream) {
      startVideoStream(video).then(() => {
        if (cameraStream) {
          startStreamingLoop();
        }
      });
    } else {
      video.srcObject = cameraStream;
      startStreamingLoop();
    }
  }
}

function startStreamingLoop() {
  isVideoStreaming = true;
  streamVideoButton.textContent = "⏹️ Stop Video";
  streamVideoButton.classList.add("active");
  addSystemMessage("Video streaming started");
  videoStreamInterval = setInterval(captureAndSendFrame, 1000);
}

// Event listeners
cameraButton.addEventListener("click", openCameraPreview);
streamVideoButton.addEventListener("click", toggleVideoStreaming);
document.getElementById("closeCameraModal").addEventListener("click", closeCameraPreview);
document.getElementById("cancelCamera").addEventListener("click", closeCameraPreview);
document.getElementById("captureImage").addEventListener("click", captureImageFromPreview);

sendFileButton.addEventListener("click", () => {
  fileInput.click();
});

fileInput.addEventListener("change", (event) => {
  const file = event.target.files[0];
  if (!file) return;
  const reader = new FileReader();
  reader.onloadend = () => {
    const base64data = reader.result.split(",")[1];
    const mimeType = file.type;
    const imageBubble = createImageBubble(reader.result, true);
    appendMessage(imageBubble);
    scrollToBottom();
    sendImage(base64data, mimeType);
    fileInput.value = "";
    addConsoleEntry("outgoing", `File sent: ${file.name} (${file.size} bytes)`, {
      name: file.name,
      size: file.size,
      type: mimeType,
    }, "📁", "user");
  };
  reader.readAsDataURL(file);
});

document.getElementById("cameraModal").addEventListener("click", (event) => {
  if (event.target === document.getElementById("cameraModal")) {
    closeCameraPreview();
  }
});

startAudioButton.addEventListener("click", () => {
  toggleAudioStreaming(startAudioButton);
});

connect();

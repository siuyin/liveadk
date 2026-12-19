// app.js: Application orchestration for the LiveAgent demo.

import { initUI, addConsoleEntry, addSystemMessage, updateConnectionStatus, setStatusConnecting } from "./ui.js";
import { config, getSessionId, generateNewSessionId } from "./config.js";
import { connectWebsocket, getWebSocketUrl, sendJson } from "./websocket.js";
import { toggleAudioStreaming, setWebsocket as setAudioWebsocket } from "./audio.js";
import { createLiveClient } from "./live-client.js";

const startBtn = document.getElementById("startBtn");
const textInput = document.getElementById("textInput");
const spinner = document.getElementById("spinner");

function main() {
  connect();
}

initUI({
  messages: document.getElementById("messages"),
  badge: document.getElementById("badge"),
  consoleContent: document.getElementById("consoleContent"),
  showAudioEvents: document.getElementById("showAudioEvents"),
});

const RECONNECT_DELAY_MS = 5000;
let websocket = null;
let reconnectTimer = null;
let reconnectCountdown = null;
//let introTimer = null;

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

function showSpinner() {
  if (!spinner) return;
  if (spinner.style.display !== "none") return;
  spinner.style.display = "flex";
}

function hideSpinner() {
  if (!spinner) return;
  if (spinner.style.display === "none") return;
  spinner.style.display = "none";
}

export function handleFlightDetailsResponse(fr) {
  const name = String(fr?.name || "");

  if (name === "flightBookingTool") {
    handleFlightSearchResponse(fr.response);
    return;
  }

  if (name === "confirmFlightBookingTool") {
    handleConfirmFlightBookingResponse(fr.response);
    return;
  }

  return;
}

function handleFlightSearchResponse(response) {
  let raw = response;
  if (raw && raw.result !== undefined) raw = raw.result;

  let payload;
  try {
    payload = typeof raw === "string" ? JSON.parse(raw) : raw;
  } catch (e) {
    console.error("Failed to parse flightBookingTool response:", e);
    return;
  }

  const { count = 0, message = "", flights = [] } = payload;

  if (!flights.length) {
    if (message) addSystemMessage(message);
    return;
  }

  const lines = [`${count} flight${count !== 1 ? "s" : ""} found:`];
  for (const f of flights) {
    lines.push(
      `${f.flight_number}: ${f.origin} → ${f.destination}, dep ${f.departure_time} arr ${f.arrival_time}, ` +
      `Economy $${f.price_economy_usd}, Business $${f.price_business_usd}`
    );
  }
  addSystemMessage(lines.join("\n"));
}

function handleConfirmFlightBookingResponse(response) {
  let raw = response;
  if (raw && raw.result !== undefined) raw = raw.result;

  let payload;
  try {
    payload = typeof raw === "string" ? JSON.parse(raw) : raw;
  } catch (e) {
    console.error("Failed to parse confirmFlightBookingTool response:", e);
    return;
  }

  const { booking_status = "", confirmation_code = "" } = payload;

  if (!booking_status) return;

  let text = booking_status;
  if (confirmation_code) {
    text += ` (Confirmation: ${confirmation_code})`;
  }
  addSystemMessage(text);
}

function isVoiceResponse(adkEvent) {
  if (!adkEvent || typeof adkEvent !== "object") return false;
  if (adkEvent.turnComplete === true) return false;
  if (adkEvent.interrupted === true) return false;
  if (adkEvent.author === "user") return false;
  if (!adkEvent.content || !Array.isArray(adkEvent.content.parts)) return false;
  return adkEvent.content.parts.some(
    (part) => part.inlineData && String(part.inlineData.mimeType || "").startsWith("audio/")
  );
}

const client = createLiveClient({
  onFunctionResponse: handleFlightDetailsResponse,
});

function handleOpen(wsUrl) {
  clearReconnectTimers();
  updateConnectionStatus(true, "Connected");
  startBtn.disabled = false;
  startBtn.textContent = "🎤 Start Voice Session";
  addConsoleEntry("incoming", "WebSocket Connected", {
    userId: config.userId,
    sessionId: getSessionId(),
    url: wsUrl,
  }, "🔌", "system");
}


function handleMessage(event) {
  let adkEvent;
  try {
    adkEvent = JSON.parse(event.data);
  } catch (e) {
    adkEvent = null;
  }
  if (adkEvent && adkEvent.inputTranscription) {
    showSpinner();
  }
  if (adkEvent && isVoiceResponse(adkEvent)) {
    hideSpinner();
  }
  if (adkEvent && adkEvent.turnComplete === true) {
    hideSpinner();
  }
  client.handleIncomingMessage(event.data);
}

function handleClose(e) {
  clearReconnectTimers();
  config.sessionId = generateNewSessionId();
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
}

function handleError(e) {
  updateConnectionStatus(false, "Error");
  addConsoleEntry("error", "WebSocket Error", {
    error: e.type,
    message: "Connection error occurred",
  }, "⚠️", "system");
}

// Connect WebSocket
function connect() {
  console.log("Running connect.");
  clearReconnectTimers();
  const wsUrl = getWebSocketUrl();
  setStatusConnecting();
  websocket = connectWebsocket(wsUrl, {
    onOpen: () => handleOpen(wsUrl),
    onMessage: (event) => handleMessage(event),
    onClose: (e) => handleClose(e),
    onError: (e) => handleError(e),
  });
  setAudioWebsocket(websocket);
}

// Send a text message
function sendMessage(message) {
  showSpinner();
  client.sendMessage(websocket, message);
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

main();

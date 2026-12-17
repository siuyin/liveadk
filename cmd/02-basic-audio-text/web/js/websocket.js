// websocket.js: WebSocket connection management.

import { addConsoleEntry, addSystemMessage, updateConnectionStatus } from "./ui.js";

export const userId = "demo-user";
export let sessionId = "demo-session-" + Math.random().toString(36).substring(7);
export let is_audio = false;
export let audioBuffer = [];
let websocketInstance = null;

export function setIsAudio(val) {
  is_audio = val;
}

export function setWebsocket(ws) {
  websocketInstance = ws;
}

export function getWebsocket() {
  return websocketInstance;
}

export function getWebSocketUrl(enableProactivity, enableAffectiveDialog) {
  const wsProtocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  const baseUrl = wsProtocol + "//" + window.location.host + "/run_live";
  const params = new URLSearchParams();
  params.append("appName", "basic-audio-text");
  params.append("userId", userId);
  params.append("sessionId", sessionId);
  if (enableProactivity) {
    params.append("proactivity", "true");
  }
  if (enableAffectiveDialog) {
    params.append("affective_dialog", "true");
  }
  const queryString = params.toString();
  return queryString ? baseUrl + "?" + queryString : baseUrl;
}

export function connectWebsocket(url, { onOpen, onMessage, onClose, onError }) {
  const websocket = new WebSocket(url);

  websocket.onopen = () => {
    console.log("WebSocket connection opened.");
    updateConnectionStatus(true);
    addSystemMessage("Connected to ADK streaming server");
    addConsoleEntry("incoming", "WebSocket Connected", {
      userId,
      sessionId,
      url,
    }, "🔌", "system");
    const sendButton = document.getElementById("sendButton");
    if (sendButton) {
      sendButton.disabled = false;
    }
    if (onOpen) onOpen();
  };

  websocket.onmessage = (event) => {
    if (onMessage) onMessage(event);
  };

  websocket.onclose = (e) => {
    console.log("WebSocket connection closed.", e);
    updateConnectionStatus(false);
    const sendButton = document.getElementById("sendButton");
    if (sendButton) {
      sendButton.disabled = true;
    }
    const reason = e.reason ? e.reason + " - " : "";
    addSystemMessage(`${reason}Connection closed. Reconnecting in 5 seconds...`);
    addConsoleEntry("error", "WebSocket Disconnected", {
      status: e.reason || "Connection closed",
      code: e.code,
      reconnecting: true,
      reconnectDelay: "5 seconds",
    }, "🔌", "system");
    if (onClose) onClose(e);
  };

  websocket.onerror = (e) => {
    console.log("WebSocket error: ", e);
    updateConnectionStatus(false);
    addConsoleEntry("error", "WebSocket Error", {
      error: e.type,
      message: "Connection error occurred",
    }, "⚠️", "system");
    if (onError) onError(e);
  };

  return websocket;
}

export function sendJson(ws, obj) {
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify(obj));
  }
}

export function sendBinary(ws, data) {
  if (ws && ws.readyState === WebSocket.OPEN) {
    ws.send(data);
  }
}

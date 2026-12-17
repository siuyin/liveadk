// websocket.js: WebSocket transport with no UI or DOM dependencies.

import { config, getSessionId } from "./config.js";

export function getWebSocketUrl(extraParams = {}) {
  const wsProtocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  const baseUrl = wsProtocol + "//" + window.location.host + config.basePath + "run_live";
  const params = new URLSearchParams({
    appName: config.appName,
    userId: config.userId,
    sessionId: getSessionId(),
    ...extraParams,
  });
  return baseUrl + "?" + params.toString();
}

export function connectWebsocket(url, { onOpen, onMessage, onClose, onError } = {}) {
  const websocket = new WebSocket(url);

  websocket.onopen = () => {
    console.log("WebSocket connection opened.");
    if (onOpen) onOpen();
  };

  websocket.onmessage = (event) => {
    if (onMessage) onMessage(event);
  };

  websocket.onclose = (e) => {
    console.log("WebSocket connection closed.", e);
    if (onClose) onClose(e);
  };

  websocket.onerror = (e) => {
    console.log("WebSocket error: ", e);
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

// audio.js: AudioWorklet management.

import { startAudioPlayerWorklet } from "./audio-player.js";
import { startAudioRecorderWorklet } from "./audio-recorder.js";
import { addConsoleEntry, addSystemMessage } from "./ui.js";
import { is_audio, setIsAudio, audioBuffer } from "./websocket.js";

let audioPlayerNode;
let audioPlayerContext;
let audioRecorderNode;
let audioRecorderContext;
let micStream;
let websocket;

export function setWebsocket(ws) {
  websocket = ws;
}

export function getAudioPlayerNode() {
  return audioPlayerNode;
}

export function setAudioPlayerNode(node, ctx) {
  audioPlayerNode = node;
  audioPlayerContext = ctx;
}

export function ensureAudioPlayerStarted() {
  if (!audioPlayerContext) {
    startAudioPlayerWorklet().then(([node, ctx]) => {
      audioPlayerNode = node;
      audioPlayerContext = ctx;
      while (audioBuffer.length > 0) {
        audioPlayerNode.port.postMessage(audioBuffer.shift());
      }
    });
  } else if (audioPlayerContext.state === "suspended") {
    audioPlayerContext.resume();
  }
}

export function startAudio() {
  ensureAudioPlayerStarted();
  return startAudioRecorderWorklet((pcmData) => {
    audioRecorderHandler(pcmData);
  }).then(([node, ctx, stream]) => {
    audioRecorderNode = node;
    audioRecorderContext = ctx;
    micStream = stream;
  });
}

export function stopAudio() {
  if (micStream) {
    micStream.getTracks().forEach((track) => track.stop());
    micStream = null;
  }
  if (audioPlayerNode) {
    audioPlayerNode.port.postMessage({ command: "endOfAudio" });
  }
  if (audioRecorderContext) {
    audioRecorderContext.close();
    audioRecorderContext = null;
  }
  setIsAudio(false);
}

export function toggleAudioStreaming(startAudioButton) {
  if (is_audio) {
    stopAudio();
    startAudioButton.textContent = "🎤 Start Voice";
    startAudioButton.classList.remove("active");
    addSystemMessage("Audio streaming stopped");
    addConsoleEntry("outgoing", "Audio Mode Disabled", { status: "Audio stopped" }, "🎤", "system");
    return Promise.resolve(false);
  }

  return startAudio().then(() => {
    setIsAudio(true);
    startAudioButton.textContent = "⏹️ Stop Voice";
    startAudioButton.classList.add("active");
    addSystemMessage("Audio mode enabled - you can now speak to the agent");
    addConsoleEntry("outgoing", "Audio Mode Enabled", {
      status: "Audio worklets started",
      message: "Microphone active - audio input will be sent to agent",
    }, "🎤", "system");
    return true;
  }).catch((error) => {
    console.error("Failed to start audio:", error);
    addSystemMessage(`Failed to start audio: ${error.message}`);
    setIsAudio(false);
    startAudioButton.textContent = "🎤 Start Voice";
    startAudioButton.classList.remove("active");
    addConsoleEntry("error", "Failed to enable audio mode", { error: error.message }, "⚠️", "system");
    return false;
  });
}

export function audioRecorderHandler(pcmData) {
  if (websocket && websocket.readyState === WebSocket.OPEN && is_audio) {
    websocket.send(pcmData);
    console.log("[CLIENT TO AGENT] Sent audio chunk: %s bytes", pcmData.byteLength);
  }
}

// audio.js: AudioWorklet management.

import { startAudioPlayerWorklet } from "./audio-player.js";
import { startAudioRecorderWorklet } from "./audio-recorder.js";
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

export function toggleAudioStreaming() {
  if (is_audio) {
    stopAudio();
    return Promise.resolve(false);
  }

  return startAudio().then(() => {
    setIsAudio(true);
    return true;
  });
}

export function audioRecorderHandler(pcmData) {
  if (websocket && websocket.readyState === WebSocket.OPEN && is_audio) {
    websocket.send(pcmData);
    console.log("[CLIENT TO AGENT] Sent audio chunk: %s bytes", pcmData.byteLength);
  }
}

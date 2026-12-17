// audio.js: AudioWorklet management.

import { startAudioPlayerWorklet } from "./audio-player.js";
import { startAudioRecorderWorklet } from "./audio-recorder.js";
import { sendBinary } from "./websocket.js";

let audioPlayerNode;
let audioPlayerContext;
let audioRecorderContext;
let micStream;
let websocket;
let isAudio = false;
const audioBuffer = [];

export function setWebsocket(ws) {
  websocket = ws;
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
    return;
  }
  if (audioPlayerContext.state === "suspended") {
    audioPlayerContext.resume();
  }
}

export function queueAudio(arrayBuffer) {
  if (audioPlayerNode) {
    audioPlayerNode.port.postMessage(arrayBuffer);
    return;
  }
  audioBuffer.push(arrayBuffer);
}

export function clearAudioBuffer() {
  audioBuffer.length = 0;
  if (audioPlayerNode) {
    audioPlayerNode.port.postMessage({ command: "endOfAudio" });
  }
}

export function startAudio() {
  ensureAudioPlayerStarted();
  return startAudioRecorderWorklet((pcmData) => {
    audioRecorderHandler(pcmData);
  }).then(([, ctx, stream]) => {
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
  isAudio = false;
}

export function toggleAudioStreaming() {
  if (isAudio) {
    stopAudio();
    return Promise.resolve(false);
  }

  return startAudio().then(() => {
    isAudio = true;
    return true;
  });
}

export function audioRecorderHandler(pcmData) {
  if (isAudio) {
    sendBinary(websocket, pcmData);
    console.log("[CLIENT TO AGENT] Sent audio chunk: %s bytes", pcmData.byteLength);
  }
}

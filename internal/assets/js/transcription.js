// transcription.js: Transcription bubble state management.

import { createMessageBubble, updateMessageBubble, appendMessage, scrollToBottom } from "./ui.js";
import { cleanCJKSpaces } from "./utils.js";

let currentInputTranscriptionId = null;
let currentInputTranscriptionElement = null;
let inputTranscriptionFinished = false;
let currentOutputTranscriptionId = null;
let currentOutputTranscriptionElement = null;
let hasOutputTranscriptionInTurn = false;

export function handleInputTranscription(adkEvent) {
  const transcriptionText = adkEvent.inputTranscription.text;
  const isFinished = adkEvent.inputTranscription.finished;

  if (!transcriptionText) {
    return;
  }

  if (inputTranscriptionFinished) {
    return;
  }

  if (currentInputTranscriptionId == null) {
    currentInputTranscriptionId = Math.random().toString(36).substring(7);
    const cleanedText = cleanCJKSpaces(transcriptionText);
    currentInputTranscriptionElement = createMessageBubble(cleanedText, true, !isFinished);
    currentInputTranscriptionElement.id = currentInputTranscriptionId;
    currentInputTranscriptionElement.classList.add("transcription");
    appendMessage(currentInputTranscriptionElement);
  } else if (currentOutputTranscriptionId == null) {
    if (isFinished) {
      const cleanedText = cleanCJKSpaces(transcriptionText);
      updateMessageBubble(currentInputTranscriptionElement, cleanedText, false);
    } else {
      const existingText = currentInputTranscriptionElement.querySelector(".bubble-text").textContent;
      const cleanText = existingText.replace(/\.\.\.$/, "");
      const accumulatedText = cleanCJKSpaces(cleanText + transcriptionText);
      updateMessageBubble(currentInputTranscriptionElement, accumulatedText, true);
    }
  }

  if (isFinished) {
    currentInputTranscriptionId = null;
    currentInputTranscriptionElement = null;
    inputTranscriptionFinished = true;
  }

  scrollToBottom();
}

export function handleOutputTranscription(adkEvent) {
  const transcriptionText = adkEvent.outputTranscription.text;
  const isFinished = adkEvent.outputTranscription.finished;
  hasOutputTranscriptionInTurn = true;

  if (!transcriptionText) {
    return;
  }

  if (currentInputTranscriptionId != null && currentOutputTranscriptionId == null) {
    currentInputTranscriptionId = null;
    currentInputTranscriptionElement = null;
    inputTranscriptionFinished = true;
  }

  if (currentOutputTranscriptionId == null) {
    currentOutputTranscriptionId = Math.random().toString(36).substring(7);
    currentOutputTranscriptionElement = createMessageBubble(transcriptionText, false, !isFinished);
    currentOutputTranscriptionElement.id = currentOutputTranscriptionId;
    currentOutputTranscriptionElement.classList.add("transcription");
    appendMessage(currentOutputTranscriptionElement);
  } else if (isFinished) {
    updateMessageBubble(currentOutputTranscriptionElement, transcriptionText, false);
  } else {
    const existingText = currentOutputTranscriptionElement.querySelector(".bubble-text").textContent;
    const cleanText = existingText.replace(/\.\.\.$/, "");
    updateMessageBubble(currentOutputTranscriptionElement, cleanText + transcriptionText, true);
  }

  if (isFinished) {
    currentOutputTranscriptionId = null;
    currentOutputTranscriptionElement = null;
  }

  scrollToBottom();
}

export function resetTranscriptionState() {
  currentInputTranscriptionId = null;
  currentInputTranscriptionElement = null;
  currentOutputTranscriptionId = null;
  currentOutputTranscriptionElement = null;
  inputTranscriptionFinished = false;
  hasOutputTranscriptionInTurn = false;
}

export function finalizeInputTranscription() {
  currentInputTranscriptionId = null;
  currentInputTranscriptionElement = null;
  inputTranscriptionFinished = true;
}

export function getHasOutputTranscriptionInTurn() {
  return hasOutputTranscriptionInTurn;
}

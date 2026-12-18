// ui.js: DOM rendering helpers with injected elements.

import { formatTimestamp } from "./utils.js";

let elements = {};

export function initUI(nextElements = {}) {
  elements = {
    messages: nextElements.messages ?? null,
    badge: nextElements.badge ?? null,
    consoleContent: nextElements.consoleContent ?? null,
    showAudioEvents: nextElements.showAudioEvents ?? null,
    streamPreview: nextElements.streamPreview ?? null,
  };
}

export function addConsoleEntry(type, content, data = null, emoji = null, author = null, isAudio = false) {
  const consoleContent = elements.consoleContent;
  if (!consoleContent) {
    return;
  }

  const showAudioEventsCheckbox = elements.showAudioEvents;
  if (isAudio && showAudioEventsCheckbox && !showAudioEventsCheckbox.checked) {
    return;
  }

  const entry = document.createElement("div");
  entry.className = `console-entry ${type}`;

  const header = document.createElement("div");
  header.className = "console-entry-header";

  const leftSection = document.createElement("div");
  leftSection.className = "console-entry-left";

  if (emoji) {
    const emojiIcon = document.createElement("span");
    emojiIcon.className = "console-entry-emoji";
    emojiIcon.textContent = emoji;
    leftSection.appendChild(emojiIcon);
  }

  const expandIcon = document.createElement("span");
  expandIcon.className = "console-expand-icon";
  expandIcon.textContent = data ? "▶" : "";

  const typeLabel = document.createElement("span");
  typeLabel.className = "console-entry-type";
  typeLabel.textContent = type === "outgoing" ? "↑ Upstream" : type === "incoming" ? "↓ Downstream" : "⚠ Error";

  leftSection.appendChild(expandIcon);
  leftSection.appendChild(typeLabel);

  if (author) {
    const authorBadge = document.createElement("span");
    authorBadge.className = "console-entry-author";
    authorBadge.textContent = author;
    authorBadge.setAttribute("data-author", author);
    leftSection.appendChild(authorBadge);
  }

  const timestamp = document.createElement("span");
  timestamp.className = "console-entry-timestamp";
  timestamp.textContent = formatTimestamp();

  header.appendChild(leftSection);
  header.appendChild(timestamp);

  const contentDiv = document.createElement("div");
  contentDiv.className = "console-entry-content";
  contentDiv.textContent = content;

  entry.appendChild(header);
  entry.appendChild(contentDiv);

  let jsonDiv = null;
  if (data) {
    jsonDiv = document.createElement("div");
    jsonDiv.className = "console-entry-json collapsed";
    const pre = document.createElement("pre");
    pre.textContent = JSON.stringify(data, null, 2);
    jsonDiv.appendChild(pre);
    entry.appendChild(jsonDiv);
    entry.classList.add("expandable");

    entry.addEventListener("click", () => {
      const isExpanded = !jsonDiv.classList.contains("collapsed");
      if (isExpanded) {
        jsonDiv.classList.add("collapsed");
        expandIcon.textContent = "▶";
        entry.classList.remove("expanded");
      } else {
        jsonDiv.classList.remove("collapsed");
        expandIcon.textContent = "▼";
        entry.classList.add("expanded");
      }
    });
  }

  consoleContent.appendChild(entry);
  consoleContent.scrollTop = consoleContent.scrollHeight;
}

export function clearConsole() {
  const consoleContent = elements.consoleContent;
  if (consoleContent) {
    consoleContent.innerHTML = "";
  }
}

export function updateConnectionStatus(connected, message) {
  const badge = elements.badge;
  if (!badge) {
    return;
  }
  badge.textContent = message || (connected ? "Connected" : "Disconnected");
}

export function setStatusConnecting() {
  const badge = elements.badge;
  if (badge) {
    badge.textContent = "Connecting…";
  }
}

export function createMessageBubble(text, isUser, isPartial = false) {
  const messageDiv = document.createElement("div");
  messageDiv.className = `message ${isUser ? "user" : "agent"}`;

  const bubbleDiv = document.createElement("div");
  bubbleDiv.className = "bubble";

  const textP = document.createElement("p");
  textP.className = "bubble-text";
  textP.textContent = text;

  if (isPartial && !isUser) {
    const typingSpan = document.createElement("span");
    typingSpan.className = "typing-indicator";
    textP.appendChild(typingSpan);
  }

  bubbleDiv.appendChild(textP);
  messageDiv.appendChild(bubbleDiv);

  return messageDiv;
}

export function createImageBubble(imageDataUrl, isUser) {
  const messageDiv = document.createElement("div");
  messageDiv.className = `message ${isUser ? "user" : "agent"}`;

  const bubbleDiv = document.createElement("div");
  bubbleDiv.className = "bubble image-bubble";

  const img = document.createElement("img");
  img.src = imageDataUrl;
  img.className = "bubble-image";
  img.alt = "Captured image";

  bubbleDiv.appendChild(img);
  messageDiv.appendChild(bubbleDiv);

  return messageDiv;
}

export function updateMessageBubble(element, text, isPartial = false) {
  const textElement = element.querySelector(".bubble-text");

  const existingIndicator = textElement.querySelector(".typing-indicator");
  if (existingIndicator) {
    existingIndicator.remove();
  }

  textElement.textContent = text;

  if (isPartial) {
    const typingSpan = document.createElement("span");
    typingSpan.className = "typing-indicator";
    textElement.appendChild(typingSpan);
  }
}

export function addSystemMessage(text) {
  const messageDiv = document.createElement("div");
  messageDiv.className = "system-message";
  messageDiv.textContent = text;
  appendMessage(messageDiv);
  scrollToBottom();
}

export function scrollToBottom() {
  const messagesDiv = elements.messages;
  if (!messagesDiv) {
    return;
  }
  messagesDiv.scrollTop = messagesDiv.scrollHeight;
}

export function appendMessage(element) {
  const messagesDiv = elements.messages;
  if (!messagesDiv) {
    return;
  }

  const placeholder = messagesDiv.querySelector(".placeholder");
  if (placeholder) {
    placeholder.remove();
  }

  const streamBubble = elements.streamPreview;
  if (streamBubble) {
    messagesDiv.insertBefore(element, streamBubble);
    return;
  }
  messagesDiv.appendChild(element);
}

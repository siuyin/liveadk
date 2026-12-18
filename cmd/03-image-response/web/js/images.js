export function getImageContainer() {
  return document.getElementById("image-disp");
}

export function getImageNotice() {
  return document.getElementById("image-notice");
}

export function setImageNoticeVisibility() {
  const container = getImageContainer();
  const notice = getImageNotice();
  if (!container || !notice) return;
  notice.style.display = container.querySelector(".image-link") ? "" : "none";
}

export function createImageLink(img) {
  const link = document.createElement("a");
  link.href = img.url;
  link.target = "_blank";
  link.rel = "noopener noreferrer";
  link.className = "image-link";

  const el = document.createElement("img");
  el.src = img.url;
  el.alt = img.description || "Image";
  el.className = "image-link__img";
  el.referrerPolicy = "no-referrer";

  link.appendChild(el);
  return link;
}

export function createImageSeparator() {
  const hr = document.createElement("hr");
  hr.className = "image-separator";
  return hr;
}

export function renderImages(images) {
  const container = getImageContainer();
  if (!container) return;
  const placeholder = container.querySelector(".placeholder");
  if (placeholder) placeholder.remove();
  if (container.children.length > 0) {
    container.appendChild(createImageSeparator());
  }
  for (const img of images) {
    container.appendChild(createImageLink(img));
  }
  setImageNoticeVisibility();
}

export function clearImages() {
  const container = getImageContainer();
  if (!container) return;
  container.innerHTML = '<p class="placeholder">No images yet...</p>';
  const notice = getImageNotice();
  if (notice) notice.style.display = "none";
}

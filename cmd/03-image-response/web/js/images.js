export function getImageContainer() {
  return document.getElementById("image-disp");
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

  link.appendChild(el);
  return link;
}

export function renderImages(images) {
  const container = getImageContainer();
  if (!container) return;
  const placeholder = container.querySelector(".placeholder");
  if (placeholder) placeholder.remove();
  for (const img of images) {
    container.appendChild(createImageLink(img));
  }
}

export function clearImages() {
  const container = getImageContainer();
  if (!container) return;
  container.innerHTML = '<p class="placeholder">No images yet...</p>';
}

export function renderImages(images) {
  const container = document.getElementById("image-disp");
  if (!container) return;
  const placeholder = container.querySelector(".placeholder");
  if (placeholder) placeholder.remove();
  for (const img of images) {
    const el = document.createElement("img");
    el.src = img.url;
    el.alt = img.description || "Image";
    el.style.maxWidth = "100%";
    el.style.maxHeight = "30vh";
    el.style.height = "auto";
    el.style.objectFit = "contain";
    el.style.display = "block";
    el.style.marginBottom = "var(--size-2)";
    el.style.borderRadius = "var(--radius-2)";
    container.appendChild(el);
  }
}

export function clearImages() {
  const container = document.getElementById("image-disp");
  if (!container) return;
  container.innerHTML = '<p class="placeholder">No images yet...</p>';
}

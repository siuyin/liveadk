import { describe, it, expect, beforeEach, afterEach } from "vitest";

function makeEl(tag) {
  let _innerHTML = "";
  const el = {
    tagName: tag.toUpperCase(),
    children: [],
    attributes: {},
    style: {},
    get innerHTML() {
      return _innerHTML;
    },
    set innerHTML(v) {
      _innerHTML = v;
      this.children = [];
    },
    setAttribute(k, v) {
      this.attributes[k] = String(v);
    },
    getAttribute(k) {
      return this.attributes[k] ?? null;
    },
    appendChild(c) {
      this.children.push(c);
      return c;
    },
    remove() {
      this.removed = true;
    },
    querySelector() {
      return null;
    },
    querySelectorAll() {
      return [];
    },
  };
  return el;
}

let container;
let placeholder;

function resetDocument() {
  container = makeEl("div");
  placeholder = makeEl("p");
  placeholder.setAttribute("class", "placeholder");
  container.querySelector = (sel) => (sel === ".placeholder" ? placeholder : null);
  globalThis.document = {
    getElementById: (id) => (id === "image-disp" ? container : null),
    createElement: (tag) => makeEl(tag),
  };
}

beforeEach(resetDocument);
afterEach(() => {
  delete globalThis.document;
});

describe("renderImages", () => {
  it("removes placeholder and adds nothing when given no images", async () => {
    const { renderImages } = await import("../images.js");
    renderImages([]);
    expect(container.children).toHaveLength(0);
    expect(placeholder.removed).toBe(true);
  });

  it("renders one clickable image link with target=_blank", async () => {
    const { renderImages } = await import("../images.js");
    renderImages([{ url: "https://example.com/img.jpg", description: "Eiffel Tower" }]);

    expect(container.children).toHaveLength(1);
    const link = container.children[0];
    expect(link.tagName).toBe("A");
    expect(link.href).toBe("https://example.com/img.jpg");
    expect(link.target).toBe("_blank");
    expect(link.rel).toBe("noopener noreferrer");

    expect(link.children).toHaveLength(1);
    const img = link.children[0];
    expect(img.tagName).toBe("IMG");
    expect(img.src).toBe("https://example.com/img.jpg");
    expect(img.alt).toBe("Eiffel Tower");

    expect(placeholder.removed).toBe(true);
  });

  it("falls back alt to 'Image' when description missing", async () => {
    const { renderImages } = await import("../images.js");
    renderImages([{ url: "https://example.com/x.png" }]);
    const img = container.children[0].children[0];
    expect(img.alt).toBe("Image");
  });

  it("appends images across calls (preserve append)", async () => {
    const { renderImages } = await import("../images.js");
    renderImages([{ url: "a.jpg" }]);
    renderImages([{ url: "b.jpg" }]);

    expect(container.children).toHaveLength(2);
    expect(container.children[0].href).toBe("a.jpg");
    expect(container.children[1].href).toBe("b.jpg");
  });
});

describe("clearImages", () => {
  it("restores the placeholder paragraph", async () => {
    const { renderImages, clearImages } = await import("../images.js");
    renderImages([{ url: "a.jpg" }]);
    expect(container.children).toHaveLength(1);

    clearImages();
    expect(container.innerHTML).toBe('<p class="placeholder">No images yet...</p>');
  });
});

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
    querySelectorAll(sel) {
      const cls = sel.startsWith(".") ? sel.slice(1) : null;
      return this.children.filter(
        (c) => (cls ? c.className === cls : c.tagName === sel.toUpperCase())
      );
    },
  };
  return el;
}

let container;
let placeholder;
let notice;

function resetDocument() {
  container = makeEl("div");
  placeholder = makeEl("p");
  placeholder.setAttribute("class", "placeholder");
  notice = makeEl("p");
  notice.setAttribute("id", "image-notice");
  notice.style.display = "none";
  container.querySelector = (sel) => {
    if (sel === ".placeholder") return placeholder;
    if (sel === ".image-link") return container.children.find((c) => c.className === "image-link") ?? null;
    return null;
  };
  globalThis.document = {
    getElementById: (id) => {
      if (id === "image-disp") return container;
      if (id === "image-notice") return notice;
      return null;
    },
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
    expect(img.referrerPolicy).toBe("no-referrer");

    expect(placeholder.removed).toBe(true);
  });

  it("falls back alt to 'Image' when description missing", async () => {
    const { renderImages } = await import("../images.js");
    renderImages([{ url: "https://example.com/x.png" }]);
    const img = container.children[0].children[0];
    expect(img.alt).toBe("Image");
  });

  it("hides the notice initially", async () => {
    const { renderImages } = await import("../images.js");
    renderImages([]);
    expect(notice.style.display).toBe("none");
  });

  it("shows the notice after rendering images", async () => {
    const { renderImages } = await import("../images.js");
    renderImages([{ url: "a.jpg" }]);
    expect(notice.style.display).toBe("");
  });

  it("appends images across calls (preserve append)", async () => {
    const { renderImages } = await import("../images.js");
    renderImages([{ url: "a.jpg" }]);
    renderImages([{ url: "b.jpg" }]);

    expect(container.children).toHaveLength(3);
    expect(container.children[0].tagName).toBe("A");
    expect(container.children[0].href).toBe("a.jpg");
    expect(container.children[1].tagName).toBe("HR");
    expect(container.children[2].tagName).toBe("A");
    expect(container.children[2].href).toBe("b.jpg");
  });

  it("inserts a separator between sets but not after the last set", async () => {
    const { renderImages } = await import("../images.js");
    renderImages([{ url: "a.jpg" }]);
    renderImages([{ url: "b.jpg" }]);

    const separators = container.querySelectorAll(".image-separator");
    expect(separators).toHaveLength(1);
    expect(separators[0].tagName).toBe("HR");

    renderImages([{ url: "c.jpg" }]);
    expect(container.querySelectorAll(".image-separator")).toHaveLength(2);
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

  it("hides the notice after clearing images", async () => {
    const { renderImages, clearImages } = await import("../images.js");
    renderImages([{ url: "a.jpg" }]);
    expect(notice.style.display).toBe("");

    clearImages();
    expect(notice.style.display).toBe("none");
  });
});

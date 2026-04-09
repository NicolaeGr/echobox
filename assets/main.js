import htmx from "htmx.org";
import Alpine from "alpinejs";
import { ModuleRegistry } from "./js/registry.js";
import "./js/alpine-player.js";

window.htmx = htmx;
window.Alpine = Alpine;
window.ModuleRegistry = ModuleRegistry;

Alpine.start();

async function mountNodes(container) {
  const elements = container.querySelectorAll("[data-modules]");
  for (const el of elements) {
    if (el.dataset.modulesLoaded) continue;
    // Mark as loading to prevent race condition if Alpine starts before mount is done
    el.dataset.modulesLoaded = "true";
    await ModuleRegistry.mount(el);
  }
}

function unmountNodes(container) {
  const elements = container.querySelectorAll("[data-modules]");
  for (const el of elements) {
    ModuleRegistry.unmount(el);
    delete el.dataset.modulesLoaded;
  }
}

document.addEventListener("htmx:beforeSwap", (event) => {
  if (event.target === document.body || document.body.contains(event.target)) {
    unmountNodes(event.target);
  }
});

document.addEventListener("htmx:afterSwap", (event) => {
  if (event.target === document.body || document.body.contains(event.target)) {
    mountNodes(event.target);
  }
  const title = event.detail.xhr?.getResponseHeader("X-Page-Title");
  if (title) {
    document.title = title;
  }
});

document.addEventListener("htmx:historyRestore", (event) => {
  mountNodes(document.body);
});

document.addEventListener("DOMContentLoaded", () => {
  mountNodes(document.body);
});

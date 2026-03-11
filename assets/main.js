import Alpine from "alpinejs";
import htmx from "htmx.org";

window.Alpine = Alpine;
Alpine.start();

window.htmx = htmx;

document.body.addEventListener("htmx:afterSwap", (event) => {
  Alpine.discoverUninitializedComponents(event.target);
});

function loadPage(url, target = "#app") {
  htmx.ajax("GET", url, { target });
  history.pushState(null, "", url);
}

window.addEventListener("popstate", () => {
  loadPage(location.pathname);
});

document.addEventListener("click", (e) => {
  const link = e.target.closest("a");
  if (!link || !link.hasAttribute("data-spa")) return;
  e.preventDefault();
  loadPage(link.href);
});

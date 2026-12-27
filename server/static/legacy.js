// Vite's fallback reads the unprefixed polyfill path from data-src.
// The v4.1.10 dynamic loader only sets src and applies the CDN prefix later.
if (item.attrs.id === "vite-legacy-polyfill") {
  childNode.setAttribute("data-src", item.attrs.src);
  // Browsers without modules never execute the module fallback in <head>.
  childNode.onload = function () {
    var entry = document.getElementById("vite-legacy-entry");
    if (entry && window.System && !window.__vite_is_modern_browser) {
      window.System.import(window.__dynamic_base__ + entry.getAttribute("data-src"));
    }
  };
}

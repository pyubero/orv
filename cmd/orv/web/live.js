// Keeps an open page up to date and switches themes. Everything else works without this file.
"use strict";

let changes;

function busy() {
  if (String(getSelection())) return true;
  if (document.activeElement.closest("main form")) return true;
  return [...document.querySelectorAll("main form")].some((form) => [...form.elements].some((field) => {
    if (["radio", "checkbox"].includes(field.type)) return field.checked !== field.defaultChecked;
    if (field.tagName === "SELECT") return false; // filters; nothing is lost
    return "defaultValue" in field && field.value !== field.defaultValue;
  }));
}

async function refresh(version) {
  const main = document.querySelector("main");
  if (version === main.dataset.version) return;
  const notice = document.getElementById("notice");
  // A page that came from a refused form can't be fetched again.
  if (busy() || main.querySelector("[role=alert]")) {
    notice.hidden = false;
    return;
  }
  const response = await fetch(location.href);
  const fresh = new DOMParser().parseFromString(await response.text(), "text/html");
  if (!fresh.querySelector("main")) return;
  if (busy()) { // typing began while the page was on its way
    notice.hidden = false;
    return;
  }
  const focused = document.activeElement.getAttribute("href");
  const open = [...document.querySelectorAll("main details")].map((details) => details.open);
  const scrolled = main.querySelector(".graph")?.scrollLeft;
  document.title = fresh.title;
  document.querySelector("nav").replaceWith(fresh.querySelector("nav"));
  document.documentElement.dataset.theme = document.getElementById("theme").value = fresh.documentElement.dataset.theme;
  main.replaceWith(fresh.querySelector("main"));
  document.querySelector(".graph")?.scrollTo(scrolled, 0);
  document.querySelectorAll("main details").forEach((details, i) => { details.open ||= open[i] ?? false; });
  if (focused) document.querySelector(`a[href="${CSS.escape(focused)}"]`)?.focus({ preventScroll: true });
  notice.hidden = true;
}

// Hidden tabs let go of their connection, because browsers allow only a few.
function listen() {
  changes?.close();
  if (document.hidden) return;
  changes = new EventSource(document.querySelector("main").dataset.changes);
  changes.onmessage = (event) => refresh(event.data).catch(() => {});
}

document.getElementById("theme").addEventListener("change", (event) => {
  document.documentElement.dataset.theme = event.target.value;
  document.cookie = `orv-theme=${event.target.value}; path=/; max-age=31536000; samesite=lax`;
});

document.addEventListener("visibilitychange", listen);
// Opening a file leaves the page as it is, but Firefox silently ends its connection.
document.addEventListener("submit", () => setTimeout(listen, 1000));
listen();

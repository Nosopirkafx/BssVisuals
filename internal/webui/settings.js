"use strict";

const pages = {
  home: ["Home", ""],
  "visuals/hud": ["HUD", "Manage the on-screen overlays and the yellow indicator."],
  "visuals/watermark": ["Watermark", ""],
  "visuals/buffs": ["Buffs", "Track Precise, Super Smoothie and other boosts during a run."],
  "tools/pre-farm": ["Pre-farm Check", "Get ready for a red or white pollen run."],
  "tools/crafting": ["Crafting Calculator", "See what materials you still need for your next item."],
  "config/profiles": ["Profiles", "Save and switch between setups."],
  "config/import-export": ["Import / Export", "Move a setup between devices or share it with someone else."],
};
const homePage = document.getElementById("home-page");
const editorPage = document.getElementById("editor-page");
const placeholder = document.getElementById("placeholder-page");
const categoryLinks = document.querySelectorAll("[data-category]");
const subnavs = document.querySelectorAll("[data-subnav]");

function navigate() {
  const requested = location.hash.slice(1);
  const route = Object.hasOwn(pages, requested) ? requested : "home";
  const [title, description] = pages[route];
  const category = route.split("/")[0];
  document.title = title + " · BSS Visuals";

  homePage.hidden = route !== "home";
  editorPage.hidden = route !== "visuals/watermark";
  placeholder.hidden = !description;
  document.getElementById("placeholder-title").textContent = title;
  document.getElementById("placeholder-description").textContent = description;

  for (const link of categoryLinks) {
    if (link.dataset.category === category) {
      link.setAttribute("aria-current", category === "home" ? "page" : "true");
    } else {
      link.removeAttribute("aria-current");
    }
  }
  for (const nav of subnavs) {
    nav.hidden = nav.dataset.subnav !== category;
    for (const link of nav.querySelectorAll("a")) {
      if (link.hash === "#" + route) link.setAttribute("aria-current", "page");
      else link.removeAttribute("aria-current");
    }
  }
}

const toggle = document.getElementById("visible");
const form = document.getElementById("watermark-form");
const text = document.getElementById("watermark-text");
const topOffset = document.getElementById("watermark-top");
const apply = document.getElementById("apply");
const exit = document.getElementById("exit");
const watermark = document.getElementById("watermark");
const sticker = document.getElementById("sticker");
const previewStatus = document.getElementById("preview-status");
const previewText = document.getElementById("preview-text");
const gameWindow = watermark.parentElement;
const status = document.getElementById("status");
const jsonHeaders = { "Content-Type": "application/json" };
let state = null;
let busy = false;
let exited = false;

function preview() {
  watermark.hidden = !state?.visible || exited;
  previewText.textContent = text.value.trim() || "Bss Visuals";
  gameWindow.style.paddingTop = Math.max(0, Math.min(240, topOffset.valueAsNumber || 0)) + "px";
  previewStatus.textContent = exited ? "Session ended" : state?.visible ? "Visible" : "Hidden";
}

function setFields() {
  toggle.checked = state.visible;
  text.value = state.text;
  topOffset.value = state.top;
}

function setBusy(value) {
  busy = value;
  for (const control of [toggle, text, topOffset, apply, exit]) {
    control.disabled = value || exited;
  }
}

async function load() {
  if (busy || exited) return;
  const draft = state && (text.value !== state.text || topOffset.valueAsNumber !== state.top);
  setBusy(true);
  try {
    const response = await fetch("/api/watermark");
    if (!response.ok) throw new Error();
    state = await response.json();
    if (draft) toggle.checked = state.visible;
    else setFields();
    if (state.sticker) {
      sticker.src = state.sticker;
      sticker.hidden = false;
    }
    status.textContent = "";
  } catch {
    exited = true;
    status.textContent = "BSS Visuals is disconnected. Launch it again while Roblox is open.";
  } finally {
    preview();
    setBusy(false);
  }
}

async function update(change, syncFields) {
  setBusy(true);
  status.textContent = "";
  try {
    const response = await fetch("/api/watermark", {
      method: "PUT",
      headers: jsonHeaders,
      body: JSON.stringify(change),
    });
    if (!response.ok) throw new Error((await response.text()).trim());
    state = await response.json();
    if (syncFields) setFields();
  } catch (error) {
    status.textContent = error.message === "Failed to fetch"
      ? "Could not update the watermark. Check that BSS Visuals is running."
      : error.message;
  } finally {
    toggle.checked = state.visible;
    preview();
    setBusy(false);
  }
}

toggle.addEventListener("change", () => update({ visible: toggle.checked }, false));
form.addEventListener("input", preview);
form.addEventListener("submit", (event) => {
  event.preventDefault();
  update({ text: text.value, top: topOffset.valueAsNumber }, true);
});

exit.addEventListener("click", async () => {
  setBusy(true);
  status.textContent = "";
  try {
    const response = await fetch("/api/exit", {
      method: "POST",
      headers: jsonHeaders,
      body: "{}",
    });
    if (!response.ok) throw new Error();
    exited = true;
    status.textContent = "BSS Visuals is closed. You can close this tab.";
  } catch {
    status.textContent = "Could not close BSS Visuals. You can exit from its console.";
  } finally {
    preview();
    setBusy(false);
  }
});

window.addEventListener("hashchange", navigate);
window.addEventListener("focus", load);
navigate();
load();

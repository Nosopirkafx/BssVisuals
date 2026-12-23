"use strict";

const pages = {
  home: ["Home", ""],
  "visuals/general": ["General", ""],
  "visuals/hud": ["HUD", ""],
  "visuals/watermark": ["Watermark", ""],
  "visuals/buffs": ["Buff Panel", ""],
  "tools/pre-farm": ["Pre-farm Check", "Get ready for a red or white pollen run."],
  "tools/crafting": ["Crafting Calculator", ""],
  config: ["Config", ""],
};
const homePage = document.getElementById("home-page");
const editorPage = document.getElementById("editor-page");
const placeholder = document.getElementById("placeholder-page");
const categoryLinks = document.querySelectorAll("[data-category]");
const subnavs = document.querySelectorAll("[data-subnav]");

let currentRoute;
const usageRoutes = new Set(["visuals/watermark", "visuals/buffs", "visuals/hud", "tools/crafting", "visuals/general", "config"]);

function navigate(trackUsage = false) {
  const legacyLibrary = location.hash === "#visuals/library";
  const hash = location.hash.slice(1);
  const requested = legacyLibrary ? "visuals/watermark" : hash.startsWith("config/") ? "config" : hash;
  const route = Object.hasOwn(pages, requested) ? requested : "home";
  if (trackUsage && route !== currentRoute && usageRoutes.has(route)) {
    fetch("/api/usage", {
      method: "POST",
      headers: jsonHeaders,
      body: JSON.stringify({ feature: route }),
    }).catch(() => {});
  }
  currentRoute = route;
  const [title, description] = pages[route];
  const category = route.split("/")[0];
  document.title = title + " · BSS Visuals";

  homePage.hidden = route !== "home";
  editorPage.hidden = route !== "visuals/watermark";
  if (legacyLibrary) imageLibrary.open = true;
  document.getElementById("general-page").hidden = route !== "visuals/general";
  document.getElementById("hud-page").hidden = route !== "visuals/hud";
  document.getElementById("buffs-page").hidden = route !== "visuals/buffs";
  document.getElementById("crafting-page").hidden = route !== "tools/crafting";
  document.getElementById("config-page").hidden = route !== "config";
  if (route === "config") refreshProfiles();
  placeholder.hidden = !description;
  document.getElementById("placeholder-title").textContent = title;
  document.getElementById("placeholder-description").textContent = description;

  for (const link of categoryLinks) {
    if (link.hasAttribute("aria-expanded")) link.setAttribute("aria-expanded", String(link.dataset.category === category));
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
const syncToggle = document.getElementById("roblox-sync-switch");
const syncStatus = document.getElementById("roblox-sync-status");
let syncBusy = false;
let syncPolling = false;
let syncRevision = 0;
window.bssRobloxSynced = false;

function showRobloxSync(sync) {
  const labels = {not_detected: "✕ Not detected", ready: "Ready to Sync", connecting: "Syncing…", synced: "✓ Synced", disconnecting: "Disconnecting…"};
  syncStatus.dataset.state = sync.status;
  syncStatus.textContent = sync.message || labels[sync.status] || labels.not_detected;
  syncToggle.checked = sync.status === "connecting" || sync.status === "synced";
  syncToggle.disabled = !["ready", "connecting", "synced"].includes(sync.status) || syncBusy;
  if (state) state.started = sync.started || 0;
  const active = sync.status === "synced";
  if (active !== window.bssRobloxSynced) {
    window.bssRobloxSynced = active;
    document.dispatchEvent(new Event("roblox-sync-change"));
  }
}

async function refreshRobloxSync() {
  if (syncBusy || syncPolling || exited) return;
  syncPolling = true;
  const revision = syncRevision;
  try {
    const response = await fetch("/api/roblox-sync");
    if (!response.ok) throw new Error();
    const sync = await response.json();
    if (!syncBusy && revision === syncRevision) showRobloxSync(sync);
  } catch {
    if (!syncBusy && revision === syncRevision) showRobloxSync({status: "not_detected", message: "Disconnected"});
  } finally { syncPolling = false; }
}

syncToggle.addEventListener("change", async () => {
  syncRevision++;
  syncBusy = true;
  syncToggle.disabled = true;
  try {
    const response = await fetch("/api/roblox-sync", {
      method:"PUT", headers:jsonHeaders, body:JSON.stringify({enabled:syncToggle.checked})
    });
    if (!response.ok) throw new Error((await response.text()).trim());
    const sync = await response.json();
    syncBusy = false;
    showRobloxSync(sync);
  } catch (error) {
    syncBusy = false;
    syncStatus.textContent = error.message || "Could not change Roblox Sync.";
    await refreshRobloxSync();
  }
});
const glow = document.getElementById("watermark-glow");
const buffEnabled = document.getElementById("buff-panel-enabled");
const buffStacks = document.getElementById("buff-panel-stacks");
const buffHideMaxStacks = document.getElementById("buff-panel-hide-max-stacks");
const buffChoices = [...document.querySelectorAll("[data-buff-choice]")];
const buffPresets = [...document.querySelectorAll("[data-buff-preset]")];

function buffSettings() {
  if (state?.buffPanel) return state.buffPanel;
  return {
    enabled: false,
    showStacks: false,
    hideMaxStacks: false,
    redBoost: false,
    focus: false,
    precision: true,
    stinger: false,
    bearMorph: false,
  };
}

function changeBuffSettings(change) {
  return update({ buffPanel: { ...buffSettings(), ...change } });
}
const form = document.getElementById("watermark-form");
const generalForm = document.getElementById("general-form");
const font = document.getElementById("visual-font");
const hudStyle = document.getElementById("hud-style");
const accent = document.getElementById("visual-accent");
const text = document.getElementById("watermark-text");
const scale = document.getElementById("watermark-scale");
const scaleValue = document.getElementById("watermark-scale-value");
const watermarkOpacity = document.getElementById("watermark-opacity");
const watermarkOpacityValue = document.getElementById("watermark-opacity-value");
const buffScale = document.getElementById("buff-scale");
const buffScaleValue = document.getElementById("buff-scale-value");
const buffOpacity = document.getElementById("buff-opacity");
const buffOpacityValue = document.getElementById("buff-opacity-value");
const hudScene = document.getElementById("hud-scene");
const hudWatermark = document.getElementById("hud-watermark");
const hudAnchor = hudWatermark.parentElement;
const hudPlacementStatus = document.getElementById("hud-placement-status");
const hudBuffs = document.getElementById("hud-buffs-preview");
const hudAnchors = { watermarkPosition: hudAnchor, buffPosition: hudBuffs.parentElement };
let hudReference;
let hudDrag;
let selectedHudOverlay = "watermarkPosition";
const hudCards = Object.fromEntries([...document.querySelectorAll("[data-hud-position]")].map(form => [form.dataset.hudPosition, form]));
const exit = document.getElementById("exit");
const openNative = document.getElementById("open-native");
const nativeStatus = document.getElementById("native-status");
const watermark = document.getElementById("watermark");
const blockList = document.getElementById("block-list");
const blockKind = document.getElementById("block-kind");
const addBlock = document.getElementById("add-block");
const images = document.getElementById("library-images");
const imageLibrary = document.getElementById("image-library");
const uploadImage = document.getElementById("upload-image");
const previewStatus = document.getElementById("preview-status");
const status = document.getElementById("status");
const profileFiles = document.getElementById("profile-files");
const openProfilesFolder = document.getElementById("open-profiles-folder");
const jsonHeaders = { "Content-Type": "application/json" };
let state = null;
let busy = false;
let exited = false;
let nativeOpening = false;
let editTimer = null;
const pendingEdits = new Set();
let blocks = [];
let libraryBusy = false;
let selectedBlock = "text";
const openBlockPicker = document.getElementById("open-block-picker");
const blockPicker = document.getElementById("block-picker");
const blockSettings = document.getElementById("block-settings");
const chooseBlockImage = document.getElementById("choose-block-image");
const moveBlockLeft = document.getElementById("move-block-left");
const moveBlockRight = document.getElementById("move-block-right");
const removeBlock = document.getElementById("remove-block");
const blockNames = {
  image: "Image",
  text: "Custom text",
  clock: "Local time",
  session: "Session time",
};

function setPicker(open) {
  blockPicker.hidden = !open;
  openBlockPicker.setAttribute("aria-expanded", String(open));
  if (open) blockKind.focus();
}

function drawBlockList() {
  const focusedKind = blockList.contains(document.activeElement) ? document.activeElement.dataset.kind : "";
  blockList.replaceChildren();
  for (const [index, kind] of blocks.entries()) {
    const row = document.createElement("li");
    const chip = document.createElement("button");
    chip.type = "button";
    chip.className = "block-chip";
    chip.dataset.kind = kind;
    chip.textContent = kind === "text" ? text.value.trim() || blockNames.text : blockNames[kind];
    chip.setAttribute("aria-pressed", String(kind === selectedBlock));
    chip.disabled = busy || exited;
    chip.draggable = !chip.disabled;
    chip.addEventListener("click", () => {
      selectedBlock = kind;
      if (kind === "image") imageLibrary.open = true;
      drawBlockList();
    });
    chip.addEventListener("dragstart", (event) => {
      event.dataTransfer.setData("application/x-bss-block", kind);
      event.dataTransfer.effectAllowed = "move";
    });
    row.addEventListener("dragover", (event) => {
      if (!event.dataTransfer.types.includes("application/x-bss-block")) return;
      event.preventDefault();
      event.dataTransfer.dropEffect = "move";
      row.classList.add("drop-target");
    });
    row.addEventListener("dragleave", (event) => {
      if (!row.contains(event.relatedTarget)) row.classList.remove("drop-target");
    });
    row.addEventListener("drop", (event) => {
      event.preventDefault();
      row.classList.remove("drop-target");
      const from = blocks.indexOf(event.dataTransfer.getData("application/x-bss-block"));
      if (!busy && from >= 0 && from !== index) moveBlock(from, index);
    });
    row.append(chip);
    blockList.append(row);
    if (kind === focusedKind && !chip.disabled) chip.focus();
  }

  for (const option of blockKind.options) option.disabled = !option.value || blocks.includes(option.value);
  if (!blockKind.value || blockKind.selectedOptions[0]?.disabled) {
    blockKind.value = Array.from(blockKind.options).find((option) => !option.disabled)?.value || "";
  }
  openBlockPicker.disabled = addBlock.disabled = busy || exited || !blockKind.value;
  const selected = blocks.indexOf(selectedBlock);
  blockSettings.hidden = selected < 0;
  document.getElementById("selected-block-title").textContent = blockNames[selectedBlock] || "";
  text.required = blocks.includes("text");
  text.hidden = selectedBlock !== "text";
  document.querySelector('label[for="watermark-text"]').hidden = text.hidden;
  chooseBlockImage.hidden = selectedBlock !== "image";
  moveBlockLeft.disabled = busy || exited || selected <= 0;
  moveBlockRight.disabled = busy || exited || selected < 0 || selected === blocks.length - 1;
  removeBlock.disabled = busy || exited || selected < 0;
}

function moveBlock(from, to) {
  const [block] = blocks.splice(from, 1);
  blocks.splice(to, 0, block);
  refreshBlocks();
}

function refreshBlocks() {
  update({ blocks });
}

async function loadLibrary(change, remove) {
  if (libraryBusy || exited) return;
  libraryBusy = true;
  uploadImage.disabled = true;
  for (const control of images.querySelectorAll("button, input")) control.disabled = true;
  try {
    const address = remove ? "/api/library?id=" + encodeURIComponent(remove) : "/api/library";
    const response = await fetch(address, remove ? {
      method: "DELETE", headers: jsonHeaders,
    } : change ? {
      method: "PUT", headers: jsonHeaders, body: JSON.stringify(change),
    } : {});
    if (!response.ok) throw new Error((await response.text()).trim());
    const library = await response.json();
    if (state) {
      state.sticker = library.sticker;
      preview();
    }
    images.replaceChildren();
    for (const item of library.images || []) {
      const card = document.createElement("div");
      card.className = "library-card";
      const image = document.createElement("img");
      image.src = item.src;
      image.alt = "";
      const name = document.createElement("strong");
      name.textContent = item.name;
      const use = document.createElement("button");
      use.type = "button";
      use.textContent = library.pinned === item.id ? "Selected" : "Use image";
      const selected = library.pinned === item.id;
      use.disabled = selected;
      card.classList.toggle("is-selected", selected);
      use.addEventListener("click", () => loadLibrary({ id: item.id, pin: true }));
      const removeImage = document.createElement("button");
      removeImage.type = "button";
      removeImage.textContent = "Remove";
      removeImage.setAttribute("aria-label", "Remove " + item.name);
      removeImage.addEventListener("click", () => loadLibrary(null, item.id));
      const actions = document.createElement("div");
      actions.className = "library-card-actions";
      actions.append(use, removeImage);
      card.append(image, name, actions);
      images.append(card);
    }
    status.textContent = "";
  } catch (error) {
    status.textContent = error.message;
    for (const control of images.querySelectorAll("button, input")) control.disabled = false;
  } finally {
    libraryBusy = false;
    uploadImage.disabled = exited;
  }
}

function buffPreviewScale() {
  return buffScale.valueAsNumber * (hudReference?.buffBaseScale ?? 100) / 10000;
}

function overlaySize(key) {
  const anchor = hudAnchors[key];
  if (key === "buffPosition") {
    const scaleFactor = buffPreviewScale();
    return { w: Math.round(hudReference.buffWidth * scaleFactor), h: Math.round(hudReference.buffRowHeight * scaleFactor) * Math.max(1, [...hudBuffs.children].filter(row => !row.hidden).length) };
  }
  return { w: anchor.offsetWidth || 172, h: anchor.offsetHeight || 38 };
}

function allowedHudPosition(x, y, { w, h }) {
  const { width, height, zones } = hudReference;
  return Number.isInteger(x) && Number.isInteger(y) && x >= 0 && y >= 0 &&
    x + w <= width && y + h <= height &&
    !zones.some(z => x < z.right && x + w > z.left && y < z.bottom && y + h > z.top);
}

function resolvedHudPosition(key) {
  const { width, height, zones } = hudReference;
  const size = overlaySize(key);
  const preset = key === "buffPosition" ? { x: Math.floor(width / 2), y: Math.floor(height / 2) } : {
    x: Math.floor((width - size.w) / 2),
    y: state?.bottom ? height - 150 - size.h : state?.top ?? 100,
    centerX: true,
  };
  const proposal = state?.[key]?.custom ? { ...state[key] } : preset;
  if (proposal.centerX) proposal.x = Math.floor((width - size.w) / 2);
  const x = Math.max(0, Math.min(width - size.w, proposal.x));
  const y = Math.max(0, Math.min(height - size.h, proposal.y));
  const xs = [x], ys = [y];
  for (const z of zones) {
    xs.push(z.left - size.w, z.right);
    ys.push(z.top - size.h, z.bottom);
  }
  let best = { x, y };
  let bestDistance = Infinity;
  let bestCentered = false;
  for (const py of ys) {
    for (const px of xs) {
      const distance = (px - x) ** 2 + (py - y) ** 2;
      const centered = Boolean(proposal.centerX && px === x);
      if ((centered && !bestCentered || centered === bestCentered && distance < bestDistance) && allowedHudPosition(px, py, size)) {
        best = { x: px, y: py };
        bestDistance = distance;
        bestCentered = centered;
      }
    }
  }
  return best;
}

function plotHudPosition(key, point, invalid = false) {
  const anchor = hudAnchors[key];
  anchor.style.left = (point.x / hudReference.width * 100) + "%";
  anchor.style.top = (point.y / hudReference.height * 100) + "%";
  anchor.toggleAttribute("data-invalid", invalid);
}

function showHudPlacementStatus(message, invalid = false) {
  hudPlacementStatus.textContent = message;
  hudPlacementStatus.toggleAttribute("data-invalid", invalid);
}

function refreshHudEditor() {
  if (!hudReference) return;
  for (const [key, anchor] of Object.entries(hudAnchors)) {
    const card = hudCards[key];
    const selected = key === selectedHudOverlay;
    anchor.setAttribute("aria-pressed", String(selected));
    card.toggleAttribute("data-selected", selected);
    if (key === hudDrag?.key) continue;
    const point = resolvedHudPosition(key);
    plotHudPosition(key, point);
    if (document.activeElement !== card.elements.x && document.activeElement !== card.elements.y) {
      card.elements.x.value = point.x;
      card.elements.y.value = point.y;
    }
  }
}

function updateHudPreviewGeometry() {
  const size = scale.valueAsNumber;
  scaleValue.value = (size / 100).toFixed(2) + "×";
  scale.setAttribute("aria-valuetext", size + "%");
  watermark.style.zoom = hudWatermark.style.zoom = size / 100;
  watermarkOpacityValue.value = watermarkOpacity.value + "%";
  watermarkOpacity.setAttribute("aria-valuetext", watermarkOpacity.value + "%");
  watermark.style.opacity = hudWatermark.style.opacity = watermarkOpacity.valueAsNumber / 100;
  buffScaleValue.value = (buffScale.valueAsNumber / 100).toFixed(2) + "×";
  buffScale.setAttribute("aria-valuetext", buffScale.value + "%");
  hudBuffs.style.zoom = buffPreviewScale();
  buffOpacityValue.value = buffOpacity.value + "%";
  buffOpacity.setAttribute("aria-valuetext", buffOpacity.value + "%");
  hudBuffs.style.opacity = buffOpacity.valueAsNumber / 100;
  hudBuffs.classList.toggle("bss-style", Boolean(state?.bssStyle));
  const buffs = buffSettings();
  const configured = buffChoices.some(choice => buffs[choice.dataset.buffChoice]);
  for (const row of hudBuffs.children) {
    row.hidden = configured ? !buffs[row.dataset.buff] : row.dataset.buff !== "precision";
    if (!row.hasAttribute("data-stacks")) continue;
    const show = buffs.showStacks && !(buffs.hideMaxStacks && row.dataset.stacks === "10");
    row.querySelector(".hud-buff-separator").hidden = !show;
    row.querySelector(".hud-buff-stack").hidden = !show;
  }
  refreshHudEditor();
}

const hudResize = new ResizeObserver(() => {
  if (!hudReference || !hudScene.clientWidth) return;
  hudScene.style.setProperty("--hud-preview-scale", hudScene.clientWidth / hudReference.width);
  refreshHudEditor();
});
hudResize.observe(hudScene);
hudResize.observe(hudAnchor);

async function saveHudPosition(key, point) {
  if (busy || exited || !hudReference) return;
  if (!allowedHudPosition(point.x, point.y, overlaySize(key))) {
    showHudPlacementStatus("The overlay must fit outside the red zones.", true);
    refreshHudEditor();
    return;
  }
  showHudPlacementStatus("Saving position…");
  const centerX = point.x === Math.floor((hudReference.width - overlaySize(key).w) / 2);
  const saved = await update({ [key]: { custom: true, x: point.x, y: point.y, centerX } });
  showHudPlacementStatus(saved ? "Position saved." : "Could not save this position.", !saved);
}

async function loadHudReference() {
  try {
    const response = await fetch("/api/hud-layout");
    if (!response.ok) throw new Error();
    hudReference = await response.json();
    const { width, height, zones } = hudReference;
    hudScene.style.setProperty("--hud-preview-scale", hudScene.clientWidth / width);
    document.getElementById("hud-zones").replaceChildren(...zones.map(z => {
      const region = document.createElement("span");
      region.className = "hud-zone";
      region.style.left = z.left / width * 100 + "%";
      region.style.top = z.top / height * 100 + "%";
      region.style.width = (z.right - z.left) / width * 100 + "%";
      region.style.height = (z.bottom - z.top) / height * 100 + "%";
      return region;
    }));
    updateHudPreviewGeometry();
    setHudEditorDisabled(busy);
  } catch {
    showHudPlacementStatus("Could not load the HUD reference layout.", true);
  }
}

function setHudEditorDisabled(value) {
  for (const control of Object.values(hudCards).flatMap(card => [card.elements.x, card.elements.y])) {
    control.disabled = value || exited || !state || !hudReference;
  }
}

for (const [key, anchor] of Object.entries(hudAnchors)) {
  anchor.addEventListener("pointerdown", event => {
    if (event.button !== 0 || busy || exited || !state || !hudReference || hudDrag) return;
    event.preventDefault();
    selectedHudOverlay = key;
    anchor.focus();
    refreshHudEditor();
    const point = resolvedHudPosition(key);
    hudDrag = { key, pointer: event.pointerId, startX: event.clientX, startY: event.clientY, point, origin: point };
    anchor.setPointerCapture(event.pointerId);
  });
  anchor.addEventListener("pointermove", event => {
    if (hudDrag?.pointer !== event.pointerId || hudDrag.key !== key) return;
    const rect = hudScene.getBoundingClientRect();
    const { width, height } = hudReference;
    const size = overlaySize(key);
    let x = Math.round(hudDrag.origin.x + (event.clientX - hudDrag.startX) * width / rect.width);
    let y = Math.round(hudDrag.origin.y + (event.clientY - hudDrag.startY) * height / rect.height);
    const centerX = Math.floor((width - size.w) / 2);
    const centerY = Math.floor((height - size.h) / 2);
    if (Math.abs(x - centerX) <= 14) x = centerX;
    if (Math.abs(y - centerY) <= 14) y = centerY;
    hudDrag.point = { x, y };
    hudCards[key].elements.x.value = x;
    hudCards[key].elements.y.value = y;
    const invalid = !allowedHudPosition(x, y, size);
    plotHudPosition(key, hudDrag.point, invalid);
    showHudPlacementStatus(invalid ? "Protected area or outside the screen." : "Release to save this position.", invalid);
  });
  anchor.addEventListener("pointerup", event => {
    if (hudDrag?.pointer !== event.pointerId || hudDrag.key !== key) return;
    const { point, origin } = hudDrag;
    hudDrag = null;
    if (point.x !== origin.x || point.y !== origin.y) saveHudPosition(key, point);
    else refreshHudEditor();
  });
  anchor.addEventListener("lostpointercapture", event => {
    if (hudDrag?.pointer !== event.pointerId || hudDrag.key !== key) return;
    hudDrag = null;
    refreshHudEditor();
  });
  anchor.addEventListener("keydown", event => {
    if (busy || exited || !state || !hudReference) return;
    const delta = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[event.key];
    if (!delta && event.key !== "Enter" && event.key !== " ") return;
    event.preventDefault();
    selectedHudOverlay = key;
    refreshHudEditor();
    if (delta) {
      const point = resolvedHudPosition(key);
      const step = event.shiftKey ? 10 : 1;
      saveHudPosition(key, { x: point.x + step * delta[0], y: point.y + step * delta[1] });
    }
  });
}

for (const [key, card] of Object.entries(hudCards)) {
  function commitCoordinates() {
    if (!state || !hudReference || busy || exited || hudDrag) return;
    const point = { x: card.elements.x.valueAsNumber, y: card.elements.y.valueAsNumber };
    const displayed = resolvedHudPosition(key);
    if (point.x !== displayed.x || point.y !== displayed.y) saveHudPosition(key, point);
  }
  card.addEventListener("focusin", () => {
    selectedHudOverlay = key;
    refreshHudEditor();
  });
  card.addEventListener("focusout", event => {
    if (!card.contains(event.relatedTarget) && card.checkValidity()) commitCoordinates();
  });
  card.addEventListener("keydown", event => {
    if (event.key !== "Enter") return;
    event.preventDefault();
    if (card.reportValidity()) commitCoordinates();
  });
  card.addEventListener("submit", event => {
    event.preventDefault();
    commitCoordinates();
  });
}
loadHudReference();

function preview() {
  document.documentElement.dataset.font = state?.font || "inter";
  document.documentElement.dataset.accent = state?.accent || "honey";
  font.value = state?.font || "inter";
  hudStyle.value = state?.bssStyle ? "bss" : "color";
  accent.value = state?.accent || "honey";
  glow.checked = state?.glow || false;
  const buffs = buffSettings();
  buffEnabled.checked = buffs.enabled;
  buffStacks.checked = Boolean(buffs.showStacks);
  buffHideMaxStacks.checked = Boolean(buffs.hideMaxStacks);
  buffHideMaxStacks.disabled = busy || exited || !state || !buffs.showStacks;
  for (const choice of buffChoices) choice.checked = buffs[choice.dataset.buffChoice];
  for (const preset of buffPresets) {
    preset.setAttribute("aria-pressed", String(buffs.focus && buffs.precision && buffs.stinger && buffs.bearMorph &&
      buffs.redBoost === (preset.dataset.buffPreset === "red")));
  }
  scale.value = state?.scale ?? 100;
  watermarkOpacity.value = state?.opacity ?? 100;
  buffScale.value = state?.buffScale ?? 100;
  buffOpacity.value = state?.buffOpacity ?? 100;
  for (const surface of [watermark, hudWatermark]) {
    surface.classList.toggle("bss-style", Boolean(state?.bssStyle));
    surface.dataset.glow = String(state?.glow || false);
    if (state) renderWatermarkBlocks(surface, { ...state, blocks, text: text.value.trim() || "Bss Visuals" });
    if (surface === hudWatermark && !surface.childElementCount) surface.textContent = "Watermark";
    surface.hidden = surface !== hudWatermark && (!state?.visible || exited || !surface.childElementCount);
  }
  updateHudPreviewGeometry();
  previewStatus.textContent = exited ? "Session ended" : state?.visible ? "Visible" : "Hidden";
}

function setFields() {
  toggle.checked = state.visible;
  text.value = state.text;
  blocks = [...state.blocks];
}

function setBusy(value) {
  busy = value;
  openNative.disabled = value || exited || nativeOpening;
  setHudEditorDisabled(value);
  for (const control of [toggle, glow, buffEnabled, buffStacks, ...buffChoices, ...buffPresets, font, accent, hudStyle, exit, blockKind, scale, watermarkOpacity, buffScale, buffOpacity]) {
    control.disabled = value || exited;
  }
  accent.disabled = value || exited || !state || state.bssStyle;
  buffHideMaxStacks.disabled = value || exited || !state || !buffSettings().showStacks;
  text.disabled = !state || exited;
  drawBlockList();
  if (!value && editTimer === null) flushEdits();
}

function scheduleEdit(field) {
  pendingEdits.add(field);
  clearTimeout(editTimer);
  editTimer = setTimeout(() => {
    editTimer = null;
    flushEdits();
  }, 250);
}

function flushEdits() {
  if (busy || exited || !state || !pendingEdits.size) return;
  const change = {};
  const value = text.value.trim();
  if (pendingEdits.has("text") && blocks.includes("text") && value && text.validity.valid && value !== state.text) {
    change.text = value;
  }
  pendingEdits.clear();
  if (Object.keys(change).length) return update(change);
}

async function load() {
  if (busy || exited) return;
  const draft = state && text.value !== state.text;
  setBusy(true);
  try {
    const response = await fetch("/api/watermark");
    if (!response.ok) throw new Error();
    state = await response.json();
    if (draft) {
      toggle.checked = state.visible;
      blocks = [...state.blocks];
    }
    else setFields();
    status.textContent = "";
  } catch {
    exited = true;
    status.textContent = "BSS Visuals is disconnected. Launch it again.";
  } finally {
    preview();
    setBusy(false);
  }
}

async function update(change) {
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
    return true;
  } catch (error) {
    status.textContent = error.message === "Failed to fetch"
      ? "Could not update the watermark. Check that BSS Visuals is running."
      : error.message;
    return false;
  } finally {
    toggle.checked = state.visible;
    blocks = [...state.blocks];
    preview();
    setBusy(false);
  }
}

toggle.addEventListener("change", () => update({ visible: toggle.checked }));
openBlockPicker.addEventListener("click", () => setPicker(blockPicker.hidden));
chooseBlockImage.addEventListener("click", () => {
  imageLibrary.open = true;
  imageLibrary.querySelector("summary").focus();
});
moveBlockLeft.addEventListener("click", () => {
  const index = blocks.indexOf(selectedBlock);
  if (index > 0) moveBlock(index, index - 1);
});
moveBlockRight.addEventListener("click", () => {
  const index = blocks.indexOf(selectedBlock);
  if (index >= 0 && index < blocks.length - 1) moveBlock(index, index + 1);
});
removeBlock.addEventListener("click", () => {
  const index = blocks.indexOf(selectedBlock);
  if (index < 0) return;
  blocks.splice(index, 1);
  selectedBlock = blocks[Math.min(index, blocks.length - 1)] || "";
  refreshBlocks();
});
addBlock.addEventListener("click", () => {
  if (blockKind.value && !blocks.includes(blockKind.value)) {
    selectedBlock = blockKind.value;
    blocks.push(selectedBlock);
    setPicker(false);
    refreshBlocks();
  }
});
imageLibrary.addEventListener("toggle", () => {
  if (imageLibrary.open) loadLibrary();
});
uploadImage.addEventListener("change", () => {
  const file = uploadImage.files[0];
  uploadImage.value = "";
  if (!file) return;
  if (file.size > 512 * 1024) {
    status.textContent = "Choose an image up to 512 KB.";
    return;
  }
  const reader = new FileReader();
  reader.onload = () => loadLibrary({ name: file.name, src: reader.result });
  reader.onerror = () => { status.textContent = "Could not read the image."; };
  reader.readAsDataURL(file);
});
glow.addEventListener("change", () => update({ glow: glow.checked }));
buffEnabled.addEventListener("change", () => changeBuffSettings({ enabled: buffEnabled.checked }));
buffStacks.addEventListener("change", () => changeBuffSettings({ showStacks: buffStacks.checked }));
buffHideMaxStacks.addEventListener("change", () => changeBuffSettings({ hideMaxStacks: buffHideMaxStacks.checked }));
for (const choice of buffChoices) {
  choice.addEventListener("change", () => changeBuffSettings({ [choice.dataset.buffChoice]: choice.checked }));
}
for (const preset of buffPresets) {
  preset.addEventListener("click", () => changeBuffSettings({
    redBoost: preset.dataset.buffPreset === "red", focus: true, precision: true, stinger: true, bearMorph: true,
  }));
}
generalForm.addEventListener("submit", (event) => event.preventDefault());
font.addEventListener("change", () => update({ font: font.value }));
hudStyle.addEventListener("change", () => update({ bssStyle: hudStyle.value === "bss" }));
accent.addEventListener("change", () => update({ accent: accent.value }));
text.addEventListener("input", () => {
  preview();
  drawBlockList();
  scheduleEdit("text");
});
scale.addEventListener("input", updateHudPreviewGeometry);
scale.addEventListener("change", () => update({ scale: Number(scale.value) }));
for (const [control, field] of [[watermarkOpacity, "opacity"], [buffScale, "buffScale"], [buffOpacity, "buffOpacity"]]) {
  control.addEventListener("input", updateHudPreviewGeometry);
  control.addEventListener("change", () => update({ [field]: control.valueAsNumber }));
}
form.addEventListener("submit", (event) => event.preventDefault());

openNative.addEventListener("click", async () => {
  nativeOpening = true;
  openNative.disabled = true;
  nativeStatus.hidden = true;
  try {
    const response = await fetch("/api/native/open", {
      method: "POST",
      headers: jsonHeaders,
      body: "{}",
    });
    if (!response.ok) throw new Error();
  } catch {
    nativeStatus.textContent = "Could not open Native UI.";
    nativeStatus.hidden = false;
  } finally {
    nativeOpening = false;
    openNative.disabled = busy || exited;
  }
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
    showRobloxSync({status:"not_detected", message:"Disconnected"});
    status.textContent = "BSS Visuals is closed. You can close this tab.";
  } catch {
    status.textContent = "Could not close BSS Visuals. You can exit from its tray icon.";
  } finally {
    preview();
    setBusy(false);
  }
});

window.addEventListener("hashchange", () => navigate(true));
openProfilesFolder.addEventListener("click", async () => {
  try {
    const response = await fetch("/api/profiles/open", { method: "POST", headers: jsonHeaders, body: "{}" });
    if (!response.ok) throw new Error((await response.text()).trim());
  } catch (error) {
    status.textContent = error.message;
  }
});
window.addEventListener("focus", () => {
  if (document.getElementById("config-page").hidden) {
    load();
    if (imageLibrary.open) loadLibrary();
  }
  else refreshProfiles();
});
setInterval(() => {
  for (const surface of [watermark, hudWatermark]) {
    if (state && !surface.hidden) updateWatermarkClocks(surface, state.started);
  }
}, 1000);
navigate();
load();
refreshRobloxSync();
setInterval(refreshRobloxSync, 1000);
async function refreshProfiles() {
  if (profileFiles.querySelector('.profile-edit')) return;
  try {
    const response = await fetch("/api/profiles");
    if (!response.ok) throw new Error((await response.text()).trim());
    const names = await response.json();
    profileFiles.replaceChildren();
    for (const name of names) {
      const row = document.createElement("li");
      const label = document.createElement("span");
      label.className = "profile-name";
      label.textContent = name;
      row.append(label);
      const actions = document.createElement("div");
      actions.className = "profile-actions";
      for (const action of ["Load", "Save", "Rename", "Delete"]) {
        const button = document.createElement("button");
        button.type = "button";
        button.textContent = action;
        button.className = "profile-" + action.toLowerCase();
        button.setAttribute("aria-label", action + " " + name);
        button.addEventListener("click", async () => {
          if (action === "Rename") {
            editProfileName(name, row);
            return;
          }
          if (action === "Delete" && !confirm("Delete " + name + "?")) return;
          await changeProfile(action.toLowerCase(), { name });
        });
        actions.append(button);
      }
      row.append(actions);
      profileFiles.append(row);
    }
    if (!names.length) {
      const empty = document.createElement("li");
      empty.textContent = "No profiles found.";
      profileFiles.append(empty);
    }
  } catch (error) {
    status.textContent = error.message;
  }
}

function profileName(value) {
  const name = value.trim();
  return /\.bssv$/i.test(name) ? name : name + ".bssv";
}

function editProfileName(name, row) {
  if (busy || exited) return;
  const form = document.createElement("form");
  form.className = "profile-edit";
  const input = document.createElement("input");
  input.value = name.replace(/\.bssv$/i, "");
  input.maxLength = 100;
  input.required = true;
  input.setAttribute("aria-label", "Rename " + name);
  const save = document.createElement("button");
  save.type = "submit";
  save.textContent = "Rename";
  const cancel = document.createElement("button");
  cancel.type = "button";
  cancel.textContent = "Cancel";
  const close = () => {
    form.remove();
    refreshProfiles();
  };
  cancel.addEventListener("click", close);
  form.addEventListener("keydown", (event) => {
    if (event.key === "Escape") close();
  });
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (await changeProfile("rename", { name, newName: profileName(input.value) })) close();
  });
  form.append(input, save, cancel);
  row.replaceChildren(form);
  input.focus();
  input.select();
}

async function changeProfile(action, payload) {
  if (busy || exited) return false;
  if (action === "create" || action === "save") {
    clearTimeout(editTimer);
    editTimer = null;
    await flushEdits();
    if (busy || exited) return false;
  }
  setBusy(true);
  const resultMessage = document.getElementById("profile-result");
  resultMessage.textContent = "";
  status.textContent = "";
  try {
    const response = await fetch("/api/profiles/" + action, {
      method: "POST", headers: jsonHeaders, body: JSON.stringify(payload),
    });
    if (!response.ok) throw new Error((await response.text()).trim());
    if (action === "load") {
      state = await response.json();
      clearTimeout(editTimer);
      editTimer = null;
      pendingEdits.clear();
      setFields();
      preview();
    }
    const result = { create: "Created", save: "Saved", load: "Loaded", rename: "Renamed to", delete: "Deleted" };
    resultMessage.textContent = result[action] + " " + (payload.newName || payload.name) + ".";
    if (action !== "rename") await refreshProfiles();
    return true;
  } catch (error) {
    status.textContent = error.message;
    return false;
  } finally {
    setBusy(false);
  }
}

const newProfile = document.getElementById("new-profile");
const newProfileForm = document.getElementById("new-profile-form");
const newProfileName = document.getElementById("new-profile-name");

function showNewProfileForm(open) {
  newProfileForm.hidden = !open;
  newProfile.setAttribute("aria-expanded", String(open));
  if (open) newProfileName.focus();
  else newProfileForm.reset();
}
newProfile.addEventListener("click", () => showNewProfileForm(newProfileForm.hidden));
document.getElementById("cancel-new-profile").addEventListener("click", () => showNewProfileForm(false));
newProfileForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (await changeProfile("create", { name: profileName(newProfileName.value) })) showNewProfileForm(false);
});

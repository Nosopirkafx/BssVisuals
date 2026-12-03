"use strict";

const pages = {
  home: ["Home", ""],
  "visuals/general": ["General", ""],
  "visuals/hud": ["HUD", ""],
  "visuals/watermark": ["Watermark", ""],
  "visuals/buffs": ["Buffs", ""],
  "tools/pre-farm": ["Pre-farm Check", "Get ready for a red or white pollen run."],
  "tools/crafting": ["Crafting Calculator", "See what materials you still need for your next item."],
  config: ["Config", ""],
};
const homePage = document.getElementById("home-page");
const editorPage = document.getElementById("editor-page");
const placeholder = document.getElementById("placeholder-page");
const categoryLinks = document.querySelectorAll("[data-category]");
const subnavs = document.querySelectorAll("[data-subnav]");

function navigate() {
  const legacyLibrary = location.hash === "#visuals/library";
  const hash = location.hash.slice(1);
  const requested = legacyLibrary ? "visuals/watermark" : hash.startsWith("config/") ? "config" : hash;
  const route = Object.hasOwn(pages, requested) ? requested : "home";
  const [title, description] = pages[route];
  const category = route.split("/")[0];
  document.title = title + " · BSS Visuals";

  homePage.hidden = route !== "home";
  editorPage.hidden = route !== "visuals/watermark";
  if (legacyLibrary) imageLibrary.open = true;
  document.getElementById("general-page").hidden = route !== "visuals/general";
  document.getElementById("hud-page").hidden = route !== "visuals/hud";
  document.getElementById("buffs-page").hidden = route !== "visuals/buffs";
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
const glow = document.getElementById("watermark-glow");
const boostMode = document.getElementById("boost-mode");
const precision = document.getElementById("precision-detection");
const form = document.getElementById("watermark-form");
const hudForm = document.getElementById("hud-form");
const generalForm = document.getElementById("general-form");
const font = document.getElementById("visual-font");
const hudStyle = document.getElementById("hud-style");
const accent = document.getElementById("visual-accent");
const text = document.getElementById("watermark-text");
const position = document.getElementById("watermark-position");
const scale = document.getElementById("watermark-scale");
const scaleValue = document.getElementById("watermark-scale-value");
const hudScene = document.getElementById("hud-scene");
const hudWatermark = document.getElementById("hud-watermark");
const hudAnchor = hudWatermark.parentElement;
const topOffset = document.getElementById("watermark-top");
const exit = document.getElementById("exit");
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
  latency: "Roblox website latency",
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
  document.getElementById("latency-note").hidden = selectedBlock !== "latency";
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

function updateHudPreviewGeometry() {
  const size = scale.valueAsNumber;
  scaleValue.value = (size / 100).toFixed(2) + "×";
  scale.setAttribute("aria-valuetext", size + "%");
  watermark.style.zoom = hudWatermark.style.zoom = size / 100;
  const bottom = state?.bottom ?? false;
  hudAnchor.classList.toggle("at-bottom", bottom);
  const offset = bottom ? 150 : (topOffset.validity.valid ? topOffset.valueAsNumber : state?.top ?? 100);
  hudAnchor.style.setProperty("--hud-offset", (offset / 1078 * 100) + "%");
}

new ResizeObserver(() => {
  hudAnchor.style.setProperty("--hud-preview-scale", hudScene.clientWidth / 1919);
}).observe(hudScene);

function preview() {
  document.documentElement.dataset.font = state?.font || "inter";
  document.documentElement.dataset.accent = state?.accent || "honey";
  font.value = state?.font || "inter";
  hudStyle.value = state?.bssStyle ? "bss" : "color";
  accent.value = state?.accent || "honey";
  glow.checked = state?.glow || false;
  boostMode.checked = state?.boostMode || false;
  precision.checked = state?.precision || false;
  position.value = state?.bottom ? "bottom" : "top";
  scale.value = state?.scale ?? 100;
  topOffset.disabled = !state || exited || state.bottom;
  updateHudPreviewGeometry();
  for (const surface of [watermark, hudWatermark]) {
    surface.classList.toggle("bss-style", Boolean(state?.bssStyle));
    surface.dataset.glow = String(state?.glow || false);
    if (state) renderWatermarkBlocks(surface, { ...state, blocks, text: text.value.trim() || "Bss Visuals" });
    surface.hidden = !state?.visible || exited || !surface.childElementCount;
  }
  previewStatus.textContent = exited ? "Session ended" : state?.visible ? "Visible" : "Hidden";
}

function setFields() {
  toggle.checked = state.visible;
  text.value = state.text;
  blocks = [...state.blocks];
  topOffset.value = state.top;
}

function setBusy(value) {
  busy = value;
  for (const control of [toggle, glow, precision, boostMode, font, accent, hudStyle, exit, blockKind, position, scale]) {
    control.disabled = value || exited;
  }
  accent.disabled = value || exited || !state || state.bssStyle;
  text.disabled = !state || exited;
  topOffset.disabled = !state || exited || state.bottom;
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
  if (pendingEdits.has("top") && topOffset.validity.valid && topOffset.valueAsNumber !== state.top) {
    change.top = topOffset.valueAsNumber;
  }
  pendingEdits.clear();
  if (Object.keys(change).length) return update(change);
}

async function load() {
  if (busy || exited) return;
  const draft = state && (text.value !== state.text || topOffset.valueAsNumber !== state.top);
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
    status.textContent = "BSS Visuals is disconnected. Launch it again while Roblox is open.";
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
  } catch (error) {
    status.textContent = error.message === "Failed to fetch"
      ? "Could not update the watermark. Check that BSS Visuals is running."
      : error.message;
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
boostMode.addEventListener("change", () => update({ boostMode: boostMode.checked }));
precision.addEventListener("change", () => update({ precision: precision.checked }));
generalForm.addEventListener("submit", (event) => event.preventDefault());
font.addEventListener("change", () => update({ font: font.value }));
hudStyle.addEventListener("change", () => update({ bssStyle: hudStyle.value === "bss" }));
accent.addEventListener("change", () => update({ accent: accent.value }));
text.addEventListener("input", () => {
  preview();
  drawBlockList();
  scheduleEdit("text");
});
position.addEventListener("change", () => update({ bottom: position.value === "bottom" }));
scale.addEventListener("input", updateHudPreviewGeometry);
scale.addEventListener("change", () => update({ scale: Number(scale.value) }));
topOffset.addEventListener("input", () => {
  updateHudPreviewGeometry();
  scheduleEdit("top");
});
form.addEventListener("submit", (event) => event.preventDefault());
hudForm.addEventListener("submit", (event) => event.preventDefault());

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
openProfilesFolder.addEventListener("click", async () => {
  try {
    const response = await fetch("/api/profiles/open", { method: "POST", headers: jsonHeaders, body: "{}" });
    if (!response.ok) throw new Error((await response.text()).trim());
  } catch (error) {
    status.textContent = error.message;
  }
});
window.addEventListener("focus", () => {
  if (document.getElementById("config-page").hidden) load();
  else refreshProfiles();
});
setInterval(() => {
  for (const surface of [watermark, hudWatermark]) {
    if (state && !surface.hidden) updateWatermarkClocks(surface, state.started);
  }
}, 1000);
navigate();
load();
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
  return /\.json$/i.test(name) ? name : name + ".json";
}

function editProfileName(name, row) {
  if (busy || exited) return;
  const form = document.createElement("form");
  form.className = "profile-edit";
  const input = document.createElement("input");
  input.value = name.replace(/\.json$/i, "");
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

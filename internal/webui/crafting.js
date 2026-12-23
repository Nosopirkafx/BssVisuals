"use strict";

const craftingRecipe = document.getElementById("crafting-recipe");
const craftingQuantity = document.getElementById("crafting-quantity");
const craftingExample = document.getElementById("crafting-example");
const craftingScan = document.getElementById("crafting-scan");
const craftingOpenLogs = document.getElementById("crafting-open-logs");
const craftingScanReview = document.getElementById("crafting-scan-review");
const craftingScanReviewItems = document.getElementById("crafting-scan-review-items");
const craftingScanReviewNote = document.getElementById("crafting-scan-review-note");
const craftingStatus = document.getElementById("crafting-status");
const craftingResults = document.getElementById("crafting-results");
const craftingTree = document.getElementById("crafting-tree");
const craftingBaseMaterials = document.getElementById("crafting-base-materials");
const craftingScannedList = document.getElementById("crafting-scanned-list");
const craftingScannedToggle = document.getElementById("crafting-scanned-toggle");
const craftingScannedTitle = document.getElementById("crafting-scanned-title");
const craftingScannedCount = document.getElementById("crafting-scanned-count");
const craftingInventorySection = document.getElementById("crafting-inventory-section");
const craftingEditInventory = document.getElementById("crafting-edit-inventory");
const craftingUseSaved = document.getElementById("crafting-use-saved");
const craftingHoneyCost = document.getElementById("crafting-honey-cost");
const craftingNumber = new Intl.NumberFormat("en-US");
const craftingCategoryOrder = ["Masks", "Boots", "Belts", "Bags", "Planters", "Tools", "Blender"];
let craftingCatalog = [];
const craftingMaterials = new Map();
let craftingInventory = null;
let craftingSavedInventory = null;
let craftingBusy = false;
let craftingCalculation = null;

function craftingUpdateScanControls() {
  const quantityDisabled = craftingBusy || !craftingCatalog.length || !craftingRecipe.value;
  craftingQuantity.disabled = quantityDisabled;
  document.getElementById("crafting-quantity-minus").disabled = quantityDisabled;
  document.getElementById("crafting-quantity-plus").disabled = quantityDisabled;
  craftingScan.disabled = craftingBusy || !craftingCatalog.length || !window.bssRobloxSynced;
  craftingScan.title = window.bssRobloxSynced ? "" : "Enable Roblox Sync before scanning inventory.";
  craftingOpenLogs.disabled = craftingBusy;
  craftingEditInventory.disabled = craftingBusy || !craftingCatalog.length || !craftingScanReview.hidden;
  craftingUseSaved.disabled = craftingBusy;
  craftingUseSaved.hidden = !craftingSavedInventory || craftingInventory === craftingSavedInventory;
  for (const control of craftingScanReview.elements) control.disabled = craftingBusy;
}
document.addEventListener("roblox-sync-change", craftingUpdateScanControls);

function craftingIsUnread(item) {
  return craftingInventory === craftingSavedInventory && !Object.hasOwn(craftingInventory, item);
}

function craftingFormat(value) {
  return craftingNumber.format(value || 0);
}

function craftingSetStatus(message, error = false) {
  craftingStatus.textContent = message;
  craftingStatus.toggleAttribute("data-error", error);
}

function craftingSetBusy(value) {
  craftingBusy = value;
  craftingRecipe.disabled = value || !craftingCatalog.length;
  craftingExample.disabled = value || !craftingCatalog.length;
  craftingUpdateScanControls();
}

function craftingPopulateCatalog() {
  const grouped = new Map();
  for (const recipe of craftingCatalog) {
    if (!grouped.has(recipe.category)) grouped.set(recipe.category, []);
    grouped.get(recipe.category).push(recipe);
    for (const ingredient of recipe.ingredients) {
      craftingMaterials.set(ingredient.item, ingredient.item.replaceAll("_", " ").replace(/\b[a-z]/g, c => c.toUpperCase()));
    }
  }
  for (const recipe of craftingCatalog) {
    if (craftingMaterials.has(recipe.id)) craftingMaterials.set(recipe.id, recipe.name);
  }
  craftingRecipe.replaceChildren();
  const placeholder = document.createElement("option");
  placeholder.value = "";
  placeholder.textContent = "Select a recipe";
  craftingRecipe.append(placeholder);
  for (const category of craftingCategoryOrder) {
    const recipes = grouped.get(category);
    if (!recipes?.length) continue;
    const group = document.createElement("optgroup");
    group.label = category;
    recipes.sort((a, b) => a.name.localeCompare(b.name));
    for (const recipe of recipes) {
      const option = document.createElement("option");
      option.value = recipe.id;
      option.textContent = recipe.name;
      group.append(option);
    }
    craftingRecipe.append(group);
  }
  craftingRecipe.value = "";
}

function craftingIcon(item, alt = "") {
  const image = document.createElement("img");
  image.className = "crafting-item-icon";
  image.src = "/api/crafting/icons/" + encodeURIComponent(item);
  image.alt = alt;
  image.addEventListener("error", () => { image.hidden = true; }, { once: true });
  return image;
}

function craftingRenderNode(row) {
  const wrapper = document.createElement("div");
  wrapper.className = "crafting-row";
  const head = document.createElement("div");
  head.className = "crafting-row-head";
  const toggle = document.createElement("button");
  toggle.type = "button";
  toggle.className = "crafting-row-toggle";
  toggle.setAttribute("aria-hidden", String(!row.children?.length));
  toggle.disabled = !row.children?.length;
  toggle.setAttribute("aria-label", "Expand " + row.name + " recipe");
  const icon = craftingIcon(row.item);
  const name = document.createElement("span");
  name.className = "crafting-item-name";
  name.textContent = row.name;
  const count = document.createElement("span");
  count.className = "crafting-item-count";
  const unread = craftingIsUnread(row.item);
  count.append(document.createTextNode((unread ? "Unread" : craftingFormat(row.have)) + " / " + craftingFormat(row.required)));
  if (row.missing > 0 && !unread) {
    const missing = document.createElement("span");
    missing.className = "crafting-missing";
    missing.textContent = "Missing: " + craftingFormat(row.missing);
    count.append(missing);
  }
  head.append(toggle, icon, name, count);
  wrapper.append(head);

  if (row.children?.length) {
    const children = document.createElement("div");
    children.className = "crafting-row-children";
    for (const child of row.children) children.append(craftingRenderNode(child));
    const expanded = row.missing > 0;
    children.hidden = !expanded;
    toggle.setAttribute("aria-expanded", String(expanded));
    toggle.setAttribute("aria-label", (expanded ? "Collapse " : "Expand ") + row.name + " recipe");
    toggle.addEventListener("click", () => {
      children.hidden = !children.hidden;
      toggle.setAttribute("aria-expanded", String(!children.hidden));
      toggle.setAttribute("aria-label", (children.hidden ? "Expand " : "Collapse ") + row.name + " recipe");
    });
    wrapper.append(children);
  }
  return wrapper;
}

function craftingRenderMaterial(row, className = "crafting-material-card") {
  const card = document.createElement("div");
  card.className = className;
  card.append(craftingIcon(row.item));
  const name = document.createElement("span");
  name.className = "crafting-material-name";
  name.textContent = row.name;
  const count = document.createElement("span");
  count.className = "crafting-material-count";
  const summary = document.createElement("strong");
  const unread = craftingIsUnread(row.item);
  summary.textContent = (unread ? "Unread" : craftingFormat(row.have)) + " / " + craftingFormat(row.required);
  count.append(summary);
  if (row.missing > 0 && !unread) {
    const missing = document.createElement("span");
    missing.textContent = "Missing " + craftingFormat(row.missing);
    count.append(missing);
  } else if (!unread) {
    card.dataset.complete = "true";
  }
  card.append(name, count);
  return card;
}

function craftingRenderScannedItem(row) {
  const card = document.createElement("div");
  card.className = "crafting-material-card";
  card.append(craftingIcon(row.item));
  const name = document.createElement("span");
  name.className = "crafting-material-name";
  name.textContent = row.name;
  const count = document.createElement("span");
  count.className = "crafting-material-count";
  const value = document.createElement("strong");
  value.textContent = craftingFormat(row.count);
  count.append(value);
  card.append(name, count);
  return card;
}

function craftingRender(result) {
  document.getElementById("crafting-result-name").textContent = result.recipeName;
  const details = [];
  if (result.unlock) details.push("Unlock: " + result.unlock);
  details.push(craftingInventory === craftingSavedInventory ? "Saved inventory" : "Example inventory");
  document.getElementById("crafting-result-meta").textContent = details.join(" · ");
  document.getElementById("crafting-quantity-label").textContent = "Amount ×" + craftingFormat(result.quantity);

  craftingHoneyCost.hidden = result.honeyCost <= 0;
  craftingHoneyCost.querySelector("strong").textContent = craftingFormat(result.honeyCost);

  craftingTree.replaceChildren();
  for (const row of result.ingredients) craftingTree.append(craftingRenderNode(row));

  craftingBaseMaterials.replaceChildren();
  if (result.baseMaterials.length) {
    for (const row of result.baseMaterials) craftingBaseMaterials.append(craftingRenderMaterial(row));
  } else {
    const empty = document.createElement("p");
    empty.className = "crafting-empty";
    empty.textContent = "No base materials are needed for this recipe.";
    craftingBaseMaterials.append(empty);
  }

  craftingResults.hidden = false;
}

function craftingRenderInventory(expand = false) {
  craftingInventorySection.hidden = false;
  const saved = craftingSavedInventory;
  const inventory = saved ?? craftingInventory;
  craftingScannedTitle.textContent = saved || !inventory ? "Saved inventory" : "Example inventory";
  const entries = Object.entries(inventory ?? {});
  entries.sort(([a], [b]) => craftingMaterials.get(a).localeCompare(craftingMaterials.get(b)));
  craftingScannedList.replaceChildren();
  for (const [item, count] of entries) {
    craftingScannedList.append(craftingRenderScannedItem({ item, count, name: craftingMaterials.get(item) }));
  }
  if (!entries.length) {
    const empty = document.createElement("p");
    empty.className = "crafting-empty";
    empty.textContent = "No counts saved yet.";
    craftingScannedList.append(empty);
  }
  craftingScannedCount.textContent = entries.length + " items";
  if (expand) craftingScannedList.hidden = false;
  craftingScannedToggle.setAttribute("aria-expanded", String(!craftingScannedList.hidden));
}

function craftingOpenEditor(counts, message) {
  const entries = Array.from(craftingMaterials).sort((a, b) => a[1].localeCompare(b[1]));
  craftingScanReviewItems.replaceChildren();
  for (const [item, name] of entries) {
    const label = document.createElement("label");
    label.append(name);
    const input = document.createElement("input");
    input.name = item;
    input.type = "number";
    input.min = "0";
    input.max = String(Number.MAX_SAFE_INTEGER);
    input.step = "1";
    input.value = counts[item] ?? "";
    input.placeholder = "Unread";
    label.append(input);
    craftingScanReviewItems.append(label);
  }
  craftingScanReviewNote.textContent = message + " Leave unknown counts blank. Enter 0 for an item you do not have.";
  craftingScanReview.hidden = false;
  craftingUpdateScanControls();
  craftingScanReview.scrollIntoView({ block: "nearest" });
}

async function craftingCalculate() {
  if (craftingBusy) return;
  craftingCalculation?.abort();
  const recipeId = craftingRecipe.value;
  const inventory = craftingInventory;
  if (!recipeId || !inventory) {
    craftingResults.hidden = true;
    craftingSetStatus("");
    return;
  }
  const quantity = craftingQuantity.valueAsNumber;
  if (!Number.isInteger(quantity) || quantity < 1 || quantity > 9999) {
    craftingResults.hidden = true;
    craftingSetStatus("Choose an amount between 1 and 9,999.", true);
    return;
  }
  const calculation = new AbortController();
  craftingCalculation = calculation;
  craftingSetStatus("Updating the recipe…");
  try {
    const response = await fetch("/api/crafting/calculate", {
      method: "POST",
      signal: calculation.signal,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ recipeId, quantity, inventory }),
    });
    if (!response.ok) throw new Error((await response.text()).trim());
    const result = await response.json();
    if (calculation.signal.aborted) return;
    craftingRender(result);
    const hasUnread = rows => rows.some(row => craftingIsUnread(row.item) || hasUnread(row.children ?? []));
    craftingSetStatus(hasUnread(result.ingredients)
      ? "Estimated totals use zero for unread counts. Edit inventory to fill them in."
      : "");
  } catch (error) {
    if (calculation.signal.aborted) return;
    craftingResults.hidden = true;
    craftingSetStatus(error.message || "Could not calculate this recipe.", true);
  } finally {
    if (craftingCalculation === calculation) craftingCalculation = null;
  }
}

async function craftingLoadExample() {
  if (craftingBusy) return;
  craftingCalculation?.abort();
  craftingSetBusy(true);
  craftingSetStatus("Loading example inventory…");
  try {
    const response = await fetch("/api/crafting/example-inventory");
    if (!response.ok) throw new Error((await response.text()).trim());
    craftingInventory = await response.json();
    craftingScanReview.hidden = true;
    craftingRenderInventory(true);
    craftingSetBusy(false);
    await craftingCalculate();
  } catch (error) {
    craftingSetStatus(error.message || "Could not load the example inventory.", true);
    craftingSetBusy(false);
  }
}

async function craftingScanInventory() {
  if (craftingScan.disabled) return;
  craftingCalculation?.abort();
  craftingSetBusy(true);
  craftingSetStatus("Opening Roblox… Keep the game in front while scanning. Press Esc to stop.");
  try {
    const response = await fetch("/api/crafting/scan", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: "{}",
    });
    if (!response.ok) throw new Error((await response.text()).trim());
    const scanned = await response.json();
    const partial = response.headers.get("X-Inventory-Partial") === "true";
    const progress = partial ? "The scan stopped early. " : "";
    craftingOpenEditor({ ...craftingSavedInventory, ...scanned },
      progress + `Read ${Object.keys(scanned).length} item counts. Previously saved counts remain where the scan read no new value.`);
    craftingSetBusy(false);
    craftingSetStatus("Review the counts and apply to save.");
  } catch (error) {
    craftingSetStatus(error.message || "Could not scan the Roblox inventory.", true);
    craftingSetBusy(false);
  }
}

async function craftingLoadCatalog() {
  craftingSetBusy(true);
  try {
    const response = await fetch("/api/crafting/catalog");
    if (!response.ok) throw new Error((await response.text()).trim());
    craftingCatalog = await response.json();
    craftingPopulateCatalog();
    const saved = await fetch("/api/crafting/inventory");
    if (!saved.ok) throw new Error((await saved.text()).trim());
    craftingSavedInventory = await saved.json();
    craftingInventory = craftingSavedInventory;
    craftingSetBusy(false);
    craftingRenderInventory(true);
    await craftingCalculate();
  } catch (error) {
    craftingSetBusy(false);
    if (craftingCatalog.length) craftingRenderInventory();
    craftingSetStatus(error.message || "Could not load crafting recipes.", true);
  }
}

craftingExample.addEventListener("click", craftingLoadExample);
craftingScan.addEventListener("click", craftingScanInventory);
craftingOpenLogs.addEventListener("click", async () => {
  try {
    const response = await fetch("/api/crafting/open-scan-logs", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: "{}",
    });
    if (!response.ok) throw new Error((await response.text()).trim());
  } catch (error) {
    craftingSetStatus(error.message || "Could not open scan logs.", true);
  }
});
craftingScanReview.addEventListener("submit", async event => {
  event.preventDefault();
  if (craftingBusy || craftingScanReview.hidden) return;
  const inventory = {};
  for (const input of craftingScanReviewItems.querySelectorAll("input")) {
    if (input.value !== "") inventory[input.name] = input.valueAsNumber;
  }
  craftingCalculation?.abort();
  craftingSetBusy(true);
  craftingSetStatus("Saving inventory…");
  try {
    const response = await fetch("/api/crafting/inventory", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(inventory),
    });
    if (!response.ok) throw new Error((await response.text()).trim());
    craftingSavedInventory = inventory;
    craftingInventory = inventory;
    craftingScanReview.hidden = true;
    craftingRenderInventory(true);
    craftingSetBusy(false);
    await craftingCalculate();
  } catch (error) {
    craftingSetStatus(error.message || "Could not save inventory.", true);
    craftingSetBusy(false);
  }
});
craftingEditInventory.addEventListener("click", () => craftingOpenEditor(craftingSavedInventory ?? {}, "Edit your saved inventory."));
document.getElementById("crafting-cancel-edit").addEventListener("click", () => {
  craftingScanReview.hidden = true;
  craftingUpdateScanControls();
  craftingCalculate();
});
craftingUseSaved.addEventListener("click", () => {
  craftingInventory = craftingSavedInventory;
  craftingUpdateScanControls();
  craftingCalculate();
});
craftingRecipe.addEventListener("change", () => {
  craftingUpdateScanControls();
  craftingCalculate();
});
craftingQuantity.addEventListener("input", () => {
  if (craftingInventory) craftingCalculate();
});
document.getElementById("crafting-quantity-minus").addEventListener("click", () => {
  craftingQuantity.value = Math.max(1, Math.min(9999, Math.trunc(craftingQuantity.valueAsNumber || 1) - 1));
  if (craftingInventory) craftingCalculate();
});
document.getElementById("crafting-quantity-plus").addEventListener("click", () => {
  craftingQuantity.value = Math.max(1, Math.min(9999, Math.trunc(craftingQuantity.valueAsNumber || 1) + 1));
  if (craftingInventory) craftingCalculate();
});
craftingScannedToggle.addEventListener("click", () => {
  craftingScannedList.hidden = !craftingScannedList.hidden;
  craftingScannedToggle.setAttribute("aria-expanded", String(!craftingScannedList.hidden));
});

craftingLoadCatalog();

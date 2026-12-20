"use strict";

const craftingRecipe = document.getElementById("crafting-recipe");
const craftingQuantity = document.getElementById("crafting-quantity");
const craftingExample = document.getElementById("crafting-example");
const craftingScan = document.getElementById("crafting-scan");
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
const craftingHoneyCost = document.getElementById("crafting-honey-cost");
const craftingNumber = new Intl.NumberFormat("en-US");
const craftingCategoryOrder = ["Masks", "Boots", "Belts", "Bags", "Planters", "Tools", "Blender"];
let craftingCatalog = [];
let craftingInventory = null;
let craftingBusy = false;
let craftingCalculation = null;
let craftingScanSnapshot = null;
let craftingScanPartial = false;
const craftingScanRecipe = "coconut_canister";

function craftingUpdateScanControls() {
  craftingScan.disabled = craftingBusy || craftingRecipe.value !== craftingScanRecipe;
  craftingScanReview.hidden = !craftingScanSnapshot || craftingRecipe.value !== craftingScanRecipe;
  for (const control of craftingScanReview.elements) control.disabled = craftingBusy;
}

function craftingInventoryForRecipe() {
  return craftingRecipe.value === craftingScanRecipe ? craftingInventory : craftingScanSnapshot ? null : craftingInventory;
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
  craftingQuantity.disabled = value || !craftingCatalog.length;
  document.getElementById("crafting-quantity-minus").disabled = value || !craftingCatalog.length;
  document.getElementById("crafting-quantity-plus").disabled = value || !craftingCatalog.length;
  craftingExample.disabled = value || !craftingCatalog.length;
  craftingUpdateScanControls();
}

function craftingPopulateCatalog() {
  const grouped = new Map();
  for (const recipe of craftingCatalog) {
    if (!grouped.has(recipe.category)) grouped.set(recipe.category, []);
    grouped.get(recipe.category).push(recipe);
  }
  craftingRecipe.replaceChildren();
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
  craftingRecipe.value = craftingCatalog.some(recipe => recipe.id === "coconut_canister")
    ? "coconut_canister"
    : craftingCatalog[0]?.id || "";
  craftingSetBusy(false);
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
  toggle.textContent = "›";
  toggle.disabled = !row.children?.length;
  toggle.setAttribute("aria-label", "Expand " + row.name + " recipe");
  const icon = craftingIcon(row.item);
  const name = document.createElement("span");
  name.className = "crafting-item-name";
  name.textContent = row.name;
  const count = document.createElement("span");
  count.className = "crafting-item-count";
  count.append(document.createTextNode(craftingFormat(row.have) + " / " + craftingFormat(row.required)));
  if (row.missing > 0) {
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
  summary.textContent = craftingFormat(row.have) + " / " + craftingFormat(row.required);
  count.append(summary);
  if (row.missing > 0) {
    const missing = document.createElement("span");
    missing.textContent = "Missing " + craftingFormat(row.missing);
    count.append(missing);
  } else {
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
  details.push(craftingScanSnapshot ? "Roblox inventory" : "Example inventory");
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

  craftingScannedList.replaceChildren();
  const inventoryRows = craftingScanSnapshot
    ? result.scannedItems.filter(row => Object.hasOwn(craftingScanSnapshot, row.item))
      .map(row => ({ ...row, count: craftingScanSnapshot[row.item] }))
    : result.scannedItems;
  for (const row of inventoryRows) {
    craftingScannedList.append(craftingRenderScannedItem(row));
  }
  if (!inventoryRows.length) {
    const empty = document.createElement("p");
    empty.className = "crafting-empty";
    empty.textContent = craftingScanSnapshot ? "No inventory counts were recognized." : "The example inventory is empty.";
    craftingScannedList.append(empty);
  }
  craftingScannedCount.textContent = inventoryRows.length + " items";
  craftingUpdateInventoryTitle();
  craftingResults.hidden = false;
}

function craftingUpdateInventoryTitle() {
  const action = craftingScannedList.hidden ? "Show" : "Hide";
  const source = craftingScanSnapshot ? " scanned items" : " items in example inventory";
  craftingScannedTitle.textContent = action + source;
}

function craftingReviewScan(result) {
  const required = new Map();
  function visit(rows) {
    for (const row of rows) {
      required.set(row.item, row.name);
      if (Object.hasOwn(craftingInventory, row.item)) visit(row.children || []);
    }
  }
  visit(result.ingredients);
  for (const row of result.scannedItems) required.set(row.item, row.name);
  const inputs = new Map(Array.from(craftingScanReviewItems.querySelectorAll("input"), input => [input.name, input]));
  const missing = [];
  for (const [item, name] of required) {
    const known = Object.hasOwn(craftingInventory, item);
    if (!known) missing.push(name);
    let input = inputs.get(item);
    if (!input) {
      const label = document.createElement("label");
      label.append(name);
      input = document.createElement("input");
      input.name = item;
      input.type = "number";
      input.min = "0";
      input.max = String(Number.MAX_SAFE_INTEGER);
      input.step = "1";
      label.append(input);
      craftingScanReviewItems.append(label);
    }
    inputs.delete(item);
    input.value = known ? craftingInventory[item] : "";
    input.placeholder = known ? "" : "Unread";
    input.required = !known;
  }
  for (const input of inputs.values()) input.closest("label").remove();
  const recognized = Object.keys(craftingScanSnapshot).length;
  const progress = craftingScanPartial ? "The scan stopped early. " : "";
  craftingScanReviewNote.textContent = progress + (missing.length
    ? `Recognized ${recognized} item types. Fill in the unread counts. Enter 0 for an item you do not have.`
    : `Recognized ${recognized} item types. Check the counts and correct any that differ from Roblox.`);
  return missing.length === 0;
}

async function craftingCalculate() {
  if (craftingBusy) return;
  craftingCalculation?.abort();
  const inventory = craftingInventoryForRecipe();
  if (!inventory) {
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
      body: JSON.stringify({ recipeId: craftingRecipe.value, quantity, inventory }),
    });
    if (!response.ok) throw new Error((await response.text()).trim());
    const result = await response.json();
    if (calculation.signal.aborted) return;
    if (craftingScanSnapshot && !craftingReviewScan(result)) {
      craftingResults.hidden = true;
      craftingSetStatus("Check the unread counts before calculating.");
      return;
    }
    craftingRender(result);
    craftingSetStatus(craftingScanSnapshot ? "Check the inventory counts." : "");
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
    craftingScanSnapshot = null;
    craftingScanPartial = false;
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
  craftingSetStatus("Opening Roblox… If it stays behind the browser, select its flashing taskbar button within 20 seconds. Leave the mouse still once the scan begins. Press Esc to stop.");
  try {
    const response = await fetch("/api/crafting/scan", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ recipeId: craftingScanRecipe }),
    });
    if (!response.ok) throw new Error((await response.text()).trim());
    craftingScanSnapshot = await response.json();
    craftingScanPartial = response.headers.get("X-Inventory-Partial") === "true";
    craftingInventory = { ...craftingScanSnapshot };
    craftingScanReviewItems.replaceChildren();
    craftingSetBusy(false);
    await craftingCalculate();
  } catch (error) {
    craftingSetStatus(error.message || "Could not scan the Roblox inventory.", true);
    craftingSetBusy(false);
  }
}

async function craftingLoadCatalog() {
  try {
    const response = await fetch("/api/crafting/catalog");
    if (!response.ok) throw new Error((await response.text()).trim());
    craftingCatalog = await response.json();
    craftingPopulateCatalog();
  } catch (error) {
    craftingSetStatus(error.message || "Could not load crafting recipes.", true);
  }
}

craftingExample.addEventListener("click", craftingLoadExample);
craftingScan.addEventListener("click", craftingScanInventory);
craftingScanReview.addEventListener("submit", event => {
  event.preventDefault();
  if (!craftingScanSnapshot || craftingBusy) return;
  for (const input of craftingScanReviewItems.querySelectorAll("input")) {
    if (input.value === "") delete craftingInventory[input.name];
    else craftingInventory[input.name] = input.valueAsNumber;
  }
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
  craftingUpdateInventoryTitle();
});

craftingLoadCatalog();

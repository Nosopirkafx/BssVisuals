function renderWatermarkBlocks(container, state) {
  const blocks = state.blocks.filter((kind) => kind !== "image" || state.sticker);
  container.replaceChildren();
  blocks.forEach((kind, index) => {
    if (index > 0) {
      const separator = document.createElement("span");
      separator.className = "block-separator";
      separator.setAttribute("aria-hidden", "true");
      separator.textContent = "·";
      container.append(separator);
    }
    if (kind === "image") {
      const image = document.createElement("img");
      image.src = state.sticker;
      image.alt = "";
      container.append(image);
      return;
    }
    const label = document.createElement("span");
    label.dataset.block = kind;
    label.className = "block-label";
    if (kind === "text") label.textContent = state.text;
    if (kind === "latency") {
      label.textContent = "N/A";
      label.title = "Latency to www.roblox.com. In-game latency may differ.";
    }
    container.append(label);
  });
  updateWatermarkClocks(container, state.started);
}

function updateWatermarkClocks(container, started) {
  const local = container.querySelector('[data-block="clock"]');
  const session = container.querySelector('[data-block="session"]');
  if (local) {
    const now = new Date();
    local.textContent = [now.getHours(), now.getMinutes()].map((part) => String(part).padStart(2, "0")).join(":");
  }
  if (session) {
    const seconds = Math.max(0, Math.floor((Date.now() - started) / 1000));
    const minutes = Math.floor(seconds / 60);
    const major = minutes < 60 ? minutes : Math.floor(minutes / 60);
    const minor = minutes < 60 ? seconds % 60 : minutes % 60;
    session.textContent = major + ":" + String(minor).padStart(2, "0");
  }
}

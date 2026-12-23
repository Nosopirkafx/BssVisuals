const buffPanel = document.getElementById('buff-panel');
const buffCanvas = document.createElement('canvas');
const buffCtx = buffCanvas.getContext('2d');
const buffIcons = buffIconSources.map(source => {
  const icon = new Image();
  icon.src = source;
  return icon;
});

const buffAssetsReady = Promise.all(buffIcons.map(icon => {
  if (icon.complete) return Promise.resolve();
  return new Promise(resolve => {
    icon.addEventListener('load', resolve, {once: true});
    icon.addEventListener('error', resolve, {once: true});
  });
}));

let lastBuffVersion = 0;
window.setBuffPanel = function(state) {
  lastBuffVersion = state.version;
  buffAssetsReady.then(() => {
    if (lastBuffVersion !== state.version || !state.rows.length || !window.buffFrame) return;
    buffPanel.toggleAttribute('data-bss', state.bssStyle);
    drawBuffPanel(state);
    window.buffFrame(state.version, buffCanvas.toDataURL('image/png').split(',')[1]);
  });
};

function drawBuffPanel(state) {
  const style = getComputedStyle(buffPanel);
  const css = name => style.getPropertyValue(name).trim();
  const scale = state.scale * 0.011;
  const px = value => Math.round(value * scale);
  const width = state.Width, rowHeight = state.RowHeight;
  const height = rowHeight * state.rows.length;
  const margin = px(10), iconX = px(8), iconY = px(5), iconSize = px(14);
  buffCanvas.width = width;
  buffCanvas.height = height;

  buffCtx.beginPath();
  buffCtx.roundRect(0, 0, width, height, px(parseFloat(style.borderRadius)));
  buffCtx.save();
  buffCtx.clip();
  buffCtx.fillStyle = css('--buff-background');
  buffCtx.fill();
  buffCtx.font = `${style.fontWeight} ${px(parseFloat(style.fontSize))}px ${style.fontFamily}`;
  buffCtx.textBaseline = 'middle';

  state.rows.forEach((row, index) => {
    const y = rowHeight * index;
    if (index > 0) {
      buffCtx.fillStyle = css('--buff-divider');
      buffCtx.fillRect(iconX, y, width - 2 * iconX, px(1));
    }
    const barY = y + rowHeight - px(6);
    const barHeight = px(6) - px(4);
    const barWidth = width - 2 * margin;
    buffCtx.fillStyle = css('--buff-track');
    buffCtx.fillRect(margin, barY, barWidth, barHeight);
    buffCtx.fillStyle = css(row.duration === 20 ? '--buff-fill-focus' :
      row.duration === 15 || row.duration === 30 ? '--buff-fill-red' : '--buff-fill-other');
    buffCtx.fillRect(margin, barY, Math.floor(barWidth * Math.min(1, row.seconds / row.duration)), barHeight);

    const icon = buffIcons[row.icon];
    if (icon && icon.complete && icon.naturalWidth) {
      buffCtx.drawImage(icon, iconX, y + iconY, iconSize, iconSize);
    }
    const labelX = px(row.stack > 0 ? 26 : 29);
    const textY = y + px(14);
    const label = row.name + (row.stack > 0 ? ' | ' : '');
    const timer = `${row.seconds}s`;
    const timerRight = width - px(row.stack > 0 ? 8 : 10);
    const timerWidth = buffCtx.measureText(timer).width;
    const stack = row.stack > 0 ? `x${row.stack}` : '';
    const stackWidth = buffCtx.measureText(stack).width;
    const room = Math.max(0, timerRight - timerWidth - labelX - stackWidth - px(5));
    const labelWidth = Math.min(room, buffCtx.measureText(label).width);
    buffCtx.fillStyle = css('--buff-name');
    buffCtx.textAlign = 'left';
    if (labelWidth > 0) buffCtx.fillText(label, labelX, textY, labelWidth);
    const stackX = labelX + labelWidth;
    buffCtx.fillStyle = css('--buff-value-background');
    if (stack) buffCtx.fillRect(stackX, y + px(4), stackWidth, px(18));
    buffCtx.fillRect(timerRight - timerWidth - px(3), y + px(4), timerWidth + px(6), px(18));
    buffCtx.fillStyle = css('--buff-accent');
    if (stack) buffCtx.fillText(stack, stackX, textY);
    buffCtx.textAlign = 'right';
    buffCtx.fillText(timer, timerRight, textY);
  });
  buffCtx.restore();
}

buffAssetsReady.then(() => { if (window.buffReady) window.buffReady(); });

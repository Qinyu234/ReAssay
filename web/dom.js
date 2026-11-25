export const select = (selector) => document.querySelector(selector);
export function make(tag, className, text) {
  const element = document.createElement(tag);
  if (className) element.className = className;
  if (text !== undefined) element.textContent = text;
  return element;
}
export function clear(element) {
  element.replaceChildren();
}
export function escapeHTML(value) {
  return String(value).replace(
    /[&<>"']/g,
    (character) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[character],
  );
}
export function formatBytes(bytes) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}
export function formatTime(value) {
  return value.replace("T", " ").slice(5, 16);
}
export function setConnection(kind, label) {
  const dot = select(".connection-dot");
  dot.className = `connection-dot ${kind}`;
  select("#connection-label").textContent = label;
}
let noticeTimer;
export function notify(message) {
  const notice = select("#notice");
  notice.textContent = message;
  notice.hidden = false;
  window.clearTimeout(noticeTimer);
  noticeTimer = window.setTimeout(() => {
    notice.hidden = true;
  }, 4200);
}

export function el<K extends keyof HTMLElementTagNameMap>(tag: K, className = "", text?: string | number): HTMLElementTagNameMap[K] {
  const node = document.createElement(tag);
  if (className) {
    node.className = className;
  }
  if (text !== undefined) {
    node.textContent = String(text);
  }
  return node;
}

export function clear(node: HTMLElement | null): void {
  if (!node) {
    return;
  }
  while (node.firstChild) {
    node.removeChild(node.firstChild);
  }
}

export function setText(id: string, value: string | number | null | undefined): void {
  const node = document.getElementById(id);
  if (!node) {
    return;
  }
  const text = value === undefined || value === null ? "" : String(value);
  if (node instanceof HTMLInputElement || node instanceof HTMLTextAreaElement || node instanceof HTMLSelectElement) {
    node.value = text;
  } else {
    node.textContent = text;
  }
}

const HISTORY_KEY = "dfc-ui.history.v1";
const MAX_HISTORY = 8;

const SAMPLE = `FROM node:20
WORKDIR /app
COPY package*.json ./
RUN apt-get update && apt-get install -y curl \\
  && npm ci
COPY . .
CMD ["node", "server.js"]
`;

const els = {
  original: document.getElementById("original"),
  converted: document.getElementById("converted"),
  convertBtn: document.getElementById("convert-btn"),
  clearBtn: document.getElementById("clear-btn"),
  sampleBtn: document.getElementById("sample-btn"),
  fileInput: document.getElementById("file-input"),
  copyBtn: document.getElementById("copy-btn"),
  downloadBtn: document.getElementById("download-btn"),
  status: document.getElementById("status"),
  filenameHint: document.getElementById("filename-hint"),
  configMeta: document.getElementById("config-meta"),
  configTarget: document.getElementById("config-target"),
  historyList: document.getElementById("history-list"),
  historyClear: document.getElementById("history-clear"),
};

let currentFilename = "";
let busy = false;

init();

async function init() {
  bind();
  renderHistory();
  await loadConfig();
}

function bind() {
  els.convertBtn.addEventListener("click", onConvert);
  els.clearBtn.addEventListener("click", onClear);
  els.sampleBtn.addEventListener("click", () => {
    els.original.value = SAMPLE;
    currentFilename = "Dockerfile.sample";
    els.filenameHint.textContent = currentFilename;
    setStatus("Sample Dockerfile loaded.", "ok");
  });
  els.fileInput.addEventListener("change", onFile);
  els.copyBtn.addEventListener("click", onCopy);
  els.downloadBtn.addEventListener("click", onDownload);
  els.historyClear.addEventListener("click", () => {
    sessionStorage.removeItem(HISTORY_KEY);
    renderHistory();
    setStatus("Browser history cleared.", "ok");
  });
  els.original.addEventListener("keydown", (e) => {
    if ((e.metaKey || e.ctrlKey) && e.key === "Enter") {
      e.preventDefault();
      onConvert();
    }
  });
}

async function loadConfig() {
  try {
    const res = await fetch("/api/config");
    if (!res.ok) throw new Error("config unavailable");
    const cfg = await res.json();
    const target = cfg.registry
      ? cfg.registry
      : `cgr.dev/${cfg.org || "ORG"}/...`;
    els.configTarget.textContent = target;
    els.configMeta.hidden = false;
  } catch {
    // Non-fatal: conversion still works.
  }
}

async function onFile(e) {
  const file = e.target.files?.[0];
  if (!file) return;
  currentFilename = file.name;
  els.filenameHint.textContent = currentFilename;
  els.original.value = await file.text();
  setStatus(`Loaded ${file.name}.`, "ok");
}

function onClear() {
  els.original.value = "";
  els.converted.value = "";
  currentFilename = "";
  els.filenameHint.textContent = "";
  els.fileInput.value = "";
  setOutputsEnabled(false);
  setStatus("");
}

async function onConvert() {
  if (busy) return;
  const content = els.original.value;
  if (!content.trim()) {
    setStatus("Paste or upload a Dockerfile first.", "error");
    return;
  }

  setBusy(true);
  setStatus("Converting…");
  try {
    const res = await fetch("/api/convert", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ content, filename: currentFilename || undefined }),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      throw new Error(data.error || `Conversion failed (${res.status})`);
    }
    els.converted.value = data.converted ?? "";
    setOutputsEnabled(Boolean(els.converted.value));
    pushHistory({
      id: crypto.randomUUID(),
      at: new Date().toISOString(),
      filename: currentFilename || "Dockerfile",
      original: data.original ?? content,
      converted: data.converted ?? "",
    });
    renderHistory();
    setStatus("Conversion complete.", "ok");
    els.converted.parentElement?.classList.remove("pane-out");
    void els.converted.parentElement?.offsetWidth;
    els.converted.parentElement?.classList.add("pane-out");
  } catch (err) {
    setStatus(err.message || "Conversion failed.", "error");
  } finally {
    setBusy(false);
  }
}

async function onCopy() {
  const text = els.converted.value;
  if (!text) return;
  try {
    await navigator.clipboard.writeText(text);
    setStatus("Copied converted Dockerfile.", "ok");
  } catch {
    setStatus("Clipboard unavailable — select and copy manually.", "error");
  }
}

function onDownload() {
  const text = els.converted.value;
  if (!text) return;
  const name = (currentFilename || "Dockerfile").replace(/(\.chainguard)?$/, "") + ".chainguard";
  const blob = new Blob([text], { type: "text/plain" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.click();
  URL.revokeObjectURL(url);
}

function setBusy(v) {
  busy = v;
  els.convertBtn.classList.toggle("busy", v);
  els.convertBtn.disabled = v;
}

function setOutputsEnabled(on) {
  els.copyBtn.disabled = !on;
  els.downloadBtn.disabled = !on;
}

function setStatus(msg, kind = "") {
  els.status.textContent = msg;
  els.status.classList.remove("error", "ok");
  if (kind) els.status.classList.add(kind);
}

function readHistory() {
  try {
    const raw = sessionStorage.getItem(HISTORY_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

function pushHistory(entry) {
  const next = [entry, ...readHistory().filter((h) => h.original !== entry.original)].slice(0, MAX_HISTORY);
  sessionStorage.setItem(HISTORY_KEY, JSON.stringify(next));
}

function renderHistory() {
  const items = readHistory();
  els.historyList.replaceChildren();
  for (const item of items) {
    const li = document.createElement("li");
    li.className = "history-item";
    li.tabIndex = 0;
    li.innerHTML = `<div><strong>${escapeHtml(item.filename || "Dockerfile")}</strong><span>${formatTime(item.at)}</span></div>`;
    const restore = () => {
      els.original.value = item.original || "";
      els.converted.value = item.converted || "";
      currentFilename = item.filename || "";
      els.filenameHint.textContent = currentFilename;
      setOutputsEnabled(Boolean(item.converted));
      setStatus("Restored from browser history.", "ok");
    };
    li.addEventListener("click", restore);
    li.addEventListener("keydown", (e) => {
      if (e.key === "Enter" || e.key === " ") {
        e.preventDefault();
        restore();
      }
    });
    els.historyList.appendChild(li);
  }
}

function formatTime(iso) {
  try {
    return new Date(iso).toLocaleString();
  } catch {
    return iso || "";
  }
}

function escapeHtml(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

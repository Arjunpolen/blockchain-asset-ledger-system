const forms = {
  create: document.getElementById("createForm"),
  update: document.getElementById("updateForm"),
  read: document.getElementById("readForm"),
  history: document.getElementById("historyForm"),
};

const controls = {
  listAssets: document.getElementById("listAssets"),
};

const statusViews = {
  create: document.getElementById("createStatus"),
  update: document.getElementById("updateStatus"),
};

const resultViews = {
  readRows: document.getElementById("readRows"),
  historyRows: document.getElementById("historyRows"),
  allAssetsRows: document.getElementById("allAssetsRows"),
};

const toast = document.getElementById("toast");
let toastTimer;

function escapeHtml(value) {
  return String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function setInlineStatus(el, kind, text) {
  el.textContent = text;
  el.classList.remove("ok", "error");
  if (kind) {
    el.classList.add(kind);
  }
}

function showToast(kind, message) {
  toast.textContent = message;
  toast.classList.remove("error", "show");
  if (kind === "error") {
    toast.classList.add("error");
  }
  toast.classList.add("show");
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => {
    toast.classList.remove("show");
  }, 2200);
}

function asNumber(value) {
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : 0;
}

function getValue(source, keys, fallback = "") {
  if (!source || typeof source !== "object") {
    return fallback;
  }
  for (const key of keys) {
    if (source[key] !== undefined && source[key] !== null && source[key] !== "") {
      return source[key];
    }
  }
  return fallback;
}

function formatAmount(value) {
  const parsed = Number(value);
  if (!Number.isFinite(parsed)) {
    return "-";
  }
  return parsed.toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

function formatTime(value) {
  if (!value) {
    return "-";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return String(value);
  }
  return date.toLocaleString();
}

function shortTxId(value) {
  const txId = String(value || "");
  if (txId.length <= 14) {
    return txId || "-";
  }
  return `${txId.slice(0, 14)}...`;
}

function badgeClass(status) {
  const normalized = String(status || "").toLowerCase();
  if (normalized === "active") {
    return "active";
  }
  if (normalized === "inactive") {
    return "inactive";
  }
  if (normalized === "deleted") {
    return "deleted";
  }
  return "unknown";
}

function statusBadge(status) {
  const text = status ? String(status) : "unknown";
  return `<span class="badge ${badgeClass(text)}">${escapeHtml(text)}</span>`;
}

function setTableRows(target, rows, emptyText, colspan) {
  if (!rows.length) {
    target.innerHTML = `<tr class="empty-row"><td colspan="${colspan}">${escapeHtml(emptyText)}</td></tr>`;
    return;
  }
  target.innerHTML = rows.join("");
}

async function callApi(method, endpoint, body) {
  const options = {
    method,
    headers: {
      "Content-Type": "application/json",
    },
  };

  if (body !== undefined) {
    options.body = JSON.stringify(body);
  }

  const response = await fetch(endpoint, options);
  const text = await response.text();
  let parsedBody = {};
  try {
    parsedBody = text ? JSON.parse(text) : {};
  } catch (_error) {
    parsedBody = text;
  }

  if (!response.ok || (parsedBody && parsedBody.success === false)) {
    const message = parsedBody && parsedBody.message ? parsedBody.message : `Request failed (${response.status})`;
    throw new Error(message);
  }

  return parsedBody;
}

function renderReadAsset(asset) {
  if (!asset || typeof asset !== "object") {
    setTableRows(resultViews.readRows, [], "No record loaded.", 2);
    return;
  }

  const dealerID = getValue(asset, ["dealerID", "DealerID"], "-");
  const msisdn = getValue(asset, ["msisdn", "MSISDN"], "-");
  const owner = getValue(asset, ["owner", "Owner"], "-");
  const status = getValue(asset, ["status", "Status"], "unknown");
  const balance = formatAmount(getValue(asset, ["balance", "Balance"], null));
  const transType = getValue(asset, ["transType", "TransType"], "-");
  const transAmount = formatAmount(getValue(asset, ["transAmount", "TransAmount"], null));
  const remarks = getValue(asset, ["remarks", "Remarks"], "-");
  const mpin = getValue(asset, ["mpin", "MPIN"], "");
  const maskedMPIN = mpin ? "*".repeat(String(mpin).length) : "-";

  const rows = [
    `<tr><td>Dealer ID</td><td>${escapeHtml(dealerID)}</td></tr>`,
    `<tr><td>MSISDN</td><td>${escapeHtml(msisdn)}</td></tr>`,
    `<tr><td>Owner</td><td>${escapeHtml(owner)}</td></tr>`,
    `<tr><td>Status</td><td>${statusBadge(status)}</td></tr>`,
    `<tr><td>Balance</td><td>${escapeHtml(balance)}</td></tr>`,
    `<tr><td>Transaction Type</td><td>${escapeHtml(transType)}</td></tr>`,
    `<tr><td>Transaction Amount</td><td>${escapeHtml(transAmount)}</td></tr>`,
    `<tr><td>Remarks</td><td>${escapeHtml(remarks)}</td></tr>`,
    `<tr><td>MPIN</td><td>${escapeHtml(maskedMPIN)}</td></tr>`,
  ];

  setTableRows(resultViews.readRows, rows, "No record loaded.", 2);
}

function renderHistory(historyRecords) {
  const entries = Array.isArray(historyRecords) ? historyRecords : [];
  const rows = entries.map((entry) => {
    const txId = getValue(entry, ["txId", "TxID", "txID"], "-");
    const timestamp = formatTime(getValue(entry, ["timestamp", "Timestamp"], ""));
    const isDelete = Boolean(getValue(entry, ["isDelete", "IsDelete"], false));
    const record = getValue(entry, ["record", "Record"], {});

    const type = isDelete ? "delete" : getValue(record, ["transType", "TransType"], "-");
    const amount = isDelete ? "-" : formatAmount(getValue(record, ["transAmount", "TransAmount"], null));
    const balance = isDelete ? "-" : formatAmount(getValue(record, ["balance", "Balance"], null));
    const status = isDelete ? "deleted" : getValue(record, ["status", "Status"], "unknown");
    const remarks = isDelete ? "Record deleted" : getValue(record, ["remarks", "Remarks"], "-");

    return `
      <tr>
        <td><span class="mono truncate" title="${escapeHtml(txId)}">${escapeHtml(shortTxId(txId))}</span></td>
        <td>${escapeHtml(timestamp)}</td>
        <td>${escapeHtml(type)}</td>
        <td>${escapeHtml(amount)}</td>
        <td>${escapeHtml(balance)}</td>
        <td>${statusBadge(status)}</td>
        <td>${escapeHtml(remarks)}</td>
      </tr>
    `;
  });

  setTableRows(resultViews.historyRows, rows, "No history loaded.", 7);
}

function renderAssetList(assets) {
  const entries = Array.isArray(assets) ? assets : [];
  entries.sort((a, b) => {
    const left = String(getValue(a, ["dealerID", "DealerID"], ""));
    const right = String(getValue(b, ["dealerID", "DealerID"], ""));
    return left.localeCompare(right);
  });

  const rows = entries.map((asset) => {
    const dealerID = getValue(asset, ["dealerID", "DealerID"], "-");
    const msisdn = getValue(asset, ["msisdn", "MSISDN"], "-");
    const owner = getValue(asset, ["owner", "Owner"], "-");
    const balance = formatAmount(getValue(asset, ["balance", "Balance"], null));
    const status = getValue(asset, ["status", "Status"], "unknown");
    const transType = getValue(asset, ["transType", "TransType"], "-");
    const transAmount = formatAmount(getValue(asset, ["transAmount", "TransAmount"], null));

    return `
      <tr>
        <td>${escapeHtml(dealerID)}</td>
        <td>${escapeHtml(msisdn)}</td>
        <td>${escapeHtml(owner)}</td>
        <td>${escapeHtml(balance)}</td>
        <td>${statusBadge(status)}</td>
        <td>${escapeHtml(transType)}</td>
        <td>${escapeHtml(transAmount)}</td>
      </tr>
    `;
  });

  setTableRows(resultViews.allAssetsRows, rows, "No assets loaded.", 7);
}

function showTableError(target, message, colspan) {
  setTableRows(target, [], message, colspan);
}

async function refreshAssets() {
  const result = await callApi("GET", "/assets");
  renderAssetList(result.data || result);
}

forms.create.addEventListener("submit", async (event) => {
  event.preventDefault();
  setInlineStatus(statusViews.create, "", "");

  const formData = new FormData(forms.create);
  const payload = {
    dealerID: String(formData.get("dealerID") || "").trim(),
    msisdn: String(formData.get("msisdn") || "").trim(),
    mpin: String(formData.get("mpin") || "").trim(),
    balance: asNumber(formData.get("balance")),
    status: String(formData.get("status") || "").trim(),
    owner: String(formData.get("owner") || "").trim(),
  };

  try {
    await callApi("POST", "/assets", payload);
    setInlineStatus(statusViews.create, "ok", "Asset created successfully.");
    showToast("ok", "Asset created.");
    await refreshAssets();
  } catch (error) {
    setInlineStatus(statusViews.create, "error", String(error.message || error));
    showToast("error", "Failed to create asset.");
  }
});

forms.update.addEventListener("submit", async (event) => {
  event.preventDefault();
  setInlineStatus(statusViews.update, "", "");

  const formData = new FormData(forms.update);
  const dealerID = String(formData.get("dealerID") || "").trim();
  const payload = {
    balance: asNumber(formData.get("balance")),
    status: String(formData.get("status") || "").trim(),
    transAmount: asNumber(formData.get("transAmount")),
    transType: String(formData.get("transType") || "").trim(),
    remarks: String(formData.get("remarks") || "").trim(),
  };

  try {
    await callApi("PUT", `/assets/${encodeURIComponent(dealerID)}`, payload);
    setInlineStatus(statusViews.update, "ok", "Asset updated successfully.");
    showToast("ok", "Asset updated.");
    await refreshAssets();
  } catch (error) {
    setInlineStatus(statusViews.update, "error", String(error.message || error));
    showToast("error", "Failed to update asset.");
  }
});

forms.read.addEventListener("submit", async (event) => {
  event.preventDefault();
  const formData = new FormData(forms.read);
  const dealerID = String(formData.get("dealerID") || "").trim();

  try {
    const result = await callApi("GET", `/assets/${encodeURIComponent(dealerID)}`);
    renderReadAsset(result.data || result);
    showToast("ok", "Asset loaded.");
  } catch (error) {
    showTableError(resultViews.readRows, String(error.message || error), 2);
    showToast("error", "Failed to load asset.");
  }
});

forms.history.addEventListener("submit", async (event) => {
  event.preventDefault();
  const formData = new FormData(forms.history);
  const dealerID = String(formData.get("dealerID") || "").trim();

  try {
    const result = await callApi("GET", `/assets/${encodeURIComponent(dealerID)}/history`);
    renderHistory(result.data || result);
    showToast("ok", "History loaded.");
  } catch (error) {
    showTableError(resultViews.historyRows, String(error.message || error), 7);
    showToast("error", "Failed to load history.");
  }
});

controls.listAssets.addEventListener("click", async () => {
  try {
    await refreshAssets();
    showToast("ok", "Asset list loaded.");
  } catch (error) {
    showTableError(resultViews.allAssetsRows, String(error.message || error), 7);
    showToast("error", "Failed to load assets.");
  }
});

window.addEventListener("DOMContentLoaded", async () => {
  try {
    await refreshAssets();
  } catch (_error) {
    // Keep default empty row if initial load fails.
  }
});

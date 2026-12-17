import { formatTime, historyUrl, pageCount, pageLink, parseQuery } from "./lib.js";

const state = parseQuery(window.location.search);

function cell(text, className) {
  const td = document.createElement("td");
  td.textContent = text ?? "";
  if (className) td.className = className;
  return td;
}

function userCell(username) {
  const td = document.createElement("td");
  const a = document.createElement("a");
  a.href = pageLink({ user: username, page: 1 });
  a.textContent = username;
  td.append(a);
  return td;
}

function render(data) {
  const rows = document.getElementById("rows");
  rows.replaceChildren(
    ...data.items.map((item) => {
      const tr = document.createElement("tr");
      tr.append(
        cell(item.number, "number"),
        cell(formatTime(item.issued_at)),
        userCell(item.username),
        cell(item.host),
        cell(item.remote_addr),
        cell(item.user_agent, "client"),
      );
      return tr;
    }),
  );
  const pages = pageCount(data.total);
  document.getElementById("status").textContent = data.total ? "" : "No numbers yet.";
  document.getElementById("page").textContent = `Page ${state.page} of ${pages}`;
  const prev = document.getElementById("prev");
  const next = document.getElementById("next");
  prev.disabled = state.page <= 1;
  next.disabled = state.page >= pages;
  prev.onclick = () => window.location.assign(pageLink({ ...state, page: state.page - 1 }));
  next.onclick = () => window.location.assign(pageLink({ ...state, page: state.page + 1 }));
}

async function load() {
  if (state.user) {
    document.getElementById("filter").hidden = false;
    document.getElementById("filter-user").textContent = state.user;
  }
  try {
    const resp = await fetch(historyUrl(state));
    if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
    render(await resp.json());
  } catch (err) {
    document.getElementById("status").textContent = `Could not load the history: ${err.message}`;
  }
}

load();

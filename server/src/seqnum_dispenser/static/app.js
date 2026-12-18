import {
  LANGUAGES,
  formatTime,
  nextSort,
  sortState,
  historyUrl,
  pageCount,
  pageLink,
  parseQuery,
  pickLanguage,
  relativeTime,
  translate,
} from "./lib.js";

const state = parseQuery(window.location.search);
let texts = {};
const t = (key, vars) => translate(texts, key, vars);

/** Load the texts of ?lang= or else the browser's language (English when that fails) and put them into the page. */
async function localize() {
  const preferred = state.lang ?? pickLanguage(navigator.languages ?? [navigator.language]);
  let lang = null;
  for (const candidate of new Set([preferred, LANGUAGES[0]])) {
    try {
      const resp = await fetch(`lang/${candidate}.json`);
      if (!resp.ok) continue;
      texts = await resp.json();
      lang = candidate;
      break;
    } catch {
      // the next candidate
    }
  }
  if (!lang) return;
  document.documentElement.lang = lang;
  document.title = t("title");
  for (const el of document.querySelectorAll("[data-i18n]")) el.textContent = t(el.dataset.i18n);
  for (const el of document.querySelectorAll("[data-i18n-aria-label]")) {
    el.setAttribute("aria-label", t(el.dataset.i18nAriaLabel));
  }
}

/** "Numbers of {{user}}" with the user name in bold, wherever the language puts it. */
function showFilter(user) {
  const [before, after = ""] = (texts.filter ?? "Numbers of {{user}}").split("{{user}}");
  const strong = document.createElement("strong");
  strong.textContent = user;
  document.getElementById("filter-text").replaceChildren(before, strong, after);
  document.getElementById("everyone").href = pageLink({ ...state, user: null, page: 1 });
  document.getElementById("filter").hidden = false;
}

function cell(text, className) {
  const td = document.createElement("td");
  td.textContent = text ?? "";
  if (className) td.className = className;
  return td;
}

/** The number as inline code, like `2026-0042` in Markdown. */
function numberCell(number) {
  const td = document.createElement("td");
  const code = document.createElement("code");
  code.textContent = number;
  td.append(code);
  return td;
}

function userCell(username) {
  const td = document.createElement("td");
  const a = document.createElement("a");
  a.href = pageLink({ ...state, user: username, page: 1 });
  a.textContent = username;
  td.append(a);
  return td;
}

function timeCell(iso, now) {
  const td = cell(relativeTime(iso, now, texts));
  td.title = formatTime(iso, undefined, { seconds: true });
  return td;
}

let shown = null;

/** The column headers sort: a click loads the first page in the new order. */
function wireSorting() {
  for (const th of document.querySelectorAll("th[data-sort]")) {
    th.setAttribute("aria-sort", sortState(state.sort, th.dataset.sort));
    th.querySelector("button").onclick = () =>
      window.location.assign(pageLink({ ...state, page: 1, sort: nextSort(state.sort, th.dataset.sort) }));
  }
}

function render(data) {
  shown = data;
  const now = new Date();
  const rows = document.getElementById("rows");
  rows.replaceChildren(
    ...data.items.map((item) => {
      const tr = document.createElement("tr");
      tr.append(
        numberCell(item.number),
        timeCell(item.issued_at, now),
        userCell(item.username),
        cell(item.host),
        cell(item.remote_addr),
        cell(item.user_agent, "client"),
      );
      return tr;
    }),
  );
  const pages = pageCount(data.total);
  document.getElementById("status").textContent = data.total ? "" : t("empty");
  document.getElementById("page").textContent = t("page", { page: state.page, pages });
  const prev = document.getElementById("prev");
  const next = document.getElementById("next");
  prev.disabled = state.page <= 1;
  next.disabled = state.page >= pages;
  prev.onclick = () => window.location.assign(pageLink({ ...state, page: state.page - 1 }));
  next.onclick = () => window.location.assign(pageLink({ ...state, page: state.page + 1 }));
}

async function load() {
  await localize();
  wireSorting();
  try {
    if (state.user) showFilter(state.user);
    const resp = await fetch(historyUrl(state));
    if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
    render(await resp.json());
  } catch (err) {
    document.getElementById("status").textContent = t("load_failed", { error: err.message });
  }
}

load();
// the relative times move on, by the second within the first minute
setInterval(() => shown && render(shown), 1000);

// Pure helpers of the history page; app.js wires them to the DOM. Unit tested with `node --test`.

export const PAGE_SIZE = 20;

/** The API's sort keys; numbers and times start descending (newest first), text ascending. */
export const SORT_KEYS = ["number", "time", "user", "host", "ip", "client"];
export const DEFAULT_SORT = "-number";
const DESCENDING_FIRST = new Set(["number", "time"]);

/** Read the page state from a query string: `?user=jdoe&page=2&sort=user`. */
export function parseQuery(search) {
  const params = new URLSearchParams(search);
  const page = Number.parseInt(params.get("page") ?? "1", 10);
  const user = params.get("user");
  const sort = params.get("sort");
  const lang = params.get("lang");
  return {
    user: user && /^[A-Za-z0-9._-]{1,64}$/.test(user) ? user : null,
    page: Number.isInteger(page) && page > 0 ? page : 1,
    sort: sort && SORT_KEYS.includes(sort.replace(/^-/, "")) ? sort : DEFAULT_SORT,
    lang: LANGUAGES.includes(lang) ? lang : null,
  };
}

/** The sort after a click on a column: the same column flips, another one starts in its natural direction. */
export function nextSort(current, key) {
  if (current.replace(/^-/, "") === key) return current.startsWith("-") ? key : `-${key}`;
  return DESCENDING_FIRST.has(key) ? `-${key}` : key;
}

/** How a column is sorted now: "descending", "ascending" or "none" (the aria-sort values). */
export function sortState(current, key) {
  if (current.replace(/^-/, "") !== key) return "none";
  return current.startsWith("-") ? "descending" : "ascending";
}

/** The API path for a page state, relative to the page, so a URL prefix needs no change here. */
export function historyUrl({ user, page, sort = DEFAULT_SORT }) {
  const base = user ? `api/history/${encodeURIComponent(user)}` : "api/history";
  return `${base}?page=${page}&size=${PAGE_SIZE}&sort=${encodeURIComponent(sort)}`;
}

/** The page link for a page state. */
export function pageLink({ user, page, sort = DEFAULT_SORT, lang = null }) {
  const params = new URLSearchParams();
  if (user) params.set("user", user);
  if (page > 1) params.set("page", String(page));
  if (sort !== DEFAULT_SORT) params.set("sort", sort);
  if (lang) params.set("lang", lang);
  const query = params.toString();
  return query ? `?${query}` : "./";
}

export function pageCount(total, size = PAGE_SIZE) {
  return Math.max(1, Math.ceil(total / size));
}

/** Calendar parts of a time in a time zone (undefined = the browser's). */
function localParts(date, timeZone) {
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hourCycle: "h23",
  }).formatToParts(date);
  const get = (type) => parts.find((p) => p.type === type)?.value ?? "";
  return {
    day: `${get("year")}-${get("month")}-${get("day")}`,
    minute: `${get("hour")}:${get("minute")}`,
    second: get("second"),
  };
}

/**
 * An ISO time as local ISO 8601 date and time, e.g. "2026-12-17 10:42" (with seconds: "2026-12-17 10:42:05").
 * Not the OS's date format: a browser only knows its language's formats (Intl), not the OS date settings, so an
 * Intl long date would look like neither.
 */
export function formatTime(iso, timeZone, { seconds = false } = {}) {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  const p = localParts(date, timeZone);
  return `${p.day} ${p.minute}${seconds ? `:${p.second}` : ""}`;
}

/**
 * A time of today relative to `now` ("12 seconds ago", "5 minutes ago", "3 hours ago"); an older one as formatTime.
 * The texts come from lang/<lang>.json.
 */
export function relativeTime(iso, now, texts, timeZone) {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  if (localParts(date, timeZone).day !== localParts(now, timeZone).day) return formatTime(iso, timeZone);
  const seconds = Math.max(0, Math.floor((now.getTime() - date.getTime()) / 1000));
  if (seconds < 60) return translate(texts, "seconds_ago", { count: seconds });
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return translate(texts, "minutes_ago", { count: minutes });
  return translate(texts, "hours_ago", { count: Math.floor(minutes / 60) });
}

/** The languages with a lang/<lang>.json; the first one is the fallback. */
export const LANGUAGES = ["en", "hu"];

/** The first of the browser's (by default the OS's) preferred languages that the page has, e.g. "hu-HU" -> "hu". */
export function pickLanguage(preferred, available = LANGUAGES) {
  for (const tag of preferred ?? []) {
    const primary = String(tag).toLowerCase().split(/[-_]/)[0];
    if (available.includes(primary)) return primary;
  }
  return available[0];
}

/**
 * A text with its `{{name}}` placeholders filled; a missing key shows itself. With a `count` it takes the i18next
 * plural form `<key>_one` or `<key>_other` when the language has it.
 */
export function translate(texts, key, vars = {}) {
  let text = texts?.[key];
  if ("count" in vars) {
    text = texts?.[`${key}_${vars.count === 1 ? "one" : "other"}`] ?? text;
  }
  text ??= key;
  return text.replace(/{{(\w+)}}/g, (whole, name) => (name in vars ? String(vars[name]) : whole));
}

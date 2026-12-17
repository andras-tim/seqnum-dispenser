// Pure helpers of the history page; app.js wires them to the DOM. Unit tested with `node --test`.

export const PAGE_SIZE = 20;

/** Read the page state from a query string: `?user=jdoe&page=2`. */
export function parseQuery(search) {
  const params = new URLSearchParams(search);
  const page = Number.parseInt(params.get("page") ?? "1", 10);
  const user = params.get("user");
  return {
    user: user && /^[A-Za-z0-9._-]{1,64}$/.test(user) ? user : null,
    page: Number.isInteger(page) && page > 0 ? page : 1,
  };
}

/** The API path for a page state, relative to the page, so a URL prefix needs no change here. */
export function historyUrl({ user, page }) {
  const base = user ? `api/history/${encodeURIComponent(user)}` : "api/history";
  return `${base}?page=${page}&size=${PAGE_SIZE}`;
}

/** The page link for a page state. */
export function pageLink({ user, page }) {
  const params = new URLSearchParams();
  if (user) params.set("user", user);
  if (page > 1) params.set("page", String(page));
  const query = params.toString();
  return query ? `?${query}` : "./";
}

export function pageCount(total, size = PAGE_SIZE) {
  return Math.max(1, Math.ceil(total / size));
}

/** An ISO time as local date and time, e.g. "2026-12-17 10:42". */
export function formatTime(iso, timeZone) {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  }).formatToParts(date);
  const get = (type) => parts.find((p) => p.type === type)?.value ?? "";
  return `${get("year")}-${get("month")}-${get("day")} ${get("hour")}:${get("minute")}`;
}

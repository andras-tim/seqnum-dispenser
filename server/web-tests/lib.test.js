import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";

import {
  LANGUAGES,
  PAGE_SIZE,
  formatTime,
  historyUrl,
  pageCount,
  nextSort,
  pageLink,
  parseQuery,
  pickLanguage,
  relativeTime,
  sortState,
  translate,
} from "../src/seqnum_dispenser/static/lib.js";

test("parseQuery reads user and page", () => {
  assert.deepEqual(parseQuery("?user=jdoe&page=3"), { user: "jdoe", page: 3, sort: "-number", lang: null });
  assert.deepEqual(parseQuery(""), { user: null, page: 1, sort: "-number", lang: null });
});

test("parseQuery drops a bad user or page", () => {
  assert.deepEqual(parseQuery("?user=a%2Fb&page=-2"), { user: null, page: 1, sort: "-number", lang: null });
  assert.deepEqual(parseQuery("?page=abc"), { user: null, page: 1, sort: "-number", lang: null });
});

test("historyUrl is relative and paged", () => {
  assert.equal(historyUrl({ user: null, page: 1 }), `api/history?page=1&size=${PAGE_SIZE}&sort=-number`);
  assert.equal(
    historyUrl({ user: "jdoe", page: 2 }),
    `api/history/jdoe?page=2&size=${PAGE_SIZE}&sort=-number`,
  );
});

test("pageLink round-trips through parseQuery", () => {
  assert.equal(pageLink({ user: null, page: 1 }), "./");
  const link = pageLink({ user: "jdoe", page: 4, sort: "ip" });
  assert.equal(link, "?user=jdoe&page=4&sort=ip");
  assert.deepEqual(parseQuery(link), { user: "jdoe", page: 4, sort: "ip", lang: null });
});

test("pageCount has at least one page", () => {
  assert.equal(pageCount(0), 1);
  assert.equal(pageCount(20), 1);
  assert.equal(pageCount(21), 2);
});

test("formatTime shows the local ISO date and time", () => {
  assert.equal(formatTime("2026-12-31T23:30:00Z", "Europe/Budapest"), "2027-01-01 00:30");
  assert.equal(formatTime("2026-06-01T10:05:09Z", "UTC", { seconds: true }), "2026-06-01 10:05:09");
  assert.equal(formatTime("garbage", "UTC"), "garbage");
});

test("relativeTime is relative within the day, then the ISO date", () => {
  const texts = {
    seconds_ago_one: "{{count}} second ago",
    seconds_ago_other: "{{count}} seconds ago",
    minutes_ago_one: "{{count}} minute ago",
    minutes_ago_other: "{{count}} minutes ago",
    hours_ago_one: "{{count}} hour ago",
    hours_ago_other: "{{count}} hours ago",
  };
  const now = new Date("2026-12-18T12:00:00Z");
  const rel = (iso) => relativeTime(iso, now, texts, "UTC");
  assert.equal(rel("2026-12-18T11:59:30Z"), "30 seconds ago");
  assert.equal(rel("2026-12-18T11:59:59Z"), "1 second ago");
  assert.equal(rel("2026-12-18T11:59:00Z"), "1 minute ago");
  assert.equal(rel("2026-12-18T11:05:00Z"), "55 minutes ago");
  assert.equal(rel("2026-12-18T10:59:00Z"), "1 hour ago");
  assert.equal(rel("2026-12-18T00:10:00Z"), "11 hours ago");
  assert.equal(rel("2026-12-17T23:59:00Z"), "2026-12-17 23:59");
  assert.equal(relativeTime("garbage", now, texts, "UTC"), "garbage");
});

test("translate takes the plural form for a count", () => {
  const texts = { n_one: "{{count}} item", n_other: "{{count}} items", plain: "{{count}} x" };
  assert.equal(translate(texts, "n", { count: 1 }), "1 item");
  assert.equal(translate(texts, "n", { count: 3 }), "3 items");
  assert.equal(translate(texts, "plain", { count: 3 }), "3 x");
});

test("pickLanguage follows the preference order", () => {
  assert.equal(pickLanguage(["hu-HU", "en-US"]), "hu");
  assert.equal(pickLanguage(["de-DE", "hu"]), "hu");
  assert.equal(pickLanguage(["en-GB", "hu-HU"]), "en");
  assert.equal(pickLanguage(["de", "fr"]), "en");
  assert.equal(pickLanguage([]), "en");
  assert.equal(pickLanguage(undefined), "en");
});

test("translate fills placeholders and shows a missing key", () => {
  const texts = { page: "Page {{page}} of {{pages}}" };
  assert.equal(translate(texts, "page", { page: 2, pages: 5 }), "Page 2 of 5");
  assert.equal(translate(texts, "page", { page: 2 }), "Page 2 of {{pages}}");
  assert.equal(translate(texts, "nope"), "nope");
});

const staticDir = new URL("../src/seqnum_dispenser/static/", import.meta.url);
const load = (name) => JSON.parse(readFileSync(new URL(`lang/${name}.json`, staticDir), "utf8"));
const placeholders = (text) => [...text.matchAll(/{{\w+}}/g)].map((m) => m[0]).sort();

test("every language has the English keys and placeholders", () => {
  const en = load("en");
  for (const lang of LANGUAGES) {
    const texts = load(lang);
    assert.deepEqual(Object.keys(texts).sort(), Object.keys(en).sort(), lang);
    for (const [key, text] of Object.entries(en)) {
      assert.deepEqual(placeholders(texts[key]), placeholders(text), `${lang} ${key}`);
    }
  }
});

test("every key the page uses is in English", () => {
  const en = load("en");
  const html = readFileSync(new URL("index.html", staticDir), "utf8");
  const js = readFileSync(new URL("app.js", staticDir), "utf8");
  const keys = [
    ...[...html.matchAll(/data-i18n(?:-aria-label)?="(\w+)"/g)].map((m) => m[1]),
    ...[...js.matchAll(/\bt\("(\w+)"/g)].map((m) => m[1]),
    "filter",
  ];
  for (const key of keys) assert.ok(key in en, key);
});

test("the sort goes through the query, the API URL and the page links", () => {
  assert.equal(parseQuery("").sort, "-number");
  assert.equal(parseQuery("?sort=user").sort, "user");
  assert.equal(parseQuery("?sort=-ip").sort, "-ip");
  assert.equal(parseQuery("?sort=evil").sort, "-number");
  assert.equal(historyUrl({ user: null, page: 1, sort: "-user" }), "api/history?page=1&size=20&sort=-user");
  assert.equal(pageLink({ user: null, page: 1, sort: "-number", lang: null }), "./");
  assert.equal(pageLink({ user: "jdoe", page: 2, sort: "host" }), "?user=jdoe&page=2&sort=host");
});

test("a click flips the same column, a new one starts in its natural direction", () => {
  assert.equal(nextSort("-number", "number"), "number");
  assert.equal(nextSort("number", "number"), "-number");
  assert.equal(nextSort("-number", "user"), "user");
  assert.equal(nextSort("user", "time"), "-time");
  assert.equal(sortState("-user", "user"), "descending");
  assert.equal(sortState("user", "user"), "ascending");
  assert.equal(sortState("user", "host"), "none");
});

test("parseQuery takes a known lang, and pageLink keeps it", () => {
  assert.equal(parseQuery("?lang=hu").lang, "hu");
  assert.equal(parseQuery("?lang=de").lang, null);
  assert.equal(parseQuery("?lang=HU").lang, null);
  const link = pageLink({ user: "jdoe", page: 2, sort: "-number", lang: "hu" });
  assert.equal(link, "?user=jdoe&page=2&lang=hu");
  assert.deepEqual(parseQuery(link), { user: "jdoe", page: 2, sort: "-number", lang: "hu" });
});

import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";

import {
  LANGUAGES,
  PAGE_SIZE,
  formatTime,
  historyUrl,
  pageCount,
  pageLink,
  parseQuery,
  pickLanguage,
  translate,
} from "../src/seqnum_dispenser/static/lib.js";

test("parseQuery reads user and page", () => {
  assert.deepEqual(parseQuery("?user=jdoe&page=3"), { user: "jdoe", page: 3 });
  assert.deepEqual(parseQuery(""), { user: null, page: 1 });
});

test("parseQuery drops a bad user or page", () => {
  assert.deepEqual(parseQuery("?user=a%2Fb&page=-2"), { user: null, page: 1 });
  assert.deepEqual(parseQuery("?page=abc"), { user: null, page: 1 });
});

test("historyUrl is relative and paged", () => {
  assert.equal(historyUrl({ user: null, page: 1 }), `api/history?page=1&size=${PAGE_SIZE}`);
  assert.equal(historyUrl({ user: "jdoe", page: 2 }), `api/history/jdoe?page=2&size=${PAGE_SIZE}`);
});

test("pageLink round-trips through parseQuery", () => {
  assert.equal(pageLink({ user: null, page: 1 }), "./");
  const link = pageLink({ user: "jdoe", page: 4 });
  assert.equal(link, "?user=jdoe&page=4");
  assert.deepEqual(parseQuery(link), { user: "jdoe", page: 4 });
});

test("pageCount has at least one page", () => {
  assert.equal(pageCount(0), 1);
  assert.equal(pageCount(20), 1);
  assert.equal(pageCount(21), 2);
});

test("formatTime shows local date and time", () => {
  assert.equal(formatTime("2026-12-31T23:30:00Z", "Europe/Budapest"), "2027-01-01 00:30");
  assert.equal(formatTime("2026-06-01T10:05:00Z", "UTC"), "2026-06-01 10:05");
  assert.equal(formatTime("garbage", "UTC"), "garbage");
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

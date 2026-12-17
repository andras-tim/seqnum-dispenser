import assert from "node:assert/strict";
import { test } from "node:test";

import {
  PAGE_SIZE,
  formatTime,
  historyUrl,
  pageCount,
  pageLink,
  parseQuery,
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

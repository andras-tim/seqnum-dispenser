"""The hard rule: a number is never issued twice, under any race."""

import multiprocessing
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime

from seqnum_dispenser.storage import Store
from tests.conftest import BUDAPEST, FakeClock

THREADS = 16
PER_THREAD = 25


def _issue_many(path: str, count: int, tag: str) -> list[int]:
    store = Store(path, 1, FakeClock(datetime(2026, 6, 1, tzinfo=BUDAPEST)))
    return [store.issue(username=tag, host="pc", remote_addr="127.0.0.1").issued.n for _ in range(count)]


def _check(numbers: list[int], store: Store) -> None:
    assert len(numbers) == len(set(numbers)), "a number was issued twice"
    assert sorted(numbers) == list(range(1, len(numbers) + 1)), "n is not contiguous"
    _, total = store.history()
    assert total == len(numbers)


def test_threads_never_get_the_same_number(store):
    with ThreadPoolExecutor(THREADS) as pool:
        futures = [pool.submit(_issue_many, store.path, PER_THREAD, f"t{i}") for i in range(THREADS)]
        numbers = [n for f in futures for n in f.result()]
    _check(numbers, store)


def test_processes_never_get_the_same_number(store):
    ctx = multiprocessing.get_context("spawn")
    with ctx.Pool(4) as pool:
        results = pool.starmap(_issue_many, [(store.path, PER_THREAD, f"p{i}") for i in range(4)])
    _check([n for r in results for n in r], store)


def test_api_under_concurrency(client):
    def one(i: int) -> str:
        resp = client.post("/api/new", json={"host": "pc"}, headers={"X-Remote-User": f"u{i % 5}"})
        assert resp.status_code == 201
        return resp.json()["number"]

    with ThreadPoolExecutor(8) as pool:
        numbers = list(pool.map(one, range(100)))
    assert len(set(numbers)) == 100

import sqlite3
from datetime import datetime

import pytest

from seqnum_dispenser.storage import ImportRefused, Store, format_number
from tests.conftest import BUDAPEST, FakeClock


def issue(store: Store, user: str = "jdoe", **kw):
    return store.issue(username=user, host="pc1", remote_addr="10.0.0.1", **kw).issued


def tables(store: Store) -> list[str]:
    with sqlite3.connect(store.path) as conn:
        rows = conn.execute("SELECT name FROM sqlite_master WHERE type='table' AND name LIKE 'issued_%'")
        return sorted(r[0] for r in rows)


@pytest.mark.parametrize(
    ("year", "n", "text"),
    [(2026, 1, "2026-0001"), (2026, 42, "2026-0042"), (2026, 9999, "2026-9999"), (2026, 12345, "2026-12345")],
)
def test_format_number(year, n, text):
    assert format_number(year, n) == text


def test_year_change_restarts_n(store, clock):
    clock.now = datetime(2026, 12, 31, 23, 59, 59, tzinfo=BUDAPEST)
    issue(store)
    assert issue(store).number == "2026-0002"
    clock.now = datetime(2027, 1, 1, 0, 0, 0, tzinfo=BUDAPEST)
    assert issue(store).number == "2027-0001"
    assert store.counters() == {2026: 2, 2027: 1}


def test_issued_at_is_utc(store, clock):
    clock.now = datetime(2027, 1, 1, 0, 30, tzinfo=BUDAPEST)
    got = issue(store)
    assert got.year == 2027  # the local year, while UTC is still 2026
    assert got.issued_at == "2026-12-31T23:30:00Z"


def test_retention_keeps_current_and_previous_year(db_path):
    clock = FakeClock(datetime(2024, 3, 1, tzinfo=BUDAPEST))
    store = Store(db_path, keep_old_years=1, clock=clock)
    store.init()
    for year in (2024, 2025, 2026):
        clock.now = datetime(year, 3, 1, tzinfo=BUDAPEST)
        issue(store)
    assert tables(store) == ["issued_2025", "issued_2026"]
    assert store.counters() == {2024: 1, 2025: 1, 2026: 1}  # counters stay


def test_retention_zero_keeps_only_current_year(db_path):
    clock = FakeClock(datetime(2025, 3, 1, tzinfo=BUDAPEST))
    store = Store(db_path, keep_old_years=0, clock=clock)
    store.init()
    issue(store)
    clock.now = datetime(2026, 3, 1, tzinfo=BUDAPEST)
    issue(store)
    assert tables(store) == ["issued_2026"]


def test_retention_runs_at_start(db_path):
    clock = FakeClock(datetime(2024, 3, 1, tzinfo=BUDAPEST))
    Store(db_path, keep_old_years=5, clock=clock).init()
    issue(Store(db_path, keep_old_years=5, clock=clock))
    clock.now = datetime(2026, 3, 1, tzinfo=BUDAPEST)
    Store(db_path, keep_old_years=1, clock=clock).init()
    assert tables(Store(db_path, 1, clock)) == []


def test_clock_back_into_a_dropped_year_continues_its_counter(db_path):
    clock = FakeClock(datetime(2024, 3, 1, tzinfo=BUDAPEST))
    store = Store(db_path, keep_old_years=0, clock=clock)
    store.init()
    issue(store)
    issue(store)
    clock.now = datetime(2025, 3, 1, tzinfo=BUDAPEST)
    issue(store)  # drops issued_2024
    clock.now = datetime(2024, 12, 1, tzinfo=BUDAPEST)
    assert issue(store).number == "2024-0003"


def test_history_spans_years(store, clock):
    clock.now = datetime(2025, 12, 31, 23, 0, tzinfo=BUDAPEST)
    issue(store, user="a")
    clock.now = datetime(2026, 1, 1, 1, 0, tzinfo=BUDAPEST)
    issue(store, user="a")
    items, total = store.history("a")
    assert total == 2
    assert [i.number for i in items] == ["2026-0001", "2025-0001"]


def test_history_sort_spans_years(store, clock):
    clock.now = datetime(2025, 12, 31, 23, 0, tzinfo=BUDAPEST)
    issue(store, user="b")
    clock.now = datetime(2026, 1, 1, 1, 0, tzinfo=BUDAPEST)
    issue(store, user="a")
    assert [i.number for i in store.history(sort="number")[0]] == ["2025-0001", "2026-0001"]
    assert [i.number for i in store.history(sort="user")[0]] == ["2026-0001", "2025-0001"]
    with pytest.raises(ValueError):
        store.history(sort="n; DROP TABLE counter")


def test_import_counter(store):
    store.import_counter(2026, 1234)
    assert issue(store).number == "2026-1235"
    items, _ = store.history("import")
    assert [i.number for i in items] == ["2026-1234"]


def test_import_counter_refuses_going_back(store):
    for _ in range(3):
        issue(store)
    with pytest.raises(ImportRefused):
        store.import_counter(2026, 3)
    with pytest.raises(ImportRefused):
        store.import_counter(2026, 0)
    store.import_counter(2026, 10)
    assert issue(store).n == 11


def test_newer_schema_is_refused(db_path, clock):
    with sqlite3.connect(db_path) as conn:
        conn.execute("PRAGMA user_version = 99")
    with pytest.raises(RuntimeError):
        Store(db_path, 1, clock).init()


def test_init_is_idempotent(store, clock):
    issue(store)
    store.init()
    assert issue(store).n == 2

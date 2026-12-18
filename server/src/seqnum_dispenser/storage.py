"""SQLite storage: a per-year counter and one log table per year.

A number is never issued twice: the counter row of a year only moves up inside a BEGIN IMMEDIATE
transaction (SQLite's write lock is taken before anything is read), and `n` is the primary key of the year's
log table, a second, independent guard. Counter rows are never deleted, so dropping a year's log frees
no number.
"""

import re
import sqlite3
from contextlib import closing, contextmanager
from dataclasses import asdict, dataclass
from datetime import UTC
from pathlib import Path
from typing import Any

from seqnum_dispenser.config import Clock

SCHEMA_VERSION = 1
_TABLE_RE = re.compile(r"^issued_(\d{4})$")


def format_number(year: int, n: int) -> str:
    return f"{year:04d}-{n:04d}"


def _table(year: int) -> str:
    # The only place a table name is built: from an int, so it cannot carry SQL.
    return f"issued_{int(year):04d}"


@dataclass(frozen=True)
class Issued:
    year: int
    n: int
    issued_at: str
    username: str
    host: str
    remote_addr: str
    user_agent: str | None

    @property
    def number(self) -> str:
        return format_number(self.year, self.n)

    def as_dict(self) -> dict[str, Any]:
        return {"number": self.number, **asdict(self)}


@dataclass(frozen=True)
class IssueResult:
    issued: Issued
    replayed: bool  # True: an earlier issue with the same Idempotency-Key


class ImportRefused(Exception):
    pass


# The sortable columns of the history; issued_at follows the number, so "time" sorts like "number".
SORT_KEYS: dict[str, tuple[str, ...]] = {
    "number": ("year", "n"),
    "time": ("issued_at",),
    "user": ("username",),
    "host": ("host",),
    "ip": ("remote_addr",),
    "client": ("user_agent",),
}


class Store:
    def __init__(self, path: str | Path, keep_old_years: int, clock: Clock) -> None:
        self.path = str(path)
        self.keep_old_years = keep_old_years
        self.clock = clock

    @contextmanager
    def _connect(self):
        # isolation_level=None: no implicit transactions, every BEGIN is explicit
        with closing(sqlite3.connect(self.path, timeout=5.0, isolation_level=None)) as conn:
            conn.row_factory = sqlite3.Row
            conn.execute("PRAGMA busy_timeout = 5000")
            conn.execute("PRAGMA synchronous = FULL")
            yield conn

    def init(self) -> None:
        Path(self.path).parent.mkdir(parents=True, exist_ok=True)
        with self._connect() as conn:
            conn.execute("PRAGMA journal_mode = WAL")
            version = conn.execute("PRAGMA user_version").fetchone()[0]
            if version > SCHEMA_VERSION:
                raise RuntimeError(f"database schema {version} is newer than this server ({SCHEMA_VERSION})")
            if version < 1:
                conn.execute("BEGIN IMMEDIATE")
                conn.execute(
                    "CREATE TABLE IF NOT EXISTS counter (year INTEGER PRIMARY KEY, last INTEGER NOT NULL)"
                )
                conn.execute(f"PRAGMA user_version = {SCHEMA_VERSION}")
                conn.execute("COMMIT")
            conn.execute("BEGIN IMMEDIATE")
            dropped = self._apply_retention(conn, self.clock().year)
            conn.execute("COMMIT")
            if dropped:
                conn.execute("VACUUM")

    # -- helpers inside a transaction ------------------------------------------------------------------------

    @staticmethod
    def _years(conn: sqlite3.Connection) -> list[int]:
        rows = conn.execute("SELECT name FROM sqlite_master WHERE type = 'table' AND name LIKE 'issued_%'")
        years = [int(m.group(1)) for (name,) in rows if (m := _TABLE_RE.match(name))]
        return sorted(years, reverse=True)

    @staticmethod
    def _ensure_table(conn: sqlite3.Connection, year: int) -> bool:
        table = _table(year)
        exists = conn.execute(
            "SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?", (table,)
        ).fetchone()
        if exists:
            return False
        conn.execute(f"""CREATE TABLE {table} (
                n           INTEGER PRIMARY KEY,
                issued_at   TEXT    NOT NULL,
                username    TEXT    NOT NULL,
                host        TEXT    NOT NULL,
                user_agent  TEXT,
                remote_addr TEXT    NOT NULL,
                request_id  TEXT    UNIQUE,
                meta        TEXT    NOT NULL DEFAULT '{{}}'
            )""")
        conn.execute(f"CREATE INDEX {table}_username ON {table} (username, n DESC)")
        return True

    def _apply_retention(self, conn: sqlite3.Connection, current_year: int) -> list[int]:
        oldest_kept = current_year - self.keep_old_years
        dropped = [y for y in self._years(conn) if y < oldest_kept]
        for year in dropped:
            conn.execute(f"DROP TABLE {_table(year)}")
        return dropped

    @staticmethod
    def _row(year: int, row: sqlite3.Row) -> Issued:
        return Issued(
            year=year,
            n=row["n"],
            issued_at=row["issued_at"],
            username=row["username"],
            host=row["host"],
            remote_addr=row["remote_addr"],
            user_agent=row["user_agent"],
        )

    def _find_request(self, conn: sqlite3.Connection, request_id: str) -> Issued | None:
        for year in self._years(conn):
            row = conn.execute(f"SELECT * FROM {_table(year)} WHERE request_id = ?", (request_id,)).fetchone()
            if row:
                return self._row(year, row)
        return None

    # -- public API ------------------------------------------------------------------------------------------

    def issue(
        self,
        username: str,
        host: str,
        remote_addr: str,
        user_agent: str | None = None,
        request_id: str | None = None,
    ) -> IssueResult:
        now = self.clock()
        year = now.year
        issued_at = now.astimezone(UTC).isoformat(timespec="seconds").replace("+00:00", "Z")
        dropped: list[int] = []
        with self._connect() as conn:
            conn.execute("BEGIN IMMEDIATE")
            try:
                if request_id and (earlier := self._find_request(conn, request_id)):
                    conn.execute("ROLLBACK")
                    return IssueResult(earlier, replayed=True)
                if self._ensure_table(conn, year):
                    dropped = self._apply_retention(conn, year)
                (n,) = conn.execute(
                    "INSERT INTO counter (year, last) VALUES (?, 1) "
                    "ON CONFLICT (year) DO UPDATE SET last = last + 1 RETURNING last",
                    (year,),
                ).fetchone()
                conn.execute(
                    f"INSERT INTO {_table(year)} (n, issued_at, username, host, user_agent, remote_addr, "
                    "request_id) VALUES (?, ?, ?, ?, ?, ?, ?)",
                    (n, issued_at, username, host, user_agent, remote_addr, request_id),
                )
                conn.execute("COMMIT")
            except BaseException:
                if conn.in_transaction:
                    conn.execute("ROLLBACK")
                raise
            if dropped:
                conn.execute("VACUUM")
        issued = Issued(year, n, issued_at, username, host, remote_addr, user_agent)
        return IssueResult(issued, replayed=False)

    def history(
        self, username: str | None = None, page: int = 1, size: int = 20, sort: str = "-number"
    ) -> tuple[list[Issued], int]:
        """A page of the log, newest first by default; `sort` is a SORT_KEYS key, `-` first for descending."""
        key = sort.removeprefix("-")
        if key not in SORT_KEYS:
            raise ValueError(f"unknown sort key {sort!r}")
        direction = "DESC" if sort.startswith("-") else "ASC"
        order = ", ".join(f"{column} {direction}" for column in SORT_KEYS[key])
        if key != "number":
            order += ", year DESC, n DESC"  # a stable order within equal values
        with self._connect() as conn:
            years = self._years(conn)
            if not years:
                return [], 0
            union = " UNION ALL ".join(f"SELECT {y} AS year, * FROM {_table(y)}" for y in years)
            where, params = ("WHERE username = ?", [username]) if username is not None else ("", [])
            total = conn.execute(f"SELECT count(*) FROM ({union}) {where}", params).fetchone()[0]
            rows = conn.execute(
                f"SELECT * FROM ({union}) {where} ORDER BY {order} LIMIT ? OFFSET ?",
                [*params, size, (page - 1) * size],
            ).fetchall()
        return [self._row(row["year"], row) for row in rows], total

    def counters(self) -> dict[int, int]:
        with self._connect() as conn:
            return dict(conn.execute("SELECT year, last FROM counter ORDER BY year").fetchall())

    def ping(self) -> None:
        with self._connect() as conn:
            conn.execute("SELECT 1").fetchone()

    def import_counter(self, year: int, last: int, host: str = "import") -> None:
        """Continue an existing counter: the next issue of `year` gets `last + 1`."""
        if last < 1:
            raise ImportRefused("last must be 1 or more")
        issued_at = self.clock().astimezone(UTC).isoformat(timespec="seconds").replace("+00:00", "Z")
        with self._connect() as conn:
            conn.execute("BEGIN IMMEDIATE")
            try:
                row = conn.execute("SELECT last FROM counter WHERE year = ?", (year,)).fetchone()
                if row and row[0] >= last:
                    raise ImportRefused(f"{year} has already issued up to {row[0]}, not lower than {last}")
                self._ensure_table(conn, year)
                conn.execute(
                    "INSERT INTO counter (year, last) VALUES (?, ?) "
                    "ON CONFLICT (year) DO UPDATE SET last = excluded.last",
                    (year, last),
                )
                conn.execute(
                    f"INSERT INTO {_table(year)} (n, issued_at, username, host, remote_addr) "
                    "VALUES (?, ?, 'import', ?, '')",
                    (last, issued_at, host),
                )
                conn.execute("COMMIT")
            except BaseException:
                if conn.in_transaction:
                    conn.execute("ROLLBACK")
                raise

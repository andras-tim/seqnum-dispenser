from datetime import datetime
from zoneinfo import ZoneInfo

import pytest
from fastapi.testclient import TestClient

from seqnum_dispenser.app import create_app
from seqnum_dispenser.config import Settings
from seqnum_dispenser.storage import Store

BUDAPEST = ZoneInfo("Europe/Budapest")


class FakeClock:
    def __init__(self, now: datetime) -> None:
        self.now = now

    def __call__(self) -> datetime:
        return self.now


@pytest.fixture
def clock() -> FakeClock:
    return FakeClock(datetime(2026, 6, 1, 12, 0, tzinfo=BUDAPEST))


@pytest.fixture
def db_path(tmp_path):
    return tmp_path / "seqnum.sqlite3"


@pytest.fixture
def store(db_path, clock) -> Store:
    s = Store(db_path, keep_old_years=1, clock=clock)
    s.init()
    return s


@pytest.fixture
def client(db_path, store) -> TestClient:
    app = create_app(Settings(db_path=str(db_path)), store=store)
    return TestClient(app)


def new(client: TestClient, user: str = "jdoe", host: str = "pc1", **headers: str):
    hdrs = {"X-Remote-User": user, **{k.replace("_", "-"): v for k, v in headers.items()}}
    return client.post("/api/new", json={"host": host}, headers=hdrs)

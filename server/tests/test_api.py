import pytest

from tests.conftest import new


def test_new_returns_the_next_number(client):
    first = new(client, User_Agent="seqnum-tray/1.0.0 (test; amd64)")
    assert first.status_code == 201
    body = first.json()
    assert body["number"] == "2026-0001"
    assert (body["year"], body["n"]) == (2026, 1)
    assert body["username"] == "jdoe"
    assert body["host"] == "pc1"
    assert body["remote_addr"] == "testclient"
    assert body["user_agent"] == "seqnum-tray/1.0.0 (test; amd64)"
    assert body["issued_at"].endswith("Z")
    assert new(client).json()["number"] == "2026-0002"


@pytest.mark.parametrize("user", [None, "", "   "])
def test_missing_or_empty_user_is_400_and_issues_nothing(client, user):
    headers = {} if user is None else {"X-Remote-User": user}
    resp = client.post("/api/new", json={"host": "pc1"}, headers=headers)
    assert resp.status_code == 400
    assert client.get("/api/history").json()["total"] == 0


@pytest.mark.parametrize("user", ["j doe", "j/doe", "x" * 65, "jdoe;drop"])
def test_invalid_user_is_422(client, user):
    assert new(client, user=user).status_code == 422


@pytest.mark.parametrize("host", ["", "pc 1", "x" * 65])
def test_invalid_host_is_422(client, host):
    assert new(client, host=host).status_code == 422


def test_idempotency_key_replays_the_same_number(client):
    first = new(client, Idempotency_Key="k-1")
    again = new(client, Idempotency_Key="k-1")
    other = new(client, Idempotency_Key="k-2")
    assert first.status_code == 201
    assert again.status_code == 200
    assert again.json()["number"] == first.json()["number"]
    assert other.json()["n"] == first.json()["n"] + 1


def test_user_agent_is_cut_to_256(client):
    assert len(new(client, User_Agent="a" * 1000).json()["user_agent"]) == 256


def test_history_is_newest_first_and_paged(client):
    for i in range(25):
        new(client, user="alice" if i % 2 else "bob")
    page1 = client.get("/api/history").json()
    assert page1["total"] == 25
    assert page1["size"] == 20
    assert [i["n"] for i in page1["items"]] == list(range(25, 5, -1))
    page2 = client.get("/api/history", params={"page": 2}).json()
    assert [i["n"] for i in page2["items"]] == list(range(5, 0, -1))
    assert client.get("/api/history", params={"page": 9}).json()["items"] == []


def test_user_history_filters_on_username(client):
    for user in ["alice", "bob", "alice", "carol", "alice"]:
        new(client, user=user)
    resp = client.get("/api/history/alice", params={"size": 2}).json()
    assert resp["total"] == 3
    assert [i["n"] for i in resp["items"]] == [5, 3]
    assert {i["username"] for i in resp["items"]} == {"alice"}
    assert client.get("/api/history/nobody").json() == {"items": [], "page": 1, "size": 20, "total": 0}


def test_history_sorts_on_a_column(client):
    for user in ["carol", "alice", "bob", "alice"]:
        new(client, user=user)

    def by(sort):
        items = client.get("/api/history", params={"sort": sort}).json()["items"]
        return [(i["username"], i["n"]) for i in items]

    assert by("user") == [("alice", 4), ("alice", 2), ("bob", 3), ("carol", 1)]
    assert by("-user") == [("carol", 1), ("bob", 3), ("alice", 4), ("alice", 2)]
    assert [n for _, n in by("number")] == [1, 2, 3, 4]
    assert [n for _, n in by("-number")] == [4, 3, 2, 1]
    assert client.get("/api/history/alice", params={"sort": "number"}).json()["items"][0]["n"] == 2


@pytest.mark.parametrize("sort", ["name", "--user", "user;drop", ""])
def test_history_rejects_an_unknown_sort(client, sort):
    assert client.get("/api/history", params={"sort": sort}).status_code == 422


@pytest.mark.parametrize("params", [{"page": 0}, {"size": 0}, {"size": 101}])
def test_history_rejects_bad_paging(client, params):
    assert client.get("/api/history", params=params).status_code == 422


def test_health(client):
    assert client.get("/api/health").json()["status"] == "ok"


def test_static_ui_is_served(client):
    resp = client.get("/")
    assert resp.status_code == 200
    assert "text/html" in resp.headers["content-type"]
    assert client.get("/app.js").status_code == 200
    assert client.get("/style.css").status_code == 200
    assert client.get("/favicon.svg").headers["content-type"] == "image/svg+xml"
    assert client.get("/favicon.png").headers["content-type"] == "image/png"


def test_ui_files_are_revalidated(client):
    for path in ("/", "/app.js", "/lang/hu.json"):
        assert client.get(path).headers["cache-control"] == "no-cache", path


def test_ui_texts_are_served_in_utf8(client):
    resp = client.get("/lang/hu.json")
    assert resp.status_code == 200
    assert resp.json()["title"] == "Sorszámok"
    assert client.get("/lang/en.json").json()["title"] == "Sequence numbers"


def test_root_path_serves_the_app_under_the_prefix(db_path, store):
    from fastapi.testclient import TestClient

    from seqnum_dispenser.app import create_app
    from seqnum_dispenser.config import Settings

    app = create_app(Settings(db_path=str(db_path), root_path="/seqnum"), store=store)
    client = TestClient(app, follow_redirects=False)
    resp = client.post("/seqnum/api/new", json={"host": "pc1"}, headers={"X-Remote-User": "jdoe"})
    assert resp.status_code == 201
    assert client.get("/seqnum/api/history/jdoe").json()["total"] == 1
    assert "text/html" in client.get("/seqnum/").headers["content-type"]
    assert client.get("/").headers["location"] == "/seqnum/"
    assert client.get("/seqnum").headers["location"] == "/seqnum/"
    assert client.get("/api/health").status_code == 404

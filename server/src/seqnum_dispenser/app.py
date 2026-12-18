"""The HTTP API and the static web UI."""

import re
from importlib.resources import files
from typing import Annotated, Any

from fastapi import Body, FastAPI, Header, HTTPException, Path, Query, Request, Response
from fastapi.responses import RedirectResponse
from fastapi.staticfiles import StaticFiles
from pydantic import BaseModel, Field
from starlette.applications import Starlette
from starlette.routing import Mount, Route

from seqnum_dispenser import __version__
from seqnum_dispenser.config import Settings
from seqnum_dispenser.storage import SORT_KEYS, Issued, Store

NAME_PATTERN = r"^[A-Za-z0-9._-]{1,64}$"
USER_AGENT_MAX = 256
PAGE_SIZE_MAX = 100
SORT_PATTERN = "^-?(" + "|".join(SORT_KEYS) + ")$"


class RevalidatedStaticFiles(StaticFiles):
    """The UI files with `Cache-Control: no-cache`: a browser checks them (ETag) on every load, so an upgrade
    never mixes a cached app.js with a new index.html."""

    def file_response(self, *args: Any, **kwargs: Any) -> Response:
        resp = super().file_response(*args, **kwargs)
        resp.headers["Cache-Control"] = "no-cache"
        return resp


class NewRequest(BaseModel):
    host: str = Field(pattern=NAME_PATTERN, description="the requesting machine, e.g. pc1")


class IssuedOut(BaseModel):
    number: str
    year: int
    n: int
    issued_at: str
    username: str
    host: str
    remote_addr: str
    user_agent: str | None


class HistoryOut(BaseModel):
    items: list[IssuedOut]
    page: int
    size: int
    total: int


def _out(issued: Issued) -> IssuedOut:
    return IssuedOut(**issued.as_dict())


def _username(x_remote_user: str | None) -> str:
    # 400, never 401: a 401 makes a browser pop up a login dialog
    name = (x_remote_user or "").strip()
    if not name:
        raise HTTPException(status_code=400, detail="X-Remote-User header is missing or empty")
    if not re.fullmatch(NAME_PATTERN, name):
        raise HTTPException(status_code=422, detail="X-Remote-User must be 1-64 chars of A-Z a-z 0-9 . _ -")
    return name


def create_app(settings: Settings | None = None, store: Store | None = None) -> Starlette:
    """The app, under SEQNUM_ROOT_PATH when it is set (e.g. /seqnum/api/new); `/` then redirects there."""
    settings = settings or Settings.from_env()
    if store is None:
        store = Store(settings.db_path, settings.keep_old_years, settings.clock())
    store.init()

    app = FastAPI(title="seqnum-dispenser", version=__version__)
    app.state.store = store

    @app.post("/api/new", status_code=201, response_model=IssuedOut)
    def new_number(
        request: Request,
        response: Response,
        body: Annotated[NewRequest, Body()],
        x_remote_user: Annotated[str | None, Header()] = None,
        idempotency_key: Annotated[str | None, Header(max_length=128)] = None,
        user_agent: Annotated[str | None, Header()] = None,
    ) -> Any:
        username = _username(x_remote_user)
        remote_addr = request.client.host if request.client else ""
        result = store.issue(
            username=username,
            host=body.host,
            remote_addr=remote_addr,
            user_agent=user_agent[:USER_AGENT_MAX] if user_agent else None,
            request_id=idempotency_key or None,
        )
        if result.replayed:
            response.status_code = 200
        return _out(result.issued)

    def _history(username: str | None, page: int, size: int, sort: str) -> HistoryOut:
        items, total = store.history(username=username, page=page, size=size, sort=sort)
        return HistoryOut(items=[_out(i) for i in items], page=page, size=size, total=total)

    sort_query = Query(
        pattern=SORT_PATTERN, description="a column, `-` in front for descending: " + ", ".join(SORT_KEYS)
    )

    @app.get("/api/history", response_model=HistoryOut)
    def history(
        page: Annotated[int, Query(ge=1)] = 1,
        size: Annotated[int, Query(ge=1, le=PAGE_SIZE_MAX)] = 20,
        sort: Annotated[str, sort_query] = "-number",
    ) -> Any:
        return _history(None, page, size, sort)

    @app.get("/api/history/{username}", response_model=HistoryOut)
    def user_history(
        username: Annotated[str, Path(pattern=NAME_PATTERN)],
        page: Annotated[int, Query(ge=1)] = 1,
        size: Annotated[int, Query(ge=1, le=PAGE_SIZE_MAX)] = 20,
        sort: Annotated[str, sort_query] = "-number",
    ) -> Any:
        return _history(username, page, size, sort)

    @app.get("/api/health")
    def health() -> dict[str, str]:
        store.ping()
        return {"status": "ok", "version": __version__}

    static_dir = files("seqnum_dispenser") / "static"
    app.mount("/", RevalidatedStaticFiles(directory=str(static_dir), html=True), name="static")
    prefix = settings.root_path
    if not prefix:
        return app
    outer = Starlette(
        routes=[
            Route("/", lambda _: RedirectResponse(prefix + "/")),
            Route(prefix, lambda _: RedirectResponse(prefix + "/")),
            Mount(prefix, app=app),
        ]
    )
    outer.state.store = store
    return outer

"""`seqnum-server`: run the server, or import an existing counter."""

import argparse
import sys

from seqnum_dispenser import __version__
from seqnum_dispenser.config import Settings
from seqnum_dispenser.storage import ImportRefused, Store


def _serve(args: argparse.Namespace, settings: Settings) -> int:
    import uvicorn

    from seqnum_dispenser.app import create_app

    app = create_app(settings)
    forwarded = settings.forwarded_allow_ips
    uvicorn.run(
        app,
        host=args.host,
        port=args.port,
        workers=1,
        proxy_headers=bool(forwarded),
        forwarded_allow_ips=forwarded or None,
        server_header=False,
    )
    return 0


def _import_counter(args: argparse.Namespace, settings: Settings) -> int:
    store = Store(settings.db_path, settings.keep_old_years, settings.clock())
    store.init()
    try:
        store.import_counter(args.year, args.last)
    except ImportRefused as exc:
        print(f"refused: {exc}", file=sys.stderr)
        return 1
    print(f"{args.year}: next number is {args.last + 1}")
    return 0


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(prog="seqnum-server", description="seqnum-dispenser server")
    parser.add_argument("--version", action="version", version=__version__)
    sub = parser.add_subparsers(dest="command", required=True)

    serve = sub.add_parser("serve", help="run the HTTP server")
    serve.add_argument("--host", default="0.0.0.0")  # noqa: S104 - a container listens on all interfaces
    serve.add_argument("--port", type=int, default=8000)
    serve.set_defaults(func=_serve)

    imp = sub.add_parser("import-counter", help="continue an existing counter: the next number is LAST + 1")
    imp.add_argument("year", type=int)
    imp.add_argument("last", type=int)
    imp.set_defaults(func=_import_counter)

    args = parser.parse_args(argv)
    return args.func(args, Settings.from_env())


if __name__ == "__main__":
    sys.exit(main())

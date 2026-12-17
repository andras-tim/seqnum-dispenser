"""seqnum-dispenser: yearly document sequence numbers over HTTP."""

from importlib.metadata import PackageNotFoundError, version

try:
    __version__ = version("seqnum-dispenser")
except PackageNotFoundError:  # running from a source tree without an install
    __version__ = "0.0.0"

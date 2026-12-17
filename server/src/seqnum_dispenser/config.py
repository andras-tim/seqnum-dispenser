"""Server settings, all from the environment."""

import os
from collections.abc import Callable, Mapping
from dataclasses import dataclass
from datetime import datetime
from zoneinfo import ZoneInfo

Clock = Callable[[], datetime]


def local_clock(tz_name: str | None) -> Clock:
    """Return a clock in the TZ zone, or in the process's local time when TZ is unset."""
    if tz_name:
        # a leading ':' is the POSIX form of a zone file name
        zone = ZoneInfo(tz_name.removeprefix(":"))
        return lambda: datetime.now(zone)
    return lambda: datetime.now().astimezone()


@dataclass(frozen=True)
class Settings:
    db_path: str = "/data/seqnum.sqlite3"
    keep_old_years: int = 1
    root_path: str = ""
    forwarded_allow_ips: str = ""
    tz_name: str | None = None

    @classmethod
    def from_env(cls, env: Mapping[str, str] | None = None) -> Settings:
        env = os.environ if env is None else env
        keep = int(env.get("SEQNUM_KEEP_OLD_YEARS", "1"))
        if keep < 0:
            raise ValueError("SEQNUM_KEEP_OLD_YEARS must be 0 or more")
        return cls(
            db_path=env.get("SEQNUM_DB", cls.db_path),
            keep_old_years=keep,
            root_path=env.get("SEQNUM_ROOT_PATH", "").rstrip("/"),
            forwarded_allow_ips=env.get("SEQNUM_FORWARDED_ALLOW_IPS", ""),
            tz_name=env.get("TZ") or None,
        )

    def clock(self) -> Clock:
        return local_clock(self.tz_name)

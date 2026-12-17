import pytest

from seqnum_dispenser import cli
from seqnum_dispenser.config import Settings, local_clock


def test_settings_defaults():
    s = Settings.from_env({})
    assert (s.db_path, s.keep_old_years, s.root_path, s.tz_name) == ("/data/seqnum.sqlite3", 1, "", None)


def test_settings_from_env():
    s = Settings.from_env(
        {"SEQNUM_DB": "/x.db", "SEQNUM_KEEP_OLD_YEARS": "3", "SEQNUM_ROOT_PATH": "/seqnum/", "TZ": "UTC"}
    )
    assert (s.db_path, s.keep_old_years, s.root_path, s.tz_name) == ("/x.db", 3, "/seqnum", "UTC")


def test_negative_retention_is_refused():
    with pytest.raises(ValueError):
        Settings.from_env({"SEQNUM_KEEP_OLD_YEARS": "-1"})


@pytest.mark.parametrize("tz", ["Europe/Budapest", ":Europe/Budapest"])
def test_local_clock_with_tz(tz):
    assert str(local_clock(tz)().tzinfo) == "Europe/Budapest"


def test_local_clock_without_tz_is_aware():
    assert local_clock(None)().tzinfo is not None


def test_cli_import_counter(tmp_path, monkeypatch, capsys):
    monkeypatch.setenv("SEQNUM_DB", str(tmp_path / "db.sqlite3"))
    monkeypatch.setenv("TZ", "Europe/Budapest")
    assert cli.main(["import-counter", "2026", "41"]) == 0
    assert "next number is 42" in capsys.readouterr().out
    assert cli.main(["import-counter", "2026", "40"]) == 1
    assert "refused" in capsys.readouterr().err

import json
import os
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

from expedition_storage import STAMP, main, process_snapshot, prune, stamp


class StorageTest(unittest.TestCase):
    def test_only_expired_unmodified_captures_are_removed(self):
        with TemporaryDirectory() as temp:
            root = Path(temp)
            folder = root / "fenn-turn-a1BC23"
            folder.mkdir()
            marker = folder / ".expedition-captures"
            save = folder / "company.json"
            save.touch()
            old = folder / "jump.png"
            old.touch()
            changed = folder / "side.webp"
            changed.touch()
            linked = folder / "linked.jpg"
            linked.symlink_to(save)
            outside = root / "outside.png"
            outside.touch()
            records = {
                name: [0, str((folder / name).stat().st_mtime_ns)]
                for name in ["jump.png", "side.webp", "company.json", "linked.jpg", "../outside.png"]
            }
            marker.write_text(json.dumps(records))
            changed.write_bytes(b"keep")
            os.utime(marker, (1, 1))
            prune(root, None, "", 50000)
            self.assertTrue(old.exists())
            prune(root, None, str(folder), 90000)
            self.assertTrue(old.exists())
            prune(root, None, "", 90000)
            self.assertFalse(old.exists())
            self.assertFalse(marker.exists())
            for item in (changed, save, linked, outside):
                self.assertTrue(item.exists())

    @patch("expedition_storage.subprocess.Popen")
    def test_partial_listing_is_never_used(self, popen):
        listing = popen.return_value
        listing.communicate.side_effect = subprocess.TimeoutExpired("ps", 5, output=b"other")
        self.assertIsNone(process_snapshot())
        listing.kill.assert_called_once()
        listing.communicate.side_effect = None
        listing.communicate.return_value = (b"other", None)
        listing.returncode = 1
        self.assertIsNone(process_snapshot())

    @patch("expedition_storage.process_snapshot", return_value=None)
    @patch("sys.argv", ["expedition_storage.py", "prepare", "21305"])
    def test_unverified_processes_require_new_folder(self, snapshot):
        with TemporaryDirectory() as temp:
            root = Path(temp).resolve()
            with patch("expedition_storage.ROOT", root), patch("expedition_storage.prune") as cleanup:
                main()
                folder = root / "expedition-21305"
                folder.mkdir()
                marker = folder / STAMP
                marker.touch()
                with self.assertRaisesRegex(SystemExit, "active builds"):
                    main()
                self.assertTrue(marker.exists())
                cleanup.assert_not_called()

    def test_returning_benchmark_uses_parent_activity(self):
        with TemporaryDirectory() as temp:
            root = Path(temp)
            run = root / "expedition-benchmark-1Bc23D"
            folder = run / "returning"
            folder.mkdir(parents=True)
            capture = folder / "rook.png"
            capture.touch()
            report = folder / "report.json"
            report.touch()
            marker = folder / ".expedition-captures"
            marker.write_text(json.dumps({capture.name: [0, str(capture.stat().st_mtime_ns)]}))
            os.utime(marker, (1, 1))
            prune(root, None, str(run / "state"), 90000)
            self.assertTrue(capture.exists())
            prune(root, None, "", 90000)
            self.assertFalse(capture.exists())
            self.assertTrue(report.exists())

    def test_rotating_builds(self):
        with TemporaryDirectory() as temp:
            root = Path(temp)
            slots = []
            for port in range(20000, 20008):
                folder = root / f"expedition-{port}"
                (folder / "web").mkdir(parents=True)
                (folder / "web/index.pck").touch()
                (folder / "field").touch()
                stamp(folder)
                os.utime(folder / STAMP, (port, port))
                slots.append(folder)
            old, current, running, changed, private, linked, recent, rollback = slots
            (changed / "custom.json").touch()
            (private / STAMP).unlink()
            (linked / "other").symlink_to(old)
            os.utime(recent / STAMP, (29500, 29500))
            os.utime(rollback / STAMP, (29600, 29600))
            prune(root, current, str(running / "field"), 30000)
            self.assertFalse(old.exists())
            for folder in slots[1:]:
                self.assertTrue(folder.is_dir(), folder)
            prune(root, current, str(running / "field"), 40000)
            self.assertFalse(recent.exists())
            self.assertTrue(rollback.exists())

import os
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

from expedition_storage import STAMP, main, process_snapshot, prune, stamp


class StorageTest(unittest.TestCase):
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

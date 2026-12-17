import os
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

from expedition_storage import STAMP, prune, stamp


class StorageTest(unittest.TestCase):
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

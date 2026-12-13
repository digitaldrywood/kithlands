"""Run with python3 scripts/test_expedition_homelands.py."""

import hashlib
import json
import random
import tempfile
import unittest
from io import BytesIO
from pathlib import Path
from unittest.mock import patch
from zipfile import ZIP_DEFLATED, ZIP_STORED, ZipFile

import expedition_homelands as lands
import expedition_scenes as scenes


class LandscapeTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory(prefix="expedition-")
        self.addCleanup(temp.cleanup)
        root = Path(temp.name)
        self.game = root / "game"
        self.game.mkdir()
        self.manifest = self.game / "world_index.json"
        self.packs = root / "web" / "packs"
        self.raw = root / "mesh_cache" / "raw"
        self.raw.mkdir(parents=True)

    def stage(self, data):
        digest = hashlib.sha256(data).hexdigest()
        (self.raw / (digest + ".zip")).write_bytes(data)
        return {"hash": digest, "bytes": len(data)}

    def test_fallback(self):
        entry = self.stage(b"original")
        self.manifest.write_text(json.dumps({"a": entry}))
        with patch.object(scenes, "zstd", None):
            lands.main(self.game)
        self.assertEqual(json.loads(self.manifest.read_bytes()), {"a": entry})
        self.assertEqual((self.packs / (entry["hash"] + ".zip")).read_bytes(), b"original")

    @unittest.skipIf(scenes.zstd is None, "requires Python 3.14 Zstandard")
    def test_repack(self):
        # Include an exact multiple of the target block size and a partial block.
        chunk = random.Random(7).randbytes(4096)
        files = {"homelands/a.scn": chunk * 64, "homelands/b.scn": chunk * 8 + b"tail"}
        source = BytesIO()
        with ZipFile(source, "w", ZIP_DEFLATED) as archive, patch.object(scenes, "BLOCK", 4096):
            archive.writestr("homelands/", b"")
            for name, body in files.items():
                archive.writestr(name, scenes.encode(body))
        original = source.getvalue()
        entry = self.stage(original)
        path = self.raw / (entry["hash"] + ".zip")
        score = self.stage(b"music")
        initial = json.dumps({"a": entry, "score": score})
        self.manifest.write_text(initial)
        lands.main(self.game)
        manifest = self.manifest.read_bytes()
        index = json.loads(manifest)
        self.assertEqual(index["score"], score)
        self.assertEqual((self.packs / (score["hash"] + ".zip")).read_bytes(), b"music")
        self.assertFalse((self.packs / path.name).exists())
        result = (self.packs / (index["a"]["hash"] + ".zip")).read_bytes()
        self.assertEqual(hashlib.sha256(result).hexdigest(), index["a"]["hash"])
        self.assertEqual(len(result), index["a"]["bytes"])
        self.assertLess(len(result), len(original))
        self.assertEqual(path.read_bytes(), original)
        self.assertEqual(lands.repack(original), result)
        with ZipFile(BytesIO(result)) as archive:
            self.assertEqual(archive.namelist(), ["homelands/", *files])
            for name, body in files.items():
                self.assertEqual(archive.getinfo(name).compress_type, ZIP_STORED)
                self.assertEqual(scenes.decode(archive.read(name)), body)
        self.manifest.write_text(initial)
        lands.main(self.game)
        self.assertEqual(self.manifest.read_bytes(), manifest)
        self.manifest.write_text(initial)
        path.write_bytes(bytes(len(original)))
        with self.assertRaisesRegex(ValueError, "Invalid landscape"):
            lands.main(self.game)
        self.assertEqual(self.manifest.read_text(), initial)


if __name__ == "__main__":
    unittest.main()

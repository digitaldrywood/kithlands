"""Checks for the optional, lossless export step."""

import random
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import expedition_scenes as scenes


@unittest.skipIf(scenes.zstd is None, "Python 3.14 required for compression")
class SceneTest(unittest.TestCase):
    def test_block_boundary(self):
        for length in (0, 1, scenes.BLOCK - 1, scenes.BLOCK, scenes.BLOCK + 1):
            with self.subTest(length=length):
                data = b"x" * length
                self.assertEqual(scenes.decode(scenes.encode(data)), data)

    def test_replace_once_and_preserve_bad_input(self):
        body = random.Random(7).randbytes(4096) * 12
        with patch.object(scenes, "BLOCK", 4096):
            source = scenes.encode(body)
        with tempfile.TemporaryDirectory() as root:
            path = Path(root) / "sample.scn"
            path.write_bytes(source[:-1])
            with self.assertRaises(ValueError):
                scenes.compact(path)
            self.assertEqual(path.read_bytes(), source[:-1])
            path.write_bytes(source)
            self.assertGreater(scenes.compact(path), 0)
            self.assertEqual(scenes.compact(path), 0)
            self.assertEqual(scenes.decode(path.read_bytes()), body)


if __name__ == "__main__":
    unittest.main()

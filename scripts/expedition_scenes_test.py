"""Checks for the optional, lossless export step."""

import json
import random
import struct
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import expedition_heroes as heroes
import expedition_mesh as meshes
import expedition_scenes as scenes


class StartupPackTest(unittest.TestCase):
    def test_civic_cloth_keeps_geometry_and_tools(self):
        source = (Path(__file__).resolve().parents[1] / "godot/assets/civic.glb").read_bytes()
        result = bytearray(meshes.grade_civic_cloth(source))
        count = struct.unpack_from("<I", source, 12)[0]
        doc = json.loads(source[20 : 20 + count])
        for node in doc["nodes"]:
            if node["name"].endswith(("Work", "Shoe")):
                continue
            for part in doc["meshes"][node["mesh"]]["primitives"]:
                attr = doc["accessors"][part["attributes"]["COLOR_0"]]
                view = doc["bufferViews"][attr["bufferView"]]
                start = 28 + count + view.get("byteOffset", 0)
                end = start + view["byteLength"]
                self.assertNotEqual(result[start:end], source[start:end], node["name"])
                result[start:end] = source[start:end]
        self.assertEqual(result, source)

    def test_startup_graph(self):
        root = Path(__file__).resolve().parents[1]
        packs = heroes.pack_sources(root / "shared/field_origins.json")
        heroes.check_startup_preloads(root / "godot", packs)
        for finish, owner in (("pelt", "region"), ("fleece", "mount_ram"), ("plumage", "mount_drake")):
            self.assertEqual([name for name, files in packs.items() if f"surfaces/{finish}.png" in files], [owner])

    def test_nested_deferred_texture(self):
        with tempfile.TemporaryDirectory() as directory:
            game = Path(directory)
            packs = {"region": ["surfaces/swell.png"]}
            (game / "expedition.gd").write_text('const Actor = preload("res://actor.gd")')
            (game / "actor.gd").write_text('extends "res://hide.gd"')
            hide = game / "hide.gd"
            hide.write_text('var wave = load("res://surfaces/swell.png")')
            heroes.check_startup_preloads(game, packs)
            hide.write_text('const WAVE = preload("res://surfaces/swell.png")')
            with self.assertRaisesRegex(ValueError, "actor.gd -> hide.gd -> surfaces/swell.png"):
                heroes.check_startup_preloads(game, packs)


class NodeIdTest(unittest.TestCase):
    def scene(self, ids, tail=scenes.SCENE_ENDS[0]):
        return (
            scenes.SCENE_HEADER
            + b"mesh"
            + scenes.field("node_count", 3, 2)
            + scenes.field("nodes", 32, 2)
            + struct.pack("<II", 20, 21)
            + scenes.field("node_ids", 32, len(ids))
            + struct.pack(f"<{len(ids)}I", *ids)
            + tail
        )

    def test_only_ids_change(self):
        for tail in scenes.SCENE_ENDS:
            expected = self.scene([1, 2], tail)
            for ids in ([543, 891], [21, 20], [1, 2]):
                self.assertEqual(scenes.stable_node_ids(self.scene(ids, tail)), expected)

    def test_skip_unknown_or_referenced_scenes(self):
        body = self.scene([24, 37])
        for other in (
            self.scene([42]),
            body[:-4],
            body.replace(b"node_ids", b"old_keys"),
            body.replace(b"mesh", scenes.field("node_count", 3, 1)),
            body.replace(scenes.field("id_paths", 30, 0), scenes.field("id_paths", 30, 1)),
            body.replace(scenes.SCENE_HEADER, struct.pack("<5I", 0, 0, 4, 8, 6)),
            body.replace(scenes.field("nodes", 32, 2), scenes.field("nodes", 32, 99)),
        ):
            self.assertEqual(scenes.stable_node_ids(other), other)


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

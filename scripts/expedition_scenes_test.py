"""Checks for the optional, lossless export step."""

import json
import random
import shutil
import struct
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import expedition_heroes as heroes
import expedition_mesh as meshes
import expedition_scenes as scenes


class TexturePackTest(unittest.TestCase):
    def texture(self, *levels):
        header = struct.pack("<4s8IIHHII", b"GST2", 1, 128, 128, 0, 0, 0, 0, 0, 2, 128, 128, len(levels) - 1, 5)
        return header + b"".join(struct.pack("<I", len(level)) + level for level in levels)

    def level(self, count):
        return b"RIFF" + struct.pack("<I", 8 + count) + b"WEBPVP8L" + bytes(count)

    def test_skip_unknown_or_incomplete_levels(self):
        good = self.texture(self.level(5000), self.level(10))
        for data in (good[:40], good[:-1], good + b"x", good.replace(b"VP8L", b"VP8 "), good.replace(b"GST2", b"GST3")):
            self.assertEqual(scenes.texture_levels(data), [])

    def test_reject_changed_pixels_and_larger_files(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "test.ctex"
            original = self.texture(self.level(5000))
            path.write_bytes(original)
            with patch.object(subprocess, "check_output", side_effect=[self.level(4500), b"a", b"b"]):
                with self.assertRaises(ValueError):
                    scenes.compact_texture(path)
            with patch.object(subprocess, "check_output", return_value=self.level(6000)):
                self.assertEqual(scenes.compact_texture(path), 0)
            self.assertEqual(path.read_bytes(), original)

    @unittest.skipUnless(shutil.which("cwebp") and shutil.which("dwebp"), "WebP tools unavailable")
    def test_transparent_channels_and_mip_chain(self):
        levels = []
        for width in (128, 64, 32):
            header = f"P7\nWIDTH {width}\nHEIGHT {width}\nDEPTH 4\nMAXVAL 255\nTUPLTYPE RGB_ALPHA\nENDHDR\n".encode()
            pixels = bytes(v for y in range(width) for x in range(width)
                           for v in (x, y, (x * y) % 256, 0 if x % 3 else 255))
            levels.append(subprocess.check_output(
                ["cwebp", "-quiet", "-lossless", "-exact", "-m", "0", "-q", "0", "-o", "-", "--", "-"],
                input=header + pixels,
            ))
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "layers.ctex"
            original = self.texture(*levels)
            path.write_bytes(original)
            saved = scenes.compact_texture(path)
            data = path.read_bytes()
            self.assertGreater(saved, 0)
            self.assertEqual(len(original) - len(data), saved)
            self.assertEqual(data[:52], original[:52])
            result = scenes.texture_levels(data)
            self.assertEqual(list(map(scenes.webp_pixels, levels)), list(map(scenes.webp_pixels, result)))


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

    def test_portrait_grade_only_changes_selected_rgb(self):
        assets = Path(__file__).resolve().parents[1] / "godot/assets"
        self.assertNotIn("ringmail", meshes.PORTRAIT_MATERIALS)
        for name in meshes.portrait_meshes():
            with self.subTest(name=name):
                source = (assets / f"{name}.glb").read_bytes()
                result = bytearray(meshes.grade_portrait(source))
                self.assertTrue(result != source, f"{name} stayed ungraded")
                visited = set()
                count = struct.unpack_from("<I", source, 12)[0]
                doc = json.loads(source[20 : 20 + count])
                for mesh in doc["meshes"]:
                    for part in mesh["primitives"]:
                        if doc["materials"][part["material"]]["name"] not in meshes.PORTRAIT_MATERIALS:
                            continue
                        if "COLOR_0" not in part["attributes"]:
                            continue
                        index = part["attributes"]["COLOR_0"]
                        if index in visited:
                            continue
                        visited.add(index)
                        attr = doc["accessors"][index]
                        self.assertEqual(attr["componentType"], 5123)
                        view = doc["bufferViews"][attr["bufferView"]]
                        stride = view.get("byteStride", 8 if attr["type"] == "VEC4" else 6)
                        start = 28 + count + view.get("byteOffset", 0) + attr.get("byteOffset", 0)
                        for i in range(attr["count"]):
                            offset = start + stride * i
                            before = struct.unpack_from("<3H", source, offset)
                            after = struct.unpack_from("<3H", result, offset)
                            for old, new in zip(before, after):
                                if new < old or new - old > 7000 or (not old and new):
                                    self.fail(f"{name} unexpected color change {old} to {new}")
                            result[offset : offset + 6] = source[offset : offset + 6]
                self.assertTrue(result == source, f"{name} changed outside the RGB channels")

    def test_startup_graph(self):
        root = Path(__file__).resolve().parents[1]
        packs = heroes.pack_sources(root / "shared/field_origins.json")
        heroes.check_startup_preloads(root / "godot", packs)
        self.assertIn("assets/tailor_civic.scn", packs["region"])
        self.assertNotIn("assets/civic.glb", packs["region"])
        self.assertEqual(packs["alden"], ["assets/hero.glb"])
        self.assertEqual([key for key, files in packs.items() if "assets/hero.glb" in files], ["alden"])
        for story in json.loads((root / "shared/field_origins.json").read_text())["stories"]:
            if story["id"] == "alden":
                continue
            self.assertIn(f"assets/tailor_{story['id']}.scn", packs[story["id"]])
            scene = f"assets/tailor_civic_{story['id']}.scn"
            self.assertEqual([key for key, files in packs.items() if scene in files], [story["id"]])
        for finish, owner in (
            ("bark", "oren"),
            ("pelt", "region"),
            ("fleece", "region"),
            ("plumage", "mount_drake"),
        ):
            self.assertEqual([name for name, files in packs.items() if f"surfaces/{finish}.png" in files], [owner])

    def test_ambient_loops_are_independent_of_the_field_and_opening_music(self):
        packs = heroes.pack_sources(heroes.GODOT.parent / "shared/field_origins.json")
        loops = {"river", "grove", "reef", "cavern", "caldera", "drizzle", "wind", "night"}
        self.assertCountEqual(packs["ambience"], [f"audio/{name}.ogg" for name in loops])
        for name, paths in packs.items():
            if name != "ambience":
                self.assertTrue(set(paths).isdisjoint(packs["ambience"]))
            self.assertNotIn("audio/reeds.ogg", paths)

    def test_creation_keeps_interface_audio_and_defers_field_media(self):
        packs = heroes.pack_sources(heroes.GODOT.parent / "shared/field_origins.json")
        field = set(packs["region"])
        sounds = {path.relative_to(heroes.GODOT).as_posix() for path in (heroes.GODOT / "audio/sfx").glob("*.wav")}
        self.assertEqual(sounds - field, {"audio/sfx/tap.wav", "audio/sfx/detent.wav", "audio/sfx/page.wav"})
        for name in ("patrols", "quarry", "regalia"):
            path = f"portraits/{name}.webp"
            self.assertIn(path, field)
            self.assertIn('importer="keep"', (heroes.GODOT / (path + ".import")).read_text())
            self.assertEqual(list(heroes.resources(heroes.GODOT, path)), [(path, (heroes.GODOT / path).read_bytes())])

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
    def scene(self, ids, minor=7, index=8, version=6):
        return (
            struct.pack("<5I", 0, 0, 4, minor, version)
            + b"mesh"
            + scenes.field("node_count", 3, 2)
            + scenes.field("nodes", 32, 2)
            + struct.pack("<II", 20, 21)
            + scenes.field("node_ids", 32, len(ids))
            + struct.pack(f"<{len(ids)}I", *ids)
            + scenes.EMPTY_REFERENCES
            + struct.pack("<II", index, 1)
            + b"RSRC"
        )

    def test_only_ids_change(self):
        for minor, index in ((7, 8), (7, 124), (8, 8), (8, 128)):
            with self.subTest(minor=minor, index=index):
                expected = self.scene([1, 2], minor, index)
                for ids in ([543, 891], [21, 20], [1, 2], [37, 37]):
                    self.assertEqual(scenes.stable_node_ids(self.scene(ids, minor, index)), expected)

    def test_skip_unknown_layouts(self):
        for minor, index, version in ((7, 128, 6), (8, 124, 6), (9, 8, 6), (8, 8, 7)):
            body = self.scene([24, 37], minor, index, version)
            self.assertEqual(scenes.stable_node_ids(body), body)

    def test_skip_malformed_or_referenced_scenes(self):
        for minor in (7, 8):
            body = self.scene([24, 37], minor)
            for other in (
                self.scene([42], minor),
                body[:-4],
                body.replace(b"node_ids", b"old_keys"),
                body.replace(b"mesh", scenes.field("node_count", 3, 1)),
                body.replace(scenes.field("id_paths", 30, 0), scenes.field("id_paths", 30, 1)),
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

    def test_seek_buffer_bounds(self):
        for length, limit in [(32000, 65536), (90000, 131072), (820000, 1048576), (2048000, 1048576)]:
            with self.subTest(length=length):
                original = (random.Random(37).randbytes(50000) * 41)[:length]
                encoded = scenes.encode(original)
                self.assertEqual(scenes.HEADER.unpack_from(encoded)[2], limit)
                self.assertEqual(scenes.decode(encoded), original)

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

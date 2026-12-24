import fcntl
import json
import os
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

import rebuild_field_art as rebuild
from expedition_storage import STAMP, main, process_snapshot, prune, stamp


class StorageTest(unittest.TestCase):
    def test_art_check_keeps_differences_failures_and_requested_copies(self):
        def generate(*args, cwd, **kwargs):
            self.assertEqual((cwd / "shared/field_world.json").read_text(), "{}")
            self.assertFalse((cwd / "shared/dungeons").exists())
            if result == "failure":
                raise subprocess.CalledProcessError(1, "blender")
            (cwd / rebuild.ASSETS / "civic.glb").write_bytes(result.encode())

        for result, flags in [("match", []), ("match", ["--keep"]), ("changed", []), ("failure", [])]:
            with self.subTest(result=result, flags=flags), TemporaryDirectory() as temp:
                root = Path(temp)
                (root / "art").mkdir()
                (root / "shared/dungeons/art").mkdir(parents=True)
                (root / "shared/dungeons/art/room.png").write_bytes(b"unused")
                (root / "shared/field_world.json").write_text("{}")
                (root / rebuild.ASSETS).mkdir(parents=True)
                asset = root / rebuild.ASSETS / "civic.glb"
                asset.write_bytes(b"match")
                with (
                    patch.object(rebuild, "ROOT", root),
                    patch.object(rebuild, "RECIPES", {"civic": "civic"}),
                    patch("sys.argv", ["rebuild_field_art.py", *flags]),
                    patch.object(rebuild.subprocess, "run", side_effect=generate),
                ):
                    if result == "changed":
                        with self.assertRaisesRegex(SystemExit, "Inspect changed"):
                            rebuild.main()
                    elif result == "failure":
                        with self.assertRaises(subprocess.CalledProcessError):
                            rebuild.main()
                    else:
                        rebuild.main()
                self.assertEqual(asset.read_bytes(), b"match")
                folders = list((root / "client/tmp").glob("field-art-*"))
                if result == "match" and not flags:
                    self.assertFalse(folders)
                else:
                    self.assertEqual(len(folders), 1)
                    self.assertTrue((folders[0] / "civic.log").is_file())
                    if result != "failure":
                        self.assertEqual((folders[0] / rebuild.ASSETS / "civic.glb").read_bytes(), result.encode())

    @unittest.skipUnless(os.uname().sysname == "Darwin", "Mac app staging")
    def test_rejected_app_export_removes_only_its_stage(self):
        with TemporaryDirectory() as temp:
            root = Path(temp)
            scripts = root / "scripts"
            scripts.mkdir()
            for name in ("expedition.command", "expedition_storage.py"):
                (scripts / name).write_bytes(Path(__file__).with_name(name).read_bytes())
            destination = root / "client/tmp/expedition-18768"
            previous = destination / "game"
            previous.mkdir(parents=True)
            keep = previous / "keep"
            keep.write_text("existing")
            result = subprocess.run(
                ["bash", str(scripts / "expedition.command"), "app"],
                env={"HOME": temp, "PATH": os.environ["PATH"], "FIELD_DEATH": "1"},
                capture_output=True,
                text=True,
            )
            self.assertEqual(result.returncode, 2, result.stderr)
            self.assertIn("Use mac or web", result.stderr)
            self.assertEqual(list(destination.iterdir()), [previous])
            self.assertEqual(keep.read_text(), "existing")

    def test_remove_only_empty_retired_capture_directories(self):
        with TemporaryDirectory() as temp:
            root = Path(temp)
            unmarked = root / "alden-trail-abcdef"
            unmarked.mkdir()
            run = root / "expedition-benchmark-ab12CD"
            returning = run / "returning"
            returning.mkdir(parents=True)
            for folder in (run, returning):
                capture = folder / "play.png"
                capture.touch()
                marker = folder / ".expedition-captures"
                marker.write_text(json.dumps({capture.name: [0, str(capture.stat().st_mtime_ns)]}))
                os.utime(marker, (1, 1))
            prune(root, None, str(run), 90000)
            self.assertTrue(returning.exists())
            prune(root, None, "", 90000)
            self.assertTrue(unmarked.exists())
            self.assertFalse(run.exists())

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

    @patch("sys.argv", ["expedition_storage.py", "prepare", "21305"])
    def test_exports_serialize_cleanup_and_release_after_failure(self):
        with TemporaryDirectory() as temp:
            root = Path(temp).resolve()
            contender = os.open(root, os.O_RDONLY)
            try:
                def competing_export(folder):
                    with self.assertRaises(BlockingIOError):
                        fcntl.flock(contender, fcntl.LOCK_EX | fcntl.LOCK_NB)
                    raise SystemExit("interrupted")

                with patch("expedition_storage.ROOT", root), patch("expedition_storage.prepare", competing_export):
                    with self.assertRaisesRegex(SystemExit, "interrupted"):
                        main()
                fcntl.flock(contender, fcntl.LOCK_EX | fcntl.LOCK_NB)
            finally:
                os.close(contender)

    def test_coast_recordings_follow_benchmark_lifetime(self):
        with TemporaryDirectory() as temp:
            root = Path(temp)
            run = root / "expedition-benchmark-1Bc23D"
            external = root / "external"
            other = root / "expedition-benchmark-0Kb15E"
            other.mkdir()
            external.mkdir()
            (other / "returning").symlink_to(external, target_is_directory=True)
            shots = []
            for folder in (run / "coast", run / "returning/coast", external / "coast"):
                folder.mkdir(parents=True)
                shot = folder / "rook-vent-000.jpg"
                shot.touch()
                shots.append(shot)
                marker = folder / ".expedition-captures"
                marker.write_text(json.dumps({shot.name: [0, str(shot.stat().st_mtime_ns)]}))
                os.utime(marker, (1, 1))
            prune(root, None, str(run / "state"), 90000)
            self.assertTrue(all(shot.exists() for shot in shots))
            prune(root, None, "", 90000)
            self.assertEqual([shot.exists() for shot in shots], [False, False, True])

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

    def test_temporary_apps_keep_current_and_rollback_separate_from_web(self):
        with TemporaryDirectory() as temp:
            root = Path(temp)
            builds = []
            for port in range(21000, 21007):
                folder = root / f"expedition-{port}"
                contents = folder / "Kithlands.app/Contents"
                for name in ("MacOS/Kithlands", "MacOS/KithlandsRenderer", "_CodeSignature/CodeResources"):
                    asset = contents / name
                    asset.parent.mkdir(parents=True, exist_ok=True)
                    asset.touch()
                (folder / "compile.log").touch()
                stamp(folder, app=True)
                os.utime(folder / STAMP, (port, port))
                builds.append(folder)
            old, running, unmarked, rollback, latest, edited, linked = builds
            (unmarked / STAMP).unlink()
            (unmarked / "user.json").touch()
            with self.assertRaises(ValueError):
                stamp(unmarked, app=True)
            (edited / "compile.log").write_text("keep")
            (linked / "link").symlink_to(latest)
            web = root / "expedition-21007"
            (web / "web").mkdir(parents=True)
            (web / "web/index.pck").touch()
            (web / "field").touch()
            stamp(web)
            os.utime(web / STAMP, (20000, 20000))
            prune(root, None, str(running / "Kithlands.app"), 21500)
            self.assertTrue(old.exists())
            prune(root, None, str(running / "Kithlands.app"), 30000)
            self.assertFalse(old.exists())
            for folder in (running, unmarked, rollback, latest, edited, linked, web):
                self.assertTrue(folder.exists(), folder)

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

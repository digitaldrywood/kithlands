import io
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory
import unittest

from expedition_play_clock import logs, summarize


PLAY = (
    'play mode=manual class="Mill Warden" level=17 party=3 active_ms=12500 '
    'combat_ms=7000 travel_ms=4000 xp_delta=510 gold_delta=-3 recovery_ms=750\n'
)
OUTCOME = (
    'outcome mode=manual hero="alden" role="Tank" quest="shoal_pitch" '
    'profiles=["Keep watch" "Auto" ""] plans=[1 2 0] starts=1 kills=1 downs=0 handins=1 spent=7 income=4\n'
)
PAIR = PLAY + OUTCOME
FIRST = "milestone mode=manual event=kill elapsed_ms=90500 level=17 party=3\n"
INVENTORY = "inventory mode=manual level=18 source=make items_delta=-4 gear_delta=1\n"


def report(*inputs):
    return summarize((f"input{i}", io.StringIO(text)) for i, text in enumerate(inputs))


class ClockTest(unittest.TestCase):
    def test_separate_modes_milestones_and_inventory(self):
        manual = FIRST + PAIR + INVENTORY
        scripted = manual.replace("manual", "scripted")
        result = report(manual, scripted + manual)
        self.assertEqual(result["scripted"]["totals"]["active_ms"], 12500)
        run = result["manual"]
        self.assertEqual(run["totals"]["active_ms"], 25000)
        self.assertEqual(run["totals"]["combat_ms"], 14000)
        self.assertEqual(run["totals"]["travel_ms"], 8000)
        self.assertEqual(run["totals"]["recovery_ms"], 1500)
        self.assertEqual(run["totals"]["xp_delta"], 1020)
        self.assertEqual(run["totals"]["gold_delta"], -6)
        self.assertEqual(run["totals"]["spent"], 14)
        self.assertEqual(run["totals"]["income"], 8)
        self.assertEqual([entry["elapsed_ms"] for entry in run["milestones"]], [90500, 90500])
        self.assertEqual(run["inventory"], [dict(level=18, source="make", items_delta=-8, gear_delta=2)])
        self.assertEqual(len(run["bands"]), 1)
        self.assertEqual(run["bands"][0]["profiles"], ("Keep watch", "Auto", ""))
        self.assertEqual(run["bands"][0]["handins"], 2)
        self.assertNotIn("quest", run["inventory"][0])

    def test_separate_bands_and_ignore_other_logs(self):
        noise = "listening on localhost\nnoise play mode=test\nplay music now\n"
        self.assertEqual(report(noise), {})
        data = PLAY + noise + OUTCOME
        for old, new in [
            ("Mill Warden", "Mage"),
            ("17", "18"),
            ("party=3", "party=2"),
            ("alden", "mira"),
            ("shoal_pitch", ""),
            ("Tank", "Healer"),
            ("Keep watch", "Rescue"),
            ("1 2 0", "2 2 0"),
        ]:
            with self.subTest(field=old):
                rows = report(noise + data + data.replace(old, new))["manual"]["bands"]
                self.assertEqual(len(rows), 2)
                self.assertTrue(all(row["kills"] == 1 for row in rows))

    def test_instant_rewards_and_unpaired_inventory(self):
        instant = PAIR.replace("12500", "0").replace("7000", "0").replace("4000", "0").replace("750", "0")
        run = report(instant + FIRST + INVENTORY.replace("manual", "scripted"))
        self.assertEqual(run["manual"]["totals"]["estimated_active_hours"], 0)
        self.assertEqual(run["manual"]["totals"]["xp_delta"], 510)
        self.assertEqual(run["scripted"]["bands"], [])
        self.assertEqual(run["scripted"]["totals"]["kills"], 0)
        self.assertEqual(run["scripted"]["inventory"][0]["items_delta"], -4)

    def test_incomplete_and_inconsistent_data(self):
        for inputs in [
            (PLAY,),
            (OUTCOME,),
            (PLAY, OUTCOME),
            (PLAY + PLAY + OUTCOME,),
            (PLAY + OUTCOME.replace("manual", "scripted"),),
            (FIRST.replace("manual", "unknown"),),
            (INVENTORY[:-2],),
            (PAIR.replace("plans=[1 2 0]", "plans=[0]"),),
            (PAIR.replace("active_ms=12500", "active_ms=2"),),
            (PAIR.replace("income=4", "income=1"),),
        ]:
            with self.subTest(inputs=inputs), self.assertRaisesRegex(ValueError, "input0:[12]"):
                report(*inputs)

    def test_file_and_stdin(self):
        script = Path(__file__).with_name("expedition_play_clock.py")
        with TemporaryDirectory() as folder:
            path = Path(folder) / "server.log"
            path.write_text(PAIR, encoding="utf-8")
            result = subprocess.run(
                [sys.executable, str(script), str(path), "-"], input=PAIR, capture_output=True,
                text=True, check=True
            )
            self.assertEqual(json.loads(result.stdout)["manual"]["totals"]["kills"], 2)
            with self.assertRaisesRegex(ValueError, "save"):
                summarize(logs([str(path.with_suffix(".json"))]))
        result = subprocess.run([sys.executable, str(script)], input=PLAY, capture_output=True, text=True)
        self.assertEqual(result.returncode, 2)
        self.assertIn("stdin:1: missing outcome", result.stderr)
        self.assertEqual(result.stdout, "")


if __name__ == "__main__":
    unittest.main()

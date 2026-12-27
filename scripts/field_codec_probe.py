"""Measure the actual Godot web import settings against Basis in a scratch project."""

import gzip
import json
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SURFACES = ROOT / "godot/surfaces"
FIELD = ("sward", "swell", "cleft", "pelt")
LABELS = ("oak", "moraine", "geology", *FIELD)
SCRIPT = """extends SceneTree
func _initialize():
	for label in __LABELS__:
		var original := Image.new()
		original.load_png_from_buffer(FileAccess.get_file_as_bytes("res://%s.png" % label))
		original.convert(Image.FORMAT_RGBA8)
		var start := Time.get_ticks_usec()
		var texture: Texture2D = load("res://%s.png" % label)
		var image := texture.get_image()
		var micros := Time.get_ticks_usec() - start
		if image.is_compressed():
			image.decompress()
		image.clear_mipmaps()
		image.convert(Image.FORMAT_RGBA8)
		var metrics := original.compute_image_metrics(image, false)
		print("PROBE ", label, " load_us=", micros, " metrics=", metrics)
	quit()
"""


def probe(mode):
    with tempfile.TemporaryDirectory() as folder:
        workspace = Path(folder)
        (workspace / "project.godot").write_text(
            'config_version=5\\n[rendering]\\nrenderer/rendering_method="gl_compatibility"\\n'
        )
        (workspace / "probe.gd").write_text(SCRIPT.replace("__LABELS__", json.dumps(LABELS)))
        for label in LABELS:
            name = label + ".png"
            (workspace / name).write_bytes((SURFACES / name).read_bytes())
            name += ".import"
            settings = (
                (SURFACES / name).read_text().replace("res://surfaces/", "res://")
            )
            settings = settings.replace("compress/mode=0", f"compress/mode={mode}")
            settings = settings.replace(
                "compress/lossy_quality=0.7", "compress/lossy_quality=0.92"
            )
            if mode == 4 and label in FIELD:
                settings = settings.replace("compress/uastc_level=0", "compress/uastc_level=3")
            (workspace / name).write_text(settings)
        args = ["godot", "--headless", "--path", folder]
        subprocess.run(args + ["--import"], check=True, stdout=subprocess.DEVNULL)
        for file in sorted((workspace / ".godot/imported").glob("*.ctex")):
            data = file.read_bytes()
            print(
                mode,
                file.name.split(".")[0],
                len(data),
                len(gzip.compress(data, 6)),
                flush=True,
            )
        subprocess.run(args + ["--script", "res://probe.gd"], check=True, timeout=45)


if __name__ == "__main__":
    for method in (0, 1, 4):
        probe(method)

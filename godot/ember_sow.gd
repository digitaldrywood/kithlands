extends RefCounted

const Carving = preload("res://wild_carving.gd")
const PELT := "492932"
const RUFF := "321f29"
const EMBER := "fe872a"
const IVORY := "f1d19a"


static func fit(rig: Node3D) -> void:
	if rig.has_meta("ember_sow") or not rig.find_child("Beast", true, false):
		return
	rig.set_meta("ember_sow", true)
	var material := StandardMaterial3D.new()
	material.vertex_color_use_as_albedo = true
	material.roughness = .82
	for key in ["Beast", "Snout", "Jaw", "PinnaL", "PinnaR", "Brush"]:
		var part := rig.find_child(key, true, false) as MeshInstance3D
		if not part:
			continue
		var c := Carving.new(key)
		match key:
			"Beast":
				c.beam(Vector3(0., -.035, -.67), Vector3(0., -.04, -.41), .219, PELT, .355, 13)
				c.beam(Vector3(0., -.04, -.41), Vector3(0., .012, .19), .355, PELT, .437, 13)
				c.beam(Vector3(0., .012, .19), Vector3(0., .11, .51), .437, RUFF, .413, 13)
				c.beam(Vector3(0., .11, .51), Vector3(0., .19, .67), .413, RUFF, .227, 13)
				for i in 11:
					var base := Vector3(0., .236 + .023 * i, i * .085 - .42)
					c.beam(base, base + Vector3(0., .16 + i * .007, -.137), .078, RUFF, .008)
					for side in [-1., 1.]:
						c.beam(base + Vector3(.12 * side, -.04, 0.), base + Vector3(.205 * side, .097, -.103), .059, "9f4431", .007)
				for side in [-1., 1.]:
					for i in 4:
						var p := Vector3(side * (.392 + i * .007), .133, .45 - i * .096)
						c.beam(p, p + Vector3(.015 * side, -.121, -.047), .027, EMBER, .016)
						c.beam(p + Vector3(.015 * side, -.121, -.047), p + Vector3(-.04 * side, -.249, .041), .016, "ce3d21", .003)
			"Snout":
				c.beam(Vector3(0., -.078, .016), Vector3(0., -.127, .313), .323, PELT, .219, 12)
				c.beam(Vector3(0., -.127, .313), Vector3(0., -.178, .56), .219, "743737", .143, 12)
				c.beam(Vector3(0., -.178, .56), Vector3(0., -.163, .62), .152, RUFF, .155, 12)
				for side in [-1., 1.]:
					c.beam(Vector3(.199 * side, -.059, .328), Vector3(.219 * side, -.047, .347), .046, EMBER, .032)
					c.beam(Vector3(side * .059, -.16, .604), Vector3(side * .059, -.16, .635), .034, "110f1b")
					c.beam(Vector3(.229 * side, -.02, .281), Vector3(.101 * side, -.006, .415), .058, RUFF, .026)
			"Jaw":
				c.beam(Vector3(0., -.205, -.19), Vector3(0., -.244, .178), .158, RUFF, .081)
				for side in [-1., 1.]:
					var root := Vector3(.106 * side, -.24, .036)
					var bend := Vector3(.271 * side, -.156, .11)
					var hook := Vector3(.315 * side, -.012, .119)
					c.beam(root, bend, .071, "ce975c", .059)
					c.beam(bend, hook, .059, IVORY, .034)
					c.beam(hook, Vector3(side * .265, .124, .07), .034, IVORY, .004)
			"PinnaL", "PinnaR":
				var side := signf(part.position.x)
				c.beam(Vector3(0., -.148, 0.), Vector3(side * .243, .131, -.086), .123, RUFF, .008)
			"Brush":
				for i in 9:
					var a := i * .65
					var b := a + .65
					c.beam(Vector3(.089 * sin(a), -.087 * cos(a), -.014 * i), Vector3(.089 * sin(b), -.087 * cos(b), -.014 * (i + 1)), .031, PELT)
		part.mesh = c.finish()
		part.material_override = material

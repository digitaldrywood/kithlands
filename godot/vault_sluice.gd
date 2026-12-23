extends RefCounted

const STONE := ["596776", "747d86", "556273", "687280", "4d596b"]
const TIMBER := ["885539", "744b34", "905e40", "745038", "7e5034"]
const VERDIGRIS := "497c76"
const BRONZE := "b17a43"
const BRASS := "e1ae62"


static func build(region: Node, room: Dictionary, tiles: Dictionary, bays: Dictionary) -> void:
	var edge := int(room.z - room.d * .5)
	for dx in range(-2, 2):
		if tiles.has(Vector2i(int(room.x) + dx, edge - 1)):
			return
	for dx in range(-2, 2):
		bays[Vector2i(int(room.x) + dx, edge - 1)] = ""
	var gate := MeshInstance3D.new()
	gate.name = "SluiceGate"
	gate.position = Vector3(room.x, 0., edge)
	gate.mesh = Sluice.new(room.id).compose()
	gate.material_override = region.materials.Rock
	gate.visibility_range_end = 38.
	region.add_child(gate)


class Sluice extends "res://wild_carving.gd":
	func compose() -> ArrayMesh:
		slab(Vector3(0., .6, -.85), Vector3(4., 6.38, .29), "171d25")
		slab(Vector3(0., -1.25, -.46), Vector3(4., 2.67, .87), "414b57")
		slab(Vector3(0., 3.87, -.49), Vector3(4., .23, .87), "596373")
		slab(Vector3(0., 3.74, -.49), Vector3(4., .064, .92), BRONZE)
		var center := Vector3(0., 1.96, -.42)
		arch(center, 1.27, .42, .75, STONE, 15)
		slab(center + Y * 1.51, Vector3(.355, .52, .79), "9e917d")
		for side in [-1., 1.]:
			_jamb(side)
		_shutters()
		_winch(center + Y * .24)
		return finish()

	func _jamb(side: float) -> void:
		for i in 8:
			var width := .73 if i < 4 else .34
			var p := Vector3((2. - width * .5) * side, .247 + i * .49, -.43)
			slab(p, Vector3(width, .478, rng.randf_range(.65, .78)), STONE[i % STONE.size()])
		var rail := X * side * 1.155 - Z * .39
		slab(rail + Y * 1.23, Vector3(.182, 2.44, .33), VERDIGRIS)
		for y: float in [.25, 1.38, 2.32]:
			var joint := rail + Y * y
			slab(joint, Vector3(.218, .119, .38), BRONZE)
			beam(joint + Z * .18, joint + Z * .213, .043, BRASS, .037, 6)
		for i in 9:
			var mark := Vector3(1.51 * side, .34 + .15 * i, -.044)
			slab(mark, Vector3(.21 if i % 3 == 0 else .105, .03, .037), "cdb98f")
		for j in 3:
			var foot := Vector3(side * (1.28 + .21 * j), .08, -.13)
			crag(foot, Vector3(.14, rng.randf_range(.08, .24), .095), ["3f5b53", "556454", "7b8260"], 5)

	func _shutters() -> void:
		for i in 11:
			var x := (i - 5) * .195
			var low := rng.randf_range(.13, .19) if i != 3 else .59
			var high := 1.96 + sqrt(1.22 * 1.22 - x * x)
			var p := Vector3(x, (high + low) * .5, -.55)
			slab(p, Vector3(.187, high - low, .157), TIMBER[i % TIMBER.size()])
			if low < .5:
				slab(Vector3(x, .34, -.464), Vector3(.185, .35, .024), "3c514b")
		for y: float in [.57, 1.43, 2.56]:
			slab(Vector3(0., y, -.422), Vector3(2.15, .135, .123), "414448")
			for x: float in [-.95, -.57, 0., .57, .95]:
				var pin := Vector3(x, y, -.365)
				beam(pin, pin + Z * .034, .037, BRONZE, .029, 6)
		slab(Vector3(0., .09, -.335), Vector3(2.22, .122, .602), "466065")
		for i in 7:
			var x := -.51 + .033 * i
			var head := Vector3(x, rng.randf_range(.52, .59), -.505)
			var foot := Vector3(x * 1.06, .082, -.098)
			var tint: String = ["3d878b", "88b8ae", "4d9c9a"][i % 3]
			var lip := Vector3(x, .39, -.315)
			beam(head, lip, .018, tint, .022, 4)
			beam(lip, foot, .022, tint, .026, 4)

	func _winch(p: Vector3) -> void:
		var spindle := p + Z * .246
		beam(spindle - Y * .85, spindle + Y * 1.08, .067, VERDIGRIS, .067, 8)
		for i in 9:
			var turn := spindle + Y * (.47 + .061 * i)
			beam(turn, turn + Y * .028, .087, BRONZE, .087, 8)
		slab(p - Z * .059, Vector3(2.26, .198, .32), "513728")
		beam(p - Z * .08, p + Z * .36, .153, BRONZE, .118, 10)
		var hub := p + Z * .277
		beam(hub + Z * .05, hub + Z * .103, .087, BRASS, .078, 6)
		for i in 24:
			var radial := X.rotated(Z, TAU * i / 24.)
			var next := X.rotated(Z, TAU * (i + 1) / 24.)
			if i % 3 == 0:
				beam(hub, hub + radial * .608, .051, BRONZE, .034, 5)
			if i not in [9, 10, 11]:
				beam(hub + radial * .6, hub + next * .6, .063, VERDIGRIS if i % 5 == 0 else BRASS, .063, 6)
			if i % 3 == 0 and i != 9:
				beam(hub + radial * .626, hub + radial * .708, .044, BRONZE, .052, 5)

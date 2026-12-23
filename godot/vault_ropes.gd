extends "res://wild_carving.gd"

const OAK := "764634"
const SPLIT := "c38c51"
const IRON := "40363a"
const BRASS := "c98d49"
const HEMP := "d3ab6d"


static func build(region: Node, room: Dictionary, tiles: Dictionary) -> void:
	var north: float = room.z - room.d * .5
	for x in range(3, 7):
		if tiles.has(Vector2i(room.x + x, north - 1.)):
			return
	var carving := new(room.id)
	carving._gantry()
	var hoist := MeshInstance3D.new()
	hoist.name = "RopeHoist"
	hoist.mesh = carving.finish()
	hoist.material_override = region.materials.Wood
	hoist.position = Vector3(room.x + 5., 0., north)
	hoist.visibility_range_end = 42.
	region.add_child(hoist)


func _gantry() -> void:
	for side: float in [-1., 1.]:
		var foot := Vector3(side * 1.04, 3.79, -.49)
		slab(foot + Y * .89, Vector3(.28, 1.78, .33), OAK)
		for y: float in [.28, 1.57]:
			var strap := foot + Y * y
			slab(strap, Vector3(.31, .125, .36), IRON)
			_pin(strap + Z * .18)
		var arm := foot + Y * 1.85
		slab(arm, Vector3(.31, .25, 1.04), "97613d")
		beam(arm - Y * .88, arm - Y * .08 + Z * .43, .106, "523125", .095, 4)
		slab(arm + Z * .35, Vector3(.325, .28, .125), IRON)
		var brace := foot + Y * .58 + Z * .12
		beam(brace, brace + Vector3(-side * .84, 1.17, .02), .107, "97603b", .12, 4)
		_pin(brace + Z * .093)
	slab(Vector3(0., 5.57, -.426), Vector3(2.16, .24, .25), "633b2b")
	slab(Vector3(.09, 5.81, -.012), Vector3(3.19, .31, .29), OAK)
	slab(Vector3(.22, 5.96, -.025), Vector3(2.92, .04, .25), "a46c40")
	for i in 6:
		var root := Vector3(-1.47, 5.69 + i * .048, .056)
		var length := rng.randf_range(.14, .48)
		beam(root, root + Vector3(-length, -.06 + .022 * i, .045), .047, SPLIT, .006, 4)
	for x: float in [-1.09, .85, 1.52]:
		var strap := Vector3(x, 5.81, -.012)
		slab(strap, Vector3(.128, .355, .33), IRON)
		_pin(strap + Z * .17)
	for x: float in [-.63, .85]:
		var block := Vector3(x, 5.08, .06)
		for offset: float in [-.06, 0., .06]:
			var loop := Vector3(x + offset, 5.81, -.012)
			slab(loop, Vector3(.046, .395, .35), "bd8d50")
			beam(loop - Y * .19 + Z * .16, block + Y * .21, .027, HEMP, .027, 5)
		_pulley(block, .255)
	rope(Vector3(-.63, 5.325, .06), Vector3(.85, 5.325, .06), .13, .032, HEMP)
	var tackle := Vector3(-.63, 3.54, .111)
	_pulley(tackle, .178)
	for side: float in [-1., 1.]:
		beam(Vector3(-.63 + side * .246, 5.08, .06), tackle + X * side * .167, .031, HEMP)
	var hook := tackle - Y * .34
	beam(tackle, hook, .047, IRON)
	var last := hook
	for i in 10:
		var a := (i + 1.) * PI * .145
		var end := hook + Vector3(.127 * (1. - cos(a)), -.127 * sin(a), 0.)
		beam(last, end, .047 - i * .003, "77615a", .044 - i * .003, 5)
		last = end
	var loose := Vector3(1.095, 5.08, .06)
	for i in 14:
		var t := (i + 1.) / 14.
		var end := Vector3(1.095 + .056 * sin(t * 7.), 5.08 - 3.31 * t, lerpf(.06, -.017, smoothstep(.0, .55, t)))
		beam(loose, end, .035, HEMP if i % 2 else "c39960", .035, 6)
		loose = end
	beam(loose + Y * .127, loose, .055, "713c2e")
	for i in 6:
		var tail := loose + Vector3((i - 2.5) * .036, -rng.randf_range(.14, .36), .0)
		beam(loose, tail, .016, HEMP, .004, 4)


func _pin(p: Vector3) -> void:
	beam(p - Z * .016, p + Z * .036, .046, BRASS, .036, 6)
	beam(p + Z * .036, p + Z * .051, .036, SPLIT, .001, 6)


func _pulley(center: Vector3, r: float) -> void:
	beam(center - Z * .072, center + Z * .072, r, IRON, r, 16)
	beam(center + Z * .074, center + Z * .097, r * .86, "97613d", r * .82, 16)
	for i in 6:
		var spoke := Vector3(cos(i * PI / 3.), sin(i * PI / 3.), 0.)
		var axis := center + Z * .097
		beam(axis, axis + spoke * r * .78, .026, BRASS, .017, 4)
	slab(center + Z * .121 + Y * r * .31, Vector3(.108, r * 1.76, .067), IRON)
	_pin(center + Z * .155)

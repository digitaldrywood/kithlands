extends "res://wild_carving.gd"

const OAK := "774428"
const GRAIN := "a36735"
const IRON := "35424c"
const RUST := "955a39"
const BRASS := "d49544"
const HEMP := "c39961"
const RADIUS := .535
const AXLE := Vector3(RADIUS, 3.9, 0.)
const TRAVEL := 2.6
const HITCH := 2.12
const LAMP := Vector3(-.67, 1.107, .55)
const EXIT := 3.6
const Pose := preload("res://pose.gd")

var gate: MeshInstance3D
var crew: Array[Dictionary] = []

var cage: MeshInstance3D
var wheel: MeshInstance3D
var counterweight: MeshInstance3D
var _fall: MeshInstance3D
var _return: MeshInstance3D


func mount(wood: Material) -> MeshInstance3D:
	crew.clear()
	_headframe()
	for i in 16:
		var start := X.rotated(Z, PI * i / 16.) * RADIUS
		beam(AXLE + start, AXLE + start.rotated(Z, PI / 16.), .035, HEMP, .035, 6)
	var frame := _batch(wood, null)
	_sheave()
	wheel = _batch(wood, frame)
	wheel.position = AXLE
	_carriage()
	_lamp_housing()
	cage = _batch(wood, frame)
	_lamp(cage)
	slab(Y * .5, Vector3(1.42, .119, .092), RUST)
	for h in [.27, .44]:
		slab(Y * (h - .09), Vector3(1.26, .144, .051), OAK)
	gate = _batch(wood, cage)
	gate.position = Y * .09 + Z * .55
	_ballast()
	counterweight = _batch(wood, frame)
	beam(Vector3.ZERO, Y, .035, HEMP, .035, 6)
	_fall = _batch(wood, frame)
	_return = MeshInstance3D.new()
	_return.mesh = _fall.mesh
	_return.material_override = wood
	_return.visibility_range_end = frame.visibility_range_end
	frame.add_child(_return)
	set_lift(0.)
	return frame


func prepare(residents: Node3D, repaired: bool, waiting: bool) -> void:
	if repaired and crew.is_empty():
		for side in [-1., 1.]:
			var entry: Dictionary = residents.resident("alden", cage.get_parent().position + X * side, 0, "Miner", true)
			entry.prop.hide()
			entry.rig.reparent(cage.get_parent(), false)
			entry.rig.scale *= .73
			crew.append(entry)
	for entry in crew:
		entry.rig.visible = repaired
	set_lift(1. if repaired and not waiting else 0.)
	set_exit(EXIT if repaired and not waiting else 0.)


func set_exit(seconds: float) -> void:
	gate.rotation.x = 1.83 * (smoothstep(0., .56, seconds) - smoothstep(2.72, EXIT, seconds))
	for i in crew.size():
		var entry := crew[i]
		var rig: Node3D = entry.rig
		var side := 2. * i - 1.
		var t := seconds - .48 - i * .36
		var travel := 2.25 * smoothstep(0., 2.65, t)
		var spread := smoothstep(1., 2.25, travel)
		var height := cage.position.y + .062 + .094 * smoothstep(.28, .56, travel)
		height -= .14 * smoothstep(.63, 1.12, travel) + .416 * smoothstep(1.12, 1.61, travel)
		rig.position = Vector3(side * (.29 + .68 * spread), height, travel - .08)
		rig.rotation.y = side * (.68 * spread - 1.46 * smoothstep(2.26, 2.75, t))
		var weight := smoothstep(0., .43, t) - smoothstep(2.2, 2.65, t)
		Pose.traveler_pose(rig, seconds + entry.phase, PI + travel * TAU / .92, weight)


func rest(point: Vector3) -> void:
	if crew.is_empty() or not crew[0].rig.visible or point.distance_squared_to(cage.get_parent().position) > 625.:
		return
	for entry in crew:
		Pose.traveler_pose(entry.rig, Time.get_ticks_msec() * .001 + entry.phase, PI, 0.)


func set_lift(progress: float) -> void:
	var rise := TRAVEL * clampf(progress, 0., 1.)
	cage.position.y = .4 - TRAVEL + rise
	if not crew.is_empty():
		set_exit(0.)
	wheel.rotation.z = -rise / RADIUS
	counterweight.position = Vector3(2. * RADIUS, 3.66 - rise, 0.)
	_fall.position = Y * (cage.position.y + HITCH)
	_fall.scale.y = AXLE.y - _fall.position.y
	_return.position = counterweight.position
	_return.scale.y = AXLE.y - _return.position.y


func _batch(wood: Material, parent: Node3D) -> MeshInstance3D:
	var piece := MeshInstance3D.new()
	piece.mesh = finish()
	_points.clear()
	_normals.clear()
	_indices.clear()
	_paint.clear()
	piece.material_override = wood
	piece.visibility_range_end = 44.
	if parent:
		parent.add_child(piece)
	return piece


func _headframe() -> void:
	slab(Y * .032, Vector3(1.89, .08, 1.56), "211b1b")
	for side in [-1., 1.]:
		var z: Vector3 = Z * side
		var lintel := Y * 3.22 + z * .59
		slab(lintel, Vector3(2.96, .24, .23), OAK)
		slab(lintel + Y * .136, Vector3(3., .065, .27), GRAIN)
		slab(z * .86 + Y * .13, Vector3(2.92, .38, .21), OAK)
		slab(z * .86 + Y * .325, Vector3(2.98, .06, .24), GRAIN)
		slab(X * side * .905 + Y * .12, Vector3(.16, .37, 1.63), OAK)
		beam(lintel - X * .1, AXLE + z * .42, .115, GRAIN, .105)
		beam(lintel + X * 1.15, AXLE + z * .42, .115, OAK, .105)
		beam(AXLE + z * .29, AXLE + z * .52, .173, IRON, .149, 10)
		for hand in [-1., 1.]:
			var foot := Vector3(hand * 1.28, 0., side * .73)
			var head := Vector3(hand * 1.16, 3.42, side * .59)
			beam(foot - Y * .46, head, .179, OAK, .133, 8)
			beam(foot - Y * .43, foot + Y * .49, .234, IRON, .218, 8)
			beam(foot.lerp(head, .67), lintel + X * hand * .44, .095, GRAIN)
			for fraction in [.15, .23, .65, .91]:
				var p := foot.lerp(head, fraction)
				var r: float = .202 - .037 * fraction
				beam(p, p + Y * .097, r, IRON, r, 8)
				beam(p + Y * .048 + z * .127, p + Y * .048 + z * .211, .037, BRASS, .034, 6)
		var rail: Vector3 = X * side * .783
		slab(rail + Y * 1.65, Vector3(.087, 3.3, .136), IRON)
		for h in [.44, 2.94]:
			slab(rail + Y * h, Vector3(.138, .111, 1.52), GRAIN)
	for i in 8:
		slab(Vector3(0., .49 + i * .291, -.77), Vector3(2.38, .24, .085), OAK if i % 2 else "633421")
	beam(Vector3(-1.14, .33, -.87), Vector3(1.14, 3.23, -.77), .096, GRAIN)
	for i in 5:
		var start := Vector3(-1.245, 1.18 + .059 * i, .682)
		beam(start, start + Y * .055, .197, HEMP, .197, 9)


func _sheave() -> void:
	beam(-Z * .54, Z * .54, .117, IRON, .117, 10)
	for side in [-1., 1.]:
		beam(Z * side * .51, Z * side * .59, .095, BRASS, .068, 8)
	for i in 24:
		var radial := X.rotated(Z, TAU * i / 24.)
		var next := radial.rotated(Z, TAU / 24.)
		if i % 3 == 0:
			beam(radial * .085, radial * RADIUS, .058, GRAIN, .039, 5)
			beam(radial * .42, radial * .48, .067, BRASS, .067, 6)
		for side in [-1., 1.]:
			var lip: Vector3 = Z * side * .067
			beam(lip + radial * RADIUS, lip + next * RADIUS, .057, IRON, .057, 5)


func _carriage() -> void:
	for i in 6:
		slab(Vector3(0., .01, -.5 + .2 * i), Vector3(1.42, .103, .193), GRAIN if i % 2 else OAK)
	for side in [-1., 1.]:
		var edge: Vector3 = X * side * .64
		beam(edge + Y * 1.74, Y * HITCH, .052, RUST)
		for i in 4:
			var base := edge + Z * (.34 - .227 * i)
			beam(base, base + Y * 1.75, .025, IRON, .025, 5)
		for h in [.09, .59, 1.72]:
			slab(edge + Y * h, Vector3(.116, .126, 1.2), IRON)
			if side < 0. or h != .59:
				slab(Y * h + Z * side * .55, Vector3(1.42, .119, .092), IRON if h != .59 else RUST)
		for face in [-1., 1.]:
			var corner: Vector3 = edge + Z * face * .55
			beam(corner, corner + Y * 1.76, .058, IRON)
			for h in [.21, .46, 1.61]:
				var band: Vector3 = corner + Y * h
				beam(band, band + Y * .077, .072, BRASS, .072, 6)
	for h in [.27, .44]:
		slab(Y * h - Z * .55, Vector3(1.26, .144, .051), OAK)
	for i in 7:
		var foot := Vector3((i - 3) * .162, .07, -.55)
		beam(foot, foot + Y * 1.68, .022, "293338", .022, 5)
	beam(Y * 1.73 - Z * .56, Y * 1.73 + Z * .56, .056, IRON)
	beam(Y * 2.04, Y * 2.16, .093, BRASS)


func _lamp_housing() -> void:
	beam(LAMP + Y * .245, LAMP + Y * .633, .024, IRON)
	beam(LAMP + Y * .206, LAMP + Y * .347, .23, "235158", .053, 8)
	beam(LAMP - Y * .211, LAMP - Y * .309, .191, "235158", .119, 8)
	for side in [-1., 1.]:
		var band: Vector3 = LAMP + Y * side * .204
		beam(band - Y * .027, band + Y * .027, .207, BRASS, .207, 8)
	for i in 6:
		var rib := LAMP + X.rotated(Y, TAU * i / 6.) * .174
		beam(rib - Y * .2, rib + Y * .2, .017, IRON, .017, 4)


func _lamp(parent: MeshInstance3D) -> void:
	var glass := StandardMaterial3D.new()
	glass.albedo_color = Color("ffdd86")
	glass.emission_enabled = true
	glass.emission = Color("ffad39")
	glass.emission_energy_multiplier = 3.
	beam(LAMP - Y * .192, LAMP + Y * .192, .167, "ffffff", .167, 8)
	var glow := _batch(glass, parent)
	glow.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF


func _ballast() -> void:
	beam(-Y * .122, Vector3.ZERO, .066, HEMP)
	beam(-Y * .18, -Y * .105, .139, BRASS, .068, 7)
	beam(-Y * .68, -Y * .18, .144, IRON, .144, 8)
	for h in [.28, .57]:
		beam(-Y * h, -Y * (h + .042), .156, RUST, .156, 8)

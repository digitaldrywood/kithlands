extends Node3D

const Carving := preload("res://wild_carving.gd")
const IRON := "353849"
const BRASS := "d18a42"
const EDGE := "f2c578"
const RUST := "814024"
const Z := Vector3.BACK
const Y := Vector3.UP
const X := Vector3.RIGHT

var station := 0
var cable: MeshInstance3D
var carrier: MeshInstance3D
var wheels: Array[MeshInstance3D] = []


func build(n: int) -> void:
	station = n
	var frame := Carving.new("mine" + str(n))
	match n:
		1:
			_hoist(frame)
		2:
			_brake(frame)
		3:
			_cart(frame)
	_mount(frame)
	set_state(0., true)


func _mount(form: Carving) -> MeshInstance3D:
	var stand := get_parent() as MeshInstance3D
	var part := MeshInstance3D.new()
	part.mesh = form.finish()
	part.material_override = stand.material_override
	part.visibility_range_end = stand.visibility_range_end
	add_child(part)
	return part


func _hoist(frame: Carving) -> void:
	var cords := Carving.new("lift cables")
	var drum := Carving.new("lift drum")
	for sign_x in [-1., 1.]:
		var side: Vector3 = X * sign_x
		for y in [.64, 1.93, 2.88]:
			var plate: Vector3 = side + Y * y
			frame.slab(plate, Vector3(.252, .162, .453), RUST)
			frame.slab(plate + Z * .229, Vector3(.076, .076, .034), EDGE, 0., PI / 4.)
		frame.beam(side * .89 + Y * 3.12, side * .45 + Y * 3.46, .075, IRON)
		cords.beam(side * .29, side * .29 - Y, .032, "b17c4f", .032, 5)
		for z in [-.17, .17]:
			frame.slab(side * .39 + Y * 3.36 + Z * z, Vector3(.12, .49, .11), BRASS)
	frame.beam(X * -.45 + Y * 3.46 - Z * .18, X * .45 + Y * 3.46 - Z * .18, .082, IRON)
	drum.beam(-Z * .115, Z * .115, .298, IRON, .298, 16)
	for i in 8:
		var radial := Y.rotated(Z, i * TAU / 8.)
		drum.beam(radial * .07 + Z * .12, radial * .28 + Z * .12, .028, BRASS, .048, 5)
	drum.beam(-Z * .23, Z * .23, .105, EDGE, .105, 8)
	frame.beam(Y * 3.46 - Z * .24, Y * 3.46 + Z * .24, .088, IRON)
	cable = _mount(cords)
	cable.position.y = 3.46
	wheels.append(_mount(drum))
	wheels[0].position.y = 3.46


func _brake(frame: Carving) -> void:
	var pivot := Y * .77 + Z * .598
	frame.beam(pivot - Z * .074, pivot, .526, IRON, .526, 24)
	for i in 17:
		var angle := (i - 8) * .083
		var center := pivot + Y.rotated(Z, angle) * .438 + Z * .015
		var tint := "c94c35" if i < 4 else ("60c8a9" if i > 12 else EDGE)
		frame.slab(center, Vector3(.029, .128 if i % 4 == 0 else .073, .032), tint, 0., angle)
	for side in [-1., 1.]:
		for z in [-.46, .46]:
			var foot: Vector3 = X * .65 * side + Z * z
			frame.slab(foot + Y * .32, Vector3(.14, .55, .235), RUST)
			frame.beam(foot + Y * .22, foot + Y * .22 + Z * signf(z) * .155, .083, BRASS, .074, 6)
	var hand := Carving.new("brake pointer")
	hand.beam(-Z * .055, Z * .05, .178, BRASS, .148, 10)
	hand.beam(Z * .05, Z * .107, .096, IRON, .091, 6)
	hand.beam(Y * .149, Y * .478, .069, "ffdd91", .008, 5)
	wheels.append(_mount(hand))
	wheels[0].position = pivot + Z * .065


func _cart(frame: Carving) -> void:
	var load := Carving.new("lunch pail")
	for s in [-1., 1.]:
		var end: Vector3 = X * s
		frame.slab(end * 1.724 + Y * .47, Vector3(.082, .24, .9), IRON)
		for z in [-.49, .49]:
			var pin: Vector3 = end * 1.33 + Z * z
			frame.slab(pin + Y * .133, Vector3(.167, .058, .284), RUST)
		for i in 5:
			var rivet: Vector3 = X * (.35 * (i - 2)) + Y * 1.46 + Z * s * .542
			load.slab(rivet, Vector3(.056, .056, .041), EDGE, 0., PI / 4.)
	var pail := Vector3(.33, 1.083, .685)
	load.slab(pail, Vector3(.542, .307, .267), "ad4730")
	load.slab(pail + Y * .172, Vector3(.579, .071, .306), BRASS)
	for side in [-1., 1.]:
		var hook: Vector3 = pail + X * side * .15
		load.beam(hook + Y * .194, hook + Y * .415 - Z * .173, .026, IRON)
		load.slab(hook + Z * .14, Vector3(.05, .31, .03), EDGE)
	carrier = _mount(load)
	for x in [-.62, .62]:
		var rims := Carving.new("wheel spokes")
		for s in [-1., 1.]:
			var face: Vector3 = Z * .67 * s
			for i in 6:
				var radial := Y.rotated(Z, i * TAU / 6.)
				rims.beam(face + radial * .085, face + radial * .244, .025, RUST, .036, 5)
			rims.beam(face, face + Z * s * .055, .089, EDGE, .071, 6)
		var wheel := _mount(rims)
		wheel.position = X * x + Y * .47
		wheels.append(wheel)


func set_state(amount: float, still: bool) -> void:
	var t := roundf(amount) if still else amount
	match station:
		1:
			cable.scale.y = 3.46 - (1.28 - 1.17 * t + 1.58)
			wheels[0].rotation.z = 1.17 * t / .29
		2:
			wheels[0].rotation.z = -.65 + 1.33 * t
		3:
			carrier.position.x = -.63 + 1.26 * t
			for i in wheels.size():
				wheels[i].position.x = carrier.position.x + (-.62 if i == 0 else .62)
				wheels[i].rotation.z = -1.26 * t / .271

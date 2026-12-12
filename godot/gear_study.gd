extends RefCounted
## A paper-doll pose layer. Arm angles are offsets from the character's own
## resting grip, so swapping a class or turning the portrait keeps the fitting.
var slot := "":
	set(value):
		if slot != value:
			slot = value
			_elapsed = 0.

var _elapsed := 0.
var _nod := Vector3.ZERO
var _show_boot := 0.
var _upper := [Vector3.ZERO, Vector3.ZERO]
var _forearm := [Vector3.ZERO, Vector3.ZERO]


func advance(dt: float) -> void:
	_elapsed += dt
	var blend := 1. - exp(-dt * 8.)
	var sweep := sin(_elapsed * 1.85)
	var breath := sin(_elapsed * 2.3)
	var look := Vector3.ZERO
	var step := 0.
	match slot:
		"head":
			look = Vector3(-.06 + .06 * breath, .34 * sweep, .04 * breath)
		"wrists", "hands", "ring_1", "ring_2":
			look = Vector3(.41 + .04 * breath, {"ring_1": -.27, "ring_2": .27}.get(slot, .12 * sweep), .04)
		"main_hand", "off_hand":
			look = Vector3(.21, (.38 + .08 * sweep) * (1 if slot == "main_hand" else -1), .0)
		"legs", "feet":
			look = Vector3(.44, -.17, .0)
			step = 1.
		"shoulders", "cloak":
			look = Vector3(.07, -.35 + .16 * sweep, .047)
		"waist", "charm":
			look = Vector3(.32, .09 * sweep, 0.)
		"neck", "body":
			look = Vector3(-.09, .16 * sweep, 0.)
	_show_boot = lerpf(_show_boot, step, blend)
	_nod = _nod.lerp(look, blend)
	for i in 2:
		var side := -1. if i == 0 else 1.
		var upper := Vector3.ZERO
		var forearm := Vector3.ZERO
		match slot:
			"hands", "wrists", "ring_1", "ring_2":
				if slot != ("ring_2" if i == 0 else "ring_1"):
					var curl := .5 + side * sweep * .5
					upper = Vector3(-.40 - .11 * curl, -.27 * side, .19 * side)
					forearm = Vector3(-.72 - .26 * curl, side * (.55 - .88 * curl), .17 * side)
					# Present the fingers ahead of bulky shoulder pieces.
					if slot.begins_with("ring"):
						forearm.x += .29
						upper.z += .14 * side
			"main_hand", "off_hand":
				if (i == 1) == (slot == "main_hand"):
					upper = Vector3(-.29 + .09 * breath, -.08 * side, side * .19)
					forearm = Vector3(-.235, side * .31 * sweep, -.11 * side)
			"body", "neck", "shoulders", "cloak", "waist", "charm":
				upper = Vector3(.08, .0, side * (.22 + .048 * breath))
				forearm = Vector3(-.15, side * .12, .0)
		_upper[i] = _upper[i].lerp(upper, blend)
		_forearm[i] = _forearm[i].lerp(forearm, blend)


func pose(bones: Skeleton3D) -> void:
	_add(bones, "Cowl", _nod)
	for i in 2:
		var side := "L" if i == 0 else "R"
		_add(bones, "Glove" + side, _upper[i])
		_add(bones, "Wrist" + side, _forearm[i])


func _add(bones: Skeleton3D, label: String, offset: Vector3) -> void:
	var index := bones.find_bone(label)
	bones.set_bone_pose_rotation(index, bones.get_bone_pose_rotation(index) * Quaternion.from_euler(offset))


func foot() -> Vector3:
	return Vector3(-.059, .083 * sin(PI * _show_boot), .218) * _show_boot

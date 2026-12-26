extends RefCounted
## Fenn swims just above the path. A sweep starts at the hips and reaches
## the fluke after the body changes direction. No simulation displacement.
var cycle := 0.
var _drift := 0.
var _slip := 0.
var _tail := Vector3.ZERO
var _fluke := Vector3.ZERO
var _floor := 0.
var _launch_floor := 0.
var _airborne := false
var _ready := false
var _side_roll := 0.
var _trail := Vector2.ZERO
var _rig: Node3D


func bind(rig: Node3D, tail: MeshInstance3D, bones: Skeleton3D) -> void:
	_rig = rig
	_tail = tail.position
	var fin: Node3D = tail.get_node("Fluke")
	_fluke = fin.position
	attach(tail, fin, bones, AABB(Vector3(-1.2, -.5, -1.25), Vector3(2.4, 2.6, 2.45)))


static func attach(tail: MeshInstance3D, fin: Node3D, bones: Skeleton3D, bounds: AABB) -> void:
	var binding := Skin.new()
	binding.add_bind(bones.find_bone("Tail"), Transform3D.IDENTITY)
	binding.add_bind(bones.find_bone("Fluke"), fin.transform.affine_inverse())
	var body := MeshInstance3D.new()
	body.name = "ArticulatedTail"
	body.mesh = _tail_mesh(tail.mesh, fin.position)
	for i in body.mesh.get_surface_count():
		body.set_surface_override_material(i, tail.get_surface_override_material(i))
	body.layers = tail.layers
	body.skin = binding
	body.skeleton = NodePath("..")
	body.custom_aabb = bounds
	bones.add_child(body)
	preload("res://field_finish.gd").bind_pose(body, bones)
	tail.layers = 0
	tail.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF


static func _tail_mesh(source: Mesh, fluke: Vector3) -> ArrayMesh:
	if source.has_meta(&"_weighted_tail"):
		return source.get_meta(&"_weighted_tail")
	var mesh := ArrayMesh.new()
	for i in source.get_surface_count():
		var arrays := source.surface_get_arrays(i)
		var points: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
		var colors: PackedColorArray = arrays[Mesh.ARRAY_COLOR]
		var indices := PackedInt32Array()
		var weights := PackedFloat32Array()
		indices.resize(points.size() * 4)
		weights.resize(points.size() * 4)
		for j in points.size():
			var p := points[j]
			var bend := smoothstep(.27, -fluke.z, -p.z)
			indices[4 * j + 1] = 1
			weights[4 * j] = 1. - bend
			weights[4 * j + 1] = bend
			if p.z < -.28:
				var angle := atan2(p.x, fluke.y - p.y)
				var glint := pow(.5 + .5 * cos(12. * angle + 25. * p.z), 3.)
				var fade := smoothstep(.28, .35, -p.z) * (1. - smoothstep(.43, .65, -p.z))
				var c := colors[j]
				colors[j] = c.lerp(Color(.12, .65, .78, c.a), (.1 + .45 * glint) * fade)
		arrays[Mesh.ARRAY_COLOR] = colors
		arrays[Mesh.ARRAY_BONES] = indices
		arrays[Mesh.ARRAY_WEIGHTS] = weights
		mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, arrays)
		mesh.surface_set_material(i, source.surface_get_material(i))
	source.set_meta(&"_weighted_tail", mesh)
	return mesh


func beat(dt: float, move: float, run: float, turn: float, fallen: float) -> float:
	cycle = fposmod(cycle + dt * (2.9 + move * 2.65 + run * 2.6), TAU)
	_drift = lerpf(_drift, turn, 1. - exp(-dt * 6.))
	return sin(cycle) * (.026 + move * .065) * (1. - fallen)


func settle(
	bones, base: Transform3D, dt: float, work: float, load: float, flinch: float
) -> Transform3D:
	if bones.riding:
		_slip = 0.
		var side := Quaternion.from_euler(Vector3(-.16, .21, -1.21 + .04 * sin(cycle)))
		var lift: float = bones.leap.tuck * .24 - bones.leap.compression if bones.leap else 0.
		var response := Vector2(lift - bones.rider_balance.x * .3, -(bones.saddle_roll + bones.rider_balance.z) * 1.2)
		_trail = _trail.lerp(response, 1. - exp(-dt * 7.))
		var fin := Quaternion.from_euler(
			Vector3(.12 * sin(cycle - .72) + _trail.x, -.11 + _trail.y, .14 * cos(cycle))
		)
		bones.set_bone_pose_rotation(bones._ids.Tail, base.basis.get_rotation_quaternion().inverse() * side)
		bones.set_bone_pose_rotation(bones._ids.Fluke, fin)
		_airborne = false
		_ready = false
		return base
	_trail = Vector2.ZERO
	var move: float = bones._move
	var fallen: float = bones.fallen
	var sweep: float = (1. - .66 * work) * (1. - fallen)
	# Keep the fluke trailing, even when the shoulders pitch forward to
	# move, bend to gather, or twist into an attack.
	var lateral: float = bones._direction.x * move * (.62 + .38 * bones._run)
	_slip = lerpf(_slip, lateral, 1. - exp(-dt * 8.))
	var pitch := .052 + .056 * sin(cycle - .64) - .071 * load
	var yaw: float = (.129 + .303 * move) * sin(cycle - .63) - _drift * 1.72 + _slip * .32
	var roll: float = .051 * cos(cycle - .39) - _drift * .41
	var aim := Quaternion.from_euler(Vector3(pitch, yaw, roll) * sweep)
	var tail := base.basis.get_rotation_quaternion().inverse() * aim
	# Fold from the hips during a reach so the tail rises behind the
	# shoulders instead of passing through the node at the player's feet.
	tail = tail.slerp(Quaternion.from_euler(Vector3(.074, .031, .0)), work)
	tail = tail.slerp(Quaternion.from_euler(Vector3(.093, .16, .08)), fallen)
	var tip := Quaternion.from_euler(
		(
			Vector3(
				.112 * cos(cycle - 1.45) + .19 * load + .23 * flinch,
				(.23 + .32 * move) * sin(cycle - 1.91) - _drift * 1.17 + _slip * .15,
				.153 * cos(cycle - 1.45)
			)
			* sweep
		)
	)
	if bones.leap:
		var curl: float = bones.leap.tuck
		tail *= Quaternion.from_euler(Vector3(.44, -.33, .11) * curl)
		tip *= Quaternion.from_euler(Vector3(.51, .62, -.18) * bones.leap.fluke_curl())
	var world := _rig.global_transform
	var hips := world * base
	var joint := hips * Transform3D(Basis(tail), _tail)
	var low := _clearance(bones.footing, joint, tip, fallen)
	# A reaching swimmer must stay anchored at the hands. Curl the tail
	# up a rising bank, or let it trail lower when the ground drops away.
	if work > 0.:
		var bend := clampf((.096 - low) * 1.4, -.27, .32) * work
		var axis := base.basis.inverse() * Vector3.RIGHT
		tail = Quaternion(axis.normalized(), bend) * tail
		joint = hips * Transform3D(Basis(tail), _tail)
		low = _clearance(bones.footing, joint, tip, fallen)
	bones.set_bone_pose_rotation(bones._ids.Tail, tail)
	bones.set_bone_pose_rotation(bones._ids.Fluke, tip)
	var height: float = (
		(.103 + .032 * sin(cycle - .39) + .029 * move - .041 * load - .033 * flinch) * (1. - fallen)
	)
	if bones.leap:
		height -= .39 * bones.leap.compression
	if not _ready:
		_floor = height - low
		_ready = true
	var fix := lerpf(_floor, height - low, 1. - exp(-dt * 24.))
	# The whole rig rolls over after the skeleton update. Reserve the
	# remaining vertical travel for the next tick, then settle onto the fin.
	var bank := _rig.rotation.z
	var buffer := fallen * minf(.079, absf(bank - _side_roll) * 1.13)
	_side_roll = bank
	var altitude: float = bones.leap.lift if bones.leap else 0.
	if altitude > 0.:
		if not _airborne:
			_launch_floor = _floor
		var glide := smoothstep(0., .24, altitude)
		fix = lerpf(fix, _launch_floor, glide)
	_airborne = altitude > 0.
	_floor = maxf(-low + buffer - altitude, fix)
	base.origin += world.basis.inverse() * Vector3.UP * _floor * (1. - work)
	return base


func _clearance(footing: Callable, joint: Transform3D, tip: Quaternion, fallen: float) -> float:
	var fin := joint * Transform3D(Basis(tip), _fluke)
	# Sample the path under the two lobes. Pitch and roll are both
	# relevant on banks and when the entire rig falls on its side.
	var root := _rig.get_parent_node_3d().global_position
	var low := minf(
		_gap(footing, joint * Vector3(0., -.631, -.42), root) - .012,
		_gap(footing, fin.origin, root) - .066
	)
	# Keep clearance through the roll, then let the outside spur bear
	# the weight once the wide surface of the tail is on its side.
	var pad := lerpf(.009, .002, smoothstep(.96, 1., fallen))
	for side in [-1., 1.]:
		var spur := joint * Vector3(.244 * side, -.681, -.224)
		low = minf(low, _gap(footing, spur, root) - pad)
		low = minf(low, _gap(footing, fin * Vector3(.318 * side, .186, -.297), root) - .001)
	return low


func _gap(footing: Callable, at: Vector3, root: Vector3) -> float:
	var ground := clampf(footing.call(at), -.33, .33) if footing.is_valid() else 0.
	return at.y - root.y - ground

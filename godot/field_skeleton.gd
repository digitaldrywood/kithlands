extends Skeleton3D
## Field characters only. Keep the imported scene's pivot hierarchy intact for
## attire. Bone attachments supply the evaluated rigid-part transforms.
# Emitted by the rendered stance, independent of snapshot cadence.
signal footfall(at: Vector3, swimming: bool)

# Includes the residual gait fade after the second sole lands.
const SETTLE_TIME := .68
const BRAKE_STEPS := .324
const MOTION_SPEED_SQUARED := .001
const SIDES := ["L", "R"]
const TRAVEL_POSE := {
	"rook": Vector3(.025, -.019, .009),
	"brin": Vector3(.046, .024, .014),
	"mira": Vector3(-.027, .028, -.011),
	"kest": Vector3(.042, -.036, -.006),
	"vara": Vector3(-.019, .012, -.008),
	"oren": Vector3(-.012, -.044, .007),
	"sol": Vector3(.057, -.033, .018)
}
const REST_POSE := {
	"hero": Vector3.ZERO,
	"rook": Vector3(-.048, .042, 0.),
	"brin": Vector3(.045, -.031, -.013),
	"mira": Vector3(-.032, -.059, .018),
	"kest": Vector3(.036, .052, -.039),
	"fenn": Vector3(-.023, .058, .013),
	"vara": Vector3(-.016, .018, -.012),
	"oren": Vector3(.021, -.042, .022),
	"sol": Vector3(.07, .028, .016)
}
const JUMP := preload("res://field_jump.gd")
var career := "":
	set(value):
		if career != value:
			career = value
			job.career = value
			_style = _stance_for(value)

var tank_shield := false
var _board_load := 0.
var delivering := false
var cargo_phase := 0.
var _cargo_blend := 0.
var armored := false
var robed := false:
	set(value):
		if robed == value:
			return
		robed = value
		for leg in _legs:
			leg.upper_mesh.visible = not value
			if value and not leg.slim_boot:
				leg.slim_boot = _slim_boot(leg.full_boot)
			leg.shoe.mesh = leg.slim_boot if value else leg.full_boot

var footing := Callable()
var leap: JUMP
var riding := false
var rider_balance := Vector3.ZERO
var saddle_lift := 0.
var saddle_pitch := 0.
var saddle_roll := 0.
var _rider_aspect := 1.
var rider_level := Quaternion.IDENTITY
var wide_saddle := false
var stirrup_ankle := Vector3.ZERO
var stirrup_rise := Vector3.ZERO
var job := preload("res://field_labor.gd").new()
var support := preload("res://field_support.gd").new()
var engaged := false
var steering := false
var charge := 0.
var fallen := 0.
var push_up := 0.
var swing_clock := 0.
var sun_cast := false
var flourish := 0.
var _greeting := 0.
var _cheer := false
var salute_pitch := 0.
var volley: RefCounted
var study: RefCounted
var _guard := 0.
var _evade_time := 0.
var _escape_line := Vector3.ZERO
var _scan := 0.
var _look := 0.
var _look_due := 0.
var _look_delay := 0.
var portrait_yaw := 0.
var portrait_weight := 0.
var speaker := Vector3.INF
var _attention := 0.
var _listening_pose := Quaternion.IDENTITY
var _transfer := 0.
var _counter := 0.
var _style := Stance.new()
var _trail := Vector3.ZERO
var _bank := 0.
var _brake := 0.
var _old_facing := 0.
var _turning := false
var draw_turn := 0.
var draw_start := 0.
var strike_turn := 0.
var _strike_facing := 0.
var _strike_prediction := 0.
var _strike_start := 0.
var _strike_time := 0.
var _strike_step_phase := 0.
var _strike_duration := 0.
var _draw_landing := false
var _pivot_landing := false
var _pivot_height := .114
var _pivot_step := 1.
var _pivot_side := 1.
var _pivot_angle := 0.
var _deceleration := 0.
var _heft := 0.
var _rest_pose := Vector3.ZERO
var _travel_pose := Vector3.ZERO
var _at_ease := 0.
var _pivot_weight := 0.
var _stationary_steer := false
var _replant := false
var _pivot_rate := 0.
var _stopping := 1.
var _launch := -1
var _flight := false
var _landing_leg := 0
var _ground := 0.
var _plant := 0.
var _step_side := 1.
var _step_length := 0.
var _lift := 0.0
var _settle_arm := 0.0
var _withdraw := 0.0
var planted_foot := Transform3D.IDENTITY
var planted_side := 0
var _rig: Node3D
var _parts: Array[Node3D] = []
var _links: Array[BoneAttachment3D] = []
var _ids: Dictionary = {}
var _legs: Array[Dictionary] = []
var _last := Vector3.ZERO
var _velocity := Vector3.ZERO
var _time := 0.0
var _phase := 0.0
var _move := 0.0
var _work := 0.0
var _hurt := 0.0
var _hip := 0.9
var _contact := 0.5
var _sidestep := 0.
var _stride := 1.24
var _walk_weight := 0.
var _run := 0.0
var _walk_support := 0.
var _direction := Vector3.BACK
var _landing_velocity := Vector3.ZERO
var _swimming_forward := false
var _swimmer: RefCounted
var _moved := false
var _eyes: MeshInstance3D
var _throat: Skin
var _build_scale := Vector3.ONE
var _hand: MeshInstance3D
var _blink_due := 0.
var _gaze := 0.
var _focus := 0.
var _release := 0.


## Pitch, yaw and roll are radians, in the skeleton's local axes. The poses
## blend over the existing gait and never affect attack timing or movement.
class Stance:
	# Degrees of freedom under load. Mass governs trunk and arm excursion.
	# Brace is the shoulder rise and spread when a foe comes into range.
	var mass := .46
	# Local weight transfer into a close strike, with the front foot planted.
	var drive := 0.
	var strike_reach := Vector2(1.54, 1.19)
	var brace := Vector3(-.16, -.09, .07)
	var cadence := 1.0
	var stance := Vector3.ZERO
	var effort := Vector3(0.22, -0.52, 0)
	# Each arm triple is shoulder pitch, elbow pitch and outward spread.
	var lead := Vector3.ZERO
	var free := Vector3.ZERO
	var strike := Vector3(-1.61, -0.21, 0.22)
	var gesture := Vector3(-0.34, -0.21, 0.22)
	var arc := 0.0
	# Contact, hold duration and end of follow-through in cycle units.
	var timing := Vector3(.31, .05, .93)
	# Offset the two hands independently on the way in and out.
	var gather := Vector3.ZERO
	var extend := Vector3.ZERO
	var counter := Vector3.ZERO


static func _stance_for(title: String) -> Stance:
	var pose := Stance.new()
	match title:
		"Mill Warden", "Oathkeeper":
			pose.drive = .85
			pose.strike_reach = Vector2(1.69, 1.15 if title == "Mill Warden" else 1.23)
			pose.strike = Vector3(-1.48, .11, .13)
			pose.timing = Vector3(.30, .055, .91)
			pose.gather = Vector3(-.37, -.11, .33)
			pose.extend = Vector3(.14, .09, -.24)
			pose.counter = Vector3(-.44, -.26, .15)
			pose.mass = 0.76
			pose.brace = Vector3(-.16, -.37, .06)
			pose.cadence = .94
			pose.stance = Vector3(.018, -.13, 0)
			pose.free = Vector3(-.19, -.57, .05)
			pose.lead = Vector3(.06, -.22, .03)
			pose.gesture = Vector3(.26, -.53, .26)
			pose.arc = .46
		"Pine Hunter", "Skald":
			pose.timing = Vector3(.375, .156, .926)
			pose.gather = Vector3(-.53, .08, .18)
			pose.extend = Vector3(-.46, .05, .16)
			pose.counter = Vector3(-.41, -.72, .03)
			pose.mass = 0.25
			pose.brace = Vector3(-.41, -.25, .11)
			pose.cadence = .84
			pose.stance = Vector3(.08, -.22, .03)
			pose.lead = Vector3(-.09, -.16, .04)
			pose.free = Vector3(.13, -.47, .02)
			pose.effort = Vector3(.046, -.79, .038)
			pose.strike = Vector3(-1.27, .07, -.08)
			pose.gesture = Vector3(-.13, -1.65, .31)
			pose.arc = -.36
		"Springkeeper":
			pose.timing = Vector3(.38, .19, .98)
			pose.gather = Vector3(-.15, .09, .26)
			pose.extend = Vector3(.12, -.29, .35)
			pose.counter = Vector3(-.74, -.27, .19)
			pose.mass = 0.38
			pose.brace = Vector3(-.25, -.23, .17)
			pose.stance = Vector3(-.042, .11, -.034)
			pose.lead = Vector3(.07, -.33, .05)
			pose.free = Vector3(-.21, -.44, .2)
			pose.effort = Vector3(-.066, .13, -.065)
			pose.strike = Vector3(-1.13, -.16, .47)
			pose.gesture = Vector3(-1.09, -.24, .68)
			pose.arc = -.26
		"Ember Mage":
			pose.timing = Vector3(.29, .09, .89)
			pose.gather = Vector3(-.54, -.28, .27)
			pose.extend = Vector3(.29, .16, .05)
			pose.counter = Vector3(-.38, -.31, .29)
			pose.mass = 0.43
			pose.brace = Vector3(-.31, -.28, .13)
			pose.stance = Vector3(.018, .18, -.032)
			pose.lead = Vector3(.15, -.59, .05)
			pose.free = Vector3(-.12, -.42, .21)
			pose.effort = Vector3(.14, .39, -.1)
			pose.strike = Vector3(-1.74, -.24, .15)
			pose.gesture = Vector3(-1.36, .08, .13)
			pose.arc = .38
		"Stonebreaker", "Ironbound":
			pose.drive = 1.
			pose.strike_reach = Vector2(1.36, 1.23)
			pose.timing = Vector3(.41, .036, .97)
			pose.gather = Vector3(-.85, -.05, .3)
			pose.extend = Vector3(.32, .11, .21)
			pose.counter = Vector3(-.22, -.29, .21)
			pose.mass = 0.94
			pose.brace = Vector3(-.21, -.31, .12)
			pose.cadence = .87
			pose.stance = Vector3(.095, .05, -.042)
			pose.lead = Vector3(.25, -.62, .1)
			pose.free = Vector3(-.17, -.25, .17)
			pose.effort = Vector3(.36, -.24, .19)
			pose.strike = Vector3(-1.68, .14, .12)
			pose.gesture = Vector3(-.54, -.24, .54)
			pose.arc = -.53
		"Field Alchemist":
			pose.timing = Vector3(.31, .048, .79)
			pose.gather = Vector3(-.43, -.62, .46)
			pose.extend = Vector3(.34, .04, .36)
			pose.counter = Vector3(-.46, -.3, .27)
			pose.mass = 0.49
			pose.brace = Vector3(-.14, -.31, .15)
			pose.cadence = 1.09
			pose.stance = Vector3(.067, .12, .036)
			pose.lead = Vector3(.13, -1.02, -.045)
			pose.free = Vector3(-.17, -.43, .18)
			pose.effort = Vector3(.11, -.48, .13)
			pose.strike = Vector3(-1.11, -.34, .03)
			pose.gesture = Vector3(.14, -.23, .74)
			pose.arc = .51
		"Frostblade":
			pose.drive = .43
			pose.timing = Vector3(.216, .048, .74)
			pose.gather = Vector3(-.23, -.03, .16)
			pose.extend = Vector3(.21, .08, .85)
			pose.counter = Vector3(-.53, -.08, .14)
			pose.mass = 0.16
			pose.brace = Vector3(-.33, -.11, .12)
			pose.cadence = 1.16
			pose.stance = Vector3(.145, -.25, -.04)
			pose.lead = Vector3(.18, -.13, .06)
			pose.free = Vector3(-.24, -.37, .09)
			pose.effort = Vector3(.31, -.55, -.08)
			pose.strike = Vector3(-1.69, .16, .06)
			pose.gesture = Vector3(.69, -.12, .28)
			pose.arc = .71
		"Fen Druid":
			pose.timing = Vector3(.35, .11, .94)
			pose.gather = Vector3(.22, -.63, .11)
			pose.extend = Vector3(-.18, .11, .23)
			pose.counter = Vector3(-.61, -.21, .14)
			pose.mass = 0.54
			pose.brace = Vector3(-.23, -.14, .15)
			pose.cadence = .91
			pose.stance = Vector3(.05, -.095, .02)
			pose.lead = Vector3(-.24, -.21, .14)
			pose.free = Vector3(.08, -.33, .14)
			pose.effort = Vector3(.17, .35, .17)
			pose.strike = Vector3(-.69, -.47, .66)
			pose.gesture = Vector3(-1.4, -.08, .31)
			pose.arc = -.62
		"Dusk Knight":
			pose.drive = .89
			pose.timing = Vector3(.36, .07, .96)
			pose.gather = Vector3(-.62, -.13, .32)
			pose.extend = Vector3(.19, .07, -.26)
			pose.counter = Vector3(-.35, -.26, .16)
			pose.mass = 0.83
			pose.brace = Vector3(-.17, -.24, .09)
			pose.cadence = .89
			pose.stance = Vector3(.082, .19, .03)
			pose.lead = Vector3(-.18, -.32, .065)
			pose.free = Vector3(.09, -.26, .14)
			pose.effort = Vector3(.16, -.61, .12)
			pose.strike = Vector3(-1.22, .07, .24)
			pose.gesture = Vector3(-.56, -.53, .19)
			pose.arc = .74
	return pose


func running() -> float:
	return _run


# Clock decreases from one to zero. A brief hold preserves the key pose
# even on a slower renderer. No simulation timing depends on this curve.
func effort(clock: float) -> float:
	var t := 1. - clampf(clock, 0., 1.)
	var timing := _style.timing
	return smoothstep(0., timing.x, t) * (1. - smoothstep(timing.x + timing.y, 1., t))


func has_melee_pose() -> bool:
	return _style.drive > 0.


func strike_pitch(target: Vector3) -> float:
	var pivot := get_bone_global_pose(_ids.GloveR).origin
	var reach := _style.strike_reach - Vector2(0., pivot.y)
	var angle := asin(clampf((target.y - pivot.y) / reach.length(), -.94, .94))
	return clampf(reach.angle() - angle, -.8, .8)


func pitch_shoulder(angle: float) -> void:
	var axis := get_bone_global_pose(_ids.Traveler).basis.inverse() * Vector3.RIGHT
	var pitch := Quaternion(axis.normalized(), angle)
	set_bone_pose_rotation(_ids.GloveR, pitch * get_bone_pose_rotation(_ids.GloveR))


func weapon_alignment(weapon: Transform3D, edge: Vector3, target: Vector3) -> Quaternion:
	var pivot := get_bone_global_pose(_ids.GloveR).origin
	var point := Geometry3D.get_closest_point_to_segment(target, weapon * (edge * .25), weapon * edge)
	var ray := point - pivot
	var toward := target - pivot
	if ray.length_squared() < .01 or ray.dot(toward) <= 0.:
		return Quaternion.IDENTITY
	var correction := Quaternion(ray.normalized(), toward.normalized())
	var tip := weapon * edge - pivot
	var miss := (correction * tip).y - toward.y
	var limit := .13 / global_basis.y.length()
	if absf(miss) > limit:
		var yaw := atan2(ray.cross(toward).y, ray.x * toward.x + ray.z * toward.z)
		var start := tip.y - toward.y
		var fraction := clampf((signf(miss) * limit - start) / (miss - start), 0., 1.) if not is_equal_approx(miss, start) else 0.
		correction = Quaternion(Vector3.UP, clampf(yaw, -.26, .26)).slerp(correction, fraction)
	return Quaternion.IDENTITY.slerp(correction, minf(1., .26 / maxf(.001, correction.get_angle())))


func align_shoulder(turn: Quaternion, weight: float) -> void:
	var frame := get_bone_global_pose(_ids.Traveler).basis.orthonormalized().get_rotation_quaternion()
	var correction := frame.inverse() * Quaternion.IDENTITY.slerp(turn, weight) * frame
	set_bone_pose_rotation(_ids.GloveR, correction * get_bone_pose_rotation(_ids.GloveR))


func release_phase() -> float:
	return volley.RELEASE if volley and volley.active else _style.timing.x


# Preserve a sampled contact pose on slow frames. The caller still
# advances the original attack clock, so a stall cannot extend the action.
func sample_swing(previous: float, current: float) -> bool:
	swing_clock = current
	var mark := 1. - release_phase()
	if previous <= mark or current > mark:
		return false
	swing_clock = mark
	return true


func tempo() -> float:
	return _style.cadence


func setup(rig: Node3D, model := "hero") -> void:
	if _rig:
		return
	_rig = rig
	_rest_pose = REST_POSE.get(model, Vector3.ZERO)
	_travel_pose = TRAVEL_POSE.get(model, Vector3.ZERO)
	_last = rig.global_position
	# Broader rigs set their feet farther apart and absorb a deeper stop.
	_heft = smoothstep(.89, 1.32, rig.scale.x)
	_time = (rig.get_instance_id() % 571) * 0.013
	var root := rig.find_child("Traveler", true, false) as Node3D
	if not root:
		return
	if root.has_node("Tail"):
		_swimmer = preload("res://field_swimmer.gd").new()
	_eyes = root.get_node_or_null("Cowl/Expression")
	_hand = root.get_node("GloveL/WristL")
	_blink_due = 1.4 + fmod(_time, 2.8)
	_look_due = .85 + fmod(_time, 2.1)
	job.attach(rig)
	_register(root)
	_register(root.get_node("Cowl"), "Traveler")
	_register(root.get_node("Mantle"), "Traveler")
	for side in SIDES:
		var arm: Node3D = root.get_node("Glove" + side)
		_register(arm, "Traveler")
		_register(arm.get_node("Wrist" + side), arm.name)
		if not _swimmer:
			var thigh: Node3D = root.get_node("Thigh" + side)
			var boot: MeshInstance3D = thigh.get_node("Boot" + side)
			_register(thigh, "Traveler")
			_register(boot, thigh.name)
			_leg(thigh, boot, side)
	if _swimmer:
		_register(root.get_node("Tail"), "Traveler")
		_register(root.get_node("Tail/Fluke"), "Tail")
		_swimmer.bind(rig, root.get_node("Tail"), self)
	reset_bone_poses()
	# The stockier rigs broaden the entire body. Restore most of the
	# sculpted skull proportions, including lids, beard and fitted gear.
	# Preserve volume, and leave the player's later build choice intact.
	var body := rig.scale
	var span := pow(body.x * body.y * body.z, 1. / 3.)
	set_bone_pose_scale(_ids.Cowl, Vector3.ONE.lerp(Vector3.ONE * span / body, .78))
	skeleton_updated.connect(_apply)


func _bone(label: String, rest: Transform3D, parent: String) -> int:
	var index := get_bone_count()
	add_bone(label)
	_ids[label] = index
	if parent != "":
		set_bone_parent(index, _ids[parent])
	set_bone_rest(index, rest)
	return index


func face_position() -> Vector3:
	if _eyes:
		return _eyes.to_global(_eyes.get_aabb().get_center())
	return to_global(get_bone_global_pose(_ids.Cowl).origin)


func _register(node: Node3D, parent: String = "") -> void:
	var index := _bone(node.name, node.transform, parent)
	var link := BoneAttachment3D.new()
	link.name = "Bind" + str(node.name)
	add_child(link)
	link.bone_idx = index
	_parts.append(node)
	_links.append(link)


func _apply() -> void:
	# Attachments are all in skeleton space. Convert back to pivot-local poses
	# without writing global transforms through nonuniform character scale.
	for i in _links.size():
		var link := _links[i]
		var parent := get_bone_parent(link.bone_idx)
		var t := link.transform
		if _throat and link.bone_idx == _ids.Cowl:
			var pose := t.basis
			t.basis = pose.scaled_local(_build_scale).scaled(Vector3.ONE / _build_scale)
			var correction := Transform3D(pose.inverse() * t.basis, Vector3.ZERO)
			if not correction.is_equal_approx(_throat.get_bind_pose(0)):
				_throat.set_bind_pose(0, correction)
		if parent >= 0:
			t = get_bone_global_pose(parent).affine_inverse() * t
		_parts[i].transform = t
	job.line_after_pose(footing)


static func _neck_layout(source: Mesh) -> Dictionary:
	if source.has_meta(&"_neck_layout"):
		return source.get_meta(&"_neck_layout")
	for i in source.get_surface_count():
		if source.surface_get_material(i).resource_name not in ["skin", "Obsidian"]:
			continue
		var arrays := source.surface_get_arrays(i)
		var points: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
		var indices: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
		var heights := PackedInt32Array()
		var count := {}
		for point in points:
			var height := roundi(point.y * 10000.)
			heights.append(height)
			count[height] = count.get(height, 0) + 1
		for start: int in count:
			if count[start] < 28:
				continue
			var rows := {}
			for offset in [0, 270, 480, 670, 880, 1130, 1380, 1650, 2050]:
				if count.get(start + offset, 0) < 28:
					break
				rows[start + offset] = smoothstep(270., 1650., float(offset))
			if rows.size() != 9:
				continue
			var keep := PackedInt32Array()
			var throat := PackedInt32Array()
			var lookup := {}
			for j in range(0, indices.size(), 3):
				var neck := heights[indices[j]] in rows and heights[indices[j+1]] in rows and heights[indices[j+2]] in rows
				for k in range(j, j + 3):
					var index := indices[k]
					if neck:
						if not lookup.has(index):
							lookup[index] = lookup.size()
						throat.append(lookup[index])
					else:
						keep.append(index)
			if throat.size() != 1500:
				continue
			var weights := PackedFloat32Array()
			var joints := PackedInt32Array()
			for index in lookup:
				var follow: float = rows[heights[index]]
				weights.append_array(PackedFloat32Array([follow, 1. - follow, 0., 0.]))
				joints.append_array(PackedInt32Array([0, 1, 0, 0]))
			var layout := {"surface": i, "keep": keep, "throat": throat, "points": lookup.keys(), "weights": weights, "joints": joints}
			source.set_meta(&"_neck_layout", layout)
			return layout
	return {}


static func _split_neck(mesh: Mesh, layout: Dictionary) -> Array:
	var head := ArrayMesh.new()
	var neck := ArrayMesh.new()
	for i in mesh.get_surface_count():
		var surface := mesh.surface_get_arrays(i)
		var mat := mesh.surface_get_material(i)
		if i == layout.surface:
			var patch := []
			patch.resize(Mesh.ARRAY_MAX)
			for slot in [Mesh.ARRAY_VERTEX, Mesh.ARRAY_NORMAL, Mesh.ARRAY_COLOR, Mesh.ARRAY_TEX_UV, Mesh.ARRAY_TEX_UV2, Mesh.ARRAY_TANGENT]:
				if surface[slot] == null:
					continue
				var compact = surface[slot].slice(0, 0)
				for index in layout.points:
					if slot == Mesh.ARRAY_TANGENT:
						compact.append_array(surface[slot].slice(4 * index, 4 * index + 4))
					else:
						compact.append(surface[slot][index])
				patch[slot] = compact
			patch[Mesh.ARRAY_INDEX] = layout.throat
			patch[Mesh.ARRAY_BONES] = layout.joints
			patch[Mesh.ARRAY_WEIGHTS] = layout.weights
			neck.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, patch)
			neck.surface_set_material(0, mat)
			surface[Mesh.ARRAY_INDEX] = layout.keep
		head.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, surface)
		head.surface_set_material(i, mat)
	return [head, neck]


func fit_neck(head: MeshInstance3D, source: Mesh) -> void:
	var layout := _neck_layout(source)
	if layout.is_empty():
		return
	var pair: Array = head.mesh.get_meta(&"_neck_pair", [])
	if pair.is_empty():
		pair = _split_neck(head.mesh, layout)
		if source == head.mesh:
			source.set_meta(&"_neck_pair", pair)
	head.mesh = pair[0]
	var attachment := get_bone_rest(_ids.Cowl)
	attachment.basis = attachment.basis.scaled_local(get_bone_pose_scale(_ids.Cowl))
	var binding := Skin.new()
	binding.add_bind(_ids.Cowl, Transform3D.IDENTITY)
	binding.add_bind(_ids.Traveler, attachment)
	var neck := MeshInstance3D.new()
	neck.name = "Throat"
	neck.mesh = pair[1]
	neck.skin = binding
	_build_scale = _rig.scale
	if not _build_scale.is_equal_approx(Vector3.ONE * _build_scale.y):
		_throat = binding
	neck.skeleton = NodePath("..")
	neck.custom_aabb = AABB(attachment.origin - Vector3.ONE * .36, Vector3.ONE * .72)
	add_child(neck)
	preload("res://field_finish.gd").bind_pose(neck, self)
	preload("res://field_finish.gd").cover(neck)


static func _weighted_boot(boot: MeshInstance3D, ankle: Vector3) -> ArrayMesh:
	var source := boot.mesh
	var stock := true
	for i in source.get_surface_count():
		if boot.get_active_material(i) != source.surface_get_material(i):
			stock = false
			break
	if stock and source.has_meta(&"_weighted_boot"):
		var existing: ArrayMesh = source.get_meta(&"_weighted_boot").get_ref()
		if existing:
			return existing
	var skin_mesh := ArrayMesh.new()
	var tread := PackedVector3Array()
	var sole_profile := PackedVector2Array()
	for i in boot.mesh.get_surface_count():
		var surface := boot.mesh.surface_get_arrays(i)
		var original := source.surface_get_material(i)
		var flexible := original != null and original.resource_name in ["leather", "cloth", "skin"]
		var vertices: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		var indices := PackedInt32Array()
		var weights := PackedFloat32Array()
		indices.resize(vertices.size() * 4)
		weights.resize(vertices.size() * 4)
		for j in vertices.size():
			var k := j * 4
			if vertices[j].y <= ankle.y - .095:
				var contact := vertices[j] - ankle
				if not tread.has(contact):
					tread.append(contact)
				var point := Vector2(vertices[j].z, vertices[j].y - ankle.y)
				if not sole_profile.has(point):
					sole_profile.append(point)
			var bend := smoothstep(ankle.y, ankle.y + 0.094, vertices[j].y)
			var cuff := 0.
			if flexible:
				cuff = .38 * smoothstep(-.085, .025, vertices[j].y) * bend
			indices[k + 1] = 1
			indices[k + 2] = 2
			weights[k] = bend - cuff
			weights[k + 1] = 1.0 - bend
			weights[k + 2] = cuff
		surface[Mesh.ARRAY_BONES] = indices
		surface[Mesh.ARRAY_WEIGHTS] = weights
		skin_mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, surface)
		skin_mesh.surface_set_material(i, boot.get_active_material(i))
	skin_mesh.set_meta(&"_tread", tread)
	skin_mesh.set_meta(&"_sole_profile", Geometry2D.convex_hull(sole_profile))
	if stock:
		source.set_meta(&"_weighted_boot", weakref(skin_mesh))
	return skin_mesh


func _leg(thigh: Node3D, boot: MeshInstance3D, side: String) -> void:
	_hip = thigh.position.y
	var heel := -boot.mesh.get_aabb().position.y
	var ankle := Vector3.DOWN * (heel - 0.108)
	var foot := _bone("Sole" + side, Transform3D(Basis.IDENTITY, ankle), boot.name)
	var shin := int(_ids[boot.name])
	var binding := Skin.new()
	binding.add_bind(shin, Transform3D.IDENTITY)
	binding.add_bind(foot, Transform3D(Basis.IDENTITY, -ankle))
	binding.add_bind(_ids[thigh.name], boot.transform)
	var skin_mesh := _weighted_boot(boot, ankle)
	var limb := MeshInstance3D.new()
	limb.name = "ArticulatedBoot" + side
	limb.mesh = skin_mesh
	limb.skin = binding
	limb.skeleton = NodePath("..")
	limb.custom_aabb = AABB(Vector3(-1, -0.25, -1.2), Vector3(2, 2, 2.4))
	add_child(limb)
	preload("res://field_finish.gd").bind_pose(limb, self)
	boot.hide()
	_legs.append(
		{
			"upper_mesh": thigh,
			"shoe": limb,
			"full_boot": skin_mesh,
			"tread": skin_mesh.get_meta(&"_tread"),
			"sole_profile": skin_mesh.get_meta(&"_sole_profile"),
			"slim_boot": null,
			"hip": thigh.position,
			"upper": boot.position,
			"lower": ankle,
			"thigh": _ids[thigh.name],
			"shin": shin,
			"foot": foot,
			"fixed": false,
			"anchor": Vector3.ZERO,
			"heading": 0.,
			"knee_turn": 0.,
			"landing_roll": 0.,
			"rocker": 0.,
			"pivot": Vector3.ZERO,
			"grade": Vector2.ZERO,
			"uneven": 0.,
			"floor": 0.,
			"size": clampf(absf(thigh.position.x) / .114, .87, 1.13),
			"release": Vector3.ZERO,
			"transfer": 1.,
			"last_goal": Vector3.ZERO,
			"landing": Vector3.ZERO,
			"touch": 0.0,
			"support": 0.5
		}
	)


# Ease the calf under the cloth while preserving the ankle weights,
# sole and original mesh intact for the next wardrobe change.
func _slim_boot(full: ArrayMesh) -> ArrayMesh:
	if full.has_meta(&"_slim_boot"):
		var existing: ArrayMesh = full.get_meta(&"_slim_boot").get_ref()
		if existing:
			return existing
	var boot := ArrayMesh.new()
	var ankle := full.get_aabb().position.y + .104
	for i in full.get_surface_count():
		var surface := full.surface_get_arrays(i)
		var vertices: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		var weights: PackedFloat32Array = surface[Mesh.ARRAY_WEIGHTS]
		for j in vertices.size():
			var k := j * 4
			weights[k] += weights[k + 2]
			weights[k + 2] = 0.
			var fit := 1. - .32 * smoothstep(ankle, ankle + .132, vertices[j].y)
			vertices[j].y -= .112 * smoothstep(ankle + .082, ankle + .36, vertices[j].y)
			vertices[j].x *= fit
			vertices[j].z *= fit
		surface[Mesh.ARRAY_VERTEX] = vertices
		surface[Mesh.ARRAY_WEIGHTS] = weights
		boot.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, surface)
		boot.surface_set_material(i, full.surface_get_material(i))
	full.set_meta(&"_slim_boot", weakref(boot))
	return boot


func recoil(strength := 1.0) -> void:
	_hurt = clampf(strength, 0.0, 1.0)


func _rotation(label: String, angles: Vector3) -> void:
	set_bone_pose_rotation(_ids[label], Quaternion.from_euler(angles))


func begin_strike_turn(yaw: float, arc: float) -> void:
	if _swimmer or _move > .05 or _stopping < SETTLE_TIME:
		return
	strike_turn = arc
	_strike_start = yaw
	_strike_facing = yaw + arc
	_strike_time = 0.
	_strike_step_phase = 0.


func aim_strike_step(facing: float, remaining: float) -> void:
	if _strike_time == 0. or _strike_step_phase > 2.:
		_strike_duration = _strike_time + remaining if _strike_time == 0. else minf(_strike_duration, _strike_time + remaining)
	_strike_prediction = clampf(angle_difference(_strike_facing, facing), -.09, .09)
	_strike_facing = facing


func _pace(dt: float, motion: float) -> void:
	var pose := _rig.global_transform
	var change := pose.origin - _last
	_last = pose.origin
	change.y = 0
	if riding:
		change = Vector3.ZERO
	if change.length_squared() > 2.25:
		change = Vector3.ZERO
		for leg in _legs:
			leg.fixed = false
			leg.transfer = 1.
	var delta := pose.basis.inverse() * change
	var interval := maxf(dt, .001)
	var advancing := (delta / interval).length_squared() > MOTION_SPEED_SQUARED
	if strike_turn:
		if advancing or riding or leap or fallen > 0. or swing_clock <= 0. or _strike_step_phase >= 3. or dt > .10:
			strike_turn = 0.
		else:
			var next := floorf(_strike_step_phase) + 1.
			var transfer := .73 if signf(strike_turn) == _step_side else .75
			var fraction := .25 if next == 1. else (transfer if next == 2. else 1.)
			var left := fraction * _strike_duration - _strike_time
			var frames := maxf(2. if _strike_step_phase == next - 1. else 1., roundf(left / interval))
			_strike_step_phase = lerpf(_strike_step_phase, next, 1. / frames)
			_strike_time += dt
			if _strike_time >= _strike_duration:
				_strike_step_phase = 3.
	if advancing or _swimmer or riding or leap or fallen > 0. or swing_clock <= 0. or not volley or not volley.active:
		draw_turn = 0.
	if draw_turn == 0.:
		_draw_landing = false
	var facing := _rig.global_rotation.y
	var yaw := angle_difference(_old_facing, facing) if _turning else 0.
	_turning = true
	_old_facing = facing
	# Preserve the direction of travel across an abrupt facing change.
	_velocity = _velocity.rotated(Vector3.UP, -yaw)
	# Quantize a crossing to one supported frame. Skipping this sample
	# at 30 Hz used to lift the trailing foot before the other had landed.
	var contact_phase := .5 if _pivot_step < .5 else 1.
	_pivot_step = minf(contact_phase, _pivot_step + dt * _pivot_rate)
	if contact_phase - _pivot_step < .024:
		_pivot_step = contact_phase
	# Start the pivot on actual arrival. Waiting for the run blend to
	# fade turns the supporting foot with the hips for several frames.
	if (
		not advancing and not _swimmer and draw_turn == 0. and strike_turn == 0.
		and (_moved or engaged or steering or _pivot_step < 1. or _replant)
		and not riding and (not leap or leap.flight <= 0. or leap.flight >= 1.)
		and fallen == 0. and _work < .05 and _plant < .05 and not study
	):
		_pivot_angle = _pivot_angle * exp(-dt * 3.) + yaw
		var turn_threshold := .02 if steering else .11
		if _pivot_step >= 1. and (absf(_pivot_angle) > turn_threshold or _replant):
			# Replant if the torso was still turning as the first boot landed.
			# This second, shorter pair of steps completes a full reversal.
			if absf(_pivot_angle) > turn_threshold:
				_pivot_side = signf(_pivot_angle)
			if _flight or (_stopping < BRAKE_STEPS and not _pivot_landing):
				var height_gap: float = _legs[1].last_goal.y - _legs[0].last_goal.y
				if absf(height_gap) > .008:
					_pivot_side = signf(height_gap)
			_pivot_height = _legs[int(_pivot_side > 0.)].last_goal.y
			_pivot_rate = 4.9 if job.turning else clampf(absf(yaw) / maxf(dt, .001) * .61, 3.0, 4.9)
			_pivot_step = minf(.5, dt * _pivot_rate)
			_stationary_steer = (
				(steering or (_replant and _stationary_steer))
				and not _flight and _stopping >= SETTLE_TIME and not job.turning
			)
			if _stationary_steer:
				var turn_speed := absf(yaw) / maxf(dt, .001)
				_pivot_weight = clampf(.12 * turn_speed + .20 * absf(_pivot_angle), .22, .36)
			else:
				_pivot_weight = clampf(absf(_pivot_angle) * 1.5, .47, 1.)
			_replant = false
		if _pivot_step < .5:
			_pivot_angle = 0.
	else:
		_pivot_angle = 0.
		_pivot_step = 1.
		_replant = false
	for leg in _legs:
		leg.release *= exp(-dt * 15.)
		leg.transfer = minf(1., leg.transfer + dt * 10.)
	_bank = lerpf(_bank, clampf(yaw / maxf(.001, dt), -5., 5.) * .031, 1. - exp(-dt * 8.))
	if advancing:
		_moved = true
	# Also supports a stationary turntable animation without world displacement.
	if not _moved:
		delta = Vector3.BACK * motion * dt * 2.15
	var target := delta / interval
	_landing_velocity = target
	if _swimmer:
		_swimming_forward = _moved and advancing
	elif _moved:
		_settle(target, dt)
	_brake = lerpf(_brake, clampf(_velocity.z - target.z, -1., 2.8), 1. - exp(-dt * 7.))
	_velocity = _velocity.lerp(target, 1 - exp(-dt * 13))
	var speed := _velocity.length()
	var weight := maxf(motion, smoothstep(0.05, 1.1, speed))
	_move = lerpf(_move, weight, 1 - exp(-dt * 18))
	if speed > 0.05:
		# Braking can reverse the velocity sign in one tick. Pass through
		# neutral, preserving inertia on the airborne leg and torso.
		_direction = _direction.rotated(Vector3.UP, -yaw)
		var heading := target if target.dot(_velocity) < 0. else _velocity
		_direction = _direction.lerp(heading.normalized(), 1. - exp(-dt * 15.))
	_run = smoothstep(1.7, 4.2, speed)
	_sidestep = smoothstep(.48, .98, absf(_direction.x)) if not riding and not _swimmer else 0.
	_contact = lerpf(0.5, .27 - .065 * _sidestep, _run)
	# Slow, deliberate attack gestures mustn't stretch a running step
	# beyond the reach of a planted ankle on the inside of a bend.
	var travel := lerpf(.54, .71, _run) / maxf(.91, _style.cadence)
	_stride = lerpf(travel, .325, _sidestep) / _contact
	_walk_support = 0. if riding or _swimmer else 1. - smoothstep(1.95, 3.1, speed)
	var transfer := .06 + .18 * (1. - _walk_support)
	_contact += transfer * (1. - _sidestep) * _walk_support
	# A light stick deflection still needs a full transfer of weight.
	# Shorten the distance between plants instead of shrinking the swing
	# inside a full-length cycle, which carries both soles along the ground.
	if _flight and not _swimmer:
		var slow := 1. - smoothstep(.32, 1.15, maxf(target.length(), speed))
		_stride *= lerpf(1., .44, slow)
		# Transfer weight over a tenth of a second, regardless of frame rate.
		_walk_weight = move_toward(_walk_weight, smoothstep(0., .1, slow), dt * 9.)
	else:
		_walk_weight = 0.
	var step := minf(delta.length() / _stride, .23)
	if leap and _flight and not riding and not _swimmer:
		step = leap.stride_step(_phase, step, dt)
	_phase = fposmod(_phase + step, 1.)


# A stopped root no longer advances the gait clock. Let the high boot
# complete its step first, then pick up the supporting foot and place it
# under the hips. Simply fading stride amplitude dragged both soles sideways.
func _settle(velocity: Vector3, dt: float) -> void:
	var walking := velocity.length_squared() > MOTION_SPEED_SQUARED
	if walking and not _flight and _stopping > .32 and _move < .36 and fallen == 0. and _evade_time <= 0.:
		# Hold the leading foot at its last world-space mark. The other
		# heel lifts before the body has accelerated to a full walk.
		var span: Vector3 = _legs[1].pivot - _legs[0].pivot
		_launch = 1 if span.dot(_rig.global_basis * velocity) > 0. else 0
		# When the turn is unfinished, push from the lower sole.
		var gap: float = _legs[1].last_goal.y - _legs[0].last_goal.y
		if absf(gap) > .012:
			_launch = 1 if gap < 0. else 0
			_legs[1 - _launch].transfer = 0.
		var leg: Dictionary = _legs[_launch]
		leg.anchor = leg.pivot
		if leg.last_goal == Vector3.ZERO or _rig.to_local(leg.anchor).length_squared() > .64:
			leg.anchor = _rig.to_global(Vector3(leg.hip.x, .114, .018))
		leg.fixed = true
		leg.support = .5
		leg.heading = _old_facing
		_phase = .16 + .5 * _launch
	elif not walking:
		_launch = -1
	# A new direction can arrive before either half of the stop finishes.
	if walking and not _flight and _stopping <= .32 and fallen == 0.:
		for leg in _legs:
			leg.transfer = 0.
	if walking or fallen > .0:
		_stopping = 1.
		_pivot_landing = false
	elif _flight and maxf(_move, _walk_weight) > .36:
		_draw_landing = draw_turn != 0.
		_stopping = 0.
		_deceleration = clampf(_velocity.length() / 4., .25, 1.)
		_landing_leg = 0 if _legs[0].last_goal.y > _legs[1].last_goal.y else 1
		for leg in _legs:
			leg.landing = leg.last_goal
			leg.landing_roll = leg.rocker
			leg.fixed = false
			leg.release = Vector3.ZERO
	if _stopping < BRAKE_STEPS and _pivot_step < 1.:
		_pivot_landing = true
	elif _stopping >= SETTLE_TIME and _pivot_step == 1.:
		_pivot_landing = false
	_stopping += dt
	_flight = walking


func _foot_target(leg: Dictionary, index: int, dt: float) -> Vector3:
	var was_fixed: bool = leg.fixed
	var t := fposmod(_phase + index * 0.5, 1)
	# A slowing runner should not extend an already planted step just
	# because the next stride will spend more time in contact.
	leg.support = _contact if t < leg.touch else minf(_contact, leg.support)
	leg.touch = t
	if index == _launch and (t >= leg.support or not leg.fixed):
		_launch = -1
	var support: float = leg.support
	var swing := clampf((t - support) / (1. - support), 0., 1.)
	var rise := sin(swing * PI)
	var reach := (0.5 - minf(t / support, 1.0) + smoothstep(0.0, 1.0, swing)) * _contact * _stride
	# Push off from the toe. Lift the heel before the foot swings through.
	var lift := smoothstep(.0, .25, swing) * (1. - smoothstep(.33, 1., swing))
	# Lead the last centimetres of swing by the root travel remaining to
	# touchdown. The ankle then approaches the ground with less slip.
	reach += minf((1. - t) * _stride, .048) * smoothstep(.82, .97, t)
	var lateral := _direction.x * reach
	if lateral * leg.hip.x < 0.:
		reach *= 1. - .58 * absf(_direction.x) * (1. - _sidestep)
	var pace := 0. if _stopping < SETTLE_TIME else maxf(_move, _walk_weight)
	var p := Vector3(leg.hip.x, 0.114, 0.018) + _direction * reach * pace
	# Stagger the planted feet to support the torso turn; the IK still
	# anchors the stance foot at speed and places both soles on the ground.
	var side := -1.0 if index == 0 else 1.0
	p.z -= side * _style.stance.y * (1.0 - pace) * .42
	p.x += side * (1.0 - pace) * (.031 + _heft * .042)
	p.x += side * (.23 - absf(leg.hip.x)) * _sidestep * pace
	# A broad build travels lower through the knee. Lighter bodies
	# fold the heel farther behind the hip when accelerating.
	# The toe clears the ground promptly and stays up through the reach
	# rather than skimming it before the planting frame.
	var recovery := rise * (.068 + .08 * _run) + rise * rise * (.016 - .009 * _run)
	recovery += lift * (.061 + .071 * _run)
	p.y += recovery * pace * (1.08 - .18 * _heft) * (1. - .38 * _sidestep)
	if _launch >= 0 and index != _launch:
		p.y += .028 * sin(PI * clampf((t - .66) / .34, 0., 1.))

	if study and index == 0:
		p += study.foot()
	p.z += side * .076 * _work
	p.x += side * (.034 * _work + lift * .041 * pace)
	# The leading sole travels in an arc, contacts before peak effort, then
	# keeps its world-space mark while the upper body completes its follow-through.
	if side == _step_side and not strike_turn:
		p.y += sin(PI * _plant) * .054
		p.z += _step_length * _plant
		p.x += side * .034 * _plant
	# A pivot transfers weight to one leg and then brings the heel around.
	var opening := side == _pivot_side
	var step_start := 0. if opening else .50
	var pivot_phase := clampf((_pivot_step - step_start) * 2., .0, 1.)
	var shuffle := sin(PI * pivot_phase)
	if _stationary_steer:
		shuffle *= 1. + .72 * (1. - shuffle)
	shuffle *= (1. - _plant) * _pivot_weight * (1. - pace) * (1. - _work) * (1. - fallen)
	if leap and not riding and _flight and leap.flight > .65 and not leg.fixed:
		var lead := smoothstep(.68, .97, t) if t > .5 else 1. - smoothstep(.09, .29, t)
		var running := maxf(_run, smoothstep(1.6, 3.4, _landing_velocity.length()))
		var load := smoothstep(.65, .96, leap.flight) * running * lead
		var steer := smoothstep(.1, .9, _landing_velocity.normalized().x * side)
		var target := Vector2(leg.hip.x + side * (.15 + .11 * steer), .105 - .072 * steer)
		var prior := Vector2(leg.last_goal.x, leg.last_goal.z)
		var step := prior.move_toward(target, dt * 5.5)
		p.x = lerpf(p.x, step.x, load)
		p.z = lerpf(p.z, step.y, load)
	# A sideways landing must start inside the support limits below.
	# Leave a small margin for the round trip through world coordinates.
	p.x = side * clampf(p.x * side, .045, absf(leg.hip.x) + .315)
	if _pivot_landing and _pivot_step <= .5 and opening:
		p.y = lerpf(_pivot_height, p.y, smoothstep(0., 1., pivot_phase))
	elif _stopping < SETTLE_TIME and not _draw_landing and not _pivot_landing:
		var first := index == _landing_leg
		var u := clampf((_stopping - (.0 if first else .164)) / .16, 0., 1.)
		var span := minf(1., p.distance_to(leg.landing) / .15)
		p = leg.landing.lerp(p, smoothstep(.0, 1., u))
		# If the packet ends in flight, catch the lower foot before
		# picking it up for the trailing half-step.
		if not first:
			p.y = lerpf(p.y, .114, smoothstep(0., .066, _stopping))
		p.y += .066 * sin(PI * u) * span
	elif leap and not riding and leap.flight > 0. and leap.flight < 1.:
		leg.fixed = false
		leg.transfer = 1.
		leg.release = Vector3.ZERO
	elif t < support and _moved and (pace > .67 or _launch == index):
		if not leg.fixed:
			leg.fixed = true
			# A low, trailing heel may have touched on the previous tick.
			# Keep that mark when the gait clock wraps into stance.
			var planted: bool = (not leap or leap.flight <= 0.) and leg.last_goal.y > 0. and leg.last_goal.y <= .122 and t < .115
			if planted and leg.pivot.distance_squared_to(_rig.to_global(p)) < .018:
				leg.anchor = leg.pivot
			else:
				leg.anchor = _rig.to_global(p)
			leg.heading = _old_facing
			leg.release = Vector3.ZERO
		var mark := _rig.to_local(leg.anchor)
		# Reach is measured from the hip, never from the next swing
		# target. Turning or reversing must not yank the support foot.
		if mark.z < -.47 or mark.z > .49 or absf(mark.x - leg.hip.x) > .32 or mark.x * side < .043:
			# Pick the heel up early at full extension, instead of
			# sliding the planted foot along the edge of reach.
			leg.fixed = false
			leg.support = maxf(t, .001)
			mark.z = clampf(mark.z, -.47, .49)
			mark.x = side * clampf(mark.x * side, .043, absf(leg.hip.x) + .32)
			leg.transfer = 0.
			leg.release = Vector3.ZERO
		p = mark
		p.y = .114
	else:
		if leg.fixed:
			var latest := _rig.to_local(leg.anchor)
			leg.release = (latest - p).limit_length(.64)
			leg.release.y = 0.
		leg.fixed = false
		p += leg.release
		p.x = side * maxf(.043, p.x * side)
	# Keep the supporting heel on its old world mark while the leading
	# foot turns, then release into the second swing without crossing knees.
	if strike_turn:
		p = _strike_step(leg, side, p)
	elif draw_turn != 0. and 1. - swing_clock < 1.32 * release_phase():
		p = _draw_step(leg, side, p)
	elif _pivot_step < 1. and _work < .05 and _plant < .05:
		var old := _rig.to_local(leg.pivot)
		if old.length_squared() > .49:
			old = p
			leg.heading = _old_facing
		if (opening and _pivot_step > .5) or (not opening and pivot_phase <= .0):
			if opening and old.distance_squared_to(p) > .000016:
				_replant = true
			if _pivot_landing:
				p.y = .114
			elif side * old.x < .027:
				p.y = maxf(p.y, .114 + minf(.046, .027 - side * old.x))
			p.x = old.x if _pivot_landing else side * maxf(.027, side * old.x)
			p.z = old.z
		else:
			var swing_arc := smoothstep(.0, .89, pivot_phase)
			p.x = lerpf(old.x, p.x, swing_arc)
			if not _pivot_landing:
				p.x = side * maxf(.034, side * p.x)
			p.z = lerpf(old.z, p.z, swing_arc)
			p.y = maxf(p.y, .114 + .112 * shuffle)
			var remaining := angle_difference(leg.heading, _old_facing)
			leg.heading += remaining * smoothstep(.06, .78, pivot_phase)
	elif not leg.fixed:
		leg.heading = _old_facing
	if leg.transfer < 1. and fallen == 0.:
		p = _redirect(leg, side, p, dt)
	elif fallen > 0.:
		leg.transfer = 1.
	leg.pivot = _rig.to_global(Vector3(p.x, .114, p.z))
	leg.roll = 0. if _draw_landing else _toe_roll(leg, index)
	if _pivot_landing and opening:
		leg.roll *= 1. - smoothstep(.18, .5, _pivot_step)
	var rocker := 0.
	if not leap and not riding and _stopping >= SETTLE_TIME and fallen == 0.:
		var forward_speed := absf(_velocity.z) * _rig.global_basis.z.length()
		var weight := smoothstep(.55, 1.48, forward_speed) * _move * smoothstep(.55, .92, absf(_direction.z))
		var heel := (1. - smoothstep(.0, .24, t / support)) + smoothstep(.77, 1., swing)
		var toe := smoothstep(.73, 1., t / support) * (1. - smoothstep(.0, .24, swing))
		rocker = (toe * (.145 + .035 * _run) - heel * (.09 - .056 * _run)) * weight * _direction.z
	elif _draw_landing and draw_turn != 0. and side != signf(draw_turn):
		var transfer := .29 if absf(draw_turn) > 1.6 else .50
		var phase := (1. - swing_clock) / release_phase()
		rocker = leg.landing_roll * (1. - smoothstep(transfer, transfer + .16, phase))
	leg.rocker = rocker
	if leap and _flight and not riding:
		var reach_ground := leap.reach_ground(t)
		p.y = lerpf(p.y, .114, reach_ground)
		leg.roll *= 1. - reach_ground
	elif leap and not riding and _stopping < SETTLE_TIME and index != _landing_leg:
		var settle := smoothstep(.85, 1., leap.flight) * (1. - smoothstep(.16, .26, _stopping))
		p.y = lerpf(p.y, .114, settle)
		leg.roll *= 1. - settle
	# Roll about the toe on push-off, or heel when backing downhill.
	# Pivoting in place at the ankle can drive the opposite end underground.
	var length_z: float = (.209 if leg.roll > 0. else .087) * leg.size
	var radius := .112 * cos(leg.roll) + length_z * absf(sin(leg.roll))
	p.y = maxf(p.y, radius + .002)
	leg.last_goal = p
	if footing.is_valid():
		leg.floor = _surface(leg, _rig.to_global(p), index)
		p.y += leg.floor
	else:
		leg.grade = Vector2.ZERO
		leg.floor = 0.
	rocker *= 1. - smoothstep(.025, .135, leg.grade.length())
	if footing.is_valid():
		rocker *= 1. - smoothstep(.0005, .0025, leg.uneven)
	if absf(rocker) > .0001 and not leg.sole_profile.is_empty():
		var level := Basis.from_euler(Vector3(leg.grade.x, _yaw(leg, index), leg.grade.y))
		var roll_axis := Vector2(sin(rocker), -cos(rocker))
		var depth := -INF
		for point: Vector2 in leg.sole_profile:
			depth = maxf(depth, point.dot(roll_axis))
		var advance := (.108 + depth) * tan(.5 * rocker)
		p += level * Vector3(0., depth - .108, advance)
		leg.roll += rocker
	if leg.fixed and not was_fixed and _flight and fallen == 0. and not leap and not riding:
		var axis := _rig.global_basis * Basis(Vector3.UP, _yaw(leg, index))
		planted_side = index
		planted_foot = Transform3D(axis.scaled_local(Vector3(leg.size, 1., leg.size)), _rig.to_global(p))
		footfall.emit(planted_foot.origin, false)
	return p


func _strike_step(leg: Dictionary, side: float, rest: Vector3) -> Vector3:
	var first := side == signf(strike_turn)
	var index := 0 if first else 1
	if first and _strike_step_phase > 1.5:
		index = 2
	var swing := clampf(_strike_step_phase - index, 0., 1.)
	var weight := lerpf(swing, smoothstep(0., 1., swing), .20 if first else .28)
	var midpoint := .55 if side == _step_side else .53
	var from := midpoint if index == 2 else 0.
	var to := midpoint if index == 0 else 1.
	var start := _strike_start + strike_turn * from
	var end := _strike_start + strike_turn * to
	if to == 1.:
		end += angle_difference(end, _strike_facing)
		if index == 1:
			end += _strike_prediction * (1. - smoothstep(2., 2.7, _strike_step_phase))
	var goal := rest
	if side == _step_side and to == 1.:
		goal += Vector3(side * .034, 0., _step_length)
	leg.heading = lerpf(start, end, weight)
	var origin := rest.rotated(Vector3.UP, start - _old_facing)
	var destination := goal.rotated(Vector3.UP, end - _old_facing)
	var point := origin.lerp(destination, weight)
	var lift := sin(PI * swing)
	if index == 1:
		point += (destination - origin).cross(Vector3.UP).normalized() * signf(strike_turn) * .064 * lift
	point.y += (.058 if first else .082) * lift
	return point


func _draw_step(leg: Dictionary, side: float, p: Vector3) -> Vector3:
	var phase := (1. - swing_clock) / release_phase()
	var first := signf(draw_turn) == side
	var start := 0. if first else .50
	var end := .50 if first else 1.
	var from := 0.
	var to := 1.
	var trailing: bool = _draw_landing and absf(draw_turn) > 1.6 and _legs[int(draw_turn < 0.)].landing.z < -.08
	if absf(draw_turn) > 1.6:
		start = 0. if first else .29
		end = .29 if first else .66
		to = (.18 if trailing else .46) if first else .72
		if phase >= end:
			start = .66 if first else 1.
			end = 1. if first else 1.32
			from = to
			to = 1.
	var step := clampf((phase - start) / (end - start), 0., 1.)
	var progress := smoothstep(0., 1., step)
	if trailing:
		const RAMP := .16
		var elapsed := minf(step, 1. - step)
		var travel := elapsed * elapsed / (2. * RAMP) if elapsed < RAMP else elapsed - .5 * RAMP
		progress = travel / (1. - RAMP)
		if step > .5:
			progress = 1. - progress
	var bearing := draw_start + draw_turn * lerpf(from, to, progress)
	var correction := angle_difference(draw_start + draw_turn * smoothstep(0., 1., phase), _old_facing)
	leg.heading = bearing + correction * smoothstep(.58, 1., phase)
	p = p.rotated(Vector3.UP, leg.heading - _old_facing)
	if _draw_landing and from == 0.:
		var size := _rig.global_basis.get_scale()
		var plant: Vector3 = (leg.landing * size).rotated(Vector3.UP, draw_start - _old_facing) / size
		var destination := p.rotated(Vector3.UP, draw_start + draw_turn * to - leg.heading)
		p = plant.lerp(destination, progress)
		p.y = lerpf(leg.landing.y, .114, smoothstep(0., .065, _stopping))
	var lift := sin(PI * step) * smoothstep(.0, 1.5, absf(draw_turn))
	if trailing and first:
		var stride := smoothstep(0., .29, phase) * (1. - smoothstep(.66, 1., phase))
		leg.heading += draw_turn * (.46 - .18) * stride
		p += Vector3.RIGHT.rotated(Vector3.UP, draw_start + .25 * draw_turn - _old_facing) * side * .05 * stride
	p.x += side * (.071 if trailing and not first else .032) * lift
	p.y += (.045 if _draw_landing and from == 0. and first else .084) * lift
	return p


# Cutting stance short moves the next target from the front of the
# stride to the back. Start at the previous world contact and accelerate
# through the swing. Keep the speed cap until we catch the moving target.
func _redirect(leg: Dictionary, side: float, p: Vector3, dt: float) -> Vector3:
	var from := _rig.to_local(leg.pivot)
	from.y = leg.last_goal.y
	if leg.fixed and leg.last_goal.y <= .121:
		p = from
	var weight := smoothstep(.0, .62, leg.transfer)
	var speed := lerpf(2.2, 9.3, weight)
	var offset := (p - from).limit_length(speed * dt)
	if offset.length_squared() < (p - from).length_squared() - .00001:
		leg.transfer = minf(.62, leg.transfer)
	p = from + offset
	p.x = side * maxf(.034, side * p.x)
	if leg.fixed:
		leg.anchor = _rig.to_global(p)
	else:
		p.y = maxf(p.y, .114 + .04 * sin(PI * (.08 + .92 * leg.transfer)))
	return p


func _toe_roll(leg: Dictionary, index: int) -> float:
	var swing := clampf((leg.touch - leg.support) / (1. - leg.support), 0., 1.)
	var roll := sin(swing * TAU) * sin(swing * PI) * (.41 + .34 * _run) * _move * _direction.z
	if _stopping < SETTLE_TIME:
		roll *= 1. - smoothstep(0., .17, _stopping)
	if (index == 1) == (_step_side > 0.):
		roll += sin(TAU * _plant) * .105
	return roll


func _yaw(leg: Dictionary, index: int) -> float:
	var outward := (-1. if index == 0 else 1.) * (.11 - .063 * _move)
	if draw_turn != 0. or strike_turn:
		outward += angle_difference(_old_facing, leg.heading)
	elif _pivot_step < 1. and _work < .05 and _plant < .05:
		outward += clampf(angle_difference(_old_facing, leg.heading), -.91, .91)
	if leg.fixed:
		outward += clampf(angle_difference(_old_facing, leg.heading), -.36, .36)
	return outward


func _surface(leg: Dictionary, at: Vector3, index: int) -> float:
	# Sample the actual asymmetrical sole, including its heading. Convert
	# to skeleton units before estimating slopes: some rigs are wider and
	# shorter than others, so a world-space angle cannot be applied directly.
	var axis := _rig.global_basis
	var factor := 1. / axis.y.length()
	var frame := axis * Basis(Vector3.UP, _yaw(leg, index))
	var toe: float = .198 * leg.size
	var heel: float = .089 * leg.size
	var edge: float = .074 * leg.size
	var center: float = footing.call(at) * factor
	var front: float = footing.call(at + frame.z * toe) * factor
	var rear: float = footing.call(at - frame.z * heel) * factor
	var outer: float = footing.call(at + frame.x * edge) * factor
	var inner: float = footing.call(at - frame.x * edge) * factor
	# A step is not an infinitely steep ramp. Bound ankle deflection,
	# then raise the shoe until no support point penetrates the deck.
	var slope := Vector2((rear - front) / (heel + toe), (outer - inner) / (2. * edge)).limit_length(
		.33
	)
	leg.grade = Vector2(atan(slope.x), atan(slope.y))
	leg.uneven = maxf(absf(front + toe * slope.x - center), absf((outer + inner) * .5 - center))
	var along := maxf(front + toe * slope.x, rear - heel * slope.x)
	var across := maxf(outer - edge * slope.y, inner + edge * slope.y)
	# Rotating the boot about its ankle shortens its vertical offset
	# from the plane. Preserve the perpendicular clearance of its sole.
	var clearance := .112 * (sqrt(1. + slope.length_squared()) - 1.)
	var support := maxf(center, maxf(along, across)) + clearance
	if slope.is_zero_approx() and leg.uneven < .001:
		var span: Vector3 = frame.x * (.10 * leg.size)
		var tip: Vector3 = at + frame.z * (.22 * leg.size)
		var back: Vector3 = at - frame.z * (.13 * leg.size)
		if (
			footing.call(tip + span) * factor <= center and footing.call(tip - span) * factor <= center
			and footing.call(back + span) * factor <= center and footing.call(back - span) * factor <= center
		):
			return support
	var sole := axis * Basis.from_euler(Vector3(leg.roll + leg.grade.x, _yaw(leg, index), leg.grade.y))
	for point: Vector3 in leg.tread:
		var offset := sole * point
		var floor_y: float = footing.call(at + offset) * factor
		support = maxf(support, floor_y - offset.y * factor - leg.last_goal.y + .002)
	return support


func fit_stirrup(tread: Vector3, scale_factor: Vector3, seat_height: float, sole_depth: float) -> void:
	_rider_aspect = scale_factor.y / scale_factor.z
	stirrup_ankle = Vector3.ZERO
	stirrup_rise = Vector3.ZERO
	if _swimmer or tread == Vector3.ZERO:
		return
	var ball := Vector3(0., -sole_depth, .10 * _legs[1].size)
	stirrup_ankle = (tread - Vector3.UP * seat_height) / scale_factor - _riding_foot(1) * ball
	var leg := _legs[1]
	var forward := .045 * _hip
	var span: Vector3 = leg.hip + Vector3.BACK * forward - stirrup_ankle
	var reach: float = leg.upper.length() + leg.lower.length() - .006
	var rise := sqrt(maxf(0., reach * reach - span.x * span.x - span.z * span.z)) - span.y
	stirrup_rise = Vector3(0., clampf(rise, 0., .08 * _hip), forward)


func _rider_nod(lean: float) -> float:
	var gaze := .06 + .11 * (lean - .14) - .76 * saddle_pitch
	return atan2(sin(gaze) * _rider_aspect, cos(gaze)) - lean


func step_down(t: float, across: float, recover: float, distance: float, dt: float) -> void:
	var root: int = _ids.Traveler
	var base: Transform3D = get_bone_pose(root)
	base.origin.y -= .075 * smoothstep(.49, .59, t) * (1. - smoothstep(.59, .73, t))
	set_bone_pose(root, base)
	if _legs.size() == 2:
		var thigh: int = _legs[1].thigh
		var swing := smoothstep(.025, .22, t) * (1. - smoothstep(.27, .51, t))
		var sweep := Quaternion(Vector3.RIGHT, 1.74 * swing)
		sweep = Quaternion(Vector3.UP, .65 * across * swing) * sweep
		set_bone_pose_rotation(thigh, sweep * get_bone_pose_rotation(thigh))
		if t >= .55:
			for i in 2:
				var leg: Dictionary = _legs[i]
				var stride := smoothstep(.55, .79, t) if i else smoothstep(.73, .94, t)
				var goal: Vector3 = get_bone_global_pose(leg.foot).origin
				goal.x += distance * (stride - recover)
				goal.y += .11 * sin(PI * stride)
				_anchor(leg, goal, base, i, dt)


func _riding_foot(index: int) -> Quaternion:
	return Quaternion.from_euler(Vector3(-.1, -.11 if index == 0 else .11, 0.))


func _anchor(leg: Dictionary, goal: Vector3, base: Transform3D, index: int, dt: float) -> void:
	var hip := base * get_bone_pose_position(leg.thigh)
	var chain := goal - hip
	var a: float = leg.upper.length()
	var b: float = leg.lower.length()
	var length := clampf(chain.length(), absf(a - b) + 0.001, a + b - 0.0001)
	var axis := chain.normalized()
	var spread := .79 if wide_saddle else .55
	var side := -1. if index == 0 else 1.
	var pole := Vector3(side * (spread if riding else .092 + _work * .33), 0., 1.)
	var outward := _yaw(leg, index)
	if riding or leap or _pivot_landing:
		leg.knee_turn = 0.
	elif (_pivot_step < 1. or draw_turn != 0.) and _work < .05 and _plant < .05 and not strike_turn:
		var steering := outward - side * (.11 - .063 * _move)
		var inward := .68 - .24 * smoothstep(.12, .20, goal.y)
		leg.knee_turn = side * clampf(side * steering * .78, -inward, .68)
	else:
		leg.knee_turn = move_toward(leg.knee_turn, 0., dt * 8.)
	if leg.knee_turn != 0.:
		pole = pole.rotated(Vector3.UP, leg.knee_turn)
	var bend := (pole - axis * axis.dot(pole)).normalized()
	var offset := (a * a - b * b + length * length) / (2 * length)
	var upper := axis * offset + bend * sqrt(maxf(0.0, a * a - offset * offset))
	var lower := axis * length - upper
	var thigh := Quaternion(leg.upper.normalized(), upper.normalized())
	var calf := Quaternion(leg.lower.normalized(), lower.normalized())
	if leg.knee_turn != 0.:
		thigh *= Quaternion(-leg.upper.normalized(), leg.knee_turn * .6)
		calf *= Quaternion(-leg.lower.normalized(), leg.knee_turn)
	# Toe-off precedes the swing, then the heel leads the landing. A small
	# outward turn comes from the ankle while the planted heel stays fixed.
	var pitch: float = leg.roll + leg.grade.x
	if leap and not riding:
		pitch = lerpf(pitch, .46, leap.tuck)
	var foot := _riding_foot(index) if riding else Quaternion.from_euler(Vector3(pitch, outward, leg.grade.y))
	set_bone_pose_rotation(leg.thigh, base.basis.get_rotation_quaternion().inverse() * thigh)
	set_bone_pose_rotation(leg.shin, thigh.inverse() * calf)
	set_bone_pose_rotation(leg.foot, calf.inverse() * foot)


# Evaluate from the actor's presentation clock. This never moves a character
# or delays a server hit. The front foot and torso have different recovery times.
func _step_action(magic: bool) -> void:
	var t := 1. - clampf(swing_clock, 0., 1.)
	var rhythm := _style.timing
	var contact := (
		smoothstep(.01, rhythm.x * .84, t)
		* (1. - smoothstep(maxf(.55, rhythm.x + rhythm.y + .1), .99, t))
	)
	var hold := (1. - _work) * (1. - fallen)
	_plant = contact * hold * (1. - smoothstep(.035, .50, _move))
	if draw_turn != 0.:
		_plant = 0.
	_step_side = -1. if magic or career in ["Pine Hunter", "Skald"] else 1.
	_step_length = .115 if magic else .159
	match career:
		"Stonebreaker", "Ironbound":
			_step_length = .203
		"Frostblade":
			_step_length = .231
		"Pine Hunter", "Skald":
			_step_length = .055
		"Dusk Knight":
			_step_length = .182
	var prep := rhythm.x * (.45 + .12 * _style.drive)
	var release := rhythm.x + rhythm.y
	var arc := lerpf(release, rhythm.z, .37 - .09 * _style.drive)
	_lift = smoothstep(0., prep, t) * (1. - smoothstep(prep, rhythm.x, t)) * hold
	_settle_arm = smoothstep(release, arc, t) * (1. - smoothstep(arc, rhythm.z, t)) * hold
	flourish = _settle_arm - _lift
	# Draw back the elbow before turning the wrist home. The returning arc
	# should clear the target instead of repeating the contact in reverse.
	_withdraw = 0.
	if _style.drive > 0. and t > release and t < 1.:
		var pull := lerpf(release, 1., .43)
		_withdraw = (
			smoothstep(release, pull, t)
			* (1. - smoothstep(pull, 1., t))
			* _style.drive
			* hold
		)


func greet(celebrate: bool, delay: float) -> void:
	_cheer = celebrate
	_greeting = 1.85 + delay


# One directional shift of weight per escape. Travel and foot placement
# stay on the normal movement track, including the tail's clearance solve.
func evade(travel: Vector3) -> void:
	if travel.is_zero_approx():
		_evade_time = 0.
	elif _evade_time <= 0. and fallen <= 0.:
		_escape_line = travel.normalized()
		_evade_time = .52


func animate(
	dt: float, motion: float, hit: float, gathering: bool, magic: bool, carrying: bool
) -> void:
	if not _rig or _parts.is_empty():
		return
	_time += dt
	if study:
		study.advance(dt)
	if (
		leap or engaged or gathering or fallen > 0. or swing_clock > 0. or charge > .01
		or support.weight > 0. or job.weight > 0. or motion > .18
	):
		_attention = 0.
		speaker = Vector3.INF
	_pace(dt, motion)
	_work = smoothstep(0., 1., job.weight)
	_board_load = move_toward(_board_load, float(tank_shield and not riding), dt * 6.)
	_cargo_blend = move_toward(_cargo_blend, float(delivering), dt * 6.)
	_step_action(magic)
	support.advance(dt, (1. - hit) * (1. - _work) * (1. - fallen), career)
	_hurt = move_toward(_hurt, 0.0, dt * 3.35)
	var pulse := _time * 2.47 * _style.cadence
	var breath := sin(pulse) + 0.12 * sin(2.0 * pulse)
	var rest := (1.0 - _move) * (1.0 - _work) * (1.0 - hit)
	_guard = lerpf(_guard, float(engaged), 1. - exp(-dt * (9. if engaged else 3.6)))
	var alert := _guard * rest * (1. - fallen) * (1. - charge)
	var relaxed := (1. - _guard) * rest * (1. - fallen) * (1. - charge)
	# Idle gestures yield to movement, work, combat and injury.
	if riding or leap or engaged or gathering or fallen > 0. or motion > .18 or hit > 0. or _hurt > 0.:
		_greeting = minf(_greeting, .22)
	_greeting = maxf(0., _greeting - dt)
	var elapsed := 1.85 - _greeting
	var greet_weight := (
		smoothstep(.0, .5, elapsed) * smoothstep(.0, .57, _greeting) * relaxed
	)
	var lift := greet_weight if _cheer else 0.
	var bow := 0. if _cheer else greet_weight
	salute_pitch = lift * 1.9
	var mass: float = _style.mass
	# Transfer weight onto one leg for several breaths. The pelvis leads
	# the shoulders, with a shorter trip under a heavy load.
	var pulse_side := sin(_time * .93 + .38 * sin(_time * .51))
	_transfer = lerpf(_transfer, clampf(pulse_side * 1.86, -1., 1.), 1. - exp(-dt * 3.4))
	var shift := _transfer * relaxed
	_look_due -= dt
	if _look_due <= 0.:
		# Irregular fixations with a short lead for the eyes on both
		# acquisition and release. The rig clock has a per-actor offset.
		if is_zero_approx(_look):
			_look = (-1. if sin(_time * 1.83) < 0. else 1.) * (.83 + .17 * cos(_time))
			_look_due = .68 + .24 * sin(_time * 3.11)
		else:
			_look = 0.
			_look_due = 3.18 + 1.28 * cos(_time * 1.36)
		_look_delay = .096
	_look_delay = maxf(0., _look_delay - dt)
	var glance := lerpf(_look, portrait_yaw, portrait_weight)
	if _look_delay <= 0. or portrait_weight > 0.:
		_scan = lerpf(_scan, glance, 1. - exp(-dt * 6.8))
	_counter = lerpf(_counter, _bank, 1. - exp(-dt * (10. - 4. * mass)))
	var beat := TAU * (_phase - _contact * 0.5)
	var wave := 0.
	if _swimmer:
		var previous_half := floori(_swimmer.cycle / PI)
		wave = _swimmer.beat(dt, _move, _run, _bank, fallen)
		if not riding and _swimming_forward and fallen == 0. and not leap and previous_half != floori(_swimmer.cycle / PI):
			footfall.emit(_rig.global_position, true)
		if not riding:
			beat = _swimmer.cycle
	# Keep the gait on the legs. Approaching an enemy at a run must
	# not steer the contact point with the current arm swing.
	var lock := hit if not gathering else 0.
	var longitudinal := 1. if riding else (0. if _swimmer else _direction.z)
	var stride := sin(beat) * _move * longitudinal * (1. - lock)
	var sway := cos(beat) * _move
	var attack := 0.0 if gathering else hit
	# Different arcs on extension and recovery. Both meet at peak effort.
	var sweep := (_lift - .55 * _settle_arm) * (0. if gathering else 1.)
	var poise := (1.0 - _work) * (1.0 - attack) * (1.0 - _move * .52)
	# Counter-rotate over the back foot as the front leg lifts. The
	# shoulders cross the centerline on the way out while the grip settles.
	var coil := _style.drive * _lift * (1. - charge)
	var through := _style.drive * _settle_arm
	var busy := (
		riding or leap != null or engaged or gathering or steering or speaker.is_finite()
		or _hurt > 0. or _evade_time > 0. or _greeting > 0. or delivering
		or swing_clock > 0. or support.weight > 0. or motion > .05 or _pivot_step < 1.
	)
	_at_ease = move_toward(_at_ease, 0. if busy else 1., dt * (6. if busy else 2.))
	var rest_weight := smoothstep(0., 1., _at_ease) * relaxed * (1. - portrait_weight)
	var bearing := _rest_pose * rest_weight
	if _swimmer:
		bearing.z -= wave * .65 * rest_weight
	var posture := _style.stance * poise + _style.effort * attack
	posture += bearing
	posture.y += (sweep * .36 - flourish * .21) * _style.arc
	posture.x += flourish * (.037 if magic else .084)
	posture.z -= _plant * _step_side * .039
	posture.x += alert * (.064 - .031 * mass) + _move * (mass - .5) * .051
	posture.y += shift * .043 - _counter * (.63 + mass * .37)
	posture.z += alert * sin(pulse * 1.32) * .009
	var wind := charge * (1. - attack) * (1. - _work)
	posture += Vector3(-.11, .28, .1) * coil + Vector3(.063, -.24, -.06) * through
	posture += support.spine
	posture.x += .41 * bow - .092 * lift
	posture.y += .14 * lift
	posture += Vector3(-.094, -.16 * _style.arc, -.031) * wind
	var flinch := sin(_hurt * PI * 0.77)
	_express(dt, attack, flinch, magic, breath)
	# Shift the pelvis toward the supporting leg before unloading the other.
	var weight_shift := sin(beat + .34) * (.019 - .009 * _run) * _move
	posture.z += weight_shift * .57 + sweep * (.064 if magic else .029)
	var travel_pitch := .069 + _run * .115
	if armored and not riding:
		travel_pitch *= .68
	var lean := (
		_move * travel_pitch * _direction.z * (1. - lock)
		+ posture.x
		+ job.spine.x * _work
		- _brake * .054
		- flinch * 0.31
		+ breath * 0.018
	)
	var gait := Vector3.ZERO
	if not riding and not _swimmer:
		var freedom := (1. - _work) * (1. - fallen) * (1. - charge) * (1. - attack) * (1. - support.weight)
		if leap:
			freedom *= 1. - leap.clearance_weight()
		gait = _travel_pose * freedom
	lean += gait.x * longitudinal * _move
	var shoulder_swing := stride * (.163 - mass * .068 + gait.y)
	var twist := shoulder_swing + posture.y + job.spine.y * _work + flinch * 0.17
	var roll := (
		posture.z
		- (.048 + gait.z) * sway
		+ flinch * 0.14
		+ shift * (.019 + .015 * mass)
		+ job.spine.z * _work
		- _bank * _move
		- _direction.x * _move * .091
	)
	var stride_lift := lerpf(.024, .045, _run)
	var transition := _walk_support * (1. - _walk_support)
	var stride_drop := lerpf(stride_lift, -.032, _walk_support) * cos(beat * 2.)
	stride_drop += .072 * transition * sin(beat * 2.)
	var drop := (
		0.012
		+ _move * (0.051 + stride_drop)
		+ absf(_brake) * (.013 + .018 * mass)
		+ alert * (.052 - .033 * mass)
		+ absf(shift) * .011
		+ .047 * wind
		+ attack * clampf(.036 + posture.x * .15, .01, .10)
		+ poise * maxf(0.0, _style.stance.x) * .38
		+ flinch * 0.096
	)
	var offset := Vector3(
		-(.046 + .009 * mass + gait.z) * sway + (.047 - .011 * mass) * shift,
		-drop,
		attack * clampf(posture.x * .72, -.04, .19) - flinch * 0.122
	)
	offset.x += weight_shift - _bank * _move * .21
	if not _swimmer:
		# A planted half-step briefly carries the whole upper body.
		var balance := (1. - _work) * (1. - attack) * (1. - fallen)
		# The landing knee takes the load before the torso rises again.
		var compression := .5 + .5 * cos(beat * 2. + .54)
		offset.y -= .016 * _heft * compression * _move * balance
		var swivel := sin(TAU * _pivot_step) * _pivot_side * _pivot_weight * balance * (1. - _move)
		if strike_turn:
			swivel = sin(PI * _strike_step_phase) * signf(strike_turn) * balance
		var dip := absf(swivel)
		if _stationary_steer and not strike_turn:
			dip = swivel * swivel
			swivel *= .32
		var catch := sin(PI * minf(1., _stopping / .32)) * _deceleration * balance
		var support_side := 1. if _landing_leg == 0 else -1.
		var transfer := support_side * sin(TAU * minf(1., _stopping / .334)) * catch
		offset.x += (.052 + .013 * _heft) * (transfer - swivel)
		offset.y -= (.059 + .046 * _heft) * catch + .033 * dip
		offset.z -= (.04 + .035 * _heft) * catch
		lean += .145 * catch + .068 * dip
		twist -= .204 * swivel
		roll += .078 * (swivel - transfer)
	offset += Vector3(-.054, -.078, -.129) * coil
	offset += Vector3(.023, -.026, .041) * through
	offset.z -= .091 * _withdraw
	offset += job.hips * _work + support.hips
	offset += _plant * Vector3(.036 * _step_side, -.038, _step_length * .33)
	# The knees yield before the body tips. Curl the upper body, then settle.
	lean += .51 * fallen
	twist -= .27 * fallen
	offset += Vector3(.023, -.29, -.12) * fallen
	var goal_l := Vector3.ZERO
	var goal_r := Vector3.ZERO
	if _swimmer:
		offset.y = job.hips.y * _work
		offset.x += wave * .33
		var forward := 1. if riding else maxf(0., _direction.z)
		lean += (.212 + .089 * _run) * _move * (1. - _work) * forward
		twist += wave - stride * (.163 - mass * .068)
		roll -= wave * .53
	else:
		goal_l = _foot_target(_legs[0], 0, dt)
		goal_r = _foot_target(_legs[1], 1, dt)
		# Rise onto the supporting deck with a delay through the hips.
		# When only the leading toe has reached a step, keep the weight low.
		var low := minf(_legs[0].floor, _legs[1].floor)
		var high := maxf(_legs[0].floor, _legs[1].floor)
		var floor_target := lerpf(low, high, .23)
		_ground = lerpf(_ground, floor_target, 1. - exp(-dt * 18.))
		offset.y += _ground
		if leap and not riding:
			var air := leap.clearance_weight()
			goal_l.y -= air * _legs[0].floor
			goal_r.y -= air * _legs[1].floor
			_legs[0].grade *= 1. - air
			_legs[1].grade *= 1. - air
			offset.y -= air * _ground
	# Compress the knees, slip a shoulder toward the exit, catch the weight
	# and recover. Re-project each tick if the hero turns toward the attacker.
	_evade_time = maxf(0., _evade_time - dt)
	var slip := 0.
	var exit_side := 0.
	if _evade_time > 0.:
		var local := _escape_line.rotated(Vector3.UP, -_rig.global_rotation.y)
		exit_side = local.x
		var t := .52 - _evade_time
		var free := (1. - _work) * (1. - fallen) * (1. - charge) * (1. - support.weight)
		free *= (1. - smoothstep(0., .6, hit)) * (1. - flinch)
		var crouch := smoothstep(0., .095, t) * smoothstep(0., .34, _evade_time) * free
		slip = smoothstep(.038, .17, t) * smoothstep(0., .275, _evade_time) * free
		var drive := slip * (1. - .19 * mass) * (.78 if robed else 1.)
		offset += local * (.119 * drive - .05 * crouch)
		offset.y -= (.086 if robed or _swimmer else .183) * crouch
		lean += .17 * crouch + local.z * drive * .23
		roll -= local.x * drive * (.56 if _swimmer else .38)
		twist += local.x * drive * .26
	# Roll forward over one shoulder on the way up. Keep both planted
	# soles in the normal contact solve while the hips come back under us.
	if not _swimmer:
		lean += .21 * push_up
		twist += .34 * push_up
		roll += .044 * push_up
		offset += Vector3(-.015, .043, .072) * push_up
	# Release the swimming combat stance as the body rolls onto its side.
	# A twisted spine can otherwise balance the entire torso on one fin.
	var angles := Vector3(lean, twist, roll)
	var balance := 0.
	if riding:
		angles = rider_balance
		angles.x += .14 + (.43 * leap.tuck + .85 * leap.compression if leap else 0.)
		offset = Vector3.ZERO
		if not _swimmer:
			var push := leap.rider_rise if leap else 0.
			offset = stirrup_rise * lerpf(saddle_lift, 1., push)
		goal_r = stirrup_ankle
		goal_l = Vector3(-goal_r.x, goal_r.y, goal_r.z)
	elif leap:
		balance = (1. - maxf(attack, charge)) * (1. - support.weight)
		angles += leap.torso * balance
		if armored:
			angles.x -= .98 * leap.compression * balance
		if not _swimmer:
			offset.y -= leap.compression * (.65 if robed or armored else 1.)
			goal_l = leap.ankle(_legs[0], -1., goal_l, robed, armored)
			goal_r = leap.ankle(_legs[1], 1., goal_r, robed, armored)
	if _swimmer and fallen > 0.:
		angles = angles.lerp(Vector3(.57, -.15, .062), smoothstep(.18, .98, fallen))
	var basis_pose := Basis.from_euler(angles)
	if riding:
		basis_pose = Basis(Quaternion.IDENTITY.slerp(rider_level, .65)) * basis_pose
	var pivot: Vector3 = _swimmer._tail if riding and _swimmer else Vector3.UP * _hip
	var base := Transform3D(basis_pose, offset + pivot - basis_pose * pivot)
	if _swimmer:
		base = _swimmer.settle(self, base, dt, _work, attack, flinch)
	else:
		var travel := 0. if riding else (1. - fallen) * (1. - _work)
		if leap:
			travel *= 1. - smoothstep(.0, .5, leap.tuck + leap.compression * 4.)
		var counter_yaw := -shoulder_swing * (1.56 + .17 * _run) * travel
		var pelvis := Basis(Vector3.UP, counter_yaw)
		# Lower the hips only as much as the planted side needs. This avoids
		# stretching the knee or skating when the stride reaches its limit.
		for i in 2:
			var leg := _legs[i]
			var goal := goal_l if i == 0 else goal_r
			var hip: Vector3 = pivot + pelvis * (leg.hip - pivot)
			set_bone_pose_position(leg.thigh, hip)
			var diff: Vector3 = base * hip - goal
			var reach_max: float = leg.upper.length() + leg.lower.length() - 0.002
			var excess := (
				diff.y - sqrt(maxf(0.0, reach_max * reach_max - diff.x * diff.x - diff.z * diff.z))
			)
			if excess > 0:
				base.origin.y -= minf(excess, 0.16)
		_anchor(_legs[0], goal_l, base, 0, dt)
		_anchor(_legs[1], goal_r, base, 1, dt)
	set_bone_pose_position(_ids.Traveler, base.origin)
	set_bone_pose_rotation(_ids.Traveler, basis_pose.get_rotation_quaternion())
	_rotation(
		"Cowl",
		Vector3(_rider_nod(angles.x), angles.y, -.68 * angles.z) if riding else Vector3(
			(
				-lean * 0.53
				+ support.nod
				+ bow * .36 - lift * .17
				+ job.look * _work
				+ breath * 0.019
				+ .13 * flinch
				- .074 * sweep
			),
			(
				-twist * 0.68
				+ sin(_time * 0.83) * relaxed * .047
				+ _scan * relaxed * (.27 - .13 * mass)
				+ _counter * .38
				- sweep * .052
				+ _bank * (1.28 - .63 * _move)
			),
			-roll * 0.5 + bearing.z * .6
		)
	)
	if riding:
		var torso := basis_pose.get_rotation_quaternion()
		var steady := torso.inverse() * Quaternion.IDENTITY.slerp(rider_level, .23) * torso
		set_bone_pose_rotation(_ids.Cowl, steady * get_bone_pose_rotation(_ids.Cowl))
	if speaker.is_finite() or _attention > 0.:
		_listen(dt, basis_pose)
	# Mantle drag trails acceleration, bank and the shoulders' recoil.
	var fabric := Vector3(
		(
			.052
			+ _move * (.109 + .116 * _run + .063 * sin(beat * 2. - .57))
			+ .024 * breath
			- lean * .47
			+ absf(_brake) * .07
			+ absf(_bank) * .25
		),
		stride * .093 - _bank * .89 - twist * .16,
		sway * .104 + shift * .044 - roll * .43
	)
	if riding:
		fabric.x = .19
	_trail = _trail.lerp(fabric, 1. - exp(-dt * 9.))
	_rotation("Mantle", _trail)
	for side in SIDES:
		var sign_side := 1.0 if side == "R" else -1.0
		var lead: bool = side == "R"
		var ready := _style.lead if lead else _style.free
		var action := _style.strike if lead else _style.gesture
		var pose := ready * poise + action * attack
		var approach := _lift * (1. - charge)
		if lead:
			pose += _style.gather * approach + _style.extend * _settle_arm
			pose += Vector3(1.09, -.85, .11) * _withdraw
		else:
			pose += _style.counter * approach
			# The support hand opens after the main gesture, rather than
			# lowering in lockstep with the carrying wrist.
			if career in ["Pine Hunter", "Skald"]:
				pose += Vector3(.29, .59, .18) * _settle_arm
			elif magic:
				pose += Vector3(-.16, .08, .22) * _settle_arm
			else:
				pose += Vector3(-.28, -.09, .1) * _settle_arm
		pose.x += (_style.brace.x if lead else _style.brace.y) * alert
		pose.z += _style.brace.z * alert
		pose.y -= .11 * alert
		# Rebalance the grip toward the loaded side and relax the other arm.
		pose.x += shift * sign_side * .039
		pose.y -= (.033 + .046 * mass) * shift * sign_side
		pose.x += _counter * sign_side * .52 * (1. - attack)
		var prepare := Vector3(-.34, -.66, .16) if lead else Vector3(-.66, -.37, .39)
		if career in ["Pine Hunter", "Skald"]:
			prepare = Vector3(-1.15, -.1, -.03) if lead else Vector3(-.14, -1.17, .35)
		elif career in ["Stonebreaker", "Ironbound", "Dusk Knight"]:
			prepare = Vector3(-1.63, -.51, .33) if lead else Vector3(-.28, -.44, .29)
		pose += prepare * wind
		if magic and career.is_empty():
			pose += Vector3(-1.27 if not lead else 0.0, -.21, .29) * attack
		var arm := stride * sign_side * (.58 if lead else .55 - .24 * mass) + pose.x + flinch * 0.43
		var spread := -.08 + pose.z + flinch * 0.31
		# Soften the loaded arm's arc and let the free one counterbalance.
		if side == "R" and carrying:
			arm -= stride * sign_side * (.305 + .134 * mass)
			spread += .035
			# Loaded wrists follow the change of direction more slowly than the
			# elbow. Keep long props out of the pumping knee on a run.
			arm += flourish * .16
			spread += _move * (.044 + .058 * _run)
		arm += breath * 0.027 + shift * sign_side * 0.026
		var elbow := -0.23 - 0.47 * _move * (1.0 - attack) + pose.y
		var rotation := -_counter * (.86 if lead else .46) * (1. - attack)
		if lead:
			rotation += _style.arc * sweep
			elbow -= absf(sweep) * .17
			elbow -= absf(flourish) * (.24 - .16 * _style.drive)
			rotation += flourish * _style.arc * .19
		else:
			rotation -= _style.arc * sweep * .34
		if _swimmer:
			var stroke := beat - sign_side * .32
			var effort := _move * (1. - attack) * (1. - _work)
			var reach := effort * (.48 if lead and carrying else 1.)
			spread += .19 * (1. - attack * .77) + .29 * effort + .19 * sin(stroke) * reach
			arm += .32 * cos(stroke) * reach
			elbow += (.17 - .19 * sin(stroke - .52)) * reach
			rotation += .12 * cos(stroke - .36) * reach
		# Arm swing trails the step and folds at the elbow on the return.
		elbow += .14 * sign_side * sin(beat - .62) * _move * longitudinal * (1. - attack)
		if magic and not lead:
			rotation += .37 * attack + .15 * sweep
			spread += .098 * sweep
			elbow -= .16 * maxf(0., sweep)
		if lead and lift > 0.:
			var pump := sin(clampf((elapsed - .52) / .6, 0., 1.) * PI)
			arm = lerpf(arm, -1.96 + .44 * pump, lift)
			elbow = lerpf(elbow, -.48 - .3 * pump, lift)
			spread = lerpf(spread, .42, lift)
		elif bow > 0.:
			arm += bow * .28
			spread += bow * .12
		if slip > 0.:
			# The outside arm counters the hips, the inside arm folds in.
			var reach := .5 - .5 * sign_side * exit_side
			arm = lerpf(arm, -.72 + 1.12 * reach, slip)
			elbow = lerpf(elbow, -1.04 + .52 * reach, slip)
			spread = lerpf(spread, .24 + .55 * reach, slip)
		if balance > 0.:
			var airborne := leap.arm(sign_side, carrying and lead)
			var tuck := leap.tuck * balance
			arm = lerpf(arm + 2. * leap.compression * balance, airborne.x, tuck)
			elbow = lerpf(elbow, airborne.y, tuck)
			spread = lerpf(spread, airborne.z, tuck)
		var job_arm := job.lead if lead else job.free
		arm = lerpf(arm, job_arm.x, _work)
		elbow = lerpf(elbow, job_arm.y, _work)
		spread = lerpf(spread, job_arm.z, _work)
		rotation = lerpf(rotation, job.turn if lead else -.31 * job.turn, _work)
		arm = lerpf(arm, -.87 if lead else -.53, fallen)
		elbow = lerpf(elbow, -.4 if lead else -1.27, fallen)
		spread = lerpf(spread, -.094 if lead else .057, fallen)
		if not lead and fallen > 0.:
			var settle := smoothstep(.38, 1., fallen)
			arm = lerpf(arm, -1.4, settle)
			elbow = lerpf(elbow, -.28, settle)
			rotation = lerpf(rotation, .81, settle)
			spread = lerpf(spread, -.20, settle)
		if _swimmer and lead:
			spread -= .24 * fallen
		if push_up > 0.:
			arm = lerpf(arm, -.15 if lead else -.94, push_up)
			elbow = lerpf(elbow, -.24 if lead else -.57, push_up)
			spread = lerpf(spread, .085 if lead else .51, push_up)
		var follow := _style.arc * sweep * (.23 if lead else -.12)
		follow += flourish * (.17 if lead else -.06)
		if carrying and lead:
			follow += .072 * _move * sin(beat - .7)
		follow += sign_side * (alert * .066 + _counter * .24 + shift * .053)
		var grip := lerpf(follow, job.grip if lead else 0., _work)
		if sun_cast and swing_clock > 0.:
			# Present the sun crest with the free arm. Keep the other hand low.
			var lift_sun := clampf(attack + .48 * approach, 0., 1.)
			var offer := Vector3(-.35, -.28, .51) if lead else Vector3(-1.19, -.16, .16)
			arm = lerpf(arm, offer.x, lift_sun)
			elbow = lerpf(elbow, offer.y, lift_sun)
			spread = lerpf(spread, offer.z, lift_sun)
			rotation = lerpf(rotation, .07 if lead else -.17, lift_sun)
			grip = lerpf(grip, .07, lift_sun)
		var twist_grip := 0.
		if not lead and _board_load > 0. and not riding:
			var hold := smoothstep(0., 1., _board_load) * (1. - _work) * (1. - fallen) * (1. - slip)
			var lift_board := .26 * alert + .1 * attack + (.14 * leap.tuck if leap else 0.)
			arm = lerpf(arm, .19 - lift_board - .12 * stride + .02 * breath, hold)
			elbow = lerpf(elbow, -1.56 - lift_board * .62 + .08 * stride, hold)
			spread = lerpf(spread, .36 - .18 * alert + .04 * _move, hold)
			rotation = lerpf(rotation, .26 + .13 * alert + .065 * stride, hold)
			grip = lerpf(grip, .4 + .06 * shift, hold)
			twist_grip = -1.06 * hold
		if support.weight > 0.:
			var arm_pose := support.lead if lead else support.free
			arm = lerpf(arm, arm_pose.x, support.weight)
			elbow = lerpf(elbow, arm_pose.y, support.weight)
			spread = lerpf(spread, arm_pose.z, support.weight)
			rotation = lerpf(rotation, support.swivel * (-.4 if lead else 1.), support.weight)
			grip = lerpf(grip, support.grip * (-.35 if lead else 1.), support.weight)
		if _attention > 0. and not riding and not delivering and support.weight == 0. and (lead or not tank_shield):
			var ease := smoothstep(0., 1., _attention) * (1. - attack) * (1. - fallen)
			arm = lerpf(arm, -.06 + .035 * breath, ease)
			elbow = lerpf(elbow, -.26, ease)
			spread = lerpf(spread, .14 + .06 * mass, ease)
			rotation = lerpf(rotation, 0., ease)
			grip = lerpf(grip, 0., ease)
		if riding:
			var brace := leap.tuck if leap else 0.
			arm = -.46 + .11 * brace - .25 * rider_balance.x
			elbow = -.82 - .54 * brace - 1.05 * rider_balance.x
			spread = .14
			rotation = -.34 * sign_side
			grip = 0.
		if lead and _cargo_blend > 0. and not riding:
			cargo_phase = beat
			var load := smoothstep(0., 1., _cargo_blend)
			load *= 1. - maxf(maxf(attack, charge), maxf(_work, maxf(fallen, support.weight)))
			arm = lerpf(arm, -.17 + .18 * stride + .018 * breath, load)
			elbow = lerpf(elbow, -.32 - .08 * _move, load)
			spread = lerpf(spread, .35 + .04 * _move, load)
			rotation = lerpf(rotation, -.06, load)
			grip = lerpf(grip, -.11, load)
		_rotation("Glove" + side, Vector3(arm, rotation, sign_side * spread))
		var wrist := Vector3(elbow, sign_side * attack * .21, grip)
		if not lead and (support.weight > 0. or twist_grip != 0.):
			# Turn around the bent forearm, keeping the wrist over its grip.
			var axis := Basis(Vector3.UP, lerpf(twist_grip, support.pronation, support.weight))
			wrist = (Basis.from_euler(wrist) * axis).get_euler()
		_rotation("Wrist" + side, wrist)
	if study:
		study.pose(self)
	if volley and volley.active:
		volley.solve(self, swing_clock, (1. - _work) * (1. - fallen))


func _listen(dt: float, torso: Basis) -> void:
	var active := speaker.is_finite()
	var rest := get_bone_pose_rotation(_ids.Cowl)
	if _attention == 0.:
		_listening_pose = rest
	_attention = move_toward(_attention, 1. if active else 0., dt * 3.)
	if _attention == 0.:
		return
	if active:
		var local := (global_basis * torso).inverse() * (speaker - face_position())
		var pitch := -atan2(local.y, maxf(.55, Vector2(local.x, local.z).length()))
		var yaw := atan2(local.x, local.z)
		var aim := Quaternion.from_euler(Vector3(clampf(pitch, -.5, .68), clampf(yaw, -.88, .88), 0.))
		var gap := _listening_pose.angle_to(aim)
		var step := minf(1. - exp(-dt * 14.), 3.2 * dt / maxf(.0001, gap))
		_listening_pose = _listening_pose.slerp(aim, step).normalized()
	var weight := .94 if active else .94 * smoothstep(0., 1., _attention)
	set_bone_pose_rotation(_ids.Cowl, rest.slerp(_listening_pose, weight))
	speaker = Vector3.INF


# Shape keys on the small expression mesh keep the cowl and crest static.
func _express(dt: float, attack: float, flinch: float, magic: bool, breath: float) -> void:
	if not _eyes:
		return
	_blink_due -= dt
	var shut := preload("res://pose.gd").blink(-_blink_due, dt)
	if _blink_due < -.205:
		_blink_due = 3.4 + sin(_time * 1.913) * 1.07
	var blink := maxf(fallen, maxf(shut, flinch * .82))
	_focus = lerpf(_focus, clampf(attack + .68 * flinch + .21 * _move, 0., 1.), 1. - exp(-dt * 15.))
	_eyes.set_blend_shape_value(0, blink)
	# Focus moves only the brow and mouth. A blink should close the eye
	# without releasing the jaw in the middle of a cast.
	_eyes.set_blend_shape_value(1, _focus * (1. - fallen))
	# As the neck catches up, rotate the eyes back toward the middle
	# of the sockets. Reserve quiet eye contact for the close portrait.
	var glance := lerpf(_look, portrait_yaw, portrait_weight)
	var rest := (1. - _move) * (1. - _guard) * (1. - charge)
	var target := clampf(_bank * 5.5 + (.91 * glance - .38 * _scan) * rest, -.92, .92)
	if speaker.is_finite():
		var sight := _eyes.global_basis.inverse() * (speaker - face_position())
		target = clampf(sight.normalized().x * 2., -.88, .88)
	_gaze = lerpf(_gaze, target * (1. - attack) * (1. - _work), 1. - exp(-dt * 25.))
	_eyes.set_blend_shape_value(2, maxf(-_gaze, 0.) * (1. - blink))
	_eyes.set_blend_shape_value(3, maxf(_gaze, 0.) * (1. - blink))
	var open := .46 + .042 * breath - .18 * _move
	if magic:
		open += attack * .76
	else:
		open -= attack * .33
	open = lerpf(open, support.release, support.weight)
	if _hand.get_node_or_null("FittedOffHand") and _hand.get_node("FittedOffHand").visible:
		open = 0.
	if volley and volley.active and swing_clock > 0. and _work < .1:
		# Close the fingers before the light gathers, then fan on release.
		open = .14 + .8 * smoothstep(.52, .66, 1. - swing_clock)
	_release = lerpf(_release, clampf(lerpf(open, job.opening, _work), 0., 1.), 1. - exp(-dt * 17.))
	# Move through an authored half-open pose to retain finger length.
	_hand.set_blend_shape_value(0, maxf(0., 2. * _release - 1.))
	_hand.set_blend_shape_value(1, 1. - absf(2. * _release - 1.))

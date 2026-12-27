extends RefCounted
## Ground gaits use actual distance in rig space. The upper limb pivots
## remain attached, with the paw rising only during the recovery stroke.
const FOOTPRINT := preload("res://creature_footprint.gd")
const CONTACT := preload("res://creature_contact.gd")
var _contact: CONTACT
var _stone: MeshInstance3D
var _glove: MeshInstance3D
var _release := 0.
var _guardian: RefCounted
var _native: RefCounted
var _airborne := false
var _stroke_lag := 0.
var _eyes: MeshInstance3D
var _lid := 0.
var _snarl := -1
var _curl := 0.
var _draft := 0.
var _steer := 0.
var _climb := 0.
var _fold := 0.
var _climb_goal := 0.
var _fold_goal := 0.
var _cry_goal := 0.
var _cry := 0.
var _recede := 0.
var _effort := -1.
var _cycle := 0.
const SLIME_CONTACT := .165
var _hop_offset := Vector3.ZERO
var _hop_floor := 0.
var _hop_floor_speed := 0.
var _hop_time := 0.
var _hop_height := 0.
var _hop_duration := 0.
var _running := 0.
var _fall := 0.
var _start := Transform3D.IDENTITY
var _travel := Vector3.BACK
var _parts := {}
var stun_left := 0.
var _sag := 0.
var _bow: Node3D
var _bolt: Node3D
var _string: Node3D
var _reloading := 0.
var _aiming := false
var _quiet_aim := false
var _spell := Vector2.ZERO
var _spell_goal := Vector2.ZERO
var _hoist := Vector2.ZERO
var _hoist_goal := Vector2.ZERO
var _bell := Vector3.ZERO
var _bell_goal := Vector3.ZERO
var _vent := Vector2.ZERO
var _vent_goal := Vector2.ZERO
var _brace := 0.
var _brace_goal := 0.
var _howl := 0.
var _howl_goal := 0.
var _rush_left := 0.
var _rush_duration := 0.
var _rush_time := -1.
var _rush_weight := 0.
var _bound := 0.
var _extension := 0.
var _landing_lead := 0.
var _air_pose := 0.
var _compression := 0.
var _rushing := false
var _finishing_rush := false
var _opening := 0.
var _last_hit := 0.
var _pads := {}
var _tracks: Array[PawTrack] = []
var _bends: Array[LimbBend] = []
var _arms: Array[ArmCurl] = []
var _tracking := false
var _paw_heading := 0.
var _brush := Vector2.ZERO
const PIVOT_ARC := .88
var _pivot := 0.
var _footfalls: Array[Vector4] = [Vector4.ZERO, Vector4.ZERO]
var _restart_pose: Array[Vector4] = [Vector4.ZERO, Vector4.ZERO]
var _restart_time := .08
var _first_boot := 0
var _second_step := .122
var _boot_yaw := Vector2.ZERO
var _boot_lift := Vector2.ZERO
var _swing_boot := -1
var _swing_time := 0.
var _swing_height := 0.
var _turn_rate := 0.
var _paw_step := 0.
var _braking := 0.
var _paw_inverse := Transform3D.IDENTITY
var _knees := {}
var _boots := {}
var _plant := 0.
var _bite_adjustment := Vector2.ZERO
var _lunge_lift := 0.
var _slope := Vector3.ZERO
var _tilt := Quaternion.IDENTITY
var _footing: RefCounted
var _flat_deck := false
var _frame := Transform3D.IDENTITY
var _loosened := {}
var _vanish: ShaderMaterial
var _surfaces := {}
var _footprint: FOOTPRINT


class LimbSkin:
	static func fit(source: Mesh, pivot := Vector3.ZERO, knee := false, hind := false, authored := false) -> ArrayMesh:
		if source.has_meta(&"_weighted_limb"):
			var cached: ArrayMesh = source.get_meta(&"_weighted_limb").get_ref()
			if cached:
				return cached
		var hinged := pivot != Vector3.ZERO
		var mesh := ArrayMesh.new()
		for surface in source.get_surface_count():
			var data := source.surface_get_arrays(surface)
			var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
			var colors = data[Mesh.ARRAY_COLOR]
			var influence: PackedVector2Array = data[Mesh.ARRAY_TEX_UV] if authored else PackedVector2Array()
			var joints := PackedInt32Array()
			var weights := PackedFloat32Array()
			joints.resize(points.size() * 4)
			weights.resize(points.size() * 4)
			for index in points.size():
				var hold := smoothstep(-.14, .13, points[index].y)
				if authored:
					hold = influence[index].x
					joints[index * 4 + 1] = 1
					joints[index * 4 + 2] = 2
					weights[index * 4] = maxf(0., 1. - 2. * hold)
					weights[index * 4 + 1] = maxf(0., 2. * hold - 1.)
					weights[index * 4 + 2] = 1. - absf(2. * hold - 1.)
					continue
				if knee:
					hold = smoothstep(-.095, .055, pivot.y - points[index].y)
				elif hinged:
					var color: Color = colors[index]
					var skin := color.g > maxf(color.r, color.b)
					var local := points[index] - pivot
					hold = smoothstep(-.11, .055, (local.z - local.y) * .707107) if skin else 0.
				joints[index * 4 + 1] = 1 if hinged else 2
				weights[index * 4] = 1. - hold
				weights[index * 4 + 1] = hold
				if not hinged:
					var depth := -points[index].y
					var shin := smoothstep(.123, .289, depth) if hind else smoothstep(.087, .279, depth)
					var heel := smoothstep(.371, .507, depth) if hind else smoothstep(.452, .564, depth)
					joints[index * 4] = 3
					joints[index * 4 + 2] = 4
					joints[index * 4 + 3] = 5
					weights[index * 4] = (1. - hold) * (1. - shin)
					weights[index * 4 + 2] = (1. - hold) * (shin - heel)
					weights[index * 4 + 3] = heel
			data[Mesh.ARRAY_BONES] = joints
			data[Mesh.ARRAY_WEIGHTS] = weights
			mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data)
			mesh.surface_set_material(surface, source.surface_get_material(surface))
		source.set_meta(&"_weighted_limb", weakref(mesh))
		return mesh

class LimbBend:
	var pivot: Node3D
	var bones := Skeleton3D.new()

	func _init(limb: MeshInstance3D, joint: Node3D, knee := false, authored := false) -> void:
		pivot = joint
		bones.name = "KneeFlex" if authored else ("Breeches" if knee else "Sleeve")
		limb.add_child(bones)
		bones.add_bone("Thigh" if knee else "Arm")
		bones.add_bone("Knee" if knee else "Elbow")
		bones.set_bone_parent(1, 0)
		bones.set_bone_rest(1, joint.transform)
		if authored:
			bones.add_bone("Kneecap")
			bones.set_bone_parent(2, 0)
			bones.set_bone_rest(2, joint.transform)
		bones.reset_bone_poses()
		limb.mesh = LimbSkin.fit(limb.mesh, joint.position, knee, false, authored)
		limb.skin = bones.create_skin_from_rest_transforms()
		limb.skeleton = limb.get_path_to(bones)
		preload("res://field_finish.gd").bind_pose(limb, bones)

	func flex() -> void:
		bones.set_bone_pose_rotation(1, pivot.quaternion)
		if bones.get_bone_count() == 3:
			bones.set_bone_pose_rotation(2, Quaternion.IDENTITY.slerp(pivot.quaternion, .5))


class ArmCurl:
	const PIVOTS := [0., .25, .60, .80]
	var bones := Skeleton3D.new()
	var turns: Array[Quaternion] = [Quaternion.IDENTITY, Quaternion.IDENTITY, Quaternion.IDENTITY]

	static func _fit(source: Mesh) -> ArrayMesh:
		if source.has_meta(&"_curl_mesh"):
			var cached: ArrayMesh = source.get_meta(&"_curl_mesh").get_ref()
			if cached:
				return cached
		var mesh := ArrayMesh.new()
		var centers := PackedVector3Array([Vector3.ZERO, Vector3.ZERO, Vector3.ZERO, Vector3.ZERO])
		var counts := PackedInt32Array([0, 0, 0, 0])
		for surface in source.get_surface_count():
			var data := source.surface_get_arrays(surface)
			var path: PackedVector2Array = data[Mesh.ARRAY_TEX_UV]
			var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
			var joints := PackedInt32Array()
			var weights := PackedFloat32Array()
			joints.resize(points.size() * 4)
			weights.resize(points.size() * 4)
			for index in points.size():
				var t := path[index].x
				if path[index].y > .5:
					for j in range(1, 4):
						if absf(t - PIVOTS[j]) < .002:
							centers[j] += points[index]
							counts[j] += 1
				var joint := 0 if t < .5 else (1 if t < .7 else 2)
				var blend := smoothstep(.11, .39, t) if joint == 0 else smoothstep(-.1, .1, t - PIVOTS[joint + 1])
				joints[4 * index] = joint
				joints[4 * index + 1] = joint + 1
				weights[4 * index] = 1. - blend
				weights[4 * index + 1] = blend
			data[Mesh.ARRAY_BONES] = joints
			data[Mesh.ARRAY_WEIGHTS] = weights
			mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data)
			mesh.surface_set_material(surface, source.surface_get_material(surface))
		for j in range(1, 4):
			assert(counts[j] > 0)
			centers[j] /= counts[j]
		mesh.set_meta(&"_centers", centers)
		source.set_meta(&"_curl_mesh", weakref(mesh))
		return mesh

	func _init(arm: MeshInstance3D) -> void:
		arm.mesh = _fit(arm.mesh)
		var centers: PackedVector3Array = arm.mesh.get_meta(&"_centers")
		bones.name = "Curl"
		arm.add_child(bones)
		bones.add_bone("Root")
		for j in range(1, 4):
			bones.add_bone("Bend%d" % j)
			bones.set_bone_parent(j, j - 1)
			bones.set_bone_rest(j, Transform3D(Basis.IDENTITY, centers[j] - centers[j - 1]))
		bones.reset_bone_poses()
		arm.skin = bones.create_skin_from_rest_transforms()
		arm.skeleton = arm.get_path_to(bones)
		bones.notification(Skeleton3D.NOTIFICATION_UPDATE_SKELETON)
		preload("res://field_finish.gd").bind_pose(arm, bones)

	func flex(index: int, angle: float, phase: float, draw: float, strike: float, flinch: float) -> void:
		var forward := index == 1 or index == 2
		for j in 3:
			var azimuth := angle + .14 * (j + 1)
			var axis := Vector3(-sin(azimuth), 0., cos(azimuth))
			var wave := phase * 3. + angle * 2. - .86 * (j + 1)
			var lift := (.083 + .046 * j) * sin(wave) + .041 * cos(wave * 1.45 + angle)
			lift += (.12 + .06 * j) * draw - .16 * strike + flinch * cos(angle) * .11
			var sweep := (.054 + .031 * j) * cos(wave - .6) + .09 * strike * sin(angle)
			if forward:
				lift *= .30
				sweep *= .43
			turns[j] = Quaternion(Vector3.UP, sweep) * Quaternion(axis, lift)
			bones.set_bone_pose_rotation(j + 1, turns[j])

	func settle(amount: float) -> void:
		for j in 3:
			bones.set_bone_pose_rotation(j + 1, turns[j].slerp(Quaternion.IDENTITY, amount))


class PawTrack:
	const ELBOW := Vector3(0., -.183, -.09)
	const WRIST := Vector3(0., -.51, -.01)
	const KNEE := Vector3(0., -.206, .113)
	const HOCK := Vector3(0., -.439, -.138)
	var shoulder: Skeleton3D
	var joint: Node3D
	var pad: Node3D
	var phase: float
	var anchor: Vector3
	var chest: Vector3
	var base: Vector3
	var side: float
	var direction: float
	var last: Vector3
	var at: Vector3
	var stop := Vector3.INF
	var offset := Vector3.ZERO
	var released := true
	var heading := 0.
	var yaw := 0.
	var turn := 0.
	var lift := 0.
	var curl := 0.

	func _attach(limb: MeshInstance3D) -> void:
		shoulder = Skeleton3D.new()
		shoulder.name = "Shoulder" if limb.name.begins_with("Fore") else "Haunch"
		limb.add_child(shoulder)
		shoulder.add_bone("Leg")
		shoulder.add_bone("Length")
		shoulder.add_bone("Torso")
		shoulder.set_bone_parent(1, 0)
		shoulder.set_bone_parent(2, 1)
		var hind := limb.name.begins_with("Hind")
		var segments := ["Thigh", "Shin", "Hock"] if hind else ["UpperArm", "Forearm", "Carpus"]
		for segment in segments:
			var index := shoulder.add_bone(segment)
			shoulder.set_bone_parent(index, 1)
		shoulder.reset_bone_poses()
		limb.mesh = LimbSkin.fit(limb.mesh, Vector3.ZERO, false, hind)
		limb.skin = shoulder.create_skin_from_rest_transforms()
		limb.skeleton = limb.get_path_to(shoulder)
		preload("res://field_finish.gd").bind_pose(limb, shoulder)

	func flex() -> void:
		shoulder.set_bone_pose_scale(1, Vector3.ONE / joint.scale)
		shoulder.set_bone_pose_rotation(2, joint.quaternion.inverse())
		shoulder.set_bone_pose_position(2, joint.quaternion.inverse() * Vector3(-.066 * side, 0., 0.))

		if direction < 0.:
			_fold_hind()
		else:
			_fold_fore()

	func _fold_fore() -> void:
		var paw := anchor * joint.scale
		var tuck := smoothstep(.0, .16, paw.y - anchor.y)
		var wrist := paw + (WRIST - anchor).rotated(Vector3.RIGHT, .84 * tuck)
		var span := wrist.length()
		var axis := wrist / span
		var upper := ELBOW.length_squared()
		var lower := ELBOW.distance_squared_to(WRIST)
		var excess := maxf(0., span - WRIST.length())
		var reserve := sqrt(upper) + sqrt(lower) - WRIST.length()
		var glide := excess * excess / (excess + reserve)
		var reach := span - glide
		var along := (upper - lower + reach * reach) / (2. * reach)
		var bend := sqrt(maxf(0., upper - along * along))
		var root := axis * glide
		var elbow := root + axis * along - axis.cross(Vector3.RIGHT) * bend
		_segment(3, ELBOW, root, elbow, Vector3.ZERO)
		_segment(4, WRIST - ELBOW, elbow, wrist, ELBOW)
		_segment(5, anchor - WRIST, wrist, paw, WRIST)

	func _segment(index: int, rest: Vector3, start: Vector3, end: Vector3, origin: Vector3) -> void:
		var rotation := Quaternion(rest.normalized(), (end - start).normalized())
		shoulder.set_bone_pose_rotation(index, rotation)
		shoulder.set_bone_pose_position(index, start - rotation * origin)

	func _fold_hind() -> void:
		var ankle := anchor * joint.scale
		var roll := (anchor.y - ankle.y) * 2.05
		var hock := ankle + (HOCK - anchor).rotated(Vector3.RIGHT, roll)
		var length := hock.length()
		var axis := hock / length
		var along := (KNEE.length_squared() - KNEE.distance_squared_to(HOCK) + length * length) / (2. * length)
		var bend := sqrt(maxf(0., KNEE.length_squared() - along * along))
		var knee := axis * along + axis.cross(Vector3.RIGHT) * bend
		_segment(3, KNEE, Vector3.ZERO, knee, Vector3.ZERO)
		_segment(4, HOCK - KNEE, knee, hock, KNEE)
		_segment(5, anchor - HOCK, hock, ankle, HOCK)

	func _init(part: Node3D, foot: Node3D, cycle: float) -> void:
		joint = part
		_attach(part)
		pad = foot
		phase = cycle
		anchor = foot.position
		chest = (part.get_parent() as Node3D).position
		base = chest + part.position + anchor
		side = signf(part.position.x)
		direction = signf(part.position.z)


func _open_glove(amount: float) -> void:
	if amount != _release:
		_release = amount
		_glove.set_blend_shape_value(0, amount)


func lens_origin() -> Vector3:
	return _parts.Iris.to_global(Vector3(0., 0., .24))


func drop_stone() -> Vector3:
	if not _stone:
		return Vector3.INF
	_stone.hide()
	return _stone.global_position


func _throw(body: Node3D, clock: float, peak: float) -> void:
	_stone.visible = clock > peak
	var windup := 1. - smoothstep(.73, 1., clock)
	var cast := 1. - smoothstep(peak, .76, clock)
	var follow := 1. - smoothstep(.23, peak, clock)
	var blend := windup * smoothstep(0., .32, clock)
	body.rotation.y = lerpf(body.rotation.y, .49 - .92 * cast, blend)
	body.rotation.x = lerpf(body.rotation.x, -.17 + .41 * cast, blend)
	_parts.Cowl.rotation.y = lerpf(_parts.Cowl.rotation.y, -body.rotation.y, blend)
	var arm: Node3D = _parts.HandR
	var elbow: Node3D = _parts.ElbowR
	arm.rotation = arm.rotation.lerp(Vector3(.17 - 1.74 * cast + .56 * follow, -.14 * cast, 1.28 - 1.04 * cast), blend)
	var forearm := Basis.from_euler(Vector3(-2.12 + 1.68 * cast + .76 * follow, -.08 - .17 * follow, .14))
	elbow.quaternion = elbow.quaternion.slerp((arm.basis.inverse() * forearm).get_rotation_quaternion(), blend)
	_parts.HandL.rotation.x = lerpf(_parts.HandL.rotation.x, -1.2 + 1.68 * cast, blend)


func _flex_wing(wing: MeshInstance3D, lag: float) -> void:
	wing.set_meta(&"wing_lag", lag)
	wing.set_instance_shader_parameter(&"wing_lag", lag)
	for trim in wing.get_children():
		if trim.has_meta("flexible_wing"):
			trim.set_meta(&"wing_lag", lag)
			trim.set_instance_shader_parameter(&"wing_lag", lag)


func _flex_wrists(lag: float) -> void:
	_flex_wing(_parts.WingL, -lag)
	_flex_wing(_parts.WingR, lag)


func bind(body: Node3D) -> void:
	if body:
		for node in body.get_children():
			if node is Node3D:
				_parts[str(node.name)] = node
		var face := _parts.get("Cowl", _parts.get("Snout", _parts.get("Mask", body))) as MeshInstance3D
		if face and face.find_blend_shape_by_name("Blink") == 0:
			_eyes = face
			if face.name == &"Snout":
				_snarl = face.find_blend_shape_by_name("Snarl")
		_airborne = _parts.has("WingL") or _parts.has("Orbit")
		if _parts.has("Arm0") and _parts.has("Orbit"):
			for i in 8:
				_arms.append(ArmCurl.new(_parts["Arm%d" % i]))
		if _parts.has("Mask") and _parts.has("LegL0"):
			_native = preload("res://home_predator_motion.gd").new()
			_native.bind(body)
			if not _native.mantis:
				for limb in _native.limbs:
					_bends.append(LimbBend.new(limb.upper, limb.lower, true, true))
			return
		if _parts.has("Escrow") or _parts.has("Scull0"):
			_guardian = preload("res://guardian_motion.gd").new()
			_guardian.bind(body)
			return
		if _parts.has("Cowl"):
			for side in ["L", "R"]:
				var hip: Node3D = _parts["Fore" + side]
				var knee := hip.get_node("Knee" + side) as Node3D
				_knees[hip] = knee
				_bends.append(LimbBend.new(hip, knee, true))
				_boots[hip] = knee.get_node("Boot" + side)
			for pivot in ["Cowl", "HandL", "HandR"]:
				for part in _parts[pivot].get_children():
					if part.name in [&"Chin", &"ElbowL", &"ElbowR"]:
						_parts[str(part.name)] = part
			for side in ["L", "R"]:
				_bends.append(LimbBend.new(_parts["Hand" + side], _parts["Elbow" + side]))
			_glove = _parts.ElbowR
			_stone = _glove.get_node("ThrowStone")
			_stone.hide()
			fit_crossbow()
		if _parts.has("Snout"):
			var phases := {"HindL": .5 - .069, "HindR": -.069, "ForeL": 0., "ForeR": .5}
			for key in phases:
				var joint: Node3D = _parts[key]
				var pad := joint.get_node_or_null(key + "Pad") as Node3D
				if pad:
					_pads[joint] = pad
					_tracks.append(PawTrack.new(joint, pad, phases[key]))
			for part in _parts.Snout.get_children():
				if part.name in [&"Jaw", &"PinnaL", &"PinnaR"]:
					_parts[str(part.name)] = part


func releasing_cast() -> bool:
	return _howl > .12 or (_native != null and maxf(_spell.y, _vent.y) > .12)


func prepare_spell(kind: String, info: Dictionary, reduced: bool) -> void:
	_spell_goal = Vector2.ZERO
	_hoist_goal = Vector2.ZERO
	_bell_goal = Vector3.ZERO
	_vent_goal = Vector2.ZERO
	var cue: String = info.get("windup_cue", "")
	if stun_left > 0. or info.get("follow_up", false):
		return
	var duration := float(info.get("duration", 0.))
	var left := float(info.get("remaining", 0.))
	if duration <= 0. or left <= 0. or info.get("radius", 0.) <= 0.:
		return
	var progress := clampf(1. - left / duration, 0., 1.)
	if _native:
		var release := float(info.get("opener_travel", 0.))
		if kind == "reef_mantis" and cue == "surge" and release > 0.:
			var launch := smoothstep(0., .72, 1. - left / release)
			_spell_goal = Vector2(.92 * smoothstep(.05, .62, progress) * (1. - launch), .76 * launch)
		elif kind == "kiln_newt" and cue == "vent_pulse":
			var heave := smoothstep(.73, .94, progress)
			_vent_goal = Vector2(smoothstep(.04, .55, progress) * (1. - heave), heave)
		elif kind == "kiln_newt" and cue == "vent":
			var spit := smoothstep(.74, .96, progress)
			_spell_goal = Vector2(.7 * smoothstep(.05, .65, progress) * (1. - spit), .56 * spit)
		if reduced:
			_spell_goal *= .45
			_vent_goal *= .45
		return
	if kind == "goblin" and cue in ["toll", "toll_shards"]:
		var strike := smoothstep(.73, .94, progress)
		var lift := smoothstep(.04, .55, progress) * (1. - strike)
		var roll := (strike - .5 * lift) * (.19 if cue == "toll_shards" else -.06)
		_bell_goal = Vector3(lift, strike, roll) * (.48 if reduced else 1.)
		return
	if kind == "goblin" and cue == "hoist":
		var pull := smoothstep(.68, .89, progress)
		_hoist_goal = Vector2(smoothstep(.04, .48, progress) * (1. - pull), pull)
		if reduced:
			_hoist_goal *= .48
		return
	if kind == "goblin" and cue in ["bolt", "scatter"]:
		_aiming = true
		_quiet_aim = reduced
		_spell_goal = Vector2(smoothstep(.02, .47, progress), 0.)
		return
	if cue != ("rockfall" if kind == "goblin" else "acid"):
		return
	_aiming = false
	var drive := smoothstep(.77, .96, progress)
	_spell_goal = Vector2(smoothstep(.02, .60, progress) * (1. - drive), drive)
	if reduced:
		_spell_goal *= .48


func fit_crossbow() -> void:
	var elbow: Node3D = _parts.ElbowL
	_bow = elbow.find_child("*_Arbalest", false, false)
	_bolt = elbow.find_child("*_Quarrel", false, false)
	_string = elbow.find_child("*_Bowstring", false, false)
	_reloading = 0.
	if _bow:
		_pose_crossbow(0.)


func loose_bolt() -> void:
	if _bow:
		_reloading = .58
		_bolt.hide()


func _pose_crossbow(raise: float) -> void:
	var grip := Vector3(-.014, -.034, .226)
	var hand: Node3D = _parts.HandL
	var elbow: Node3D = _parts.ElbowL
	var rest := Basis.from_euler(Vector3(.64, -.32, .21))
	var aimed := (hand.basis * elbow.basis).inverse()
	var pitch := rest.slerp(aimed, raise) * Basis(Vector3.RIGHT, (-.045 if _quiet_aim else -.15) * smoothstep(.38, .58, _reloading))
	var slack := smoothstep(.05, .5, _reloading)
	_bow.transform = Transform3D(pitch, grip)
	_bolt.transform = _bow.transform
	_bolt.visible = _reloading < .15
	_string.transform = _bow.transform * Transform3D(
		Basis.from_scale(Vector3(1., 1., 1. - .94 * slack)),
		Vector3(0., 0., .249 * .94 * slack)
	)


func _aim_crossbow(body: Node3D) -> float:
	var lift := clampf(_spell.x + _spell.y, 0., 1.)
	var recoil := smoothstep(.38, .58, _reloading) * (.3 if _quiet_aim else 1.)
	var aim := maxf(lift, recoil)
	var reach := aim * (.68 if _quiet_aim else 1.)
	var shoulder: Node3D = _parts.HandL
	var elbow: Node3D = _parts.ElbowL
	body.rotation.x = lerpf(body.rotation.x, -.12 + .09 * recoil, aim)
	body.rotation.z *= 1. - aim
	_parts.Cowl.rotation.x += .19 * aim
	_parts.Cowl.rotation.y = lerpf(_parts.Cowl.rotation.y, -.16, aim)
	shoulder.rotation = shoulder.rotation.lerp(Vector3(-1.36 + .26 * recoil, .18, -.21), reach)
	elbow.rotation.x = lerpf(elbow.rotation.x, 1.12 - .32 * recoil, reach)
	_parts.HandR.rotation.x -= .5 * aim
	_parts.HandR.rotation.z += .32 * aim
	_parts.ElbowR.rotation.x -= .69 * aim
	return aim


func _ring_bell(body: Node3D) -> void:
	var lift := _bell.x
	var strike := _bell.y
	var nod := strike * smoothstep(.02, .35, strike)
	body.rotation.x += -.21 * lift + .34 * strike
	body.rotation.z += _bell.z
	_parts.Cowl.rotation.x += -.29 * lift + .44 * nod
	_parts.Cowl.rotation.z -= .45 * _bell.z
	_parts.HandR.rotation += Vector3(-.57 * lift + .33 * strike, 0., .64 * lift + .28 * strike)
	_parts.HandL.rotation += Vector3(-.43 * lift + .24 * strike, 0., -.52 * lift - .38 * strike)
	_parts.ElbowR.rotation.x -= .46 * lift
	_parts.ElbowL.rotation.x -= .38 * lift


func _pull_hoist(body: Node3D) -> void:
	var lift := _hoist.x
	var pull := _hoist.y
	body.rotation.x += .12 * lift - .24 * pull
	body.rotation.y += .21 * lift - .17 * pull
	_parts.Cowl.rotation.x += -.47 * lift + .37 * pull
	_parts.Cowl.rotation.y -= .21 * lift - .17 * pull
	_parts.HandR.rotation += Vector3(-2.18 * lift - .78 * pull, -.48 * lift - .46 * pull, -.68 * lift - .58 * pull)
	_parts.HandL.rotation += Vector3(-1.73 * lift - .37 * pull, .21 * lift + .38 * pull, .62 * lift + .64 * pull)
	_parts.ElbowR.rotation.x += 1.24 * lift + .33 * pull
	_parts.ElbowL.rotation.x += 1.14 * lift + .17 * pull


func _rockfall(body: Node3D) -> void:
	var lift := _spell.x
	var drive := _spell.y
	body.rotation.x += -.18 * lift + .29 * drive
	body.rotation.y += .19 * lift - .12 * drive
	_parts.Cowl.rotation.x += -.14 * lift - .18 * drive
	_parts.Cowl.rotation.y -= .19 * lift - .12 * drive
	_parts.HandR.rotation += Vector3(-1.85 * lift - .95 * drive, -.18 * lift, .82 * lift + .15 * drive)
	_parts.HandL.rotation += Vector3(-1.56 * lift - .71 * drive, .11 * lift, -.88 * lift - .17 * drive)
	_parts.ElbowR.rotation.x -= .65 * lift
	_parts.ElbowL.rotation.x -= .69 * lift


func prepare_rush(info: Dictionary, reduced: bool) -> void:
	var travel := float(info.get("opener_travel", 0.))
	var windup := float(info.get("duration", 0.)) - travel
	var left := float(info.get("remaining", 0.))
	_brace_goal = 0.
	_howl_goal = 0.
	if (
		travel == 0. and left > 0. and windup > 0. and stun_left <= 0.
		and info.get("windup_cue") == "howl" and info.get("radius", 0.) > 0.
		and not info.get("follow_up", false)
	):
		_howl_goal = smoothstep(.08, .78, 1. - left / windup) * (.45 if reduced else 1.)
	if travel <= 0. or left <= 0. or windup <= 0. or stun_left > 0.:
		if _rushing:
			_finishing_rush = true
		_rushing = false
		return
	var until_launch := left - travel
	var windup_weight := smoothstep(0., .76, 1. - until_launch / windup)
	_brace_goal = windup_weight * smoothstep(-.18, 0., until_launch) * (.45 if reduced else 1.)
	if not _rushing:
		_rush_time = -1.
	if _rush_time < 0.:
		_rush_left = left
		_rush_duration = travel
		_rush_weight = .36 if reduced else 1.
	_rushing = true
	_finishing_rush = false


func _bound_step(forward: float, dt: float) -> void:
	if _rush_time < 0.:
		if not _rushing or _rush_left > _rush_duration or forward <= 1.5 * dt or _rush_left < .16:
			return
		_rush_duration = minf(_rush_duration, _rush_left + dt)
		_rush_time = 0.
	_rush_time += dt
	var t := clampf(_rush_time / _rush_duration, 0., 1.)
	_bound = 4. * t * (1. - t) * _rush_weight
	var contact := _rush_time - _rush_duration
	_air_pose = smoothstep(.0, .17, t) * (1. - smoothstep(.16, .31, contact))
	_extension = smoothstep(.12, .63, t) * (1. - smoothstep(.78, 1., t)) * _rush_weight
	_compression = smoothstep(-.015, .065, contact) * (1. - smoothstep(.065, .24, contact)) * _rush_weight
	if contact >= .31 and not _rushing:
		_rush_time = -1.


func prepare_dive(info: Dictionary, reduced: bool) -> void:
	_cry_goal = 0.
	var duration := float(info.get("duration", 0.))
	var left := float(info.get("remaining", 0.))
	if duration <= 0. or left <= 0. or info.get("radius", 0.) <= 0. or stun_left > 0.:
		_climb_goal = 0.
		_fold_goal = 0.
		return
	var progress := clampf(1. - left / duration, 0., 1.)
	var weight := .32 if reduced else 1.
	if info.get("windup_cue") == "rigging_echo":
		_climb_goal = 0.
		_fold_goal = 0.
		var elapsed := maxf(0., duration - left)
		var call := sin(PI * minf(1., fmod(elapsed, .2) / .18)) if elapsed < .6 else 0.
		_cry_goal = weight * maxf(call, smoothstep(.62, .97, progress))
		return
	_climb_goal = smoothstep(0., .48, progress) * (1. - smoothstep(.72, 1., progress)) * weight
	_fold_goal = smoothstep(.55, .92, progress) * weight


func _slime_lead(velocity: Vector3) -> Vector3:
	return (velocity * (.5 * SLIME_CONTACT)).limit_length(.24)


func _slime_stride(travel: Vector3, dt: float) -> void:
	if dt <= 0. or travel.length() > .6:
		_hop_offset = Vector3.ZERO
		return
	if _hop_height == 0.:
		_hop_offset = _hop_offset.move_toward(Vector3.ZERO, dt * 1.6)
		return
	var contact := _hop_time - _hop_duration
	if contact < dt:
		var before := smoothstep(0., _hop_duration, _hop_time - dt)
		var after := smoothstep(0., _hop_duration, _hop_time)
		var lead := _slime_lead(travel / dt)
		if _hop_time < dt:
			_hop_offset -= travel * (1. - _hop_time / dt)
		_hop_offset = _hop_offset.lerp(lead, (after - before) / maxf(.000001, 1. - before))
	_hop_offset -= travel * clampf(contact / dt, 0., 1.)
	_hop_offset = _hop_offset.limit_length(.32)


func _slime_floor(actor: Node3D, travel: Vector3, previous: Vector3, dt: float) -> float:
	var ground: RefCounted = actor.ground
	if not ground or dt <= 0. or travel.length_squared() > .36:
		return 0.
	var remaining := _hop_duration - _hop_time
	if _hop_height <= 0. or remaining <= 0.:
		if _hop_offset.is_zero_approx():
			return 0.
		return ground.resident_height(actor.position + _hop_offset) - actor.position.y
	var velocity := travel / dt
	var lead := _slime_lead(velocity)
	var landing: float = ground.resident_height(actor.position + velocity * remaining + lead)
	if _hop_time <= dt:
		var start := actor.position - travel + previous
		_hop_floor = ground.resident_height(start)
		_hop_floor_speed = (landing - _hop_floor) / _hop_duration
		_hop_floor += _hop_floor_speed * _hop_time
	else:
		var interval := remaining + dt
		var acceleration := 2. * ((landing - _hop_floor) / interval - _hop_floor_speed) / interval
		_hop_floor += dt * (_hop_floor_speed + .5 * acceleration * dt)
		_hop_floor_speed += acceleration * dt
	return _hop_floor - actor.position.y


func _slime_hop(distance: float, dt: float, elite: bool) -> Vector2:
	const GRAVITY := 18.
	if _hop_height > 0.:
		_hop_time += dt
		if _hop_time >= _hop_duration + SLIME_CONTACT:
			_hop_time -= _hop_duration + SLIME_CONTACT
			_hop_height = 0.
	else:
		_hop_time = dt
	if _hop_height == 0.:
		var speed := distance / maxf(.001, dt)
		if speed < .12 or stun_left > 0.:
			return Vector2.ZERO
		_hop_height = (.19 if elite else .29) * smoothstep(0., 2.8, speed)
		_hop_duration = sqrt(8. * _hop_height / GRAVITY)
	var t := minf(1., _hop_time / _hop_duration)
	var landing := clampf((_hop_time - _hop_duration) / SLIME_CONTACT, 0., 1.)
	var compression := smoothstep(0., .35, landing) * (1. - smoothstep(.35, 1., landing))
	return Vector2(4. * t * (1. - t), compression) * _hop_height


func _raise_lip(weight: float) -> void:
	if _snarl >= 0 and _curl != weight:
		_curl = weight
		_eyes.set_blend_shape_value(_snarl, weight)


func _close_eyes(weight: float) -> void:
	if _eyes and _lid != weight:
		_lid = weight
		_eyes.set_blend_shape_value(0, weight)


static func tail_turn(previous: Vector2, angle: float, dt: float, lag: float) -> Vector2:
	var target := clampf(-angle * lag / maxf(.001, dt), -.38, .38)
	var blend := 1. - exp(-2. * dt / lag)
	var root := lerpf(previous.x, target, blend)
	return Vector2(root, lerpf(previous.y, .5 * (previous.x + root), blend))


func advance(
	actor: Node3D, displacement: Vector3, dt: float, hit: float, flinch: float, defer_pose := false, turn := 0.
) -> void:
	var rig: Node3D = actor.rig
	var body: Node3D = actor.body
	var motion: float = actor.motion
	var phase: float = actor.phase
	var kind: String = actor.kind
	if _bow:
		_reloading = maxf(0., _reloading - dt)
	if _glove:
		if actor.throwing:
			var peak: float = actor.THROW_PEAK
			_open_glove((1. - smoothstep(peak, peak + .14, actor.attack)) * smoothstep(.08, .36, actor.attack))
		else:
			_open_glove(move_toward(_release, 0., dt * 7.))
	if _eyes and not defer_pose:
		var beat := fposmod(phase + .71, 4.37)
		var blink := preload("res://pose.gd").blink(beat, dt * (1. + .33 * motion))
		_close_eyes(maxf(blink * (1. - hit), .82 * smoothstep(.12, .78, flinch)))
	var distance := displacement.length()
	var elite: bool = not actor._livery.is_empty()
	var target_effort := clampf((actor._battle_stage - 1) * .5, 0., 1.)
	_effort = target_effort if _effort < 0. else move_toward(_effort, target_effort, dt * 2.5)
	var effort := _effort
	# Opening motion precedes full extension and relaxes on recovery.
	_opening = lerpf(
		_opening, 4. * hit * (1. - hit) if hit > _last_hit else 0., 1. - exp(-dt * 25.)
	)
	_last_hit = hit
	if distance > .0001:
		_travel = _travel.lerp(displacement.normalized(), 1. - exp(-dt * 18.))
	_running = lerpf(_running, smoothstep(1.47, 3.8, distance / maxf(.001, dt)), 1. - exp(-dt * 9.))
	var contact := lerpf(.59, .32, _running)
	var reach := lerpf(.47, .708, _running) if kind == "wolf" else lerpf(.291, .362, _running)
	var step := distance * contact / reach
	if _native or kind in ["goblin", "slime"]:
		var target := Vector2.ZERO if actor.throwing else _spell_goal
		_spell = _spell.lerp(target, 1. - exp(-dt * (18. if target != Vector2.ZERO else 10.)))
		if _spell.length_squared() < .000001:
			_spell = Vector2.ZERO
	if kind == "goblin" and (_bell != Vector3.ZERO or _bell_goal != Vector3.ZERO):
		var bell := Vector3.ZERO if actor.throwing else _bell_goal
		_bell = _bell.lerp(bell, 1. - exp(-dt * (18. if bell != Vector3.ZERO else 10.)))
		if _bell.length_squared() < .000001:
			_bell = Vector3.ZERO
	if kind == "goblin" and (_hoist != Vector2.ZERO or _hoist_goal != Vector2.ZERO):
		var rope := Vector2.ZERO if actor.throwing else _hoist_goal
		_hoist = _hoist.lerp(rope, 1. - exp(-dt * (18. if rope != Vector2.ZERO else 10.)))
		if _hoist.length_squared() < .000001:
			_hoist = Vector2.ZERO
	if kind == "kiln_newt":
		var vent := Vector2.ZERO if actor.throwing else _vent_goal
		_vent = _vent.lerp(vent, 1. - exp(-dt * (18. if vent != Vector2.ZERO else 10.)))
		if _vent.length_squared() < .000001:
			_vent = Vector2.ZERO
	if kind == "bat":
		_climb = lerpf(_climb, _climb_goal, 1. - exp(-dt * 14.))
		_fold = lerpf(_fold, _fold_goal, 1. - exp(-dt * 19.))
		_cry = lerpf(_cry, _cry_goal, 1. - exp(-dt * 24.))
	if kind == "wolf":
		_howl = lerpf(_howl, _howl_goal, 1. - exp(-dt * (13. if stun_left > 0. else 8.)))
		_brush = tail_turn(_brush, turn, dt, .095)
		_bound_step(displacement.z, dt)
		if _finishing_rush and actor.attack <= 0. and _brace < .001 and _opening < .001:
			_finishing_rush = false
		_brace = lerpf(_brace, _brace_goal, 1. - exp(-dt * (22. if _brace_goal < _brace else 12.)))
	var stagger := 0.
	if _native or kind in ["wolf", "bat", "goblin", "slime"]:
		stun_left = maxf(0., stun_left - dt)
		var speed := 13.
		var recovery := .23
		if kind == "bat":
			recovery = .38
			speed = 7. if stun_left > recovery else 16.
		_sag = lerpf(_sag, smoothstep(0., recovery, stun_left), 1. - exp(-dt * speed))
		stagger = smoothstep(0., 1., _sag) * (.55 if actor.reduced_windup else 1.)
	if kind == "wolf" and not _pads.is_empty():
		var was_turning := _pivot * signf(turn) > .04
		_pivot = signf(turn) * smoothstep(.45, 3., absf(turn) / maxf(dt, .001)) * (1. - smoothstep(.05, .65, motion))
		if absf(_pivot) > .9 and not was_turning and motion < .04:
			_tracking = false
			_cycle = 0.
		var arc_length := minf(absf(turn), dt) * absf(body.position.z)
		step += arc_length * contact / reach * 2. * (1. - absf(_pivot)) * motion
		step = maxf(step, absf(turn) * absf(_pivot) / PIVOT_ARC)
		motion = maxf(motion, absf(_pivot))
	elif kind == "goblin":
		var warp := absf(turn) > maxf(.6, dt * actor.PATROL_TURN_RATE.goblin + .00001)
		if distance > .0001:
			if _braking > 0.:
				for side in 2:
					_restart_pose[side] = _settle_boot(side)
				_restart_time = 0.
			_restart_time = minf(.08, _restart_time + dt)
			_braking = 0.
		else:
			if _braking == 0.:
				_first_boot = 1 if _footfalls[1].y > _footfalls[0].y else 0
				_second_step = .122
			if actor.attack > 0. and _braking < _second_step:
				_second_step = maxf(_second_step, _braking + actor.attack / actor.ENEMY_ATTACK_RATE)
			_braking += dt
		_turn_boots(turn, dt, motion, actor.attack > 0. or stagger > .05 or warp)
	_cycle = fposmod(_cycle + step, 1.)
	var floor_offset := 0.
	var hop := _slime_hop(distance, dt, elite) if kind == "slime" else Vector2.ZERO
	if kind == "slime":
		var travel: Vector3 = actor.basis * (displacement * actor._rest_scale)
		travel.y = 0.
		var previous := _hop_offset
		_slime_stride(travel, dt)
		floor_offset = _slime_floor(actor, travel, previous, dt)
	if _airborne:
		# A wing or feeler trails a change in course by a fraction of a beat.
		var lean := clampf(turn / maxf(.001, dt * 9.), -1., 1.)
		if kind == "bat":
			var course := lean * motion * (.45 if actor.reduced_windup else 1.)
			_steer = lerpf(_steer, course, 1. - exp(-dt * 22.))
		var bank_target := clampf(_travel.x * motion + .64 * lean + .36 * _steer, -1., 1.)
		_draft = lerpf(_draft, bank_target, 1. - exp(-dt * 7.))
	if _native:
		_native.travel(displacement, turn, dt)
		_native.breath_offset += dt * (1. + .33 * motion) * effort
	if _guardian:
		_guardian.travel(actor, displacement, turn, dt)
	# Movement, opening, heading and secondary motion advance even while
	# the camera looks away. Re-entry uses this frame's exact pose.
	if defer_pose:
		if kind == "goblin" and _braking == 0.:
			_paw(_parts.ForeL, 0., reach, contact, 0., motion, .44, true)
			_paw(_parts.ForeR, .5, reach, contact, 0., motion, .44, true)
		if kind == "wolf" and not _pads.is_empty():
			_frame = actor.transform.scaled_local(actor._rest_scale)
			_lunge_lift = 0.
			_bite_adjustment = Vector2.ZERO
			_plant = -.094 * _opening
			_wolf_step(actor, dt, distance, motion, reach, contact, 0., true)
		return
	var angle := _cycle * TAU
	var gait := cos(angle) * motion
	rig.position.z = hit * (.63 if kind == "boss" else .38) - flinch * .27
	rig.rotation = Vector3(-flinch * .22, 0, 0)
	if rig.has_meta("crownwater"):
		_crownwater(rig.get_meta("crownwater"), phase, hit, flinch, motion)
	if _native:
		_native.advance(actor, hit, _opening, flinch, effort, stagger, _spell, _vent)
		for bend in _bends:
			bend.flex()
		return
	if not _contact:
		_contact = CONTACT.new(body, kind)
	if _guardian:
		_guardian.advance(actor, dt, hit, _opening, effort, flinch)
		_contact.project(actor)
		return
	match kind:
		"bat":
			# The ears turn before a dive. Carry the weight forward on the
			# downstroke and sweep the outer span aft on recovery.
			var pulse := phase * (13.8 if elite else 16.)
			if actor.actor_id == "vault_dusk":
				pulse = phase * 10. + .84 * sin(phase * 4.)
			elif actor.actor_id == "cf_right":
				pulse = phase * 9.6 + .72 * sin(phase * 3.) - .51 * _opening
			elif actor.actor_id == "vault_ash":
				pulse = phase * 19. + .41 * sin(phase * 5.)
			var wing := (sin(pulse) * .69 + .135 * sin(pulse * 2. + .4)) * (1. - .72 * _fold)
			wing += .19 * _climb - .26 * _fold
			var landed := smoothstep(.08, .93, _sag)
			var flare := sin(PI * landed) * (.19 if actor.reduced_windup else .38)
			wing = lerpf(wing, -.07 + .025 * sin(phase * 6.), landed) + flare
			_stroke_lag = (.3 * cos(pulse) + .1 * cos(2. * pulse + .4)) * (1. - .72 * _fold) * (1. - stagger)
			_stroke_lag *= 1. - landed
			_flex_wrists(_stroke_lag)
			body.position.y = (
				sin(pulse * .5) * .053
				- cos(pulse - .4) * .047
				- hit * (.37 if elite else .28)
				+ _opening * .124
			)
			var gape := maxf(.14 * _climb + .51 * _fold, maxf(.29 * _opening + .38 * hit, .54 * _cry))
			_parts.Mandible.rotation.x = gape * (1. - stagger)
			var listen := .17 * sin(phase * 2.3) + .21 * _opening + .25 * _cry
			var flatten := .39 * hit + .17 * motion + .34 * _fold + .46 * stagger
			_parts.PinnaL.rotation = Vector3(
				-flatten, listen, .18 * sin(phase * 3.) - .16 * _opening
			)
			_parts.PinnaR.rotation = Vector3(
				-flatten, listen, -.17 * sin(phase * 3.7) + .16 * _opening
			)
			# Rotate around the chest instead of the point on the floor below.
			var dip := hit * .38 - _opening * .19 - .27 * flinch
			dip += .39 * _fold - .21 * _climb + .24 * stagger - .22 * _cry
			dip = lerpf(dip, .61 + .03 * sin(phase * 5.) + .06 * flinch, landed)
			body.rotation.x = dip
			body.position.z = -.74 * sin(dip)
			body.position.y += .75 * (1. - cos(dip)) + .13 * flinch
			rig.position.y = .04 + .13 * absf(_draft) + .49 * _climb
			rig.position.z += (.26 * _fold - .12 * _climb) * actor._rest_scale.z
			var steering := _steer * (1. - _fold) * (1. - landed)
			var glide := 1. - smoothstep(0., .32, absf(_draft)) * motion
			var bank := .21 * flinch + .12 * motion * sin(phase * 3.6) * glide
			var roll := lerpf(.26, .43, motion * (.45 if actor.reduced_windup else 1.))
			body.rotation.z = (sin(phase * 3.) * .081 * glide - _draft * roll + .15 * stagger + bank) * (1. - landed)
			body.position.x = .74 * sin(body.rotation.z)
			if landed > 0.:
				var toes: Vector3 = rig.quaternion * (body.transform * Vector3(0., .741, -.027))
				rig.position.y = lerpf(rig.position.y, .009 - toes.y, landed)
				rig.position.z = lerpf(rig.position.z, (-.027 - toes.z) * actor._rest_scale.z, landed)
			var tuck := -.34 * hit - .13 * _opening - .12 * motion - .17 * maxf(0., cos(pulse)) - .68 * _fold - .49 * stagger
			tuck = lerpf(tuck, -.78, landed)
			var twist := lerpf(.14 * cos(pulse), -.12, landed)
			var right_turn := maxf(steering, 0.)
			var left_turn := maxf(-steering, 0.)
			var pitch := .18 * cos(pulse)
			_parts.WingL.rotation = Vector3(
				twist + pitch * right_turn, tuck - .42 * left_turn,
				-wing * (1. + .21 * right_turn) + (.6 * bank - .34 * flinch) * (1. - landed)
			)
			_parts.WingR.rotation = Vector3(
				twist + pitch * left_turn, -tuck + .42 * right_turn,
				wing * (1. + .21 * left_turn) + (.6 * bank - .13 * flinch) * (1. - landed)
			)
		"slime":
			# One compress-launch-land cycle per push. The fronds lag the
			# body and both mouthparts spread before the forward snap.
			var bounce := hop.x / .29
			var landing := hop.y / .29
			gait = bounce - landing
			var offset: Vector3 = actor.basis.inverse() * _hop_offset
			rig.position.x = offset.x
			rig.position.z += offset.z
			rig.position.y = hop.x + floor_offset
			var stretch := (
				1.
				+ sin(phase * 4.) * .062
				+ hit * .23
				+ bounce * .17
				- flinch * .38
				- landing * .23
				- _opening * .14
			)
			stretch *= 1. - .30 * _spell.x + .25 * _spell.y
			stretch = lerpf(stretch, .68 + .025 * sin(phase * 4.), stagger)
			var width := 1. / sqrt(stretch)
			rig.scale = actor._rest_scale * Vector3(width, stretch, width)
			rig.rotation.x = .067 * gait - .061 * flinch
			_read_ground(actor)
			rig.quaternion = _tilt * rig.quaternion
			rig.position.y += _slope.z * (rig.position.z - offset.z)
			_parts.Fronds.rotation = Vector3(
				.13 * sin(phase * 4.2) - .25 * gait + .37 * hit - .19 * _opening - .45 * flinch - .51 * _spell.x + .52 * _spell.y + .68 * stagger,
				.08 * sin(phase * 2),
				.13 * sin(phase * 3.14)
			)
			var gape := .11 * sin(phase * 3.4) + .42 * _opening - .19 * hit + .78 * _spell.x - .19 * _spell.y + .38 * stagger
			_parts.PalpL.rotation = Vector3(-.12 * hit + .12 * bounce, -gape, -.14 * _opening)
			_parts.PalpR.rotation = Vector3(-.12 * hit + .12 * bounce, gape, .14 * _opening)
			body.rotation.y = .087 * sin(phase * 3.1) + hit * .16
			body.rotation.z = .043 * sin(phase * 3.6) - .08 * flinch
			if actor.kiln_shell:
				_seat_kiln(actor, .45 * (stretch - 1.))
		"wolf", "goblin":
			var wolf := kind == "wolf"
			_read_ground(actor)
			var size: float = actor._rest_scale.y
			var rise := motion * (.008 + .033 * _running) * sin(angle * 2. - .81)
			if wolf:
				# Couch into the uphill shoulder and load the hindquarters before push-off.
				rise -= .083 * _sag
				rise -= motion * (.235 * absf(_slope.z) + .018 * _running)
			# Front feet step into a lunge, hind feet hold a longer brace.
			# Recoil folds the legs before the weight returns to centre.
			rig.rotation.x = 0.
			rise -= (.106 if wolf else .094) * flinch
			if not wolf:
				# Stay under the hips in a bent-knee run. Load the leading
				# leg during the punch and rise over it during recovery.
				rise = rise * .59 - .024 * motion - .037 * _opening - .018 * hit
				rise += .02 * _bell.x - .06 * _bell.y
				rise += .024 * _hoist.x - .095 * _hoist.y
				rise -= .032 * _spell.x + .094 * _spell.y + .095 * stagger
			if wolf and _air_pose > 0.:
				rise = lerpf(rise, -.085 * _compression, _air_pose)
			rig.position.y = rise * size
			rig.position.z = size * ((.28 if wolf else .19) * hit - .157 * flinch)
			_plant = rig.position.z / size
			body.rotation.y = .048 * gait - .16 * hit
			if wolf:
				var lock_on := smoothstep(0., .93, hit) if actor._melee_lunge else 0.
				body.rotation.y *= 1. - lock_on
				var hind := cos(angle - .46) * motion
				var coil := _brace if _rushing or _finishing_rush else _opening * (1. - hit)
				body.rotation.x = .043 * motion * sin(angle * 2. + .4) - .106 * hit + .087 * coil
				rig.position.z -= .094 * size * coil
				_plant -= .094 * coil
				body.rotation.z = (
					.105 * flinch + (.083 if actor.actor_id == "vault_dawn" else .036) * gait * (1. - lock_on)
				)
				_parts.Snout.rotation.z = (
					-.22 * flinch
					+ (.066 * gait + .093 * hit if actor.actor_id == "vault_yew" else 0.)
				)
				body.rotation.x -= .094 * flinch + .078 * _howl + .16 * _bound
				body.rotation.x += .23 * _extension + .096 * _compression
				var crouch := .052 * coil + .057 * _brace
				if lock_on > 0. and _footing:
					var bank := _grade(Vector3.BACK * (1. - _plant)) - _grade(Vector3.FORWARD * (1. + _plant))
					var compression := lerpf(.071, .138, smoothstep(-.08, .08, bank))
					crouch += compression * lock_on * smoothstep(0., .16, absf(bank)) * smoothstep(.79, 1.4, size)
				rig.position.y -= crouch * size
				rise -= crouch
				_parts.Brush.rotation.x = .15 * cos(phase * 3.7) + .17 * hind + .18 * hit
				_parts.Brush.rotation.y = .24 * sin(phase * 3.7) - hind * .21 + _brush.y
				var glance := .18 * sin(phase * 1.9) * (1. - motion) - .11 * gait
				_parts.Snout.rotation.y = glance * (1. - lock_on) * (1. - _brace) * (1. - _howl)
				_parts.Snout.rotation.x = (
					.059 * sin(phase * 3) + .45 * hit - .044 * gait - .11 * flinch - .81 * _howl
				)
				if actor.actor_id == "vault_yew":
					_parts.Snout.rotation.x += .231 + .195 * _opening
				if actor.actor_id == "vault_dawn":
					_parts.Snout.rotation.x -= .124 + .113 * _opening
				# Hunting ears track independently, flatten against the skull
				# in a rush, and relax while the jaw closes around a bite.
				var prick := pow(maxf(0., sin(phase * 2.7)), 16.)
				if _sag > .001:
					body.rotation.x += .076 * _sag
					_parts.Snout.rotation.x += (.31 + .027 * sin(phase * 5.)) * _sag
					_parts.Snout.rotation.z -= .145 * _sag
					_parts.Brush.rotation.x -= .23 * _sag
					_parts.Brush.rotation.y *= 1. - .82 * _sag
					prick *= 1. - _sag
				var pin := .26 * motion + .31 * hit + .08 * float(elite) + .53 * _sag + .66 * _brace + .56 * _howl
				var tension := maxf(.78 * _brace, smoothstep(.05, .83, hit + _opening * .85)) * (1. - _sag)
				_raise_lip(move_toward(_curl, tension, dt * (14. if tension > _curl else 5.)))
				var listen := -_brush.x * (1. - tension) * (1. - _sag)
				_parts.PinnaL.rotation = Vector3(
					-pin, .14 * prick + clampf(listen, -.19, .055), .25 * prick + .19 * hit
				)
				_parts.PinnaR.rotation = Vector3(
					-pin, -.14 * prick + clampf(listen, -.055, .19), -.18 * hit + .095 * sin(phase * 3.3)
				)
				_parts.Jaw.rotation.x = (
					.068
					+ .055 * sin(phase * 4.7)
					+ motion * .12
					+ _opening * (.44 + .12 * effort)
					+ .43 * smoothstep(.16, .96, _howl)
					- .09 * hit
				)
				body.quaternion = _tilt * body.quaternion
				_bite_height(actor, hit, size, dt)
				_wolf_step(actor, dt, distance, motion, reach, contact, rise, false)
				rig.position.y += size * _bound * minf(.34, 1.4 * _rush_duration * _rush_duration)
			else:
				var glance := sin(phase * 1.97) * .22 + .07 * sin(phase * 4.)
				var brace := .07 if elite else 0.
				if actor.actor_id == "vault_elm":
					brace = .123 + .074 * sin(phase * 2.)
				body.rotation.x = .091 * motion + .21 * hit - .13 * flinch - .12 * _opening + brace
				body.rotation.y += .36 * _opening - .19 * hit - .24 * flinch
				_parts.Cowl.rotation = Vector3(
					.035 * sin(phase * 3.) - .14 * hit + .17 * flinch - brace,
					glance * (1. - motion) + .2 * hit - .07 * gait,
					-.065 * gait + .28 * flinch
				)
				_parts.HandR.rotation.y = .49 * _opening - .26 * hit
				_parts.HandL.rotation.y = -.26 * _opening + .12 * hit
				body.rotation.z = .084 * gait + .042 * sin(phase * 2.3) + .116 * hit
				_parts.HandL.rotation.z = -.17 - .24 * hit - .43 * flinch
				_parts.HandR.rotation.z = .17 + .32 * hit
				_parts.HandL.rotation.x = .5 * gait - hit
				# The fist winds back toward the shoulder, then straightens
				# through contact while the free arm counterbalances.
				var pump := sin(angle - .33) * motion
				_parts.HandR.rotation.x = -.48 * gait - hit * 1.29 + .34 * _opening
				_parts.ElbowR.rotation = Vector3(
					-.23 - .52 * flinch + .18 * pump - .68 * _opening + .38 * hit, 0., 0.
				)
				_parts.ElbowL.rotation.x = -.18 - .19 * pump - .37 * _opening + .24 * hit
				var aim := 0.
				if actor.throwing:
					_throw(body, actor.attack, actor.THROW_PEAK)
				else:
					if _bow and _aiming:
						aim = _aim_crossbow(body)
					elif _spell != Vector2.ZERO:
						_rockfall(body)
					if _hoist != Vector2.ZERO:
						_pull_hoist(body)
					if _bell != Vector3.ZERO:
						_ring_bell(body)
				if stagger > 0.:
					body.rotation.x += .17 * stagger
					body.rotation.z -= .09 * stagger
					_parts.Cowl.rotation.x += .32 * stagger
					_parts.Cowl.rotation.z -= .18 * stagger
					_parts.HandL.rotation.x -= .31 * stagger
					_parts.HandR.rotation.x -= .24 * stagger
					_parts.ElbowL.rotation.x -= .19 * stagger
				if _bow:
					_pose_crossbow(aim)
				_parts.Chin.rotation.x = (
					.062 + .045 * sin(phase * 3.4) + .34 * _opening + .12 * flinch
				)
				body.quaternion = Quaternion.IDENTITY.slerp(_tilt, .55) * body.quaternion
				if _flat_deck and _frame.origin.y > 0.:
					var low := minf(_grade(Vector3.LEFT * .19), _grade(Vector3.RIGHT * .19))
					var settle := clampf(low * .5, -.07, 0.)
					rig.position.y += settle * size
					rise += settle
				_paw(_parts.ForeL, 0., reach, contact, rise, motion, .44)
				_paw(_parts.ForeR, .5, reach, contact, rise, motion, .44)
				for bend in _bends:
					bend.flex()
		"archivist":
			# Draw up over the book, pitch forward, then trail the arms.
			rig.position.y = .265 + .112 * sin(phase * 2) - hit * .115 + flinch * .23
			rig.position.y += .084 * _opening + .07 * motion
			# When the enlarged guardian confronts a hero at melee range,
			# drift back over the tentacles to clear the open book. The
			# ring, ground mark and authoritative position stay fixed.
			var crowded := 0.
			if actor.facing_target and actor._rest_scale.y > 1.3:
				var offset: Vector3 = actor.aim - actor.position
				crowded = 1. - smoothstep(1.25, 2.38, Vector2(offset.x, offset.z).length())
			_recede = lerpf(_recede, crowded, 1. - exp(-dt * 6.))
			rig.position.z -= .19 * _opening + .64 * _recede * (1. - hit)
			rig.position.y += .16 * _recede
			body.rotation.x = .11 * hit + .033 * sin(phase * 1.47) + .064 * motion
			body.rotation.z = .045 * cos(phase * 1.47) - .097 * _draft
			_parts.Orbit.rotation.y = phase * .85 + hit + effort * .38 * sin(phase * 4.)
			# The moving astrolabe lens sweeps across a page, snaps back
			# to the attacker and contracts as power accumulates.
			_parts.Iris.rotation = Vector3(
				.065 * cos(phase * 2.3) - .094 * hit,
				.16 * sin(phase * 1.7) * (1. - hit),
				.19 * sin(phase * 2.) + .48 * _opening
			)
			_parts.Iris.scale.y = 1. - .27 * _opening - .18 * flinch
			body.rotation.y = .21 * hit - .17 * _opening
			for i in 8:
				var a := TAU * (i + .5) / 8
				var lift := (
					.29 * sin(phase * 3. + a * 2.)
					+ .12 * cos(phase * 4. + a)
					+ (.62 + .17 * sin(a)) * hit
					+ .5 * flinch * cos(a)
					- _opening * (.18 + effort * .15)
				)
				# Keep the forward pair below the open codex. The arm beside
				# the book uncoils to the side instead of through its pages.
				var spread := .066 * sin(phase * 2. + a) + .086 * _draft * cos(a)
				if i in [1, 2]:
					spread += (.34 if i == 1 else -.19) * (1. + .28 * hit)
					lift = clampf(lift * .47, -.23, .29)
				elif i == 0:
					lift = minf(lift, .55)
					spread += .18 * hit
				var pivot: Node3D = _parts["Arm%d" % i]
				pivot.basis = Basis(Vector3.UP, spread) * Basis(Vector3(-sin(a), 0, cos(a)), lift)
				_arms[i].flex(i, a, phase, _opening, hit, flinch)
		"boss":
			# Hold a low hover, banking into a thrust after drawing back.
			rig.position.y = .282 + .1 * sin(phase * 2.8) - .115 * hit + .044 * cos(phase * 8.)
			rig.position.y += .074 * _opening + .09 * absf(_draft)
			rig.position.z -= .23 * _opening
			body.rotation.z = .069 * sin(phase * 2.8) - .126 * _draft
			body.rotation.y = .087 * cos(phase * 2.3) * (1. - motion) - .12 * _opening
			body.rotation.x = .12 * hit + .028 * sin(phase * 2.8)
			var flutter := .18 * sin(phase * 11.) + .37 * _opening + .19 * flinch
			_parts.PalpusL.rotation = Vector3(-.21 * hit, .11 * motion, -.23 - flutter)
			_parts.PalpusR.rotation = Vector3(
				-.20 * hit, .08 * motion, .23 + flutter + .071 * sin(phase * 6.)
			)
			var sweep := sin(phase * 8) * .72 + .15 * sin(phase * 16. + .5) - .25 * hit
			var lift := cos(phase * 8) * .16 + .32 * hit + .085 + .13 * flinch
			_parts.WingL.rotation = Vector3(0, sweep, -lift)
			_parts.WingR.rotation = Vector3(0, -sweep, lift)
			# Lower fans trail each stroke with more flex while enraged.
			var drag := .38 * flinch + .22 * cos(phase * 8.) + _opening * .31
			var curl := .16 * sin(phase * 8. - .45) - .27 * hit + effort * .09
			_parts.HindwingL.rotation = Vector3(curl, sweep - drag, -lift - curl)
			_parts.HindwingR.rotation = Vector3(curl, -sweep + drag, lift + curl)
	if _airborne:
		# Fly in the local tangent plane, including the forward displacement
		# of a dive. Rotate about the shadow rather than the centre of mass.
		var surface: Basis = actor.shadow.basis
		var up := Vector3(-surface.x.y, 1., -surface.z.y).normalized()
		var bank := Quaternion(Vector3.UP, up)
		rig.quaternion = bank * rig.quaternion
		rig.position = bank * Vector3(0., rig.position.y * actor._rest_scale.y, rig.position.z)
	_contact.project(actor)


# The actor already samples the grade spanning its shadow. Use that for
# posture, then place each foot on its own side of the ramp/deck joint.
func _seat_kiln(actor: Node3D, lift: float) -> void:
	var joint: Basis = actor.body.basis
	var undo: Vector3 = actor._rest_scale / actor.rig.scale
	actor.kiln_shell.basis = joint.inverse() * Basis.from_scale(undo) * joint
	actor.kiln_shell.position = joint.inverse() * (Vector3.UP * lift * undo.y)


func _read_ground(actor: Node3D) -> void:
	var plane: Basis = actor.shadow.basis
	_slope = Vector3(plane.x.y, 0., plane.z.y)
	_tilt = Quaternion(Vector3.UP, (Vector3.UP - _slope).normalized())
	_footing = actor.ground
	_flat_deck = _footing != null and _footing.grade(actor.position) == null
	if _footing or not _pads.is_empty():
		_frame = actor.transform.scaled_local(actor._rest_scale)


func _grade(point: Vector3) -> float:
	point.z += _plant
	if not _footing:
		return _slope.dot(point)
	var at := _frame * point
	return (_footing.resident_height(at) - _frame.origin.y) / _frame.basis.y.length()


func _bite_height(actor: Node3D, hit: float, size: float, dt: float) -> void:
	_lunge_lift = clampf(_plant / .28, 0., 1.)
	if hit <= 0. or not actor._melee_lunge:
		_bite_adjustment = Vector2.ZERO
		return
	var target: Node3D = actor.melee_recipient
	var head: Node3D = _parts.Snout
	if is_instance_valid(target) and target.is_visible_in_tree() and "anchor_height" in target:
		var offset := actor.to_local(target.global_position)
		if offset.length_squared() <= 3.5 * 3.5:
			var jaw: Node3D = _parts.Jaw
			var tip := actor.to_local(jaw.to_global(Vector3(0., 0., .29)))
			var pivot := actor.to_local(head.global_position)
			var arm := Vector2(tip.z - pivot.z, tip.y - pivot.y)
			var height: float = offset.y + target.anchor_height * .41
			var fall := (pivot.y - height) / size
			height += smoothstep(.40, .60, fall) * target.anchor_height * .093
			var angle := asin(clampf((height - pivot.y) / maxf(.01, arm.length()), -.9, .9))
			var pitch := clampf(arm.angle() - angle, -.78, .46)
			var depth := pivot.z + arm.rotated(-pitch).x
			var travel := clampf(Vector2(offset.x, offset.z).length() - .24 - depth, -.16, .155 * size)
			_bite_adjustment = _bite_adjustment.lerp(Vector2(pitch, travel), 1. - exp(-dt * 28.))
	var weight := smoothstep(0., .96, hit)
	head.rotation.x += _bite_adjustment.x * weight
	var push := _bite_adjustment.y * weight
	actor.rig.position.z += push
	_plant += push / size


func _wolf_step(
	actor: Node3D, dt: float, distance: float, motion: float,
	reach: float, contact: float, rise: float, defer_pose: bool
) -> void:
	var yaw := angle_difference(_paw_heading, actor.rotation.y) / maxf(dt, .001)
	_turn_rate = lerpf(_turn_rate, clampf(yaw, -2., 2.) if _tracking else 0., 1. - exp(-dt * 13.))
	_paw_heading = actor.rotation.y
	_paw_step = lerpf(7.4, 9.6, absf(_pivot)) * dt * actor._rest_scale.y
	_paw_inverse = _frame.affine_inverse()
	if _air_pose > 0.:
		var offset: Vector3 = _paw_inverse.basis * (actor.goal - actor.position)
		_landing_lead = clampf(offset.z, 0., .38)
	if distance > .0001 or absf(_pivot) > .04 or (absf(_plant) > .001 and not actor._melee_lunge) or not _tracking:
		_braking = 0.
	else:
		_braking += dt
		if _air_pose > 0. and _rush_time - _rush_duration >= .16:
			_braking = maxf(_braking, .28)
	if motion < .0001 or (motion < .04 and _braking == 0.):
		_tracking = false
		if defer_pose:
			return
	for mark in _tracks:
		_paw(mark.joint, mark.phase, reach, contact, rise, motion, .69, defer_pose, mark)
		if not defer_pose:
			mark.flex()
	_tracking = motion >= .04 or (_tracking and _braking > 0.)


func _settle_boot(side: int) -> Vector4:
	if _braking >= _second_step + .13:
		return Vector4.ZERO
	var start := _footfalls[side]
	if side != _first_boot:
		var landing := 1. - smoothstep(0., .05, _braking)
		start.y *= landing
		start.w *= landing
	var u := clampf((_braking - (0. if side == _first_boot else _second_step)) / .13, 0., 1.)
	var pose := start * (1. - smoothstep(.1, .9, u))
	var length := Vector2(start.x, start.z).length()
	pose.y += maxf(0., .065 * smoothstep(.005, .10, length) - start.y * .5) * sin(PI * u)
	return pose


func _turn_boots(turn: float, dt: float, motion: float, braced: bool) -> void:
	if dt <= 0.:
		return
	if braced or motion > .2:
		_boot_yaw = _boot_yaw.move_toward(Vector2.ZERO, dt * 8.)
		_boot_lift = _boot_lift.move_toward(Vector2.ZERO, dt * .86)
		_swing_boot = -1
		return
	if _swing_boot < 0 and _boot_yaw == Vector2.ZERO and absf(turn) < .35 * dt:
		return
	var steps := clampi(ceili(dt * 60.), 1, 12)
	for i in steps:
		_pivot_boot(turn / steps, dt / steps)


func _pivot_boot(turn: float, dt: float) -> void:
	_boot_yaw -= Vector2.ONE * turn
	if _swing_boot < 0:
		if absf(turn) < .35 * dt and _boot_yaw.length() < .065:
			_boot_yaw = _boot_yaw.move_toward(Vector2.ZERO, dt * 1.6)
			return
		_swing_boot = 0 if absf(_boot_yaw.x) > absf(_boot_yaw.y) else 1
		if is_equal_approx(absf(_boot_yaw.x), absf(_boot_yaw.y)):
			_swing_boot = 0 if turn > 0. else 1
		_swing_time = 0.
		_swing_height = .078 * smoothstep(0., .56, absf(_boot_yaw[_swing_boot]) + .09 * absf(turn) / dt)
	var duration := .1
	var prior := smoothstep(0., duration, _swing_time)
	_swing_time = minf(duration, _swing_time + dt)
	var weight := (smoothstep(0., duration, _swing_time) - prior) / maxf(.000001, 1. - prior)
	var lead := clampf(turn / dt * (duration - _swing_time + .038), -.84, .84)
	_boot_yaw[_swing_boot] = lerpf(_boot_yaw[_swing_boot], lead, weight)
	_boot_lift[_swing_boot] = _swing_height * sin(PI * _swing_time / duration)
	if _swing_time >= duration - .00001:
		_boot_lift[_swing_boot] = 0.
		_swing_boot = -1


func _paw(
	part: Node3D,
	offset: float,
	reach: float,
	contact: float,
	rise: float,
	motion: float,
	height: float,
	defer_pose := false,
	mark: PawTrack = null
) -> void:
	if mark and _pivot * mark.side * mark.direction > 0.:
		contact = lerpf(contact, .43, absf(_pivot))
	var t := fposmod(_cycle + offset, 1.)
	var swing := clampf((t - contact) / (1. - contact), 0., 1.)
	var travel := (.5 - minf(t / contact, 1.) + smoothstep(0., 1., swing)) * reach * motion
	var lift := sin(PI * swing) * sin(PI * swing) * motion * (.062 + .066 * _running)
	var pad: Node3D = mark.pad if mark else null
	var anchor := mark.anchor if mark else Vector3.DOWN * height
	var back := mark != null and mark.direction < 0.
	var hold := _plant < 0. and (_rushing or _finishing_rush)
	var brace := _plant * (1. if back or not pad or hold else .29)
	var stride := _travel * travel
	if not mark:
		var roll := .39 * sin(TAU * swing) * motion * sin(PI * swing)
		var side := 0 if part == _parts.ForeL else 1
		var pose := Vector4(stride.x, lift, stride.z, roll)
		if _braking > 0.:
			pose = _settle_boot(side)
		else:
			if _restart_time < .08:
				pose = _restart_pose[side].lerp(pose, smoothstep(0., .08, _restart_time))
			_footfalls[side] = pose
		if defer_pose:
			return
		var boot_shift := Vector3(pose.x, pose.y - rise, pose.z - _plant)
		var push := clampf(_plant / .19, 0., 1.)
		if side == (_first_boot if _braking > 0. and _braking < _second_step else 0):
			boot_shift.y = maxf(boot_shift.y, .068 * sin(PI * push) - rise)
			boot_shift.z += .84 * _plant
		else:
			var heel := .35 * push
			var toe := Vector3(0., -.115, .216)
			boot_shift += toe - toe.rotated(Vector3.RIGHT, heel)
			pose.w += heel
		_boot(part.get_parent() as Node3D, part, boot_shift, pose.w)
		return
	var bite_lift := .06 * sin(PI * _lunge_lift) if not back else 0.
	lift += bite_lift
	if pad and _pivot != 0.:
		var arc := Vector3.UP.cross(part.position + anchor) * signf(_pivot)
		stride = stride.lerp(arc * (travel * contact * PIVOT_ARC / reach), absf(_pivot))
	var shift := Vector3(stride.x, -rise + lift, stride.z - brace)
	var yaw := 0.
	var curl := lerpf(.66, .18, absf(_pivot)) * sin(TAU * swing) * motion * sin(PI * swing)
	if pad:
		shift.y += maxf(0., .094 * (cos(curl) - 1.) + .105 * sin(curl) - lift)
	if _braking > 0. and _tracking:
		if not mark.stop.is_finite():
			mark.stop = mark.last
			mark.released = true
			mark.offset = Vector3.ZERO
			mark.yaw = 0.
		var remaining: Vector3 = _paw_inverse * mark.stop - mark.chest - part.position - anchor
		remaining.y = 0.
		var first_pair := fposmod(_cycle - .0345, 1.) >= .5
		var early := first_pair == (offset <= 0.)
		var u := clampf((_braking - (0. if early else .13)) / .14, 0., 1.)
		var weight := 1. - smoothstep(.08, .92, u)
		shift = remaining * weight
		shift.z -= brace
		shift.y = -rise + bite_lift + mark.lift * weight + .083 * sin(PI * u) * smoothstep(0., .048, remaining.length())
		curl = mark.curl * weight
		yaw = mark.turn * weight
		mark.last = _frame * (mark.base + shift + Vector3.BACK * _plant)
	elif pad and motion >= .04:
		var side := mark.side
		var inside := _turn_rate * side * mark.direction
		var spread := lerpf(minf(.18, .24 * maxf(0., inside)), .043, absf(_pivot)) * motion
		shift.x += side * spread * (smoothstep(.06, .86, swing) if swing > 0. else 1.)
		var point := mark.base + shift + Vector3.BACK * _plant
		var world := _frame * point
		if not _tracking:
			mark.last = world
			mark.offset = Vector3.ZERO
			mark.yaw = 0.
			mark.released = true
		mark.stop = Vector3.INF
		var planting: bool = swing <= 0. and mark.released
		if swing <= 0.:
			if planting:
				mark.at = world
				mark.heading = _paw_heading
			var delta: Vector3 = _paw_inverse * mark.at - point
			delta.y = 0.
			mark.offset = delta.limit_length(.32 + absf(mark.chest.z) * .14)
			mark.yaw = clampf(angle_difference(_paw_heading, mark.heading), -.6, .6)
		mark.released = swing > 0.
		var grip := smoothstep(.04, .83, motion) * (1. - smoothstep(0., 1., swing))
		if not back:
			grip *= 1. - smoothstep(.0, .28, maxf(0., _plant))
		var aim: Vector3 = world + _frame.basis * mark.offset * grip
		var previous: Vector3 = mark.last
		previous.y = aim.y
		if previous.distance_squared_to(aim) < 1.44 and _paw_step > 0.:
			aim = previous.move_toward(aim, _paw_step)
		var lateral := (_paw_inverse * aim).x * side
		if lateral < .09:
			aim += _frame.basis.x * side * (.09 - lateral)
			shift.y += .083 * smoothstep(0., .17, .09 - lateral)
		if planting:
			mark.at = aim
		mark.last = aim
		shift += _paw_inverse.basis * (aim - world)
		yaw = mark.yaw * grip
		mark.lift = shift.y + rise
		mark.curl = curl
		mark.turn = yaw
	if _air_pose > 0.:
		var touchdown := _rush_time - _rush_duration
		var delay := .019 * mark.side
		var spread := (-.36 if back else .49) + .055 * mark.side
		var tuck := (.12 if back else .16) + .028 * mark.side
		var reach_out := smoothstep(-.13, -.045, touchdown)
		var landing := smoothstep(-.02, .129 + delay, touchdown)
		var ahead := lerpf(spread * _extension, _landing_lead, reach_out)
		var pad_height := tuck * _bound - .10 * _extension
		if back:
			ahead = lerpf(spread * _rush_weight, 0., landing) * smoothstep(.12, .63, _rush_time / _rush_duration)
			pad_height += .16 * reach_out * (1. - landing) * _rush_weight
		else:
			pad_height = lerpf(pad_height, .025 * (1. - smoothstep(-.055, .013 + delay, touchdown)), reach_out)
		shift = shift.lerp(Vector3(0., pad_height - rise, ahead - _plant), _air_pose)
		curl = lerpf(curl, (.58 if back else -.48) * _extension * (1. - reach_out), _air_pose)
		yaw *= 1. - _air_pose
		mark.last = _frame * (mark.base + shift + Vector3.BACK * _plant)
		mark.lift = shift.y + rise
		mark.turn = yaw
		mark.curl = curl
		mark.released = true
		mark.offset = Vector3.ZERO
		mark.yaw = 0.
	if defer_pose:
		return
	var body := part.get_parent() as Node3D
	var stance := Basis(_tilt) * Basis(Vector3.UP, yaw)
	var support := mark.base + shift
	if _footing:
		var sole := stance * Vector3(0., -.094, .075)
		shift.y += _grade(support + sole) - (sole.y + .094)
	else:
		shift.y += _grade(support)
	var goal := anchor + shift
	var local := body.basis.inverse() * (goal + part.position) - part.position
	# Only the long axis stretches. Preserve the fixed pad offset on Z.
	var span := sqrt(maxf(.0, local.length_squared() - anchor.z * anchor.z))
	part.scale.y = clampf(span / absf(anchor.y), .73, 1.25)
	part.quaternion = Quaternion((anchor * part.scale).normalized(), local.normalized())
	if pad:
		# Keep all four toes level through stance, then curl them off the ground.
		stance *= Basis(Vector3.RIGHT, curl)
		pad.basis = (body.basis * part.basis).inverse() * stance


# Intersect the two link lengths with the target ankle in hip space.
# The bend follows the body heading, while the sole stays level through
# weight transfer. Knees do not rely on an upright or unrotated torso.
func _boot(body: Node3D, hip: Node3D, shift: Vector3, roll: float) -> void:
	var knee: Node3D = _knees[hip]
	var shoe: Node3D = _boots[hip]
	var side := 0 if hip == _parts.ForeL else 1
	var yaw := _boot_yaw[side]
	var rest := hip.position + knee.position + shoe.position
	var goal := (body.position + rest).rotated(Vector3.UP, yaw) - body.position + shift
	goal.y += _boot_lift[side]
	var ankle := body.position + goal
	var support := _grade(ankle)
	if _flat_deck:
		var forward := Vector3.BACK.rotated(Vector3.UP, yaw)
		var heel := _grade(ankle - forward * .056)
		var toe := _grade(ankle + forward * .16)
		var pitch := clampf(atan2(heel - toe, .216), -.3, .3)
		roll += pitch
		if pitch != 0.:
			var rotation := Basis(Vector3.UP, yaw) * Basis(Vector3.RIGHT, pitch)
			support = -INF
			for z in [-.056, .056, .16]:
				var sole := rotation * Vector3(0., -.115, z)
				support = maxf(support, _grade(ankle + sole) - (sole.y + .115))
	goal.y += support
	var end := body.basis.inverse() * goal - hip.position
	var axis := end.normalized()
	var a := knee.position.length()
	var b := shoe.position.length()
	var length := clampf(end.length(), absf(a - b) + .001, a + b - .001)
	var span := (a * a - b * b + length * length) / (2. * length)
	var bend := Vector3(signf(hip.position.x) * .144, 0., 1.)
	var out := bend.slide(axis).normalized()
	var joint := axis * span + out * sqrt(maxf(0., a * a - span * span))
	hip.quaternion = Quaternion(knee.position.normalized(), joint.normalized())
	var local := hip.basis.inverse() * (axis * length - joint)
	knee.quaternion = Quaternion(shoe.position.normalized(), local.normalized())
	shoe.quaternion = (
		(body.quaternion * hip.quaternion * knee.quaternion).inverse()
		* _tilt
		* Quaternion(Vector3.UP, yaw)
		* Quaternion(Vector3.RIGHT, roll)
	)


# Blend from the exact pose at defeat. Each joint follows its own delay
# so the impact wave travels from load-bearing limbs to loose extremities.
func _slump(joint: Node3D, rest: Vector3, amount: float) -> void:
	if not _loosened.has(joint):
		_loosened[joint] = joint.transform
	var old: Transform3D = _loosened[joint]
	joint.quaternion = old.basis.get_rotation_quaternion().slerp(
		Quaternion.from_euler(rest), amount
	)
	joint.scale = old.basis.get_scale().lerp(Vector3.ONE, amount)


func revive(rig: Node3D, size: Vector3) -> void:
	if _stroke_lag != 0.:
		_stroke_lag = 0.
		_flex_wrists(0.)
	_brush = Vector2.ZERO
	_open_glove(0.)
	_sag = 0.
	_hop_height = 0.
	_hop_offset = Vector3.ZERO
	_spell = Vector2.ZERO
	_spell_goal = Vector2.ZERO
	_aiming = false
	_reloading = 0.
	if _bow:
		_pose_crossbow(0.)
	_hoist = Vector2.ZERO
	_hoist_goal = Vector2.ZERO
	_bell = Vector3.ZERO
	_bell_goal = Vector3.ZERO
	_vent = Vector2.ZERO
	_vent_goal = Vector2.ZERO
	_brace = 0.
	_brace_goal = 0.
	_howl = 0.
	_howl_goal = 0.
	_rush_time = -1.
	_bound = 0.
	_extension = 0.
	_air_pose = 0.
	_compression = 0.
	_landing_lead = 0.
	_rushing = false
	_finishing_rush = false
	_climb = 0.
	_fold = 0.
	_climb_goal = 0.
	_fold_goal = 0.
	_cry_goal = 0.
	_cry = 0.
	stun_left = 0.
	_restart_time = .08
	_second_step = .122
	_footfalls.fill(Vector4.ZERO)
	_boot_yaw = Vector2.ZERO
	_boot_lift = Vector2.ZERO
	_swing_boot = -1
	_tracking = false
	_braking = 0.
	_recede = 0.
	_effort = -1.
	for node in _surfaces:
		if is_instance_valid(node):
			node.material_override = _surfaces[node]
	_surfaces.clear()
	if _footprint:
		rig.get_parent().shadow.transform = _footprint.shadow
		_footprint = null
	for joint in _loosened:
		joint.transform = _loosened[joint]
	_loosened.clear()
	if _parts.has("Mandible"):
		_parts.Mandible.rotation.x = 0.
	for bend in _bends:
		bend.flex()
	for mark in _tracks:
		mark.flex()
	for arm in _arms:
		arm.settle(1.)
	_opening = 0.
	_last_hit = 0.
	_running = 0.
	_draft = 0.
	_steer = 0.
	if _native:
		_native.reset()
	if _guardian:
		_guardian.reset()
	_fall = 0.
	_close_eyes(0.)
	_raise_lip(0.)
	rig.transform = Transform3D(Basis.from_scale(size), Vector3.ZERO)


func fall(actor: Node3D, dt: float) -> bool:
	_open_glove(move_toward(_release, 0., dt * 7.))
	var rig: Node3D = actor.rig
	if _fall == 0.:
		_start = rig.transform
		_footprint = FOOTPRINT.new(actor)
	# Stay on the last grounded pose until the server clears this drop.
	# No repeated joint evaluation or material swaps while resting.
	var holding: bool = actor.loot_id != ""
	if holding and _fall >= .70:
		return false
	var duration := 1.12 if actor.kind in ["boss", "archivist"] else .86
	_fall = minf(.70 if holding else 1., _fall + dt / duration)
	_close_eyes(maxf(_lid, smoothstep(.025, .26, _fall)))
	var impact := smoothstep(.06, .57, _fall)
	var settle := smoothstep(.70, 1., _fall)
	# The landing pose is still once the dissolve begins.
	if not _surfaces.is_empty():
		_fade(actor, settle)
		return _fall >= 1.
	var arc := sin(PI * impact)
	var dip := 0.
	var size: Vector3 = actor._rest_scale
	var scale_progress := impact
	var end := Vector3.ZERO
	var lift := .0
	var trail := smoothstep(.21, .61, _fall)
	var buckle := smoothstep(.015, .43, _fall)
	var bounce := sin(PI * smoothstep(.51, .68, _fall))
	var final_z := -.22
	var body: Node3D = actor.body
	actor.shadow.material_override.set_shader_parameter(&"support", 1. - buckle)
	match actor.kind:
		"reef_mantis", "kiln_newt":
			lift = -.185 if actor.kind == "reef_mantis" else -.085
			end = Vector3(.015, -.12, -.035)
			_slump(body, Vector3.ZERO, buckle)
			_native.fall(buckle, trail, _slump)
		"lockjaw", "tollkeeper":
			var croc: bool = actor.kind == "lockjaw"
			# Rock off the lead foot, then roll back onto the belly or shell.
			end = (
				Vector3(.008 - .12 * arc, -.34, -.002 - .11 * arc)
				if croc
				else Vector3(.012, .29, .001 + .077 * arc)
			)
			lift = -.012 if croc else -.137
			dip = (.026 if croc else .136) * arc
			_slump(body, Vector3.ZERO, buckle)
			_guardian.fall(croc, buckle, trail, _slump)
		"wolf":
			end = Vector3(.025, 0, 1.61)
			lift = .404
			dip = .16 * sin(PI * smoothstep(.195, .58, _fall)) - .019 * arc
			_slump(body, Vector3(.1, .04, 0), buckle)
			_slump(_parts.ForeL, Vector3(.96, 0, .14), buckle)
			_slump(_parts.ForeR, Vector3(-.52, .2, .18), trail)
			_slump(_parts.HindL, Vector3(-.44, 0, .09), buckle)
			_slump(_parts.HindR, Vector3(-.12, 0, .22), trail)
			for mark in _tracks:
				mark.flex()
			_slump(_parts.Brush, Vector3(-.17, -.05, 0.), trail)
			_slump(_parts.Snout, Vector3(.31, -.18, .13), trail)
			_slump(_parts.Jaw, Vector3(.042, 0, 0), trail)
			_raise_lip(move_toward(_curl, 0., dt * 5.))
			_slump(_parts.PinnaL, Vector3(-.47, .08, .36), trail)
			_slump(_parts.PinnaR, Vector3(-.51, -.08, -.32), trail)
			for pad in _pads.values():
				_slump(pad, Vector3(.31, 0, 0), buckle)
		"goblin":
			end = Vector3(-1.57, 0, .09)
			lift = .418
			dip = .177 * sin(PI * smoothstep(.088, .555, _fall))
			final_z = .16
			_slump(body, Vector3(-.112, 0., 0.), buckle)
			_slump(_parts.ForeL, Vector3(.56, 0, -.31), buckle)
			_slump(_parts.ForeR, Vector3(.29, 0, .19), impact)
			for hip in _knees:
				var left: bool = hip == _parts.ForeL
				_slump(_knees[hip], Vector3(.42 if left else .11, 0., 0.), trail)
				_slump(_boots[hip], Vector3(-.19 if left else .13, 0., 0.), trail)
			_slump(_parts.HandL, Vector3(-.07, 0., -.61), trail)
			_slump(_parts.HandR, Vector3(.01, 0., .89), trail)
			_slump(_parts.ElbowL, Vector3(-.38, 0, 0), impact)
			_slump(_parts.ElbowR, Vector3(-.17, 0, 0), trail)
			for bend in _bends:
				bend.flex()
			_slump(_parts.Cowl, Vector3(-.16, .31, 0.), trail)
		"slime":
			# Flow out on contact. The crown sinks after the rim, then
			# recoils once before the puddle spreads to its resting width.
			var drop := smoothstep(.135, .425, _fall)
			var surge := sin(PI * smoothstep(.423, .665, _fall))
			var spill := smoothstep(.435, .692, _fall)
			var depth := 1. - .83 * drop + .27 * surge + .06 * spill
			var wide := 1. + .42 * drop - .27 * surge - .085 * spill
			scale_progress = drop
			size *= Vector3(wide, depth, wide - .085 * surge)
			_slump(_parts.Fronds, Vector3(.88 - .51 * surge, .24, -.32 * surge), trail)
			_slump(_parts.PalpL, Vector3(-.16, -.44, -.08), buckle)
			_slump(_parts.PalpR, Vector3(-.19, .38, .08), trail)
		"bat":
			# One wing stalls. The outer wrist catches the ground first,
			# then both wrists and the muzzle take the weight.
			_flex_wrists(_stroke_lag * (1. - buckle))
			var stall := sin(PI * smoothstep(.055, .51, _fall))
			var slap := sin(PI * smoothstep(.49, .675, _fall))
			end = Vector3(1.53 - .1 * slap, -.21 + .05 * stall, .02 + .52 * stall)
			final_z = -.85
			lift = .276
			_slump(body, Vector3.ZERO, buckle)
			body.position = _loosened[body].origin.lerp(Vector3.ZERO, buckle)
			_slump(_parts.WingL, Vector3(.2 + .134 * slap, .1, -.64 + .98 * stall), buckle)
			_slump(_parts.WingR, Vector3(.325, .125, .25 - .68 * slap), trail)
			_slump(_parts.Mandible, Vector3.ZERO, buckle)
			_slump(_parts.PinnaL, Vector3(-.41, 0, .05), impact)
			_slump(_parts.PinnaR, Vector3(-.61, 0, -.12), impact)
		"boss":
			end = Vector3(-1.37, -.11, .07)
			lift = .25
			final_z = .76
			_slump(body, Vector3.ZERO, buckle)
			_slump(_parts.PalpusL, Vector3(.51, 0., .09), impact)
			_slump(_parts.PalpusR, Vector3(.61, 0., -.14), trail)
			_slump(_parts.WingL, Vector3(.19, .53, .33), buckle)
			_slump(_parts.WingR, Vector3(.15, -.42, -.29), trail)
			_slump(_parts.HindwingL, Vector3(.08, .34, -.24), impact)
			_slump(_parts.HindwingR, Vector3(.08, -.20, .23), trail)
		"archivist":
			end = Vector3(-.12, .57, -.09)
			lift = -.534
			dip = -.161 * sin(PI * smoothstep(.15, .595, _fall))
			_slump(body, Vector3.ZERO, buckle)
			_slump(_parts.Iris, Vector3(.13, -.08, .63), buckle)
			_parts.Iris.scale.y *= 1. - .92 * impact
			_slump(_parts.Orbit, Vector3(.41, 1.46, .30), trail)
			for i in 8:
				var a := TAU * (i + .5) / 8
				_arms[i].settle(smoothstep(.0, .39, _fall))
				var curl := .62 if i not in [1, 2] else .5
				_slump(
					_parts["Arm%d" % i],
					Vector3(-sin(a) * curl, .1, cos(a) * curl),
					trail if i % 2 else buckle
				)
	var final := Vector3(0, lift * size.y, final_z * size.z)
	# Guardians and flyers already track the grade throughout the
	# fall. Other rigs roll onto the grade as they make contact.
	var normal := _footprint.normal
	var tilt := Quaternion(Vector3.UP, normal)
	var end_pose := Quaternion.from_euler(end)
	if _guardian or _native or _airborne:
		end_pose = tilt * end_pose
		final = tilt * final
		tilt = Quaternion.IDENTITY
	else:
		tilt = Quaternion.IDENTITY.slerp(tilt, impact)
	var settle_axis := normal if _guardian or _native or _airborne else Vector3.UP
	rig.quaternion = tilt * _start.basis.get_rotation_quaternion().slerp(end_pose, impact)
	rig.scale = _start.basis.get_scale().lerp(size, scale_progress)
	if actor.kiln_shell:
		_seat_kiln(actor, -.22 * scale_progress)
	rig.position = (
		tilt
		* (
			_start.origin.lerp(final, impact)
			+ settle_axis * (.036 * arc + .016 * bounce - dip) * size.y
		)
	)
	_footprint.follow(actor, _fall, impact, _airborne)
	if holding and _fall >= .70:
		# Lift the sparks clear of tall carapaces without marking the
		# bounding box of the entire rig (wings, tails or accessories).
		var torso: AABB = body.global_transform * body.get_aabb()
		actor.loot_lift = maxf(0., torso.end.y - actor.shadow.global_position.y - .37 * size.y)
		preload("res://field_hide.gd").mark(rig, true, true)
	if settle > 0.:
		_fade(actor, settle)
	return _fall >= 1.


# The original body keeps its size through impact. A short amber dissolve
# clears the remains without sinking a flying rig or shrinking an upright one.
func _fade(actor: Node3D, progress: float) -> void:
	if _surfaces.is_empty():
		if not _vanish:
			_vanish = ShaderMaterial.new()
			_vanish.shader = preload("res://field_release.gdshader")
		_vanish.set_shader_parameter("front", _footprint.release_plane(actor))
		for node: MeshInstance3D in actor.rig.find_children("*", "MeshInstance3D", true, false):
			_surfaces[node] = node.material_override
			node.material_override = _vanish
	_vanish.set_shader_parameter("progress", progress)
	actor.shadow.basis = _footprint.landed.scaled(Vector3.ONE * maxf(.005, 1. - progress))


# Recoil pulls in the siphons. The collector's dial winds up before
# release. Changes follow the same attack clock as the base creature.
func _crownwater(kit: Dictionary, t: float, hit: float, flinch: float, motion: float) -> void:
	for name: String in kit:
		var limb: Node3D = kit[name]
		var side := -1. if name.ends_with("L") else 1.
		if name == "Phase2" or name == "Phase3":
			var target := .5 if name == "Phase2" else 1.
			var unfurl := 1. - smoothstep(0., .5, absf(target - _effort))
			limb.scale.y = lerpf(.04, 1., unfurl)
		elif name.begins_with("Siphon"):
			var reach := .21 * sin(t * 4.5 + side) + .67 * hit - .29 * _opening
			limb.rotation = Vector3(
				.1 * cos(t * 3.),
				-reach * side,
				side * (.19 + .21 * sin(t * 5. + side) - .15 * flinch + .29 * _opening)
			)
		elif name.begins_with("Harp"):
			var fold := .55 * hit + .18 * motion - .24 * _opening + .1 * sin(t * 4. + side)
			limb.rotation = Vector3(
				-fold, side * (.29 - .58 * _opening), -side * .12 * sin(t * 6.3)
			)
		elif name.begins_with("Valve"):
			limb.rotation.z = side * (.17 * sin(t * 3.1) - .24 * _opening + .45 * hit)
		elif name.begins_with("Crest"):
			limb.rotation.x = -.23 * motion - .42 * hit + .1 * sin(t * 3.2 + side)
		elif name == "Escapement":
			limb.rotation.z = .4 * t + .35 * sin(t * 3.7) - .82 * _opening + hit

extends Skeleton3D
## Field characters only. Keep the imported scene's pivot hierarchy intact for
## attire. Bone attachments supply the evaluated rigid-part transforms, while
## boots use two-point skinning around the ankle so the sole can remain flat.
const SIDES := ["L", "R"]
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
var _stride := 1.24
var _run := 0.0
var _direction := Vector3.BACK
var _swimmer := false
var _moved := false


func setup(rig: Node3D) -> void:
	if _rig:
		return
	_rig = rig
	_last = rig.global_position
	_time = (rig.get_instance_id() % 571) * 0.013
	var root := rig.find_child("Traveler", true, false) as Node3D
	if not root:
		return
	_swimmer = root.has_node("Tail")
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
	reset_bone_poses()
	skeleton_updated.connect(_apply)


func _bone(label: String, rest: Transform3D, parent: String) -> int:
	var index := get_bone_count()
	add_bone(label)
	_ids[label] = index
	if parent != "":
		set_bone_parent(index, _ids[parent])
	set_bone_rest(index, rest)
	return index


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
		if parent >= 0:
			t = get_bone_global_pose(parent).affine_inverse() * t
		_parts[i].transform = t


func _leg(thigh: Node3D, boot: MeshInstance3D, side: String) -> void:
	_hip = thigh.position.y
	var heel := -boot.mesh.get_aabb().position.y
	var ankle := Vector3.DOWN * (heel - 0.108)
	var foot := _bone("Sole" + side, Transform3D(Basis.IDENTITY, ankle), boot.name)
	var shin := int(_ids[boot.name])
	var binding := Skin.new()
	binding.add_bind(shin, Transform3D.IDENTITY)
	binding.add_bind(foot, Transform3D(Basis.IDENTITY, -ankle))
	var skin_mesh := ArrayMesh.new()
	for i in boot.mesh.get_surface_count():
		var surface := boot.mesh.surface_get_arrays(i)
		var vertices: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		var indices := PackedInt32Array()
		var weights := PackedFloat32Array()
		indices.resize(vertices.size() * 4)
		weights.resize(vertices.size() * 4)
		for j in vertices.size():
			var k := j * 4
			var bend := smoothstep(ankle.y, ankle.y + 0.094, vertices[j].y)
			indices[k + 1] = 1
			weights[k] = bend
			weights[k + 1] = 1.0 - bend
		surface[Mesh.ARRAY_BONES] = indices
		surface[Mesh.ARRAY_WEIGHTS] = weights
		skin_mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, surface)
		skin_mesh.surface_set_material(i, boot.get_active_material(i))
	var limb := MeshInstance3D.new()
	limb.name = "ArticulatedBoot" + side
	limb.mesh = skin_mesh
	limb.skin = binding
	limb.skeleton = NodePath("..")
	limb.custom_aabb = AABB(Vector3(-1, -0.25, -1.2), Vector3(2, 2, 2.4))
	add_child(limb)
	boot.hide()
	_legs.append(
		{
			"hip": thigh.position,
			"upper": boot.position,
			"lower": ankle,
			"thigh": _ids[thigh.name],
			"shin": shin,
			"foot": foot,
			"fixed": false,
			"anchor": Vector3.ZERO
		}
	)


func recoil(strength := 1.0) -> void:
	_hurt = clampf(strength, 0.0, 1.0)


func _rotation(label: String, angles: Vector3) -> void:
	set_bone_pose_rotation(_ids[label], Quaternion.from_euler(angles))


func _pace(dt: float, motion: float) -> void:
	var pose := _rig.global_transform
	var change := pose.origin - _last
	_last = pose.origin
	change.y = 0
	if change.length_squared() > 2.25:
		change = Vector3.ZERO
		for leg in _legs:
			leg.fixed = false
	var delta := pose.basis.inverse() * change
	if delta.length_squared() > 0.000001:
		_moved = true
	# Also supports a stationary turntable animation without world displacement.
	if not _moved:
		delta = Vector3.BACK * motion * dt * 2.15
	_velocity = _velocity.lerp(delta / maxf(dt, 0.001), 1 - exp(-dt * 13))
	var speed := _velocity.length()
	var weight := maxf(motion, smoothstep(0.05, 1.1, speed))
	_move = lerpf(_move, weight, 1 - exp(-dt * 18))
	if speed > 0.05:
		_direction = _velocity.normalized()
	_run = smoothstep(1.7, 4.2, speed)
	_contact = lerpf(0.5, 0.27, _run)
	_stride = lerpf(0.54, 0.71, _run) / _contact
	_phase = fposmod(_phase + minf(delta.length() / _stride, 0.23), 1.0)


func _foot_target(leg: Dictionary, index: int) -> Vector3:
	var t := fposmod(_phase + index * 0.5, 1)
	var swing := clampf((t - _contact) / (1 - _contact), 0, 1)
	var rise := sin(swing * PI)
	var reach := (0.5 - minf(t / _contact, 1.0) + smoothstep(0.0, 1.0, swing)) * _contact * _stride
	var p := Vector3(leg.hip.x, 0.114, 0.018) + _direction * reach * _move
	p.y += rise * rise * (0.154 + 0.171 * _run) * _move
	if t < _contact and _moved and _move > 0.67:
		if not leg.fixed:
			leg.fixed = true
			leg.anchor = _rig.to_global(p)
		p = _rig.to_local(leg.anchor)
		p.y = 0.114
	else:
		leg.fixed = false
	return p


func _anchor(leg: Dictionary, goal: Vector3, base: Transform3D, index: int) -> void:
	var hip: Vector3 = base * leg.hip
	var chain := goal - hip
	var a: float = leg.upper.length()
	var b: float = leg.lower.length()
	var length := clampf(chain.length(), absf(a - b) + 0.001, a + b - 0.0001)
	var axis := chain.normalized()
	var bend := (Vector3.BACK - axis * axis.z).normalized()
	var offset := (a * a - b * b + length * length) / (2 * length)
	var upper := axis * offset + bend * sqrt(maxf(0.0, a * a - offset * offset))
	var lower := axis * length - upper
	var thigh := Quaternion(leg.upper.normalized(), upper.normalized())
	var calf := Quaternion(leg.lower.normalized(), lower.normalized())
	var swing := clampf((fposmod(_phase + index * 0.5, 1) - _contact) / (1.0 - _contact), 0, 1)
	var roll := sin(swing * TAU) * sin(swing * PI) * 0.41 * _move
	var foot := Quaternion(Vector3.RIGHT, roll)
	set_bone_pose_rotation(leg.thigh, base.basis.get_rotation_quaternion().inverse() * thigh)
	set_bone_pose_rotation(leg.shin, thigh.inverse() * calf)
	set_bone_pose_rotation(leg.foot, calf.inverse() * foot)


func animate(
	dt: float, motion: float, hit: float, gathering: bool, magic: bool, carrying: bool
) -> void:
	if not _rig or _parts.is_empty():
		return
	_time += dt
	_pace(dt, motion)
	_work = lerpf(_work, 1.0 if gathering else 0.0, 1.0 - exp(-dt * 13))
	_hurt = move_toward(_hurt, 0.0, dt * 3.35)
	var breath := sin(_time * 2.47) + 0.12 * sin(_time * 4.94)
	var rest := (1.0 - _move) * (1.0 - _work) * (1.0 - hit)
	var shift := sin(_time * 1.11) * rest
	var beat := TAU * (_phase - _contact * 0.5)
	var stride := sin(beat) * _move
	var sway := cos(beat) * _move
	var attack := 0.0 if gathering else hit
	var reach := hit * _work
	var flinch := sin(_hurt * PI * 0.77)
	var lean := (
		_move * (0.069 + _run * 0.115)
		+ attack * 0.22
		+ _work * 0.57
		+ reach * 0.24
		- flinch * 0.31
		+ breath * 0.018
	)
	var twist := stride * 0.14 - attack * (0.18 if magic else 0.52) + reach * 0.21 + flinch * 0.17
	var roll := -0.048 * sway + flinch * 0.14 + shift * 0.023
	var drop := (
		0.032
		+ _move * (0.051 + 0.055 * cos(beat * 2))
		+ 0.19 * _work
		+ reach * 0.07
		+ attack * 0.067
		+ flinch * 0.096
	)
	var offset := Vector3(
		-0.051 * sway + 0.019 * shift, -drop, attack * 0.159 - _work * 0.104 - flinch * 0.122
	)
	var goal_l := Vector3.ZERO
	var goal_r := Vector3.ZERO
	if _swimmer:
		offset.y = 0.183 + 0.058 * breath + 0.084 * _move
		lean += 0.46 * _move
		twist += sin(_time * 4.37) * 0.082
		_rotation(
			"Tail", Vector3(0.149 + breath * 0.063, sin(_time * 5.21) * (0.22 + _move * 0.39), 0.03)
		)
		_rotation("Fluke", Vector3(cos(_time * 5.17) * 0.219, sin(_time * 5.21 - 1.17) * 0.56, 0))
	else:
		goal_l = _foot_target(_legs[0], 0)
		goal_r = _foot_target(_legs[1], 1)
	var basis_pose := Basis.from_euler(Vector3(lean, twist, roll))
	var pivot := Vector3.UP * _hip
	var base := Transform3D(basis_pose, offset + pivot - basis_pose * pivot)
	if not _swimmer:
		# Lower the hips only as much as the planted side needs. This avoids
		# stretching the knee or skating when the stride reaches its limit.
		for i in 2:
			var leg := _legs[i]
			var goal := goal_l if i == 0 else goal_r
			var diff: Vector3 = base * leg.hip - goal
			var reach_max: float = leg.upper.length() + leg.lower.length() - 0.002
			var excess := (
				diff.y - sqrt(maxf(0.0, reach_max * reach_max - diff.x * diff.x - diff.z * diff.z))
			)
			if excess > 0:
				base.origin.y -= minf(excess, 0.16)
		_anchor(_legs[0], goal_l, base, 0)
		_anchor(_legs[1], goal_r, base, 1)
	set_bone_pose_position(_ids.Traveler, base.origin)
	set_bone_pose_rotation(_ids.Traveler, basis_pose.get_rotation_quaternion())
	_rotation(
		"Cowl",
		Vector3(
			-lean * 0.53 + reach * 0.34 + breath * 0.028,
			-twist * 0.63 + sin(_time * 0.83) * rest * 0.083,
			-roll * 0.5
		)
	)
	_rotation(
		"Mantle",
		Vector3(
			0.065 + _move * (0.34 + 0.125 * sin(beat * 2.0 - 0.57)) + 0.048 * breath - lean * 0.23,
			stride * 0.072,
			sway * 0.09 + shift * 0.044
		)
	)
	for side in SIDES:
		var sign_side := 1.0 if side == "R" else -1.0
		var punching := 1.0 if side == "R" or magic else 0.21
		var arm := (
			stride * sign_side * 0.58
			- attack * punching * 1.61
			- _work * 1.01
			- reach * 0.34
			+ flinch * 0.43
		)
		var spread := 0.079 + attack * (0.51 if magic else 0.22) + flinch * 0.31
		# Soften the loaded arm's arc and let the free one counterbalance.
		if side == "R" and carrying:
			arm -= stride * sign_side * 0.34
			spread += 0.078
		arm += breath * 0.027 + shift * sign_side * 0.026
		var elbow := -0.23 - 0.47 * _move - 0.19 * reach - attack * (0.42 if magic else 0.21)
		if _swimmer:
			spread += 0.27 + _move * (0.47 + 0.29 * sin(_time * 4.36))
			arm += 0.31 * cos(_time * 4.36) * _move
		_rotation("Glove" + side, Vector3(arm, -sign_side * reach * 0.24, -sign_side * spread))
		_rotation("Wrist" + side, Vector3(elbow, sign_side * attack * 0.21, 0))

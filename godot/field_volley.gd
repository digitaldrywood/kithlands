extends RefCounted
## Pine Hunter presentation only. Both palms and the gathering spark share
## one animated point in skeleton space. No targeting or combat state here.
const RELEASE := .61
const GRIP := Vector3(.024, -.323, .132)
const CENTER := Vector3(.20, 0., 0.)
const REACH := .76
var active := false
var _strings: Array[MeshInstance3D] = []
var _wisp: MeshInstance3D
var _frame := Quaternion.IDENTITY
var _weight := .0
var _nock := CENTER
var _glow := .0


func fit(hand: MeshInstance3D, equipped: bool) -> void:
	if active == equipped:
		return
	active = equipped
	_weight = .0
	_nock = CENTER
	_glow = 0.
	if active and _strings.is_empty():
		var strand := CylinderMesh.new()
		strand.top_radius = .0042
		strand.bottom_radius = .0042
		strand.radial_segments = 5
		strand.rings = 0
		strand.height = 1.
		strand.material = _shine("efd5a4", .22)
		for i in 2:
			_strings.append(_attach(hand, strand))
		var light := SphereMesh.new()
		light.radius = .032
		light.height = .064
		light.radial_segments = 10
		light.rings = 5
		light.material = _shine("7ff9de", 1.7)
		_wisp = _attach(hand, light)
	if _wisp:
		_wisp.hide()
	for line in _strings:
		line.visible = active
	if active:
		present(hand)


func _attach(hand: MeshInstance3D, mesh: Mesh) -> MeshInstance3D:
	var visual := MeshInstance3D.new()
	visual.mesh = mesh
	visual.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	hand.add_child(visual)
	return visual


func _shine(tint: Color, strength: float) -> StandardMaterial3D:
	var finish := StandardMaterial3D.new()
	finish.albedo_color = tint
	finish.emission_enabled = true
	finish.emission = tint
	finish.emission_energy_multiplier = strength
	return finish


func spark() -> Vector3:
	return _nock - Vector3.RIGHT * .046


func solve(bones: Skeleton3D, clock: float, freedom: float) -> void:
	var t := 1. - clampf(clock, 0., 1.)
	_weight = smoothstep(.01, .205, t) * (1. - smoothstep(.665, .98, t)) * freedom
	_nock = CENTER
	_glow = 0.
	if _weight < .001:
		_weight = 0.
		return
	var pull := smoothstep(.16, .45, t)
	var loose := smoothstep(.525, RELEASE, t)
	var settle := smoothstep(.645, .93, t)
	var left := bones.get_bone_global_pose(bones.find_bone("GloveL")).origin
	var right := bones.get_bone_global_pose(bones.find_bone("GloveR")).origin
	var middle := left.lerp(right, .5)
	# Lift into a held sight line, then let the extended arm yield on release.
	var pivot := middle + Vector3(-.104, -.095 + .267 * pull - .23 * settle, .36 + .30 * pull)
	pivot += Vector3(.04, .021, .042) * loose
	var finish := pivot - Vector3(0., 0., .2 + .35 * pull)
	finish += Vector3(-.155, .046, -.091) * loose
	var main := reach(bones, "R", pivot, Vector3(.46, -.73, .22), _weight)
	var other := reach(bones, "L", finish, Vector3(-.89, .28, -.34), _weight)
	var upright := Basis(Vector3.UP, PI * .5) * Basis(Vector3.RIGHT, .245 - .18 * pull + .25 * settle)
	_frame = (main.basis.inverse() * upright).get_rotation_quaternion()
	var local := upright.inverse() * (other.origin - main.origin)
	var tension := smoothstep(.14, .21, t) * (1. - loose)
	_nock = CENTER.lerp(local, tension)
	_nock.x -= .033 * sin((t - .61) * 39.) * (1. - smoothstep(.61, .76, t)) * float(t > .61)
	_glow = smoothstep(.24, .50, t) * (1. - smoothstep(.53, .69, t)) * freedom


# Solve the two articulated segments in the shoulder frame. Interpolate
# authored local poses so interrupting a cast preserves the elbows' lengths.
static func reach(
	bones: Skeleton3D, side: String, goal: Vector3, pole: Vector3, weight := 1.
) -> Transform3D:
	var palm := GRIP if side == "R" else Vector3(-GRIP.x, GRIP.y, GRIP.z)
	var arm := bones.find_bone("Glove" + side)
	var wrist := bones.find_bone("Wrist" + side)
	var parent := bones.get_bone_global_pose(bones.get_bone_parent(arm)).basis
	var start := bones.get_bone_global_pose(arm).origin
	var segment := bones.get_bone_pose_position(wrist)
	var a := segment.length()
	var b := palm.length()
	var aim := goal - start
	var axis := aim.normalized()
	var distance := clampf(aim.length(), absf(a - b) + .005, a + b - .004)
	var along := (distance * distance + a * a - b * b) / (2. * distance)
	var elbow := (
		axis * along + pole.slide(axis).normalized() * sqrt(maxf(.0, a * a - along * along))
	)
	var upper := Quaternion(segment.normalized(), elbow.normalized())
	var lower := Quaternion(palm.normalized(), (axis * distance - elbow).normalized())
	var shoulder := parent.get_rotation_quaternion().inverse() * upper
	var forearm := upper.inverse() * lower
	bones.set_bone_pose_rotation(arm, bones.get_bone_pose_rotation(arm).slerp(shoulder, weight))
	bones.set_bone_pose_rotation(wrist, bones.get_bone_pose_rotation(wrist).slerp(forearm, weight))
	var pose := bones.get_bone_global_pose(wrist)
	return Transform3D(pose.basis, pose * palm)


func present(hand: MeshInstance3D) -> void:
	if _weight > .0:
		hand.quaternion = hand.quaternion.slerp(_frame, _weight)
	for i in 2:
		var delta := CENTER + Vector3.UP * (REACH if i else -REACH) - _nock
		var line := _strings[i]
		line.position = _nock + delta * .5
		line.quaternion = Quaternion(Vector3.UP, delta.normalized())
		line.scale = Vector3(1., delta.length(), 1.)
	_wisp.visible = _glow > .02
	if _wisp.visible:
		_wisp.position = spark()
		_wisp.scale = Vector3(2.4, 1., 1.) * _glow

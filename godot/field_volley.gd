extends RefCounted
## Pine Hunter presentation only. Both palms and the gathering spark share
## one animated point in skeleton space. No targeting or combat state here.
const RELEASE := .61
const LIFT := .26
const QUIET_LIFT := .08
const GRIP := Vector3(.024, -.323, .132)
const CENTER := Vector3(.20, 0., 0.)
const REACH := .76
const REST := Vector3(0., .081, -.043)
const LENGTH := .84
const DRAW := .55
static var _shaft: ArrayMesh
static var _case: ArrayMesh
var target := Vector3.INF
var lift := LIFT
var quiver: MeshInstance3D
var _arrow: MeshInstance3D
var _loaded := false
var active := false
var _strings: Array[MeshInstance3D] = []
var _wisp: MeshInstance3D
var _frame := Quaternion.IDENTITY
var _weight := .0
var _nock := CENTER
var _glow := .0


func fit(hand: MeshInstance3D, body: Node3D, equipped: bool) -> void:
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
		_arrow = _attach(hand, shaft())
		if not _case:
			_case = _make_quiver()
		quiver = _attach(body, _case)
		quiver.name = "Quiver"
		quiver.layers = hand.layers
	quiver.visible = active
	_loaded = false
	if _arrow:
		_arrow.hide()
	if _wisp:
		_wisp.hide()
	for line in _strings:
		line.visible = active
	if active:
		present(hand)


func mount(body: Node3D) -> void:
	if not active:
		return
	var mantle := body.get_node("Mantle") as Node3D
	var anchor := mantle if mantle.visible else body
	if quiver.get_parent() != anchor:
		quiver.reparent(anchor, false)
	quiver.position = Vector3(-.25, 1.51, -.232)
	quiver.rotation = Vector3(0., 0., 2.13)
	if mantle.visible:
		quiver.position -= mantle.position
		quiver.position.z -= .061
		quiver.rotate_object_local(Vector3.UP, -.51)


static func shaft() -> ArrayMesh:
	if not _shaft:
		_shaft = _make_arrow()
	return _shaft


static func flight(travel: Vector3, lift: float, progress: float) -> Transform3D:
	var tip_at := travel * progress + Vector3.UP * (4. * lift * progress * (1. - progress))
	var tangent := travel + Vector3.UP * (4. * lift * (1. - 2. * progress))
	var forward := tangent.normalized() if tangent.length_squared() > .000001 else Vector3.FORWARD
	var up := Vector3.UP if absf(forward.y) < .999 else Vector3.BACK
	var side := up.cross(forward).normalized()
	return Transform3D(Basis(-forward, forward.cross(side), side), tip_at - forward * LENGTH)


static func _make_arrow() -> ArrayMesh:
	var surface := SurfaceTool.new()
	surface.begin(Mesh.PRIMITIVE_TRIANGLES)
	surface.set_smooth_group(-1)
	var rings := [
		Vector3(0., .013, .013), Vector3(.044, .013, .013), Vector3(.055, .009, .009),
		Vector3(.23, .009, .009), Vector3(.248, .011, .011), Vector3(.255, .009, .009),
		Vector3(.651, .009, .009), Vector3(.663, .011, .011), Vector3(.674, .011, .011),
		Vector3(.686, .014, .014), Vector3(.73, .014, .014),
		Vector3(.703, .047, .012), Vector3(.719, .044, .014), Vector3(LENGTH, .001, .001)
	]
	var colors := [
		"927750", "39221b", "875629", "293535", "be8e4a", "895429", "432d25",
		"bd9156", "392623", "616369", "273138", "91a2ad", "5e727d"
	]
	_rings(surface, rings, colors, 8, Transform3D.IDENTITY, true)
	_feathers(surface, Transform3D.IDENTITY)
	return _finish(surface)


static func _make_quiver() -> ArrayMesh:
	var surface := SurfaceTool.new()
	surface.begin(Mesh.PRIMITIVE_TRIANGLES)
	surface.set_smooth_group(-1)
	var rings := []
	for section in [
		Vector2(.035, 0.), Vector2(.035, .072), Vector2(0., .076), Vector2(0., .092),
		Vector2(.016, .092), Vector2(.023, .086), Vector2(.085, .084), Vector2(.092, .087),
		Vector2(.105, .087), Vector2(.11, .08), Vector2(.46, .068), Vector2(.466, .073),
		Vector2(.5, .073), Vector2(.507, .068), Vector2(.585, .066), Vector2(.59, .07),
		Vector2(.602, .07), Vector2(.63, .056), Vector2(.63, 0.)
	]:
		rings.append(Vector3(section.x, section.y, section.y))
	_rings(surface, rings, [
		"241610", "43261c", "b57945", "e0b275", "503024", "20514c", "47281c", "c79851",
		"402018", "87472c", "492719", "46231b", "bd894b", "683627", "39201b", "d3a763",
		"5c3526", "39231d"
	], 12, Transform3D.IDENTITY)
	for distance in [.16, .47]:
		var buckle := Transform3D(Basis(Vector3.UP, PI / 2.), Vector3(-distance, 0., .042))
		_rings(surface, [
			Vector3(0., .055, .028), Vector3(.046, .055, .028), Vector3(.056, .054, .028),
			Vector3(.136, .051, .027)
		], ["4c271c", "bc8741", "41251d"], 8, buckle)
	for i in 5:
		var angle := TAU * i / 5.
		var radial := Vector3(0., cos(angle), sin(angle))
		var axis := (Vector3.RIGHT + radial * .21).normalized()
		var y := radial.cross(axis).normalized()
		var frame := Transform3D(Basis(axis, y, axis.cross(y)), radial * .047)
		frame.origin += axis * (.29 + .024 * (i % 3))
		_rings(surface, [
			Vector3(0., .012, .012), Vector3(.046, .012, .012), Vector3(.055, .009, .009),
			Vector3(.225, .009, .009), Vector3(.24, .01, .01), Vector3(.4, .009, .009)
		], ["c49b69", "44251a", "a86a39", "263533", "ac7944"], 5, frame)
		_feathers(surface, frame, true)
	return _finish(surface)


static func _rings(surface: SurfaceTool, rings: Array, colors: Array, sides: int, frame: Transform3D, blade := false) -> void:
	for i in rings.size() - 1:
		for j in sides:
			var tint := Color(colors[i])
			if blade and i == rings.size() - 2 and j in [0, 3, 4, 7]:
				tint = Color("a8b4b6")
			surface.set_color(tint)
			for k in [0, 1, 2, 1, 3, 2]:
				var ring: Vector3 = rings[i + k % 2]
				var angle := (j + floorf(k * .5)) * TAU / sides
				surface.add_vertex(frame * Vector3(-ring.x, ring.y * cos(angle), ring.z * sin(angle)))


static func _feathers(surface: SurfaceTool, frame: Transform3D, barred := false) -> void:
	for j in 3:
		var wing := Vector3.UP.rotated(Vector3.RIGHT, j * TAU / 3.)
		var tint := Color("bc8d52" if j == 0 else "227666")
		if barred:
			tint = Color("e8cf99" if j != 1 else "45a69b")
		for barb in 12:
			surface.set_color(tint.darkened(.5 if barb in [2, 3, 8] else .12 * (barb % 2)))
			for k in [0, 1, 2, 1, 3, 2]:
				var along := (barb + floorf(k * .5)) / 12.
				var height := .041 - .033 * smoothstep(.46, 1., along)
				var radius := height if k % 2 else .007
				surface.add_vertex(frame * (Vector3.LEFT * (.064 + along * .166 - radius * .87) + wing * radius))


static func _finish(surface: SurfaceTool) -> ArrayMesh:
	surface.generate_normals()
	var finish := StandardMaterial3D.new()
	finish.vertex_color_use_as_albedo = true
	finish.cull_mode = BaseMaterial3D.CULL_DISABLED
	finish.roughness = .49
	surface.set_material(finish)
	return surface.commit()


func _attach(hand: Node3D, mesh: Mesh) -> MeshInstance3D:
	var visual := MeshInstance3D.new()
	visual.mesh = mesh
	if hand is MeshInstance3D:
		visual.layers = hand.layers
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


func tip() -> Vector3:
	return _nock + Vector3.LEFT * LENGTH * _arrow.scale.x


func spark() -> Vector3:
	return _nock - Vector3.RIGHT * .046


func solve(bones: Skeleton3D, clock: float, freedom: float) -> void:
	var t := 1. - clampf(clock, 0., 1.)
	_weight = smoothstep(.01, .205, t) * (1. - smoothstep(.665, .98, t)) * freedom
	_nock = CENTER
	_loaded = t >= .205 and t < RELEASE and _weight > .95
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
	var upright := Basis(Vector3.UP, PI * .5) * Basis(Vector3.RIGHT, .245 - .18 * pull + .25 * settle)
	var main := reach(bones, "R", pivot, Vector3(.46, -.73, .22), _weight)
	if target.is_finite():
		var sight := bones.to_local(target + Vector3.UP * (4. * lift)) - main.origin
		var aimed := upright
		for step in 3:
			var line := sight - aimed * REST
			if line.z < .4:
				break
			var arc := Quaternion(Vector3.BACK, line.normalized())
			aimed = Basis(arc) * upright
		var aligned := smoothstep(.55, .92, sight.slide(Vector3.UP).normalized().z)
		upright = upright.slerp(aimed, aligned * pull * (1. - settle))
	_arrow.scale.x = 1. / (bones.global_basis * upright.x).length()
	var finish := pivot + upright * (REST + Vector3.RIGHT * lerpf(CENTER.x, DRAW, pull))
	finish += Vector3(-.155, .046, -.091) * loose
	var other := reach(bones, "L", finish, Vector3(-.89, .28, -.34), _weight, true)
	_frame = (main.basis.inverse() * upright).get_rotation_quaternion()
	var local := upright.inverse() * (other.origin - main.origin)
	var tension := smoothstep(.14, .21, t) * (1. - loose)
	var seat := smoothstep(.11, .2, t) * (1. - smoothstep(RELEASE, .73, t))
	_nock = (CENTER + REST * seat).lerp(local, tension)
	if t >= .525 and t <= RELEASE:
		_nock = REST + Vector3.RIGHT * lerpf(DRAW, CENTER.x, loose)
	_nock.x -= .033 * sin((t - .61) * 39.) * (1. - smoothstep(.61, .76, t)) * float(t > .61)
	_glow = smoothstep(.24, .50, t) * (1. - smoothstep(.53, .69, t)) * freedom


# Solve the two articulated segments in the shoulder frame. Interpolate
# authored local poses so interrupting a cast preserves the elbows' lengths.
static func reach(
	bones: Skeleton3D, side: String, goal: Vector3, pole: Vector3, weight := 1., draw_arm := false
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
	var reach_vector := axis * distance - elbow
	var forearm: Quaternion
	if draw_arm:
		var hinge := segment.cross(palm).normalized()
		var bend := elbow.cross(axis).normalized()
		var roll := (upper * hinge).signed_angle_to(bend, elbow.normalized())
		upper = Quaternion(elbow.normalized(), roll) * upper
		var flexion := elbow.angle_to(reach_vector) - segment.angle_to(palm)
		forearm = Quaternion(hinge, flexion)
	else:
		forearm = upper.inverse() * Quaternion(palm.normalized(), reach_vector.normalized())
	var shoulder := parent.get_rotation_quaternion().inverse() * upper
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
	_arrow.visible = _loaded
	_arrow.position = _nock
	_wisp.visible = _glow > .02
	if _wisp.visible:
		_wisp.position = spark()
		_wisp.scale = Vector3(1.45, .72, .72) * _glow

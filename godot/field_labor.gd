extends RefCounted
## Presentation only. The server owns channel duration, interruption and output.
## The hand prop inherits the wrist, including torso and shoulder follow-through.
const WOOD := Color("815135")
const STEEL := Color("81919a")
const BRASS := Color("cc9550")
const SEW := ["weave", "stitch", "leather", "inscribe"]
static var _library := {}
var focus := Vector3.ZERO
var weight := 0.
var spine := Vector3.ZERO
var hips := Vector3.ZERO
var lead := Vector3.ZERO
var free := Vector3.ZERO
var look := 0.
var turn := 0.
var grip := 0.
var opening := 0.
var pick := 0.
var _tool := MeshInstance3D.new()
var _stand := MeshInstance3D.new()
var _ik := preload("res://work_contact.gd").new()
var _line: MeshInstance3D
var _bob: MeshInstance3D
var _sprig: MeshInstance3D
var _stroke := 0.
var _kit_at := Vector3.ZERO
var _surface := 0.
var _part := SurfaceTool.new()
var _mode := ""
var _tail := 0.
var _elapsed := 0.
var _pending := false


func attach(rig: Node3D) -> void:
	_ik.attach(rig)
	rig.add_child(_stand)
	_stand.hide()
	_stand.name = "FieldKit"
	var wrist := rig.find_child("WristR", true, false)
	wrist.add_child(_tool)
	_tool.name = "Handcraft"
	_tool.position = _ik.RIGHT
	_tool.hide()


func handcraft(kind: String, target: Vector3, trade: String, deferred: bool) -> void:
	var process := str(
		(
			{
				"Weaving": "weave",
				"Leatherworking": "leather",
				"Tailoring": "stitch",
				"Enchanting": "inscribe",
				"Blacksmithing": "forge",
				"Cooking": "cook",
				"Alchemy": "alchemy"
			}
			. get(trade, kind)
		)
	)
	begin(process, target, 1.52, deferred)


func begin(kind: String, target: Vector3, seconds := 0., deferred := false) -> void:
	_mode = kind
	_tool.rotation = Vector3.ZERO
	_surface = 0.
	_elapsed = 0.
	focus = target
	_tail = seconds
	_pending = deferred
	_tool.hide()
	if not _library.has(kind):
		_library[kind] = _model(kind)
	_tool.mesh = _library[kind]
	_stand.hide()
	_stand.mesh = null
	if kind in ["forge", "craft", "cook", "alchemy", "mine"] or kind in SEW:
		var key := "kit_" + kind
		if not _library.has(key):
			_library[key] = _kit(kind)
		_stand.mesh = _library[key]
		_kit_at = Vector3(.075, 0, .78)
		if kind in ["cook", "alchemy"]:
			_kit_at = Vector3(.137, 0, .678)
		elif kind in SEW:
			_kit_at = Vector3(.052, 0, .634)
		elif kind == "mine":
			_kit_at = Vector3(.04, 0, 1.05)
		_stand.position = _kit_at
	if kind == "herbs" and not _sprig:
		_sprig = MeshInstance3D.new()
		if not _library.has("cutting"):
			_library.cutting = _cutting()
		_sprig.mesh = _library.cutting
		_ik.left.add_child(_sprig)
		_sprig.position = _ik.LEFT
		_sprig.hide()
	if kind == "fish" and not _line:
		_line = MeshInstance3D.new()
		var twine := CylinderMesh.new()
		twine.top_radius = .003
		twine.bottom_radius = .005
		twine.height = 1.
		twine.radial_segments = 6
		twine.rings = 0
		var fiber := StandardMaterial3D.new()
		fiber.albedo_color = Color("bdb699")
		twine.material = fiber
		_line.mesh = twine
		_line.top_level = true
		_tool.add_child(_line)
		_line.hide()
		_bob = MeshInstance3D.new()
		_bob.top_level = true
		var cork := SphereMesh.new()
		cork.radius = .041
		cork.height = .123
		cork.radial_segments = 8
		cork.rings = 4
		var dye := StandardMaterial3D.new()
		dye.albedo_color = Color("fb7945")
		cork.material = dye
		_bob.mesh = cork
		_tool.add_child(_bob)
		_bob.hide()


func line_after_pose(footing: Callable) -> void:
	if _line:
		_line.visible = _mode == "fish" and _tool.visible
		_bob.visible = _line.visible
	if weight <= 0.:
		return
	_ik.start()
	var blend := smoothstep(.28, .93, weight)
	if _stand.visible and footing.is_valid():
		_surface = clampf(
			footing.call(_ik.rig.to_global(_kit_at)) / _ik.rig.global_basis.y.length(), -.12, .12
		)
		_stand.position.y = _surface
	var at := _stand.position
	match _mode:
		"mine", "forge", "craft", "plant":
			var deep := _mode in ["mine", "plant"]
			var down := blend * smoothstep(.02, .99, _stroke)
			var target := at + Vector3.UP * (.184 if deep else .754)
			var tip := Vector3(0, -.14, .59) if deep else Vector3(0, -.117, .39)
			if _mode == "plant":
				var bed := _ik.rig.to_local(focus)
				var raised := bed.z < 1.78 and bed.y > .075
				target = Vector3(0, bed.y + .02 if raised else .046, 1.078 if raised else .933)
				tip = Vector3(0, -.13, .656)
			var hold := Vector3(.1, .78, -.61) if deep else Vector3(.17, .82, -.55)
			_ik.reach(_ik.right, target + hold.normalized() * tip.length(), down)
			_ik.strike(_tool, tip, target, down)
			if deep:
				_ik.reach(_ik.left, Vector3(-.31, .586, .4), down)
			else:
				_ik.reach(_ik.left, Vector3(-.21, .83, .62), blend)
		"cook", "alchemy":
			var a := TAU * _elapsed * (1.28 if _mode == "cook" else -.84)
			var tip := at + Vector3(.128 * cos(a), .816, .095 * sin(a))
			_ik.reach(_ik.right, tip + Vector3(.02, .347, -.024), blend)
			_ik.strike(_tool, Vector3(0, 0, -.35), tip, blend)
			_ik.reach(_ik.left, at + Vector3(-.273, .816, 0), blend)
		"fish":
			_cast(blend)
		"weave", "stitch", "leather", "inscribe":
			_fine_work(at, blend)
		_:
			_ik.reach(_ik.left, Vector3(-.092, .185, .652), blend * pick)
			_ik.reach(_ik.right, Vector3(.294, .517, .293), blend * pick)


func _fine_work(at: Vector3, blend: float) -> void:
	var a := TAU * _elapsed * 1.45
	var pass_side := sin(a)
	var lift := smoothstep(-.25, .75, cos(a))
	var tip := Vector3(0, 0, -.268)
	var work := Vector3(.1 * pass_side, .853, .03 * cos(a))
	match _mode:
		"weave":
			work.y += .03 * (1. - lift)
			work.x *= 1.55
		"stitch":
			work.y += .23 * lift
			work.x += .053
		"leather":
			work.y += .091 * lift
			work.z += .063 * pass_side
		"inscribe":
			work.y += .046 + .035 * lift
			work.z += .052 * cos(a)
	var goal := at + work
	var palm := goal + Vector3(.128, .208, -.106).normalized() * tip.length()
	_ik.reach(_ik.right, palm, blend)
	_ik.strike(_tool, tip, goal, blend)
	_ik.reach(_ik.left, at + Vector3(-.174, .896, .015), blend)


func _cast(blend: float) -> void:
	var release := smoothstep(.14, .44, _elapsed)
	var reel := smoothstep(.67, 1.02, _elapsed)
	var angle := -1.02 * (1. - release) + .028 - .56 * reel
	_ik.reach(_ik.right, Vector3(.119, 1.104 + .16 * reel, .492), blend)
	var end := Vector3(0., -.27, 1.53)
	var axis := Vector3(0, 0, 1).rotated(Vector3.RIGHT, angle)
	var target := _ik.rig.to_local(_tool.global_position) + axis
	_ik.strike(_tool, end, target, blend)
	var crank := TAU * _elapsed * 2.
	_ik.brace(_tool, Vector3(-.113, -.066 + .033 * sin(crank), .045 * cos(crank)), blend)
	var tip := _tool.to_global(end)
	var cast := smoothstep(.19, .61, _elapsed)
	var water := focus + Vector3.UP * (.032 + .025 * sin(_elapsed * 13.))
	var bob := tip.lerp(water, cast) + Vector3.UP * .19 * sin(PI * cast)
	var strand := bob - tip
	_bob.global_position = bob
	_line.global_transform = Transform3D(
		(
			Basis(Quaternion(Vector3.UP, strand.normalized()))
			if strand.length() > .001
			else Basis.IDENTITY
		),
		tip + strand * .5
	)
	_line.scale = Vector3(1, maxf(.001, strand.length()), 1)


func finish(kind: String, target: Vector3, deferred := false) -> void:
	# Immediate server events (planting and mint) have no channel.
	if weight < .05 or deferred or kind != _mode:
		begin(kind, target, 1.25 if kind == "fish" else .96, deferred)
	else:
		_tail = .10


func advance(dt: float, channel: bool, menu: bool, cancel: bool, arrived := true) -> bool:
	if cancel:
		_tail = 0.
		_pending = false
	if not menu:
		_pending = false
	var active := not cancel and arrived and (channel or (_tail > 0. and not _pending))
	if active:
		_tail = maxf(0., _tail - dt)
		_elapsed += dt
	weight = move_toward(weight, 1. if active else 0., dt * (6. if active else 4.8))
	_tool.visible = _tool.mesh != null and weight > .1
	_stand.visible = _stand.mesh != null and _tool.visible
	if _stand.visible:
		_stand.scale = Vector3.ONE * maxf(.001, smoothstep(.1, .68, weight))
	if _sprig:
		_sprig.visible = _mode == "herbs" and _elapsed > .438 and weight > .18
		if _sprig.visible:
			var size := smoothstep(.438, .533, _elapsed) * smoothstep(.18, .62, weight)
			_sprig.scale = Vector3.ONE * maxf(.001, size)
	if weight <= 0.:
		return false
	var t := _elapsed
	var beat := sin(TAU * t * 1.6)
	_tool.scale = Vector3.ONE * maxf(.001, smoothstep(.08, .53, weight))
	turn = 0.
	grip = 0.
	opening = .26
	pick = 0.
	match _mode:
		"mine", "forge", "craft", "plant":
			# Slow lift, brief acceleration into contact and a smaller rebound.
			var deep := _mode in ["mine", "plant"]
			var p := fmod(t * (1.13 if deep else 1.68), 1.)
			var drive := smoothstep(.36, .63, p) * (1. - smoothstep(.7, 1.22, p))
			drive += (1. - smoothstep(0., .22, p)) * .37
			var stroke := clampf(drive, 0., 1.)
			_stroke = stroke
			pick = stroke if deep else .34 * stroke
			spine = Vector3(
				.06 + stroke * (.56 if deep else .31), .21 - .44 * stroke, -.06 + .14 * stroke
			)
			hips = Vector3(
				.05 - .09 * stroke, -.046 - stroke * (.21 if deep else .121), -.043 + .095 * stroke
			)
			lead = Vector3(-1.75 + .85 * stroke, -.85 + .59 * stroke, .26 - .13 * stroke)
			free = Vector3(-.61 + .13 * stroke, -.58, .18 + .15 * stroke)
			look = .34
			turn = -.21 * stroke
			_tool.rotation.x = .78 + .39 * stroke
		"weave", "stitch", "leather", "inscribe":
			spine = Vector3(.381 + .043 * beat, -.08 + .045 * beat, .02 * beat)
			hips = Vector3(.018, -.094, .051)
			lead = Vector3(-.72, -.81, .15)
			free = Vector3(-.65, -.53, .063)
			look = .411
			opening = .21
		"cook", "alchemy":
			var side := cos(TAU * t * 1.6)
			spine = Vector3(.32 + .022 * beat, -.09 + .08 * side, .02 * beat)
			hips = Vector3(.033 * side, -.06, .04)
			lead = Vector3(-.84 + .075 * beat, -.8 - .054 * beat, .02 + .03 * side)
			free = Vector3(-.48, -1.01, .066)
			look = .39
			turn = -.29 + .045 * side
			grip = .15 * side
			_tool.rotation.x = -.24 - .12 * beat
		"fish":
			var pull := smoothstep(.48, .8, t) * (1. - smoothstep(.80, 1.3, t))
			spine = Vector3(.17 - .35 * pull, .18 + .07 * pull, -.05)
			hips = Vector3(.047, -.096, -.085 * pull)
			lead = Vector3(-.74 - .38 * pull, -.65 - .23 * pull, .012)
			free = Vector3(-.72, -.79 + .15 * beat, .01)
			look = -.045
			turn = -.34
			_tool.rotation.x = 1. - .15 * pull
		_:
			# Let the articulated left hand open over the plant, close on
			# contact and bring it up. The right arm braces against the knee.
			var reach := smoothstep(.06, .45, t) * (1. - smoothstep(.51, .94, t))
			pick = reach
			var gather := smoothstep(.40, .55, t) * (1. - smoothstep(.76, .97, t))
			opening = .45 + .51 * reach - .83 * gather
			spine = Vector3(.39 + .54 * reach, .11 + .36 * reach, .16 * reach)
			hips = Vector3(.033 - .042 * reach, -.174 - .28 * reach, -.106)
			lead = Vector3(-.36 - .11 * reach, -.32, .31)
			free = Vector3(-.66 - .56 * reach, -1.22 + 1.13 * reach, .13 - .24 * reach)
			look = .33 + .17 * reach
			turn = .32 * reach
	return true


# An octagonal lathe with tapered ferrules. Models are shared across actors.
func _shaft(a: Vector3, b: Vector3, r: float, end: float, dye: Color) -> void:
	var axis := (b - a).normalized()
	var u := axis.cross(Vector3.RIGHT if absf(axis.x) < .91 else Vector3.UP).normalized()
	_part.set_color(dye)
	for i in 8:
		var x := u.rotated(axis, TAU * i / 8.)
		var y := u.rotated(axis, TAU * (i + 1) / 8.)
		var ring := [a + x * r, a + y * r, b + y * end, b + x * end, a, b]
		for j in [0, 1, 2, 0, 2, 3, 4, 1, 0, 5, 3, 2]:
			_part.add_vertex(ring[j])


func _model(mode: String) -> ArrayMesh:
	if (
		mode not in ["mine", "forge", "craft", "fish", "cook", "alchemy", "plant"]
		and mode not in SEW
	):
		return null
	_part.begin(Mesh.PRIMITIVE_TRIANGLES)
	var z := Vector3.BACK
	var y := Vector3.UP
	if mode in SEW:
		_needle(mode)
		return _finish()
	var tip := z * (.59 if mode == "mine" else .656 if mode == "plant" else .39)
	_shaft(-z * .16, tip, .027, .021, WOOD)
	for n in [-.13, .11]:
		_shaft(z * n, z * (n + .034), .031, .031, BRASS)
	if mode == "fish":
		_shaft(Vector3.ZERO, Vector3(-.09, -.064, 0), .015, .014, STEEL)
		_shaft(Vector3(-.09, -.064, 0), Vector3(-.049, -.064, 0), .057, .057, BRASS)
		var a := tip
		for i in 6:
			var b := a + z * .19 - y * .018 * i
			_shaft(a, b, .021 - i * .002, .019 - i * .002, WOOD if i % 2 else BRASS)
			a = b
	elif mode in ["cook", "alchemy"]:
		_shaft(tip - z * .6, tip, .019, .022, BRASS)
		_shaft(tip - z * .74, tip - z * .59, .059, .03, WOOD)
	elif mode == "plant":
		_shaft(tip, tip - y * .103, .028, .039, STEEL)
		_shaft(
			tip - y * .105 - Vector3.RIGHT * .111,
			tip - y * .105 + Vector3.RIGHT * .111,
			.026,
			.026,
			STEEL
		)
	elif mode == "mine":
		_shaft(tip - y * .14, tip, .048, .065, STEEL)
		_shaft(tip, tip + y * .12, .065, .039, STEEL)
		_shaft(tip + y * .12, tip + y * .25 - z * .037, .04, .009, STEEL)
	else:
		_shaft(tip - y * .117, tip + y * .108, .079, .081, WOOD if mode == "craft" else STEEL)
		for h in [-.11, .088]:
			_shaft(tip + y * h, tip + y * (h + .023), .085, .085, BRASS)
	return _finish()


# A travel block under the striking face or a banded mixing pot under the spoon.
# Keep both rooted independently of the wrist and share their baked surfaces.
func _kit(mode: String) -> ArrayMesh:
	_part.begin(Mesh.PRIMITIVE_TRIANGLES)
	var y := Vector3.UP
	var iron := Color("42444a")
	var oak := Color("65402e")
	if mode == "mine":
		_shaft(Vector3.ZERO, y * .156, .223, .136, iron)
		_shaft(y * .156, y * .186, .12, .061, STEEL)
		_shaft(Vector3(.067, .11, .057), Vector3(.13, .143, .08), .062, .022, BRASS)
		return _finish()
	if mode in SEW:
		_frame(mode)
		return _finish()
	var striking := mode in ["forge", "craft"]
	var top := .57 if striking else .67
	_shaft(Vector3.ZERO, y * top, .213, .17, oak)
	for band in [.076, top - .086]:
		var r: float = lerpf(.213, .17, band / top) + .006
		_shaft(y * band, y * (band + .033), r, r, iron)
	if striking:
		var face := STEEL if mode == "forge" else WOOD
		_shaft(y * top, y * .61, .208, .19, face)
		_shaft(y * .61, y * .665, .131, .098, iron)
		_shaft(y * .665, y * .711, .176, .176, face)
		_shaft(
			Vector3(-.135, .729, -.008),
			Vector3(.135, .729, .008),
			.022,
			.027,
			Color("ff8135") if mode == "forge" else BRASS
		)
	else:
		var glaze := Color("576561") if mode == "alchemy" else iron
		_shaft(y * top, y * .755, .104, .21, glaze)
		_shaft(y * .755, y * .847, .21, .224, glaze)
		_shaft(y * .847, y * .872, .234, .229, BRASS)
		_shaft(
			y * .873, y * .875, .21, .21, Color("518477") if mode == "alchemy" else Color("ae6537")
		)
		for side in [-1., 1.]:
			var end := Vector3(.2 * side, .816, 0.)
			_shaft(end, end + Vector3(.112 * side, 0, .005), .027, .037, WOOD)
	return _finish()


func _cutting() -> ArrayMesh:
	_part.begin(Mesh.PRIMITIVE_TRIANGLES)
	var stalk := Vector3(.025, .052, .234)
	_shaft(-stalk * .33, stalk, .011, .004, Color("426934"))
	for i in 5:
		var base := stalk * (.31 + .13 * i)
		var tip := base + Vector3(.098 if i % 2 else -.094, .022, .071)
		var mid := base.lerp(tip, .48)
		var green := Color("529b43") if i % 2 else Color("85b855")
		_shaft(base, mid, .006, .029, green)
		_shaft(mid, tip, .029, .001, green)
	_shaft(stalk, stalk + Vector3.BACK * .064, .021, .034, Color("b774ae"))
	return _finish()


func _needle(mode: String) -> void:
	var z := Vector3.BACK
	var dye := Color("3c958c") if mode == "inscribe" else WOOD
	_shaft(z * .116, -z * .104, .031, .021, dye)
	_shaft(-z * .115, -z * .085, .03, .031, BRASS)
	_shaft(z * .068, z * .102, .036, .037, BRASS)
	if mode == "weave":
		_shaft(-z * .099, -z * .237, .051, .033, Color("ce955a"))
		_shaft(-z * .23, -z * .268, .035, .011, BRASS)
	elif mode == "inscribe":
		_shaft(-z * .114, -z * .215, .026, .046, BRASS)
		_shaft(-z * .211, -z * .268, .046, .002, Color("80ffe6"))
	else:
		_shaft(-z * .107, -z * .268, .026 if mode == "leather" else .012, .003, STEEL)


func _frame(mode: String) -> void:
	var y := Vector3.UP
	var cloth: Color = {
		"leather": Color("934324"),
		"stitch": Color("4b7a9b"),
		"weave": Color("d4a165"),
		"inscribe": Color("487774")
	}[mode]
	_shaft(Vector3.ZERO, y * .784, .194, .128, WOOD)
	_shaft(y * .745, y * .779, .14, .142, BRASS)
	_shaft(y * .783, y * .827, .245, .247, WOOD)
	_shaft(y * .827, y * .848, .22, .219, cloth)
	if mode == "weave":
		for i in range(-4, 5):
			var pos := Vector3(.04 * i, .85, 0)
			_shaft(
				pos + Vector3.FORWARD * .134, pos + Vector3.BACK * .134, .006, .006, Color("f4e8bf")
			)
	elif mode == "inscribe":
		for i in 6:
			var pos := Vector3(.158, .848, 0).rotated(y, TAU * i / 6.)
			_shaft(pos, pos + y * .056, .027, .004, Color("80ffe6"))
	else:
		for i in range(-3, 4):
			var pos := Vector3(.043 * i, .85, .088)
			_shaft(pos, pos + Vector3.RIGHT * .024, .006, .006, BRASS)


func _finish() -> ArrayMesh:
	_part.generate_normals()
	var finish := StandardMaterial3D.new()
	finish.vertex_color_use_as_albedo = true
	finish.vertex_color_is_srgb = true
	finish.cull_mode = BaseMaterial3D.CULL_DISABLED
	_part.set_material(finish)
	return _part.commit()

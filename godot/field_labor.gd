extends RefCounted
## Presentation only. The server owns channel duration, interruption and output.
## The hand prop inherits the wrist, including torso and shoulder follow-through.
const WOOD := Color("815135")
const STEEL := Color("81919a")
const BRASS := Color("cc9550")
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
var _tool := MeshInstance3D.new()
var _line: MeshInstance3D
var _part := SurfaceTool.new()
var _mode := ""
var _tail := 0.
var _elapsed := 0.
var _pending := false


func attach(rig: Node3D) -> void:
	var wrist := rig.find_child("WristR", true, false)
	wrist.add_child(_tool)
	_tool.name = "Handcraft"
	_tool.position = Vector3(.024, -.323, .132)
	_tool.hide()


func begin(kind: String, target: Vector3, seconds := 0., deferred := false) -> void:
	_mode = kind
	_elapsed = 0.
	focus = target
	_tail = seconds
	_pending = deferred
	_tool.hide()
	if not _library.has(kind):
		_library[kind] = _model(kind)
	_tool.mesh = _library[kind]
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


func line_after_pose() -> void:
	if not _line:
		return
	_line.visible = _mode == "fish" and _tool.visible
	if _line.visible:
		var tip := _tool.to_global(Vector3(0., -.27, 1.53))
		var length := clampf(tip.y, .06, 1.84)
		_line.global_position = tip - Vector3.UP * length * .5
		_line.scale.y = length


func finish(kind: String, target: Vector3) -> void:
	# Immediate server events (planting and mint) have no channel.
	if weight < .05:
		begin(kind, target, .91)
	else:
		_tail = .10


func advance(dt: float, channel: bool, menu: bool, cancel: bool) -> bool:
	if cancel:
		_tail = 0.
		_pending = false
	if not menu:
		_pending = false
	var active := not cancel and (channel or (_tail > 0. and not _pending))
	if active:
		_tail = maxf(0., _tail - dt)
		_elapsed += dt
	weight = move_toward(weight, 1. if active else 0., dt * (6. if active else 4.8))
	_tool.visible = _tool.mesh != null and weight > .1
	if weight <= 0.:
		return false
	var t := _elapsed
	var beat := sin(TAU * t * 1.6)
	_tool.scale = Vector3.ONE * maxf(.001, smoothstep(.08, .53, weight))
	turn = 0.
	grip = 0.
	match _mode:
		"mine", "forge", "craft":
			# Slow lift, brief acceleration into contact and a smaller rebound.
			var deep := _mode == "mine"
			var p := fmod(t * (1.13 if deep else 1.68), 1.)
			var drive := smoothstep(.36, .63, p) * (1. - smoothstep(.7, 1.22, p))
			drive += (1. - smoothstep(0., .22, p)) * .37
			var stroke := clampf(drive, 0., 1.)
			spine = Vector3(
				.06 + stroke * (.56 if deep else .31), .21 - .44 * stroke, -.06 + .14 * stroke
			)
			hips = Vector3(
				.05 - .09 * stroke, -.046 - stroke * (.21 if deep else .047), -.043 + .095 * stroke
			)
			lead = Vector3(-1.75 + .85 * stroke, -.85 + .59 * stroke, .26 - .13 * stroke)
			free = Vector3(-.61 + .13 * stroke, -.58, .18 + .15 * stroke)
			look = .34
			turn = -.21 * stroke
			_tool.rotation.x = .78 + .39 * stroke
		"cook", "alchemy":
			var side := cos(TAU * t * 1.6)
			spine = Vector3(.31 + .045 * beat, -.09 + .16 * side, .068 * beat)
			hips = Vector3(.033 * side, -.06, .04)
			lead = Vector3(-.87 + .086 * beat, -.8 + .09 * beat, .02 + .09 * side)
			free = Vector3(-.48, -1.01, .066)
			look = .39
			turn = -.29 + .13 * side
			grip = .15 * side
			_tool.rotation.x = -.16 - .2 * beat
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
			# Squat, brace, pick and draw the hand back to the chest.
			var reach := smoothstep(.06, .45, t) * (1. - smoothstep(.51, .94, t))
			spine = Vector3(.48 + .43 * reach, -.08 - .22 * reach, .09 * reach)
			hips = Vector3(-.049, -.213 - .15 * reach, -.119)
			lead = Vector3(-.76 - .51 * reach, -1.13 + .89 * reach, .14 - .08 * reach)
			free = Vector3(-.43 - .19 * reach, -.44, .28)
			look = .45
			turn = -.25 * reach
			grip = -.4 * reach
	return true


# An octagonal lathe with tapered ferrules. Models are shared across actors.
func _shaft(a: Vector3, b: Vector3, r: float, end: float, dye: Color) -> void:
	var axis := (b - a).normalized()
	var u := axis.cross(Vector3.RIGHT).normalized()
	_part.set_color(dye)
	for i in 8:
		var x := u.rotated(axis, TAU * i / 8.)
		var y := u.rotated(axis, TAU * (i + 1) / 8.)
		var ring := [a + x * r, a + y * r, b + y * end, b + x * end, a, b]
		for j in [0, 1, 2, 0, 2, 3, 4, 1, 0, 5, 3, 2]:
			_part.add_vertex(ring[j])


func _model(mode: String) -> ArrayMesh:
	if mode not in ["mine", "forge", "craft", "fish", "cook", "alchemy"]:
		return null
	_part.begin(Mesh.PRIMITIVE_TRIANGLES)
	var z := Vector3.BACK
	var y := Vector3.UP
	var tip := z * (.59 if mode == "mine" else .39)
	_shaft(-z * .16, tip, .027, .021, WOOD)
	for n in [-.13, .11]:
		_shaft(z * n, z * (n + .034), .031, .031, BRASS)
	if mode == "fish":
		var a := tip
		for i in 6:
			var b := a + z * .19 - y * .018 * i
			_shaft(a, b, .021 - i * .002, .019 - i * .002, WOOD if i % 2 else BRASS)
			a = b
	elif mode in ["cook", "alchemy"]:
		_shaft(tip - z * .6, tip, .019, .022, BRASS)
		_shaft(tip - z * .71, tip - z * .59, .059, .03, WOOD)
	elif mode == "mine":
		_shaft(tip - y * .14, tip, .048, .065, STEEL)
		_shaft(tip, tip + y * .12, .065, .039, STEEL)
		_shaft(tip + y * .12, tip + y * .25 - z * .037, .04, .009, STEEL)
	else:
		_shaft(tip - y * .117, tip + y * .108, .079, .081, WOOD if mode == "craft" else STEEL)
		for h in [-.11, .088]:
			_shaft(tip + y * h, tip + y * (h + .023), .085, .085, BRASS)
	_part.generate_normals()
	var finish := StandardMaterial3D.new()
	finish.vertex_color_use_as_albedo = true
	finish.vertex_color_is_srgb = true
	finish.cull_mode = BaseMaterial3D.CULL_DISABLED
	_part.set_material(finish)
	return _part.commit()

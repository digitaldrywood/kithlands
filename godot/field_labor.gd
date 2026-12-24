extends RefCounted
## Presentation only. The server owns channel duration, interruption and output.
## The hand prop inherits the wrist, including torso and shoulder follow-through.
const WOOD := Color("815135")
const STEEL := Color("81919a")
const BRASS := Color("cc9550")
const WATER := preload("res://field_watering.gd")
const HARVEST := ["listen", "reap", "wheat", "herbs", "apple", "redcap", "apiary", "pumpkin", "sunroot", "flax", "sage", "blossom"]
var _pour: WATER
const SEW := ["weave", "stitch", "leather", "inscribe"]
static var _library := {}
var career := ""
var focus := Vector3.ZERO
var preserve_framing := false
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
var _carry := Vector3.ZERO
var _appraise := Vector3.ZERO
var _guide := Vector3.ZERO
var _tool := MeshInstance3D.new()
var _marks: MeshInstance3D
var _stand := MeshInstance3D.new()
var _ik := preload("res://work_contact.gd").new()
var _line: MeshInstance3D
var _bob: MeshInstance3D
var _haul_lines: Array[MeshInstance3D] = []
var haul_pose := {}
var _sprig: MeshInstance3D
var _stroke := 0.
var _kit_at := Vector3.ZERO
var _surface := 0.
var _part := SurfaceTool.new()
var _mode := ""
var _tail := 0.
var turning := false
var _elapsed := 0.
var _pending := false
var _pouch: MeshInstance3D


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
	if _pouch:
		_pouch.hide()
	if kind == "study_loot" and not _pouch:
		if not _library.has("pickup_pouch"):
			_library.pickup_pouch = preload("res://loot_lights.gd").pouch_mesh()
		_pouch = MeshInstance3D.new()
		_pouch.mesh = _library.pickup_pouch
		_pouch.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		_ik.rig.add_child(_pouch)
		_pouch.hide()
	_mode = kind
	_stroke = 0.
	haul_pose = {}
	if kind == "haul" and _haul_lines.is_empty():
		var rope := CylinderMesh.new()
		rope.top_radius = .017
		rope.bottom_radius = .017
		rope.height = 1.
		rope.radial_segments = 6
		rope.rings = 0
		var hemp := StandardMaterial3D.new()
		hemp.albedo_color = Color("d7a862")
		rope.material = hemp
		for i in 2:
			var strand := MeshInstance3D.new()
			strand.mesh = rope
			strand.top_level = true
			strand.hide()
			_ik.rig.add_child(strand)
			_haul_lines.append(strand)
	for strand in _haul_lines:
		strand.hide()
	preserve_framing = false
	if kind == "water" and not _pour:
		_pour = WATER.new()
		_tool.add_child(_pour)
	if _pour:
		_pour.reset()
	_tool.rotation = Vector3.ZERO
	_surface = 0.
	_elapsed = 0.
	turning = false
	focus = target
	_tail = seconds
	_pending = deferred
	_tool.hide()
	var tool_kind := "mine" if kind == "extract" else kind
	if not _library.has(tool_kind):
		_library[tool_kind] = _model(tool_kind)
	_tool.mesh = _library[tool_kind]
	_stand.hide()
	_stand.mesh = null
	if kind in ["forge", "craft", "cook", "alchemy", "mine"] or kind in SEW:
		var key := "kit_" + kind
		if not _library.has(key):
			_library[key] = preload("res://work_surfaces.gd").new().make(kind)
		_stand.mesh = _library[key]
		_kit_at = Vector3(.075, 0, .78)
		if kind in ["cook", "alchemy"]:
			_kit_at = Vector3(.137, 0, .678)
		elif kind in SEW:
			_kit_at = Vector3(.052, 0, .634)
		elif kind == "mine":
			_kit_at = Vector3(.04, 0, 1.05)
		_stand.position = _kit_at
	if (_stand.mesh or kind == "extract") and not _marks:
		_marks = preload("res://work_marks.gd").new()
		_stand.add_child(_marks)
	if _sprig:
		_sprig.hide()
	if kind in HARVEST:
		if not _sprig:
			_sprig = MeshInstance3D.new()
			_ik.left.add_child(_sprig)
			_sprig.position = _ik.LEFT
		var sample := "picked_" + kind
		if not _library.has(sample):
			_library[sample] = _cutting() if kind == "herbs" else _crop(kind)
		_sprig.mesh = _library[sample]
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
	if _mode == "haul":
		_haul(blend)
		return
	if _mode == "water":
		# The right hand carries the rear grip. The left steadies the bail.
		var hand := Vector3(.092, .98 - .062 * _stroke, .39 + .164 * _stroke)
		var tilt := Basis(Vector3.RIGHT, .06 + .95 * _stroke)
		# The far handle limits the reach. Bring the whole vessel closer
		# when a stance would leave the support hand floating behind it.
		var shoulder := _ik.rig.to_local(_ik.left.get_parent().global_position)
		var span := _ik.left.position.length() + _ik.LEFT.length() - .005
		var offset := tilt * WATER.GRIP
		var reach := (hand + _carry + offset - shoulder).limit_length(span)
		_ik.reach(_ik.right, shoulder + reach - offset, blend)
		_tool.global_basis = _ik.rig.global_basis * tilt.scaled(Vector3.ONE * maxf(.001, blend))
		_ik.brace(_tool, WATER.GRIP, blend)
		if _tail > 0.:
			_pour.pour(_tool, focus + Vector3.UP * .02, _elapsed)
		else:
			_pour.reset()
		return
	if _mode.begins_with("study_"):
		_inspect_hands(blend)
		if _mode == "study_loot" and _pouch.visible:
			var size := .64 * smoothstep(.24, .35, _elapsed) * (1. - smoothstep(.58, .73, _elapsed)) * blend
			var wrist := _ik.right.to_global(_ik.RIGHT)
			var swing := -.18 * sin(PI * smoothstep(.33, .66, _elapsed))
			var pose := _ik.rig.global_basis.orthonormalized() * Basis(Vector3.RIGHT, swing)
			var scale := maxf(.001, size)
			_pouch.global_transform = Transform3D(pose.scaled(Vector3.ONE * scale), wrist - pose.y * .34 * scale)
		return
	if _mode == "extract":
		_stand.position = _ik.rig.to_local(focus) - Vector3.UP * .184
	elif _stand.visible and footing.is_valid():
		_surface = clampf(
			footing.call(_ik.rig.to_global(_kit_at)) / _ik.rig.global_basis.y.length(), -.12, .12
		)
		_stand.position.y = _surface
	var at := _stand.position
	match _mode:
		"grind", "bake":
			var bake := _mode == "bake"
			var height := .99 if bake else 1.43
			var feed := Vector3(.13, height + .045 * _stroke, .29 + .30 * _stroke)
			_ik.reach(_ik.right, feed + _carry * .25, blend)
			var aim := Vector3(-.04, height + .1 - .16 * _stroke, 1.29)
			_ik.strike(_tool, Vector3.BACK, aim, blend)
			_ik.reach(_ik.left, Vector3(-.245, height - .12, .41 + .09 * _stroke) + _guide, blend)
		"mine", "extract", "forge", "craft", "plant":
			var deep := _mode in ["mine", "extract", "plant"]
			var planting := _mode == "plant"
			var target := at + Vector3.UP * (.184 if deep else .754)
			var tip := Vector3(0, -.14, .59) if deep else Vector3(0, -.117, .39)
			if planting:
				var bed := _ik.rig.to_local(focus)
				var raised := bed.z < 1.78 and bed.y > .075
				target = Vector3(0, bed.y + .02 if raised else .046, 1.078 if raised else .933)
				tip = Vector3(0, -.13, .656)
			# Carry the load outside the head, then move it over the
			# workpiece. Only the right hand guides the short mallet.
			var hold := Vector3(.012, .807, -.585) if deep else Vector3(.17, .82, -.55)
			if _mode == "extract":
				hold = Vector3(.08, .32, -.54)
			var high := Vector3(.158, 1.65, .425) if deep else Vector3(.388, 1.404, .493)
			var raised_tip := Vector3(.436, 2.03, .703) if deep else Vector3(.44, 1.84, .694)
			if planting:
				high = Vector3(.052, 1.037, .453)
				raised_tip = Vector3(.236, 1.167, .899)
			var arc := sin(_stroke * PI)
			var mark := target + hold.normalized() * tip.length()
			var palm := (high + _carry).lerp(mark, _stroke) + Vector3(.024, .085, .047) * arc
			_ik.reach(_ik.right, palm, blend)
			var end := (
				(raised_tip + _carry * 1.47).lerp(target, _stroke) + Vector3(.016, .064, .341) * arc
			)
			_ik.strike(_tool, tip, end, blend)
			if deep:
				_ik.brace(_tool, Vector3(0., 0., -.117), blend)
			else:
				_ik.reach(_ik.left, at + Vector3(-.246, .81, -.087) + _guide, blend)
		"cook", "alchemy":
			var brew := _mode == "alchemy"
			var a := TAU * _elapsed * (1.28 if not brew else -.84)
			var draw := smoothstep(.68, 1.05, _elapsed) * (1. - smoothstep(1.11, 1.44, _elapsed))
			var tip := at + Vector3(.128 * cos(a), .804 + .02 * sin(a * 2.), .095 * sin(a))
			tip += Vector3(-.06, .154, -.069) * draw if brew else Vector3(0., .039, 0.) * draw
			_ik.reach(_ik.right, tip + Vector3(.02, .347, -.024), blend)
			_ik.strike(_tool, Vector3(0, 0, -.35), tip, blend)
			_ik.reach(_ik.left, at + Vector3(-.273, .816, 0) + _guide * .49, blend)
		"fish":
			_cast(blend)
		"weave", "stitch", "leather", "inscribe":
			_fine_work(at, blend)
		_:
			var touch := Vector3(-.092, .185, .652)
			var support := Vector3(.294, .517, .293)
			if _mode in ["apiary", "wheat"]:
				touch = Vector3(-.095, .783, .70)
				support = Vector3(.224, .813, .677)
			elif _mode in ["listen", "trace", "reap"]:
				touch = _ik.rig.to_local(focus)
				if _mode == "trace":
					touch += Vector3(-.26, -.085, -.05) * smoothstep(.44, .87, _elapsed)
				elif _mode == "reap":
					var sweep := smoothstep(.29, .61, _elapsed)
					support = touch + Vector3(.35 - .29 * sweep, -.08, -.22)
			elif _mode == "apple":
				touch = Vector3(-.142, .163, .579)
			elif _mode == "redcap":
				touch = Vector3(-.102, .208, .657)
			_ik.reach(_ik.left, touch, blend * pick)
			_ik.reach(_ik.right, support, blend * pick)
			if _mode == "reap":
				_ik.strike(_tool, Vector3(-.11, 0., .232), touch - Vector3.UP * .083, blend * pick)
			# Bring the sample back into view as the character stands.
			if _mode in HARVEST:
				var inspect := smoothstep(.56, .845, _elapsed)
				var cradle := smoothstep(.88, 1.28, _elapsed)
				var weigh := sin((_elapsed - .88) * 4.15)
				var sample := (
					Vector3(-.172, 1.204, .437)
					+ _appraise
					+ Vector3(.054 + .043 * weigh, .068 * weigh, -.014) * cradle
				)
				_ik.reach(_ik.left, sample, blend * inspect)
				if _mode == "listen":
					_ik.reach(_ik.left, Vector3(-.207, 1.59, .194), blend * cradle)
				if _mode == "reap":
					_ik.reach(_ik.right, Vector3(.42, .85, .27), blend * cradle)
					_ik.strike(_tool, Vector3.BACK, Vector3(.64, .74, 1.), blend * cradle)
					return
				# Longer channels let the free hand brush the find clean.
				# This continues while waiting for the server's result.
				var brush := Vector3(.146 + .024 * weigh, .04 * cos(_elapsed * 4.15), .055 * weigh)
				_ik.reach(_ik.right, sample + brush + _guide, blend * cradle)
	if _stand.visible:
		_marks.visible = blend > .96
		if _marks.visible:
			_marks.draw("mine" if _mode == "extract" else _mode, _elapsed, _tool)


func _fine_work(at: Vector3, blend: float) -> void:
	var t := _elapsed
	var tip := Vector3(0, 0, -.268)
	var work := Vector3(0, .855, 0)
	var support := Vector3(-.155, .903, -.027)
	var handle := Vector3(.115, .208, -.09)
	match _mode:
		"weave":
			# Bring the shuttle across and return through the next shed.
			var pass_side := sin(TAU * t * .873)
			work.x = .138 * pass_side
			work.z = .024 * cos(TAU * t * .873)
			work.y += .034 * pass_side * pass_side
			support += Vector3(.033 * pass_side, .029 * (1. - pass_side), .126)
			handle.x = .16 - .058 * pass_side
		"stitch":
			var pass_id := smoothstep(.44, .59, t) + smoothstep(.96, 1.11, t)
			var pull := _pull()
			work += Vector3(-.051 + .043 * pass_id + .085 * pull, .234 * pull, .064 - .042 * pull)
			support.x += .043 * pass_id
			handle.x = .066 + .081 * pull
		"leather":
			var stamp := _stamp()
			work += Vector3(
				.043 * (smoothstep(.34, .54, t) + smoothstep(.8, 1., t) - 1.),
				.127 * (1. - stamp),
				.072
			)
			handle = Vector3(.049, .232, -.038)
			support.z += .115
		"inscribe":
			var a := TAU * smoothstep(.11, 1.36, t)
			work += Vector3(.124 * cos(a), .012 + .014 * sin(3. * a), .124 * sin(a))
			handle.x -= .07 * cos(a)
			support.x = -.211
	var goal := at + work
	var palm := goal + handle.normalized() * tip.length()
	_ik.reach(_ik.right, palm, blend)
	_ik.strike(_tool, tip, goal, blend)
	_ik.reach(_ik.left, at + support + _guide * .44, blend)


func _pull() -> float:
	var p := fmod(_elapsed, .52) / .52
	return smoothstep(.19, .67, p) * (1. - smoothstep(.69, 1., p))


func _stamp() -> float:
	var p := fmod(_elapsed, .46) / .46
	return smoothstep(.17, .46, p) * (1. - smoothstep(.56, .97, p))


func _haul(blend: float) -> void:
	var draw := _stroke
	var front := Vector3(-.094, .84 + .41 * draw, .66 - .31 * draw)
	var rear := Vector3(.115, .98 + .31 * draw, .44 - .25 * draw)
	_ik.reach(_ik.left, front, blend)
	_ik.reach(_ik.right, rear, blend)
	var guide := _ik.left.to_global(_ik.LEFT)
	var grip_point := _ik.right.to_global(_ik.RIGHT)
	_stretch(_haul_lines[0], focus, guide)
	_stretch(_haul_lines[1], guide, grip_point)


func _stretch(line: MeshInstance3D, start: Vector3, end: Vector3) -> void:
	var strand := end - start
	line.global_transform = Transform3D(
		Basis(Quaternion(Vector3.UP, strand.normalized())) if strand.length() > .001 else Basis.IDENTITY,
		start + strand * .5
	)
	line.scale = Vector3(1, maxf(.001, strand.length()), 1)


func _cast(blend: float) -> void:
	var release := smoothstep(.14, .44, _elapsed)
	var reel := smoothstep(.67, 1.02, _elapsed)
	var angle := -1.02 * (1. - release) + .028 - .56 * reel
	_ik.reach(_ik.right, Vector3(.119, 1.104 + .16 * reel, .492) + _carry, blend)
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
	_bob.global_position = bob
	_stretch(_line, tip, bob)


func plant_clearance(origin: Vector3, eye: Vector3, angle: float) -> float:
	if _mode not in ["listen", "reap"]:
		return angle
	var back := origin - focus
	back.y = 0.
	return angle * smoothstep(.49, .94, back.normalized().dot(eye))


func at_ground() -> bool:
	return _mode in ["plant", "water", "gather"] or _mode in HARVEST


func finish(kind: String, target: Vector3, deferred := false) -> void:
	# Immediate server events (planting and mint) have no channel.
	if weight < .05 or deferred or kind != _mode:
		begin(kind, target, 1.25 if kind == "fish" else .96, deferred)
	else:
		_tail = .10


func ready(channel: bool, menu: bool) -> bool:
	return channel or (_tail > 0. and not (_pending and menu))


func face(channel: bool, menu: bool, available: bool, angle: float, stepping: bool) -> bool:
	if not available or _elapsed > 0. or not ready(channel, menu):
		turning = false
	elif turning:
		turning = angle > .025 or stepping
	else:
		turning = angle > PI * .25
	return turning


func advance(dt: float, channel: bool, menu: bool, cancel: bool, arrived := true) -> bool:
	if cancel:
		_tail = 0.
		_pending = false
	if _pouch and (cancel or _mode != "study_loot"):
		_pouch.hide()
	if not menu:
		_pending = false
	var active := not cancel and arrived and ready(channel, menu)
	if active:
		_tail = maxf(0., _tail - dt)
		_elapsed += dt
	if _pouch:
		_pouch.visible = active and _mode == "study_loot" and _elapsed > .24 and _elapsed < .73
	weight = move_toward(weight, 1. if active else 0., dt * (6. if active else 4.8))
	for strand in _haul_lines:
		strand.visible = _mode == "haul" and active and weight > .55
	_tool.visible = _tool.mesh != null and weight > .1
	_stand.visible = (_stand.mesh != null or _mode == "extract") and _tool.visible
	if _stand.visible:
		_stand.scale = Vector3.ONE * maxf(.001, smoothstep(.1, .68, weight))
	if _sprig:
		_sprig.visible = _mode in HARVEST and _elapsed > .438 and weight > .18
		if _sprig.visible:
			var size := smoothstep(.438, .533, _elapsed) * smoothstep(.18, .62, weight)
			_sprig.scale = Vector3.ONE * maxf(.001, size)
	if weight <= 0.:
		if _pour and _pour.visible:
			_pour.reset()
		return false
	var t := _elapsed
	var beat := sin(TAU * t * 1.6)
	# Solve from a stable handle orientation on every frame. Reusing the
	# last contact quaternion would accumulate roll on repeated strokes.
	_tool.rotation = Vector3.ZERO
	_tool.scale = Vector3.ONE * maxf(.001, smoothstep(.08, .53, weight))
	turn = 0.
	grip = 0.
	opening = .26
	pick = 0.
	if _mode != "haul":
		_stroke = 0.
	if _mode.begins_with("study_"):
		_inspect_posture(t)
		return true
	match _mode:
		"grind", "bake":
			_stroke = .5 - .5 * cos(TAU * t * (.82 if _mode == "bake" else 1.09))
			spine = Vector3(.095 + .23 * _stroke, -.08 + .18 * _stroke, -.047)
			hips = Vector3(.032, -.049 - .045 * _stroke, .028)
			lead = Vector3(-1.01, -.42, .13)
			free = Vector3(-.82, -.58, -.14)
			look = .33
			opening = .18
		"water":
			_stroke = smoothstep(.09, .39, t) * (1. - smoothstep(.69, .98, t))
			spine = Vector3(.14 + .24 * _stroke, -.12 + .18 * _stroke, -.06)
			hips = Vector3(.025, -.09 * _stroke, -.054)
			lead = Vector3(-1.06, -.41, .12)
			free = Vector3(-1.12, -.52, -.16)
			look = .38
			opening = .14
		"mine", "extract", "forge", "craft", "plant":
			# Slow lift, brief acceleration into contact and a smaller rebound.
			var deep := _mode in ["mine", "extract", "plant"]
			var p := fmod(t * (1.13 if deep else 1.68), 1.)
			var drive := smoothstep(.30, .604, p) * (1. - smoothstep(.69, 1., p))
			if _mode == "plant":
				drive = smoothstep(.19, .59, p) * (1. - smoothstep(.74, 1., p))
			else:
				drive -= .079 * sin(PI * smoothstep(.68, .83, p))
			var stroke := clampf(drive, 0., 1.)
			_stroke = stroke
			pick = stroke if deep else .34 * stroke
			spine = Vector3(
				.06 + stroke * (.56 if deep else .31), .21 - .44 * stroke, -.06 + .14 * stroke
			)
			hips = Vector3(
				.05 - .09 * stroke, -.046 - stroke * (.21 if deep else .121), -.043 + .095 * stroke
			)
			if deep:
				spine.y = .124 + .022 * stroke
				spine.z = -.026 - .026 * stroke
				hips = Vector3(.012, -.05 - .238 * stroke, .026 + .11 * stroke)
			if _mode == "extract":
				spine.x = .05 + .31 * stroke
				hips = Vector3(.01, -.06 - .084 * stroke, .03 + .042 * stroke)
			lead = Vector3(-1.75 + .85 * stroke, -.85 + .59 * stroke, .26 - .13 * stroke)
			free = Vector3(-.61 + .13 * stroke, -.58, .18 + .15 * stroke)
			look = .34
			turn = -.21 * stroke
			_tool.rotation.x = .78 + .39 * stroke
		"weave", "stitch", "leather", "inscribe":
			var pull := _pull() if _mode == "stitch" else 0.
			var stamp := _stamp() if _mode == "leather" else 0.
			var cross := sin(TAU * t * .873) if _mode == "weave" else 0.
			var trace := sin(TAU * smoothstep(.11, 1.36, t)) if _mode == "inscribe" else 0.
			spine = Vector3(
				.34 - .184 * pull + .117 * stamp + .061 * trace,
				-.087 + .165 * cross - .098 * pull,
				-.064 * cross - .058 * stamp
			)
			hips = Vector3(
				.018 + .053 * cross, -.094 + .052 * pull - .048 * stamp, .051 + .036 * trace
			)
			turn = .15 * cross - .23 * pull + .14 * stamp
			grip = .08 * cross + .12 * trace
			lead = Vector3(-.72, -.81, .15)
			free = Vector3(-.65, -.53, .063)
			look = .437 - .184 * pull - .058 * trace
			opening = .21
		"cook", "alchemy":
			var side := cos(TAU * t * (1.28 if _mode == "cook" else -.84))
			spine = Vector3(.32 + .022 * beat, -.09 + .08 * side, .02 * beat)
			hips = Vector3(.033 * side, -.06, .04)
			lead = Vector3(-.84 + .075 * beat, -.8 - .054 * beat, .02 + .03 * side)
			free = Vector3(-.48, -1.01, .066)
			look = .39
			turn = -.29 + .045 * side
			grip = .15 * side
			_tool.rotation.x = -.24 - .12 * beat
		"haul":
			if haul_pose:
				_stroke = haul_pose.pull
				focus = haul_pose.knot
			var brace := sin(PI * _stroke)
			spine = Vector3(.34 - .50 * _stroke, .13 - .26 * _stroke, -.045 * brace)
			hips = Vector3(.024, -.093 - .058 * brace, -.123 * _stroke)
			lead = Vector3(-.58, -.95, .035)
			free = Vector3(-.82, -.44, -.035)
			look = .22 - .11 * _stroke
			opening = .04
			turn = -.12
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
			if _mode == "trace":
				reach = smoothstep(.04, .41, t) * (1. - smoothstep(1.06, 1.47, t))
			pick = reach
			var gather := smoothstep(.40, .55, t) * (1. - smoothstep(.76, .97, t))
			opening = .45 + .51 * reach - .83 * gather
			spine = Vector3(.39 + .54 * reach, .11 + .36 * reach, .16 * reach)
			hips = Vector3(.033 - .042 * reach, -.174 - .28 * reach, -.106)
			lead = Vector3(-.36 - .11 * reach, -.32, .31)
			free = Vector3(-.66 - .56 * reach, -1.22 + 1.13 * reach, .13 - .24 * reach)
			look = .33 + .17 * reach
			turn = .32 * reach
			if _mode in HARVEST:
				look += .216 * smoothstep(.56, .83, t)
				opening *= 1. - .74 * smoothstep(.51, .693, t)
			if _mode in ["apiary", "wheat"]:
				spine = Vector3(.17 + .171 * reach, .143 * reach, .026)
				hips = Vector3(.02, -.068 - .105 * reach, .039)
				look = .377
			elif _mode == "redcap":
				grip = .22 * sin(PI * gather)
				spine.y += .17 * gather
			elif _mode == "apple":
				hips.x -= .086 * reach
			if _mode in HARVEST:
				var rise := smoothstep(.75, 1.23, t)
				spine = spine.lerp(Vector3(.084, .165 + .065 * sin(t * 4.15), .018), rise)
				hips = hips.lerp(Vector3(-.021, -.063, .016), rise)
				look = lerpf(look, .463 - .09 * sin((t - .88) * 4.15), rise)
				if _mode == "listen":
					spine.z -= .17 * rise
					look -= .38 * rise
					turn = -.28 * rise
	# A loose pickup has no authored contact point to drive the wrist solver.
	# Preserve the measured reach at contact, blending back into the class stance.
	var reach_hips := hips
	var reach_spine := spine
	_technique(t)
	if _mode == "gather":
		var contact := smoothstep(.41, .95, pick)
		hips = hips.lerp(reach_hips, contact)
		spine = spine.lerp(reach_spine, contact)
	return true


# Immediate story interactions are short observations. Never conjure a
# resource model or transfer an item before its server-side award.
func _inspect_posture(t: float) -> void:
	var follow := smoothstep(.66, 1.21, t)
	pick = smoothstep(.08, .51, t) * (1. - smoothstep(1.14, 1.42, t))
	var bend := pick * (1. - .83 * follow)
	_ik.elbow = Vector2.ZERO
	lead = Vector3(-.37, -.31, .16)
	free = Vector3(-.17, -.44, .12)
	look = .16
	opening = .83
	match _mode:
		"study_npc":
			# Nod in greeting, then raise the open palm.
			spine = Vector3(.25 * bend, -.035, .026)
			hips = Vector3(-.055, -.038 * bend, -.016)
			look = .124 * sin(TAU * t)
			lead = Vector3(-.72, -1.48, .43)
		"study_loot":
			var lift := smoothstep(.35, .68, t)
			pick = smoothstep(.025, .34, t) * (1. - smoothstep(.63, .82, t))
			var crouch := pick * (1. - .88 * lift)
			spine = Vector3(.78, -.15, .08) * crouch
			hips = Vector3(-.046, -.395, .077) * crouch
			look = .35 * crouch
			opening *= 1. - .88 * smoothstep(.28, .39, t)
		"study_flower":
			spine = Vector3(.84 * pick, .17 * pick, -.08)
			hips = Vector3(.043, -.413 * pick, .086 * pick)
			look = .34
		"study_treasure":
			spine = Vector3(.55 * bend, -.076, .018)
			hips = Vector3(.016, -.33 * bend, .088 * bend)
			look = .22 + .26 * follow
			opening *= 1. - .78 * follow
		"study_ore":
			spine = Vector3(.34 * pick, .19 * sin(t * 16.), .061)
			hips = Vector3(.04, -.13 * pick, .102 * pick)
			opening = .06
		_:
			spine = Vector3(.27 * pick, .094 * sin(t * 4.), 0.)
			hips = Vector3(.0, -.145 * pick, .062)
			look = .19 * pick


func _inspect_hands(blend: float) -> void:
	var t := _elapsed
	var extent := clampf(_ik.rig.to_local(focus).z, .49, .87)
	var contact := blend * pick
	match _mode:
		"study_npc":
			var wave := Vector3(.394 + .136 * sin(t * 12.), 1.63, .367)
			_ik.reach(_ik.right, wave, contact * smoothstep(.38, .71, t))
		"study_loot":
			var lift := smoothstep(.35, .68, t)
			var take := Vector3(.11, .19, extent).lerp(Vector3(.26, .88, .19), lift)
			_ik.reach(_ik.right, take, contact)
			_ik.reach(_ik.left, Vector3(-.32, .58 + .32 * lift, .37), contact)
		"study_flower":
			var trace := lerpf(-.28, .095, smoothstep(.44, 1.16, t))
			_ik.reach(_ik.left, Vector3(trace, .169, extent), contact)
			_ik.reach(_ik.right, Vector3(.31, .564, .334), contact)
		"study_treasure":
			# Trace both hands back toward the face to appraise the find.
			var raised := smoothstep(.61, 1.15, t)
			var spot := Vector3.UP * .629 + Vector3.BACK * extent
			var lifted := spot.lerp(Vector3(.0, 1.256, .428), raised)
			_ik.reach(_ik.left, lifted + Vector3(-.124, .0, .0), contact)
			_ik.reach(_ik.right, lifted + Vector3(.217 - .133 * raised, .077, .02), contact)
		"study_ore":
			var knock := pow(maxf(0., cos((t - .56) * 16.)), 2.)
			_ik.reach(_ik.right, Vector3(.087, 1.056, extent - .19 * (1. - knock)), contact)
			_ik.reach(_ik.left, Vector3(-.26, .883, extent), contact)
		_:
			var rise := smoothstep(.54, 1.16, t)
			var spot := Vector3(.0, .74 + .37 * rise, extent - .13 * rise)
			_ik.reach(_ik.left, spot + Vector3(-.255, .109, 0.), contact)
			_ik.reach(_ik.right, spot + Vector3(.14, .0, .0), contact)


# Shift around the task, never move the bench, the impact point or the
# harvesting hand. The elbow poles and free-hand paths then drive the arm solve.
func _technique(t: float) -> void:
	var load := _stroke
	if _mode in HARVEST:
		load = pick
	elif _mode == "fish":
		load = smoothstep(.14, .44, t) * (1. - smoothstep(.62, 1.02, t))
	elif _mode == "leather":
		load = _stamp()
	elif _mode == "stitch":
		load = 1. - _pull()
	elif _mode in ["cook", "alchemy", "weave", "inscribe"]:
		var rate := 1.28 if _mode == "cook" else .84 if _mode == "alchemy" else .873
		load = .5 - .5 * cos(TAU * rate * t)
	var lift := 1. - load
	var back := smoothstep(.39, .94, t) * lift
	var swing := 1. - 2. * load
	_carry = Vector3.ZERO
	_appraise = Vector3.ZERO
	_guide = Vector3.ZERO
	_ik.elbow = Vector2.ZERO
	match career:
		"Mill Warden", "Oathkeeper":
			# Plant on the left hip. The other arm stays low and braced.
			hips += Vector3(-.065, -.048, .031) * (.44 + .56 * load)
			spine.z += .124 * load
			_ik.elbow = Vector2(.29, -.39)
			_guide = Vector3(-.067, .018, -.066) * lift
			_appraise = Vector3(-.072, -.084, .015)
		"Stonebreaker", "Ironbound":
			# Compress then drive with both shoulders, elbows flared.
			hips += Vector3(.019 * swing, -.096 + .032 * load, .045)
			spine.x += .143 * lift
			_ik.elbow = Vector2(.62, .56)
			_carry = Vector3(.073, -.082, -.048)
			_appraise = Vector3(.022, -.139, .029)
			_guide = Vector3(-.066, .086, -.01) * back
		"Pine Hunter", "Skald":
			# Offset the hips and sight down the working arm.
			hips += Vector3(.088 * lift, -.045, .024)
			spine += Vector3(.092 * lift, -.18 * lift, -.142 * lift)
			look += .091 * swing
			_ik.elbow = Vector2(-.31, .36 * swing)
			_carry = Vector3(.087, -.057, .013)
			_appraise = Vector3(.065, .036, .027)
		"Frostblade":
			# Narrow arc, crossing from one hip to the other on release.
			hips.x += .084 * swing
			spine.y -= .23 * swing
			_ik.elbow = Vector2(-.46, -.35)
			_guide = Vector3(-.04, .059, -.101) * lift
			_carry = Vector3(-.055, -.036, .063)
			_appraise = Vector3(.073, -.077, -.039)
		"Springkeeper":
			# Cushion contact and lift the sample between open palms.
			spine.z -= .136 * swing
			hips.y -= .059 * load
			look -= .12 * back
			_ik.elbow = Vector2(.11, .52 * lift)
			_guide = Vector3(-.058, -.039, -.013) * back
			_appraise = Vector3(.041, .069, -.057)
			opening += .16 * lift
		"Fen Druid":
			# Settle over the work, drawing the sample low and wide.
			hips += Vector3(-.085 * lift, -.089, .059)
			spine += Vector3(.144 * lift, .158 * swing, .123 * lift)
			_ik.elbow = Vector2(.29, .49)
			_carry = Vector3(.002, -.11, .073)
			_appraise = Vector3(-.121, -.143, .011)
			_guide = Vector3(.049, .041, .043) * lift
		"Field Alchemist":
			# Bring the piece to eye level for a closer examination.
			spine.z += .186 * lift
			spine.x += .126 * load
			hips.z += .047
			look -= .227 * back
			_appraise = Vector3(.089, .144, -.069)
			_guide = Vector3(-.008, .097, -.071) * back
			_ik.elbow = Vector2(-.24, .26)
		"Ember Mage":
			# Fan the free arm clear on the backswing.
			hips.x -= .057 * swing
			spine.y += .219 * lift
			spine.z -= .093 * load
			_ik.elbow = Vector2(.24, .72 * lift)
			_guide = Vector3(-.13, .158, -.072) * lift
			_appraise = Vector3(-.081, .057, -.025)
			_carry = Vector3(.069, .051, -.044)
		"Dusk Knight":
			# Keep the shoulders square, draw the tool back on a high guard.
			hips += Vector3(-.052 * lift, -.024 * load, .029)
			spine.y *= .45
			spine.x -= .088 * lift
			_ik.elbow = Vector2(.43 * swing, -.26)
			_carry = Vector3(-.018, .114, -.041)
			_guide = Vector3(.041, .049, -.11) * lift
			_appraise = Vector3(.056, -.058, -.105)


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
	if mode == "water":
		return WATER.can()
	if mode == "reap":
		_part.begin(Mesh.PRIMITIVE_TRIANGLES)
		_shaft(Vector3(0, 0, -.094), Vector3(0, 0, .143), .025, .022, WOOD)
		_shaft(Vector3(0, 0, .102), Vector3(0, 0, .146), .028, .028, BRASS)
		var edge := Vector3(0., 0., .146)
		for i in range(1, 10):
			var angle := i * .325
			var next := Vector3(.108 * (cos(angle) - 1.), 0., .146 + .098 * sin(angle))
			_shaft(edge, next, .023 - .002 * (i - 1), .023 - .002 * i, STEEL)
			edge = next
		return _finish()
	if (
		mode not in ["grind", "bake", "mine", "forge", "craft", "fish", "cook", "alchemy", "plant"]
		and mode not in SEW
	):
		return null
	_part.begin(Mesh.PRIMITIVE_TRIANGLES)
	var z := Vector3.BACK
	var y := Vector3.UP
	if mode in SEW:
		_needle(mode)
		return _finish()
	if mode in ["grind", "bake"]:
		var length := .64 if mode == "bake" else .32
		_shaft(-z * .137, z * length, .026, .019, WOOD)
		_shaft(z * .13, z * .158, .031, .031, BRASS)
		if mode == "bake":
			for i in 9:
				var side := Vector3.RIGHT * (i - 4) * .031
				_shaft(side + z * (.54 + .013 * absf(i - 4)), side + z * .85, .022, .016, Color("c99a60"))
		else:
			_shaft(z * .26, z * .43, .032, .088, Color("ab7039"))
			_shaft(z * .422, z * .436, .076, .075, Color("eac47e"))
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


func _crop(kind: String) -> ArrayMesh:
	_part.begin(Mesh.PRIMITIVE_TRIANGLES)
	var root := Vector3.BACK * .068
	match kind:
		"wheat":
			for i in 8:
				var dir := Vector3.UP.rotated(Vector3.BACK, i * 2.4)
				var stalk := root * (3.4 + .35 * (i % 3)) + dir * .072
				_shaft(-stalk * .43, stalk, .009, .007, Color("b89042"))
				_shaft(stalk, stalk + root, .011, .024, Color("d9942c"))
				_shaft(stalk + root, stalk + root * 2.1, .024, .002, Color("ffdd82"))
			_shaft(-root * .2, root * .24, .031, .031, Color("6f4329"))
		"apiary":
			for i in 7:
				var angle := TAU * i / 6
				var tile := (
					root if i == 6 else root + Vector3(.052 * cos(angle), 0., .052 * sin(angle))
				)
				_shaft(
					tile - Vector3.UP * .024, tile + Vector3.UP * .024, .03, .03, Color("da9130")
				)
				_shaft(
					tile + Vector3.UP * .024, tile + Vector3.UP * .026, .023, .022, Color("ffca4b")
				)
		"redcap":
			_shaft(Vector3.ZERO, root, .018, .031, Color("e7c594"))
			_shaft(root, root * 1.35, .081, .065, Color("a64423"))
			_shaft(root * 1.35, root * 1.74, .065, .014, Color("d0743f"))
		"pumpkin":
			for i in 8:
				var rib := Vector3.UP.rotated(Vector3.BACK, TAU * i / 8.) * .067
				_shaft(root * .25, root + rib, .029, .047, Color("e67f27"))
				_shaft(root + rib, root * 2., .047, .026, Color("d96721"))
			_shaft(root * 1.81, root * 2.54, .018, .008, Color("63723b"))
		"sunroot":
			_shaft(root * -.73, root * 1.55, .006, .047, Color("ef9f31"))
			for i in 4:
				var leaf := Vector3.UP.rotated(Vector3.BACK, i * 1.57) * .061
				_shaft(root * 1.52, root * 2.94 + leaf, .027, .001, Color("7f9a42"))
		"flax", "sage", "blossom", "listen", "reap":
			var bloom := Color({"flax": "78acff", "sage": "c897d8", "blossom": "f4d9ab", "listen": "f9fcff", "reap": "8fb2ef"}[kind])
			for i in 5:
				var tip := Vector3.UP.rotated(Vector3.BACK, i * 2.4) * .062 + root * (2.3 + .2 * i)
				_shaft(-root, tip, .007, .004, Color("628039"))
				_shaft(tip, tip + root * .42, .026, .012, bloom)
		"apple":
			_shaft(root * .24, root, .04, .072, Color("a32623"))
			_shaft(root, root * 1.95, .072, .038, Color("c13523"))
			_shaft(root * 1.87, root * 2.44, .009, .004, WOOD)
			_shaft(root * 2.04, root * 2.35 + Vector3.RIGHT * .076, .018, .002, Color("75953a"))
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


func _finish() -> ArrayMesh:
	_part.generate_normals()
	var finish := StandardMaterial3D.new()
	finish.vertex_color_use_as_albedo = true
	finish.vertex_color_is_srgb = true
	finish.cull_mode = BaseMaterial3D.CULL_DISABLED
	_part.set_material(finish)
	return _part.commit()

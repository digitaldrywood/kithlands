extends SceneTree
## Run with godot --headless --path godot --script "$PWD/scripts/field_contacts_test.gd"
const TRAIL := preload("res://hedgerow.gd")
const ACTOR := preload("res://field_actor.gd")
const STEPS := 120
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _check_hare(hz: int, startled: bool, resting := false) -> void:
	var den := TRAIL.new()
	root.add_child(den)
	den.populate("alden", Vector2.ZERO, "Hare")
	var a: Dictionary = den.trails.back()
	a.home = Vector3.ZERO
	a.alert = 1.61 if startled else 0.
	var pads := {}
	for side in ["L", "R"]:
		for end in ["Front", "Back"]:
			var key: String = "Hare" + end + side
			var leg: MeshInstance3D = a.body.get_node(key)
			var toes := PackedVector3Array()
			for vertex in leg.mesh.get_faces():
				if vertex.y < leg.get_aabb().position.y + .05:
					toes.append(vertex)
			pads[key] = toes
	var planted := {}
	var drift := 0.
	var height := 0.
	var clearance := 1.
	var reach := 0.
	var hops := 0
	var airborne := false
	var reversed := false
	var turned := false
	for tick in range(hz * 6):
		var dt := 1. / hz
		den._hare_hop(a, dt, tick * dt, resting)
		var flying: bool = a.rise > .00001
		if flying:
			planted.clear()
			height = maxf(height, a.rise)
			if not reversed and a.gait >= PI:
				a.goal = -1.
				reversed = true
			if a.hop.from == a.hop.to:
				turned = true
		elif airborne:
			hops += 1
		airborne = flying
		for side in ["L", "R"]:
			for end in ["Front", "Back"]:
				var key: String = "Hare" + end + side
				var leg: MeshInstance3D = a.body.get_node(key)
				var sole := leg.to_global(Vector3(0., leg.get_aabb().position.y, .092 if end == "Front" else .115))
				for toe in pads[key]:
					clearance = minf(clearance, leg.to_global(toe).y)
				if flying:
					if end == "Front" and a.gait > PI:
						reach = maxf(reach, a.root.to_local(sole).z)
					continue
				if planted.has(key):
					drift = maxf(drift, sole.distance_to(planted[key]))
				else:
					planted[key] = sole
		if a.wait > 0.:
			break
	print("Hare ", hz, " Hz, resting ", resting, ", startled ", startled, ", drift ", drift, ", height ", height, ", clearance ", clearance, ", reach ", reach)
	if drift > .002 or height < (.1 if resting else .13) or clearance < -.004 or reach < (.25 if resting else .26) or not turned or hops < 3 or a.u != -1. or airborne:
		failed = true
	den.free()


func _hare_deck(hz: int, step: float, urgent: bool) -> void:
	var den := TRAIL.new()
	root.add_child(den)
	den.populate("alden", Vector2.ZERO, "Hare")
	var a: Dictionary = den.trails.back()
	var edge: float = a.span * (.5 if urgent else .25)
	den.elevation = func(p: Vector3) -> float: return step if p.x >= edge else 0.
	a.alert = 1.61 if urgent else 0.
	var error := 0.
	var tilt := 0.
	var samples := 0
	for tick in hz:
		den._hare_hop(a, 1. / hz, float(tick) / hz, false)
		var ground := step if a.root.position.x >= edge else 0.
		if absf(a.root.position.y - ground) > .001:
			failed = true
		if a.hop.is_empty():
			break
		if a.rise <= .00001:
			continue
		var phase: float = a.gait / TAU
		var expected := .22 + phase * step + 4.905 * float(a.hop.air) ** 2 * phase * (1. - phase)
		error = maxf(error, absf(a.body.global_position.y - expected))
		tilt = maxf(tilt, absf(a.body.global_basis.x.normalized().y))
		samples += 1
	print("Hare deck ", hz, " Hz, step ", step, ", urgent ", urgent, ", error ", error, ", roll ", tilt)
	if samples < hz * .29 or error > .001 or tilt > .005 or absf(a.body.global_position.y - .22 - step) > .001:
		failed = true
	den.free()


func _check_crab(hz: int, grade := 0.) -> void:
	var den := TRAIL.new()
	root.add_child(den)
	den.populate("fenn", Vector2.ZERO, "Crab")
	if grade != 0.:
		den.elevation = func(p: Vector3) -> float: return grade * p.z
	var a: Dictionary = den.trails.back()
	a.pace = 1.
	a.wait = 0.
	var toes := {}
	for side in ["L", "R"]:
		for i in 4:
			var leg: MeshInstance3D = a.body.find_child("CrabShin" + side + str(i), true, false)
			var tip := Vector3.UP
			for vertex in leg.mesh.get_faces():
				if vertex.y < tip.y:
					tip = vertex
			toes[leg] = tip
	var drift := 0.
	var gap := 0.
	var planted := {}
	var dt := 1. / hz
	for direction in [1., -1.]:
		a.goal = direction
		var lifted := {}
		var held := {}
		for tick in range(hz >> 1):
			den._advance(Vector3(5., 0., 0.), tick * dt, {}, dt)
			for leg: MeshInstance3D in toes:
				var toe := leg.to_global(toes[leg])
				var rise := toe.y - grade * toe.z - .002
				for part: Node3D in [leg, leg.get_parent()]:
					if not part.basis.is_equal_approx(part.basis.orthonormalized()):
						failed = true
				if not _trail_stance(a, leg.name):
					planted.erase(leg)
					if rise > .035:
						lifted[leg] = true
				elif planted.has(leg):
					gap = maxf(gap, absf(rise))
					drift = maxf(drift, toe.distance_to(planted[leg]))
					held[leg] = true
				else:
					planted[leg] = toe
		if lifted.size() != 8 or held.size() != 8 or drift > .002 or gap > .001:
			failed = true
	print("Crab ", hz, " Hz, grade ", grade, ", reversal drift ", drift, ", height error ", gap)
	den.free()


func _check_newt(hz: int, turning: bool, grade := 0.) -> void:
	var den := TRAIL.new()
	root.add_child(den)
	den.populate("rook", Vector2.ZERO, "Newt")
	if grade != 0.:
		den.elevation = func(p: Vector3) -> float: return grade * p.z
	var a: Dictionary = den.trails.back()
	var planted := {}
	var drift := 0.
	var height := 0.
	var sink := 0.
	var dt := 1. / hz
	for tick in range(hz * 3):
		var t := minf(2., tick * dt)
		var distance := t * (3.8 * .29 if turning else 1.025)
		a.root.rotation.y = 3.8 * t if turning else 0.
		a.root.position = Vector3.ZERO if turning else Vector3(0., grade * distance, distance)
		a.gait = fposmod(distance * TAU / TRAIL.NEWT_STRIDE, TAU)
		den._pose(a, t, tick < 2 * hz, dt)
		for key in ["ForeL", "RearR", "ForeR", "RearL"]:
			var foot: Node3D = a.body.find_child("NewtPad" + key, true, false)
			var toe := foot.to_global(Vector3(0., -.022, .075))
			var clearance := toe.y - grade * toe.z
			height = maxf(height, clearance)
			sink = minf(sink, clearance)
			var beat := fposmod(a.gait / TAU + (.5 if key in ["ForeL", "RearR"] else 0.), 1.)
			if beat > .5 or tick < hz / 4:
				planted.erase(key)
			elif planted.has(key):
				drift = maxf(drift, toe.distance_to(planted[key]))
			else:
				planted[key] = toe
			if tick == hz * 3 - 1 and clearance > .004:
				failed = true
	print("Newt ", hz, " Hz, grade ", grade, ", pivot ", turning, ", drift ", drift, ", lift ", height, ", sink ", sink)
	if drift > .004 or height < .035 or sink < -.002:
		failed = true
	den.free()


func _newt_reversal(hz: int, grade: float, side: float) -> void:
	var den := TRAIL.new()
	root.add_child(den)
	den.populate("rook", Vector2.ZERO, "Newt")
	den.elevation = func(p: Vector3) -> float: return grade * p.z
	var a: Dictionary = den.trails.back()
	a.home = Vector3.ZERO
	a.root.position = Vector3.ZERO
	a.u = 0.
	a.wait = 0.
	a.goal = -side
	a.yaw = atan2(a.span, 1.13) + (PI if side < 0. else 0.)
	var planted := {}
	var drift := 0.
	var sink := 0.
	var peak := 0.
	var last := {}
	var contacts := 0
	var turn := 0.
	var reversed := false
	for tick in hz * 2:
		var prior: float = a.yaw
		var visitor := Vector3.BACK * 5. if tick < roundi(.3 * hz) else Vector3.LEFT * side
		den._advance(visitor, float(tick) / hz, {}, 1. / hz)
		var delta := angle_difference(prior, a.yaw)
		if tick == 0:
			turn = delta
		if delta * turn < 0. and absf(delta) > .01:
			reversed = true
		for key in ["ForeL", "RearR", "ForeR", "RearL"]:
			var pad: Node3D = a.body.find_child("NewtPad" + key, true, false)
			var toe := pad.to_global(Vector3(0., -.022, .075))
			if last.has(key):
				peak = maxf(peak, toe.distance_to(last[key]) * hz)
			last[key] = toe
			sink = minf(sink, toe.y - grade * toe.z)
			if a[key].lift > .00001:
				planted.erase(key)
			elif planted.has(key):
				drift = maxf(drift, toe.distance_to(planted[key]))
			else:
				planted[key] = toe
				contacts += 1
	print("Newt pivot interrupt ", hz, " ", side, " ", grade, " drift ", drift, " sink ", sink, " peak ", peak, " contacts ", contacts)
	if not reversed or a.u * side < .1 or contacts < 12 or drift > .004 or sink < -.002 or peak > 12.:
		push_error("Newt lost contact or snapped during a pivot at %d Hz on %.2f grade" % [hz, grade])
		failed = true
	den.free()


func _fox_forage(hz: int) -> void:
	var den := TRAIL.new()
	root.add_child(den)
	den.populate("kest", Vector2.ZERO, "Fox")
	var fox: Dictionary = den.trails.back()
	var head: Node3D = fox.body.get_node("FoxHead")
	var paw: Node3D = fox.body.find_child("FrontPawL", true, false)
	var dt := 1. / hz
	var turn := 0.
	var speed := 0.
	var dip := 0.
	for frame in hz:
		var t := frame * dt
		var fleeing := t >= .75
		fox.alert = 1.61 if fleeing else 0.
		var before := head.global_basis.get_rotation_quaternion()
		var foot := paw.global_position
		den._pose(fox, t + .2, t < .25 or fleeing, dt)
		if frame > 0:
			turn = maxf(turn, before.angle_to(head.global_basis.get_rotation_quaternion()) * hz)
			speed = maxf(speed, foot.distance_to(paw.global_position) * hz)
		dip = maxf(dip, head.rotation.x)
	print("Fox %d Hz: head %.2f rad/s, paw %.2f m/s, forage %.2f rad" % [hz, turn, speed, dip])
	if turn > 13. or speed > 2.5 or dip < .7 or head.rotation.x > -.1:
		failed = true
	den.free()


func _blocked_trail(species: String, side: float, hz: int, circling: bool) -> void:
	var den := TRAIL.new()
	root.add_child(den)
	den.populate("alden", Vector2.ZERO, species)
	var animal: Dictionary = den.trails.back()
	var dt := 1. / hz
	var closest := INF
	var incoming := Vector3(side * .94, 0., side * .15)
	for tick in 3 * hz:
		var blocked := tick >= roundi(.2 * hz)
		var visitor := incoming if blocked else Vector3.LEFT * side
		if circling:
			var angle := PI * minf(1., tick * dt / .68)
			visitor = Vector3(-1.48 * side * cos(angle), 0., 1.48 * sin(angle))
		den._advance(animal.home + visitor, tick * dt, {}, dt)
		if blocked:
			closest = minf(closest, animal.root.position.distance_to(animal.home + visitor))
	print(species, " ", hz, " Hz circle " if circling else " Hz approach ", side, " clearance ", closest, " end ", animal.u * side)
	if closest < .3 or animal.u * side > -.75:
		failed = true
	den.free()


func _check_escape(species: String, side: float, hz: int) -> void:
	var den := TRAIL.new()
	root.add_child(den)
	den.populate("alden", Vector2.ZERO, species)
	var animal: Dictionary = den.trails.back()
	animal.home = Vector3.ZERO
	animal.u = side * .15
	animal.root.position = Vector3.RIGHT * animal.u * animal.span
	var dt := 1. / hz
	var held := true
	for tick in 6 * hz:
		den._advance(Vector3.ZERO, tick * dt, {}, dt)
		if tick > 3 * hz and (not is_equal_approx(animal.u, side) or animal.get("hop")):
			held = false
	var departed := false
	for tick in 6 * hz:
		den._advance(Vector3.BACK * 5., 6. + tick * dt, {}, dt)
		if animal.u * side < .8:
			departed = true
			break
	if not held or not departed:
		push_error("%s blocked path at %s Hz, side %s, held %s, departed %s" % [species, hz, side, held, departed])
		failed = true
	den.free()


func _trail_stance(animal: Dictionary, key: String) -> bool:
	if animal.species == "Hare":
		return animal.get("rise", 0.) <= .00001
	if animal.pace == 0.:
		return true
	var phase: float = animal.gait / TAU
	if animal.species == "Crab":
		if key in ["CrabShinL0", "CrabShinL2", "CrabShinR1", "CrabShinR3"]:
			phase += .5
	else:
		if key.ends_with("L"):
			phase += .5
		if "Hind" in key or "Rear" in key:
			phase += .5
	return fposmod(phase, 1.) <= (.41 if animal.species == "Fox" else .5)


func _trail_ground(place: String, species: String, deck: float, slope := 0., hz := 60) -> void:
	var field := preload("res://field_footing.gd").new()
	var residents := preload("res://region_residents.gd").new()
	root.add_child(residents)
	field.configure({}, residents)
	var den := residents._critters
	den.populate(place, Vector2.ZERO, species)
	var animal: Dictionary = den.trails.back()
	if deck > 0.:
		var paving := PlaneMesh.new()
		paving.size = Vector2(5., 5.)
		field.place(paving, Transform3D(Basis.IDENTITY, Vector3(0., deck, 2.77)), true)
	if slope:
		den.elevation = func(at: Vector3): return slope * smoothstep(.18, .78, at.x) + (at.z - 2.77) * .08
	animal.wait = .25
	animal.alert = 1.
	var peak := 0.
	var planted := {}
	var soles := {}
	var parts := {
		"Fox": ["FrontPaw", "HindPaw"],
		"Hare": ["HareFront", "HareBack"],
		"Newt": ["NewtPadFore", "NewtPadRear"],
		"Crab": ["CrabShinL", "CrabShinR"]
	}
	for prefix: String in parts[species]:
		for suffix: String in (["0", "1", "2", "3"] if species == "Crab" else ["L", "R"]):
			var paw: MeshInstance3D = animal.body.find_child(prefix + suffix, true, false)
			soles[paw] = paw.mesh.get_faces()
	for frame in hz:
		den._advance(Vector3.ZERO, float(frame) / hz, {}, 1. / hz)
		for paw: MeshInstance3D in soles:
			if not _trail_stance(animal, paw.name):
				continue
			var bottom := INF
			for vertex: Vector3 in soles[paw]:
				var at := paw.global_transform * vertex
				var height: float = den.elevation.call(at) if slope else deck
				bottom = minf(bottom, at.y - height)
			peak = maxf(peak, absf(bottom))
			if animal.pace == 1. and animal.u > 0.:
				planted[paw] = true
	print(species, " Hz ", hz, " ground ", deck, " slope ", slope, " planted error ", peak, " moving feet ", planted.size())
	if peak > (.005 if not slope else .01) or planted.size() != soles.size():
		failed = true
	residents.free()


func _fox_turn(hz: int, side: float, grade: float, out: String) -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(510, 338)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var den := TRAIL.new()
	stage.add_child(den)
	den.populate("kest", Vector2.ZERO, "Fox")
	den.elevation = func(at: Vector3) -> float: return grade * at.z
	var a: Dictionary = den.trails.back()
	a.home = Vector3.ZERO
	a.goal = side
	a.wait = 2.
	var dt := 1. / hz
	var paws: Array[Node3D] = []
	for end in ["Front", "Hind"]:
		for tag in ["L", "R"]:
			paws.append(a.body.find_child(end + "Paw" + tag, true, false))
	for tick in hz:
		den._advance(Vector3.RIGHT * 5., tick * dt - 1., {}, dt)
	var camera: Camera3D
	if out and side == 1. and hz == 60 and grade == 0.:
		DirAccess.make_dir_recursive_absolute(out)
		camera = Camera3D.new()
		stage.add_child(camera)
		camera.projection = Camera3D.PROJECTION_ORTHOGONAL
		camera.size = 1.68
		preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("324352"))
		camera.position = Vector3(1.7, 1.27, -.72)
		camera.look_at(Vector3(0., .29, 0.))
		for index in 13:
			for dir in [0., PI * .5]:
				var line := MeshInstance3D.new()
				line.mesh = BoxMesh.new()
				line.mesh.size = Vector3(.005, .005, 2.4)
				line.rotation.y = dir
				line.position = line.basis.x * (index - 6.) * .2
				stage.add_child(line)
	var drift := 0.
	var mismatch := 0.
	var velocity := 0.
	var contacts := 0
	var planted := {}
	var previous := {}
	var angular := 0.
	for tick in roundi(hz * 1.75):
		var prior: float = a.yaw
		den._advance(Vector3.RIGHT * side, tick * dt, {}, dt)
		angular = maxf(angular, absf(angle_difference(prior, a.yaw)) * hz)
		for paw in paws:
			var at := paw.global_position - paw.global_basis.y * .058
			if previous.has(paw):
				velocity = maxf(velocity, at.distance_to(previous[paw]) * hz)
			previous[paw] = at
			if not _trail_stance(a, paw.name):
				planted.erase(paw)
				continue
			if not planted.has(paw):
				contacts += 1
				planted[paw] = at
			drift = maxf(drift, at.distance_to(planted[paw]))
			mismatch = maxf(mismatch, absf(at.y - grade * at.z))
		if camera and tick in [0, 2, 4, 6, 8, 10, 12, 15, 18, 22, 26, 30, 34, 39]:
			await process_frame
			await RenderingServer.frame_post_draw
			if stage.get_texture().get_image().save_png(out.path_join("turn-%02d.png" % tick)) != OK:
				failed = true
	print("Scatter ", hz, " ", side, " ", grade, " drift ", drift, " height ", mismatch, " speed ", velocity, " turn ", angular, " contacts ", contacts, " goal ", a.u)
	if drift > .002 or mismatch > .005 or velocity > 7.5 or angular > 5.:
		push_error("Fox lost footing or snapped during escape at %d Hz on %.2f grade" % [hz, grade])
		failed = true
	if contacts < 12 or not is_equal_approx(a.u, -side):
		push_error("Fox failed to step away from visitor")
		failed = true
	stage.free()


func _tail_turn(species: String, hz: int) -> void:
	var den := TRAIL.new()
	root.add_child(den)
	var tails: Array[Node3D] = []
	for side: float in [-1., 1.]:
		den.populate("kest", Vector2.ZERO, species)
		var animal: Dictionary = den.trails.back()
		animal.wait = 10.
		animal.yaw = atan2(animal.span, 1.13) - side * 1.25
		tails.append(animal.body.get_node("Brush" if species == "Fox" else "NewtTail"))
	var dt := 1. / hz
	var trace := PackedFloat64Array()
	for tick in hz * 2:
		for animal in den.trails:
			animal.goal = -1. if tick >= hz / 5 and tick < 2 * hz / 5 else 1.
		den._advance(Vector3.RIGHT * 5., tick * dt, {}, dt)
		trace.append(angle_difference(tails[0].rotation.y, tails[1].rotation.y) * .5)
	var lag := trace[hz / 5]
	var reverse := trace[2 * hz / 5 - 1]
	var label := "%s %d Hz tail %.3f reverse %.3f rest %.4f" % [species, hz, lag, reverse, trace[-1]]
	print(label)
	if lag > -.10 or reverse < .10 or absf(trace[-1]) > .001:
		push_error(label)
		failed = true
	den.free()


func _run() -> void:
	for hz in [30, 60, 120]:
		for species in ["Crab", "Fox", "Newt", "Hare"]:
			for side: float in [-1., 1.]:
				_blocked_trail(species, side, hz, false)
				_blocked_trail(species, side, hz, true)
	if "--blocked-trail" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	for hz in [30, 60, 120]:
		for species in ["Fox", "Newt"]:
			_tail_turn(species, hz)
	if "--tail-turn" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	for hz in [30, 60, 120]:
		for side in [-1., 1.]:
			for grade in [0., .15, -.15]:
				await _fox_turn(hz, side, grade, OS.get_environment("STUDIO_OUT"))
	if "--fox-turn" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	for deck in [0., .085]:
		_trail_ground("kest", "Fox", deck)
		_trail_ground("rook", "Newt", deck)
		_trail_ground("alden", "Hare", deck)
		_trail_ground("fenn", "Crab", deck)
	for hz in [30, 60, 120]:
		for slope in [-.085, .085]:
			_trail_ground("kest", "Fox", 0., slope, hz)
			_trail_ground("rook", "Newt", 0., slope, hz)
			_trail_ground("alden", "Hare", 0., slope, hz)
			_trail_ground("fenn", "Crab", 0., slope, hz)
	for hz in [24, 60, 120]:
		_fox_forage(hz)
	if "--fox-forage" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	for hz in [30, 60, 120]:
		for species in ["Crab", "Fox", "Newt", "Hare"]:
			for side: float in [-1., 1.]:
				_check_escape(species, side, hz)
		_check_crab(hz)
		_check_crab(hz, .18)
		_check_crab(hz, -.18)
		_check_newt(hz, false)
		_check_newt(hz, true)
		_check_newt(hz, false, .18)
		_check_newt(hz, false, -.18)
		for grade in [-.18, .18]:
			for side in [-1., 1.]:
				_newt_reversal(hz, grade, side)
		_check_hare(hz, false, true)
		_check_hare(hz, false)
		_check_hare(hz, true)
		for step in [-.085, .085]:
			_hare_deck(hz, step, false)
			_hare_deck(hz, step, true)
	var den := TRAIL.new()
	root.add_child(den)
	den.populate("vale", Vector2.ZERO, "Fox")
	var animal: Dictionary = den.trails.back()
	animal.root.position = Vector3.ZERO
	animal.pace = 1.
	var fox: Node3D = animal.body
	var peak := 0.
	var slide := 0.
	var last := {}
	for tick in STEPS:
		var beat := tick / float(STEPS)
		animal.gait = TAU * beat
		animal.root.position.z = beat * TRAIL.FOX_STRIDE
		den._pose(animal, beat, true, 1. / STEPS)
		for side in ["L", "R"]:
			for end in ["Front", "Hind"]:
				var key: String = end + "Paw" + side
				var pad := fox.find_child(key, true, false) as Node3D
				var phase := fposmod(
					beat + (.5 if side == "L" else 0.) + (.5 if end == "Hind" else 0.), 1.
				)
				if phase > .41:
					last.erase(key)
					continue
				var at := pad.global_position
				if last.has(key):
					slide = maxf(slide, absf(at.z - last[key]))
				else:
					last[key] = at.z
				peak = maxf(peak, absf(at.y - .058))
	print("Fox plant drift: ", peak, " m vertical, ", slide, " m along trail")
	if peak > .002 or slide > .002:
		failed = true
	den.free()
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.spawn({"id": "1", "kind": "goblin", "x": 0., "z": 0.}, true)
	actor.set_process(false)
	actor.rotation = Vector3.ZERO
	actor.motion = 1.
	for speed: float in [0., 1.75, 3.2, 4.]:
		peak = 0.
		slide = 0.
		last.clear()
		actor.motion = 0. if speed == 0. else 1.
		for tick in range(240):
			actor.phase += 1. / 60.
			actor._creature.advance(actor, Vector3.BACK * speed / 60., 1. / 60., 0., 0.)
			var contact := lerpf(.59, .32, actor._creature._running)
			if tick < 65:
				continue
			for side in ["L", "R"]:
				var leg := actor.body.get_node("Fore" + side) as Node3D
				var foot := leg.get_node("Knee" + side + "/Boot" + side) as Node3D
				var phase := fposmod(actor._creature._cycle + (.5 if side == "R" else 0.), 1.)
				if phase > contact:
					last.erase(side)
					continue
				var at := foot.global_position
				var planted := at.z + speed * tick / 60.
				if last.has(side):
					slide = maxf(slide, absf(planted - last[side]))
				else:
					last[side] = planted
				peak = maxf(peak, absf(at.y - .121 * actor.rig.scale.y))
		print("Goblin ", speed, " m/s plant drift ", peak, " m vertical, ", slide, " m along path")
		if peak > .009 or slide > .015:
			failed = true
	actor.free()
	_ramp_checks()
	_enemy_contacts()
	_stones()
	quit(1 if failed else 0)


# Kest has the steepest starter grade. Follow it uphill and downhill,
# traverse the slope sideways, then cross a deck junction at an angle.
func _ramp_checks() -> void:
	var field := preload("res://field_footing.gd").new()
	var grade := preload("res://homeland_grade.gd").new("kest", Vector2(-210., 0.))
	field.grades.append(grade)
	var start := Vector3(-204., 0., 0.)
	for kind: String in ["wolf", "goblin"]:
		var actor := ACTOR.new()
		root.add_child(actor)
		actor.spawn({"id": "1", "kind": kind, "x": 0., "z": 0.}, true)
		actor.set_process(false)
		actor.ground = field
		actor.motion = 1.
		for yaw: float in [PI * .5, PI * -.5, 0., .83]:
			actor.rotation.y = yaw
			var peak := 0.
			var slip := 0.
			var last := {}
			var count := 0
			for tick in 550:
				var step_distance := .038
				actor.position = start + actor.basis.z * (step_distance * tick)
				if yaw < 0.:
					actor.position.x += 17.
				if yaw == 0.:
					actor.position.x += 6.
				actor.position.y = field.height(actor.position)
				actor._slope()
				actor.phase += 1. / 60.
				var creature := actor._creature
				creature.advance(actor, Vector3.BACK * step_distance, 1. / 60., 0., 0.)
				if tick < 60:
					continue
				var contact := lerpf(.59, .32, creature._running)
				for key: String in ["ForeL", "ForeR", "HindL", "HindR"]:
					var joint := actor.body.get_node_or_null(key) as Node3D
					if joint == null:
						continue
					var back := key.begins_with("Hind")
					var phase := fposmod(
						(
							creature._cycle
							+ (.5 if key.ends_with("R") else 0.)
							+ (.431 if back else 0.)
						),
						1.
					)
					if phase > contact:
						last.erase(key)
						continue
					var toe := (
						(
							joint.get_node(key + "Pad") as Node3D
							if kind == "wolf"
							else joint.find_child("Boot*", true, false)
						)
						as Node3D
					)
					var at := toe.global_position
					var clearance := .094 if kind == "wolf" else .121
					var error := absf(at.y - field.height(at) - clearance)
					peak = maxf(peak, error)
					if last.has(key):
						slip = maxf(slip, at.distance_to(last[key]))
					else:
						last[key] = at
					count += 1
			print(
				kind,
				" yaw ",
				yaw,
				" planted frames ",
				count,
				", height error ",
				peak,
				", drift ",
				slip
			)
			if count < 250 or peak > .01 or slip > .012:
				failed = true
		actor.free()
	_fox_grade(field, start)


func _stones() -> void:
	var victim := Node3D.new()
	root.add_child(victim)
	victim.position = Vector3.BACK * 5.4
	for hz in [12, 24, 30, 60, 120]:
		var enemy := ACTOR.new()
		root.add_child(enemy)
		var info := {"id":"watch", "kind":"goblin", "name":"Thief", "level":1, "x":0., "z":0., "hp":10, "cast":""}
		enemy.spawn(info, true)
		enemy.set_process(false)
		enemy.rotation.y = 0.
		var contacts := []
		enemy.spell_release.connect(func(at: Vector3, _color: Color): contacts.append(at))
		enemy.gesture("hit", "stone")
		enemy.spell_recipient = victim
		var windup := 0.
		var released := false
		for i in hz:
			enemy._process(1. / hz)
			var stone: MeshInstance3D = enemy._creature._stone
			if not released and contacts.is_empty():
				windup = minf(windup, stone.global_position.z)
				if not stone.visible or enemy.attack <= ACTOR.THROW_PEAK:
					failed = true
			elif not released:
				released = true
				var at: Vector3 = contacts[0]
				print("Throw ", hz, " Hz back ", windup, " release ", at)
				if at.distance_to(stone.global_position) > .0001 or at.z < .8 or absf(at.x) > .15 or at.y < .8:
					failed = true
				if stone.visible or enemy.attack != ACTOR.THROW_PEAK:
					failed = true
				if not is_equal_approx(enemy._creature._glove.get_blend_shape_value(0), 1.):
					push_error("Throwing grip closed at release at %d Hz" % hz)
					failed = true
		if contacts.size() != 1 or windup > -.24 or enemy.throwing:
			failed = true
		for bearing in [-PI, -PI / 2., 0., PI / 2., PI]:
			for speed in [-4.6, 4.6]:
				contacts.clear()
				enemy.rotation.y = bearing
				victim.position = Vector3.BACK * 5.4
				enemy.gesture("hit", "stone")
				enemy.spell_recipient = victim
				var peak := 0.
				var miss := INF
				var launch := -1
				for frame in hz:
					victim.position.x += speed / hz
					var yaw := enemy.rotation.y
					enemy._process(1. / hz)
					peak = maxf(peak, absf(angle_difference(yaw, enemy.rotation.y)) * hz)
					if launch < 0 and not contacts.is_empty():
						launch = frame
						miss = rad_to_deg(enemy.basis.z.angle_to(victim.position - enemy.position))
						var at: Vector3 = contacts[0]
						if at.distance_to(enemy._creature._stone.global_position) > .0001:
							failed = true
				var expected := (1. - ACTOR.THROW_PEAK) / ACTOR.ENEMY_ATTACK_RATE
				print("Crossing %d %.3f %.1f %.3f %.3f %d" % [hz, bearing, speed, peak, miss, launch])
				if contacts.size() != 1 or miss > .1 or peak > 18.1 or absf((launch + 1.) / hz - expected) >= 1. / hz:
					failed = true
		victim.position = Vector3.BACK * 5.4
		for cancel in ["hide", "down", "interrupt"]:
			contacts.clear()
			enemy.gesture("hit", "stone")
			enemy._process(.075)
			match cancel:
				"hide":
					enemy.hide()
					enemy._process(.02)
					enemy.show()
				"down":
					info.hp = 0
					enemy.update(info, false, 4., null)
					info.hp = 10
					enemy.update(info, false, 4., null)
				"interrupt":
					enemy.gesture("hit")
			if contacts != [Vector3.INF] or enemy.throwing or enemy._creature._stone.visible:
				failed = true
		enemy.free()
	victim.free()


func _enemy_contacts() -> void:
	var party := [{"id":"0", "hp":25, "x":1.2, "z":0.}, {"id":"1", "hp":15, "x":-1., "z":0.}]
	for kind in ["wolf", "goblin"]:
		var info := {"id":"hunter", "kind":kind, "name":"Hunter", "level":1, "x":0., "z":0., "hp":10, "cast":"", "victim":"0"}
		var enemy := ACTOR.new()
		root.add_child(enemy)
		enemy.spawn(info, true)
		enemy.set_process(false)
		var contacts := []
		enemy.melee_contact.connect(func(_edge): contacts.append(enemy.attack))
		info.status = "Pursuing"
		if ACTOR.enemy_focus(info, party) != null:
			failed = true
		info.status = "Attacking"
		var victim := Vector3.RIGHT * 1.2
		for start in [-PI * .5, -1.54, -1.6, PI * .5]:
			for rate in [30, 60, 120]:
				var dt := 1. / float(rate)
				contacts.clear()
				enemy.rotation.y = start
				enemy.aim = enemy.basis.z
				for rest in rate / 2:
					enemy._process(dt)
				enemy.update(info, false, 1., ACTOR.enemy_focus(info, party))
				if enemy.aim.distance_to(victim) > .001:
					failed = true
				enemy.gesture("hit")
				enemy.strike_at(victim)
				enemy.update(info, false, 1., Vector3.LEFT)
				var duration := maxf(.115, absf(angle_difference(start, PI * .5)) / ACTOR.LUNGE_TURN_RATE[kind])
				var peak := 0.
				var slip := 0.
				var previous := {}
				var samples := 0
				for tick in ceili(duration * rate) - 1:
					var heading := enemy.rotation.y
					enemy._process(dt)
					peak = maxf(peak, absf(angle_difference(heading, enemy.rotation.y)) * rate)
					if kind == "wolf" and enemy.attack == 1.:
						var gait = enemy._creature
						for mark in gait._tracks:
							var joint: Node3D = mark.joint
							if mark.released:
								previous.erase(joint)
								continue
							var pad: Node3D = mark.pad
							if previous.has(joint):
								slip = maxf(slip, pad.global_position.distance_to(previous[joint]))
								samples += 1
							previous[joint] = pad.global_position
				if kind == "wolf" and duration > .115:
					print("Pivot ", rate, " Hz peak ", peak, " slip ", slip, " samples ", samples)
					if peak > ACTOR.WOLF_TURN_RATE + .01 or samples < 3 or slip > .003:
						failed = true
				if contacts:
					failed = true
				enemy._process(dt)
				var alignment := enemy.basis.z.dot(Vector3.RIGHT)
				for tick in rate / 2:
					enemy._process(dt)
				print(kind, " ", rate, " Hz facing ", alignment, " contacts ", contacts)
				if alignment < .99 or contacts.size() != 1:
					failed = true
		contacts.clear()
		enemy.gesture("hit")
		enemy.strike_at(victim)
		enemy.hide()
		enemy._process(.016)
		enemy.show()
		enemy.gesture("hit", "bolt")
		enemy._process(.25)
		if contacts.size() != 1:
			failed = true
		info.victim = "absent"
		if ACTOR.enemy_focus(info, party) != null:
			failed = true
		info.cast = "Heavy"
		info.aoe_x = 2.
		info.aoe_z = 3.
		if ACTOR.enemy_focus(info, party) != Vector3(2., 0., 3.):
			failed = true
		enemy.free()


func _fox_grade(field: RefCounted, start: Vector3) -> void:
	var den := TRAIL.new()
	root.add_child(den)
	den.populate("kest", Vector2.ZERO, "Fox")
	var animal: Dictionary = den.trails.back()
	var fox: Node3D = animal.body
	var pivot: Node3D = animal.root
	animal.pace = 1.
	den.elevation = field.height
	var peak := 0.
	var drift := 0.
	var last := {}
	var distance := 0.
	for i in 601:
		var at := start + Vector3.RIGHT * i * .022
		at.y = field.height(at)
		if i > 0:
			distance += at.distance_to(pivot.position)
		pivot.position = at
		pivot.rotation = Vector3(0., PI * .5, 0.)
		var beat := distance / TRAIL.FOX_STRIDE
		animal.gait = beat * TAU
		den._pose(animal, beat, true, .03)
		for side in ["L", "R"]:
			for end in ["Front", "Hind"]:
				var key: String = end + "Paw" + side
				var phase := fposmod(
					beat + (.5 if side == "L" else 0.) + (.5 if end == "Hind" else 0.), 1.
				)
				if phase > .41:
					last.erase(key)
					continue
				var paw := fox.find_child(key, true, false) as Node3D
				var pad := paw.global_position - paw.global_basis.y * .058
				peak = maxf(peak, absf(pad.y - field.height(pad)))
				if last.has(key):
					drift = maxf(drift, pad.distance_to(last[key]))
				else:
					last[key] = pad
	print("Fox uphill plant error ", peak, ", drift ", drift)
	if peak > .005 or drift > .005:
		failed = true
	den.free()

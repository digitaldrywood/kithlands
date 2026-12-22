extends SceneTree
## Evaluate actual tail and fin vertices, including the whole-rig knockout.
const KIT := preload("res://field_actor.gd")
const STATES := [
	"idle", "cruise", "dash", "bank", "right", "left", "reverse", "evade", "brake", "swing", "gather", "down", "recover"
]
var failures := 0
var highest := 0.
var lowest := INF
var rest := 0.
var samples := 0
var jump_count := 0
var worst_drift := 0.
var profile: Dictionary


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var path := preload("field_career_data.gd").SHARED.path_join("field_origins.json")
	for story in JSON.parse_string(FileAccess.get_file_as_string(path)).stories:
		if story.id == "fenn":
			profile = story.jump
	for hz in [30, 60, 120]:
		_direction_change(hz)
		_strokes(hz)
	if "--direction" in OS.get_cmdline_user_args():
		quit(int(failures > 0))
		return
	for build in ["000000", "100000", "200000", "300000"]:
		for slope in [
			Vector2.ZERO,
			Vector2(0., -.18),
			Vector2(0., .18),
			Vector2(.17, -.13),
			Vector2(-.16, .19)
		]:
			for hz in [30, 60]:
				_route(build, slope, hz)
	print("Jumps ", jump_count, ", peak drift ", worst_drift)
	if samples != 35100 or jump_count != 160:
		push_error("Incomplete swimmer route")
		failures += 1
	print("Samples ", samples, ", maximum resting gap ", rest)
	print(
		(
			"Fenn in 4 builds on 5 grades at 30 and 60 Hz: %.3f..%.3f m, %d failures"
			% [lowest, highest, failures]
		)
	)
	quit(1 if failures else 0)


func _strokes(hz: int) -> void:
	var actor := KIT.new()
	root.add_child(actor)
	actor.spawn({"hero_id": "fenn", "id": "0", "x": 0., "z": 0.}, false)
	actor.set_process(false)
	actor.rotation = Vector3.ZERO
	var bones = actor.bones
	var dt := 1. / hz
	var worst := 0.
	for direction: Vector3 in [Vector3.BACK, Vector3.RIGHT, Vector3.FORWARD]:
		var last := [Vector3.ZERO, Vector3.ZERO]
		var first := []
		var reach := 0.
		var strokes := 0
		for tick in hz * 6:
			var before: float = bones._swimmer.cycle
			actor.position += direction * 4.2 * dt
			bones.animate(dt, 1., 0., false, false, true)
			var after: float = bones._swimmer.cycle
			var crossing := tick > hz * 2 and after < before
			if crossing:
				strokes += 1
			for i in 2:
				var bone: int = bones._ids.WristL if i == 0 else bones._ids.WristR
				var hand: Vector3 = bones.get_bone_global_pose(bone) * (Vector3.DOWN * .23)
				if crossing:
					var start: Vector3 = last[i].lerp(hand, (TAU - before) / (TAU - before + after))
					if strokes == 1:
						first.append(start)
					else:
						worst = maxf(worst, start.distance_to(first[i]))
				if strokes and i == 0:
					reach = maxf(reach, hand.distance_to(first[i]))
				last[i] = hand
		if strokes < 4 or reach < .1:
			failures += 1
			push_error("Incomplete arm stroke at %d Hz: %d beats, %.3f reach" % [hz, strokes, reach])
	print("Swim hand drift at %d Hz: %.4f" % [hz, worst])
	if worst > .04:
		failures += 1
		push_error("Hands fell out of step with the tail")
	actor.free()


func _direction_change(hz: int) -> void:
	var actor := KIT.new()
	root.add_child(actor)
	actor.spawn({"hero_id": "fenn", "id": "0", "x": 0., "z": 0.}, false)
	actor.set_process(false)
	actor.rotation = Vector3.ZERO
	var bones = actor.bones
	var dt := 1. / hz
	var previous := Vector3.ZERO
	var peak := 0.
	for direction: Vector3 in [Vector3.BACK, Vector3.RIGHT, Vector3.LEFT, Vector3.FORWARD, Vector3.ZERO]:
		var drift := 0.
		var lean := 0.
		var count := 0
		for tick in hz * 2:
			actor.position += direction * 4.2 * dt
			bones.animate(dt, direction.length(), 0., false, false, true)
			var hip: Transform3D = bones.get_bone_global_pose(bones._ids.Tail)
			var fin: Transform3D = bones.get_bone_global_pose(bones._ids.Fluke)
			var span := fin.origin - hip.origin
			if previous != Vector3.ZERO:
				peak = maxf(peak, previous.distance_to(span) / dt)
			previous = span
			if tick >= hz:
				drift += span.x
				lean += bones.get_bone_global_pose(bones._ids.Traveler).basis.y.z
				count += 1
		drift /= count
		lean /= count
		if direction == Vector3.ZERO and (absf(drift) > .06 or absf(lean) > .05):
			failures += 1
			push_error("Swimmer kept leaning after stopping")
		if absf(direction.x) > 0. and (drift * direction.x > -.09 or absf(lean) > .21):
			failures += 1
			push_error("Swimmer did not trail sideways travel")
		if direction.z != 0. and lean * direction.z < .12:
			failures += 1
			push_error("Swimmer leaned against travel")
	if peak > 3.2:
		failures += 1
		push_error("Abrupt fin reversal at %d Hz: %.3f" % [hz, peak])
	actor.free()


func _route(build: String, slope: Vector2, hz: int) -> void:
	var actor := KIT.new()
	root.add_child(actor)
	actor.spawn({"hero_id": "fenn", "id": "0", "appearance": build, "x": 0., "z": 0.}, false)
	actor.set_process(false)
	actor.rotation = Vector3.ZERO
	actor.bones._time = 0.
	actor.bones.footing = func(at: Vector3) -> float:
		return slope.dot(Vector2(at.x - actor.global_position.x, at.z - actor.global_position.z))
	var parts: Dictionary = {}
	for label in ["Tail", "Fluke"]:
		var node := actor.rig.find_child(label, true, false) as MeshInstance3D
		var pts := PackedVector3Array()
		for i in node.mesh.get_surface_count():
			pts.append_array(node.mesh.surface_get_arrays(i)[Mesh.ARRAY_VERTEX])
		parts[actor.bones.find_bone(label)] = pts
	for moving in [false, true]:
		for reduced in [false, true]:
			_jump(actor, parts, slope, hz, moving, reduced)
	actor.rotation = Vector3.ZERO
	var reached := false
	var step := 2 if hz == 30 else 1
	for state in STATES:
		match state:
			"evade":
				actor.bones.evade(actor.basis.x)
			"swing":
				actor.attack = 1.
			"gather":
				actor.collect({"kind": "gather", "x": actor.position.x, "z": actor.position.z})
			"down":
				actor.down = true
			"recover":
				actor.down = false
		for frame in range(0, 90, step):
			if state in ["right", "left", "reverse"]:
				var direction := -actor.basis.z if state == "reverse" else actor.basis.x * (1. if state == "right" else -1.)
				actor.position += direction * .07 * step
				actor.goal = actor.position
			elif state == "evade":
				actor.position += actor.basis.x * .066 * step
				actor.goal = actor.position
			elif state in ["cruise", "dash", "bank"]:
				if state == "bank":
					actor.rotation.y += .022 * step
				actor.position += actor.basis.z * (.032 if state == "cruise" else .07) * step
				actor.goal = actor.position
			# Use the same slope for the lying pose and the terrain sampler.
			var plane := Basis.IDENTITY
			plane.x.y = slope.dot(Vector2(actor.basis.x.x, actor.basis.x.z))
			plane.z.y = slope.dot(Vector2(actor.basis.z.x, actor.basis.z.z))
			actor.shadow.basis = plane
			actor._process(1. / hz)
			if state == "gather" and actor.bones.job.weight > .99:
				reached = true
			# Test every tick, including the transition into a reach.
			var low := _clearance(actor, parts, slope)
			samples += 1
			highest = maxf(highest, low)
			lowest = minf(lowest, low)
			var landed: bool = state == "down" and frame > 60
			if landed:
				rest = maxf(rest, low)
			if not is_finite(low) or low < 0. or low > (.005 if landed else .26):
				failures += 1
				push_error(
					"%s grade %s %d fps %s frame %d: %.5f m" % [build, slope, hz, state, frame, low]
				)
				break
	if not reached:
		push_error("Missing gather reach for " + build)
		failures += 1
	actor.free()


func _jump(actor, parts: Dictionary, slope: Vector2, hz: int, moving: bool, reduced: bool) -> void:
	var dt := 1. / hz
	var hip: int = actor.bones._ids.Tail
	var launch := 0.
	var peak := 0.
	var lowest_gap := INF
	var drift := 0.
	for frame in range(-hz, hz):
		if frame == 0 and not actor.jump(profile, reduced):
			push_error("Fenn could not jump")
			failures += 1
			return
		if moving:
			actor.rotation.y += dt * 1.12
			actor.position += actor.basis.z * 4.2 * dt
			actor.goal = actor.position
		actor._process(dt)
		var socket: Vector3 = actor.rig.transform * actor.bones.get_bone_global_pose(hip).origin
		if frame < 0:
			launch = socket.y
			continue
		lowest_gap = minf(lowest_gap, _clearance(actor, parts, slope))
		if actor.jumping:
			var lift: float = actor.bones.leap.lift
			peak = maxf(peak, lift)
			if actor.bones.leap.flight > .35 and actor.bones.leap.flight < .65:
				drift = maxf(drift, absf(socket.y - launch - lift))
	worst_drift = maxf(worst_drift, drift)
	jump_count += 1
	if actor.jumping or lowest_gap < -.001 or drift > .09 or peak < profile.height * (.41 if reduced else .96):
		failures += 1
		push_error("Fenn %s Hz %s moving=%s reduced=%s gap=%.4f peak=%.4f drift=%.4f" % [hz, slope, moving, reduced, lowest_gap, peak, drift])


func _clearance(actor: Node3D, parts: Dictionary, slope: Vector2) -> float:
	var result := INF
	var up := Vector3(-slope.x, 1., -slope.y)
	for bone in parts:
		var pose: Transform3D = actor.rig.global_transform * actor.bones.get_bone_global_pose(bone)
		# Project the plane into bone space once instead of allocating
		# a transformed mesh for each sample.
		var axis := pose.basis.transposed() * up
		var offset := up.dot(pose.origin - actor.global_position)
		for p: Vector3 in parts[bone]:
			result = minf(result, offset + axis.dot(p))
	return result

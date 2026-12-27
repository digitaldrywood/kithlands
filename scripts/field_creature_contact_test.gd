extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_creature_contact_test.gd"
const ACTOR := preload("res://field_actor.gd")
const DECK := .104
const CHESTS := {
	"bat": Vector3(0., 1.022, .063),
	"archivist": Vector3(0., .365, .169),
	"boss": Vector3(0., .181, .115),
}
const RIG_TIPS := {
	"reef_mantis": [
		"Leg@0/Ankle@0", "Leg@1/Ankle@1", "Leg@2/Ankle@2", "Mask/Crown",
		"Mask/Feeler@", "Mask/Lens@", "Strike@/Hammer@", "Fan",
	],
	"kiln_newt": [
		"Leg@0/Ankle@0/Pad@0", "Leg@1/Ankle@1/Pad@1", "Wake0/Wake1/Wake2/Wake3",
		"Mask/Crown", "Mask/Chin", "Mask/Gill@",
	],
	"lockjaw": ["Scull0/Scull1/Scull2", "Snout/Jaw", "Crest@", "Fore@", "Hind@"],
	"tollkeeper": ["Escrow", "Eye@", "Mandible@", "Pincer@/Claw@", "Stilt0@", "Stilt1@", "Stilt2@"],
	"archivist": ["Orbit", "Iris", "Arm0", "Arm1", "Arm2", "Arm3", "Arm4", "Arm5", "Arm6", "Arm7"],
	"wolf": ["Brush", "Fore@/Fore@Pad", "Hind@/Hind@Pad", "Snout/Jaw", "Snout/Pinna@"],
	"bat": ["Wing@", "Pinna@", "Mandible"],
	"boss": ["Wing@", "Hindwing@", "Palpus@"],
	"slime": ["Fronds", "Palp@"],
	"goblin": ["Cowl/Chin", "Fore@/Knee@/Boot@", "Hand@/Elbow@"],
}
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	if OS.get_cmdline_user_args().is_empty() or "--slime-deck" in OS.get_cmdline_user_args():
		for rate in [24, 60, 120]:
			for elite in [false, true]:
				_slime_deck(rate, elite)
		if failed or "--slime-deck" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--vale-deck" in OS.get_cmdline_user_args():
		_vale_deck()
		if failed or "--vale-deck" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--archer" in OS.get_cmdline_user_args():
		for rate in [12, 30, 60, 120]:
			for quiet in [true, false]:
				for cue in ["bolt", "scatter"]:
					_archer(cue, rate, quiet)
		if failed or "--archer" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--bell" in OS.get_cmdline_user_args():
		for rate in [12, 30, 60, 120]:
			for quiet in [true, false]:
				for cue in ["toll", "toll_shards"]:
					_bell(cue, rate, quiet)
		if failed or "--bell" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--hoist" in OS.get_cmdline_user_args():
		for rate in [12, 30, 60, 120]:
			for quiet in [true, false]:
				_hoist(rate, quiet)
		if failed or "--hoist" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--tail-turn" in OS.get_cmdline_user_args():
		for rate in [30, 60, 120]:
			_wolf_tail(rate)
		if failed or "--tail-turn" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--groups" in OS.get_cmdline_user_args():
		for kind in ACTOR.HEIGHTS:
			_group(kind)
		if failed or "--groups" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--phases" in OS.get_cmdline_user_args():
		for rate in [12, 30, 60, 120]:
			_phase_changes(rate)
		if failed or "--phases" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--slime-hop" in OS.get_cmdline_user_args():
		for rate in [12, 30, 60, 120]:
			for elite in [false, true]:
				_slime_stop(rate, elite)
				_slime_stride(rate, elite)
		if failed or "--slime-hop" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--bat-turn" in OS.get_cmdline_user_args():
		for rate in [12, 30, 60, 120]:
			for quiet in [true, false]:
				for direction in [-1., 1.]:
					_bat_turn(rate, quiet, direction)
		if failed or "--bat-turn" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--bat-landing" in OS.get_cmdline_user_args():
		for rate in [12, 30, 60, 120]:
			for quiet in [true, false]:
				_bat_landing(rate, quiet)
		if failed or "--bat-landing" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	var count := 0
	for kind in ACTOR.HEIGHTS:
		_check(RIG_TIPS.has(kind), "Missing enemy rig contract for " + kind)
		if failed:
			break
		count += _rig(kind)
		if kind in ACTOR.NATIVE_FAUNA:
			count += _rig(kind, "hatchling")
		if kind in ACTOR.NATIVE_FAUNA or kind in ["bat", "wolf", "goblin", "slime"]:
			count += _rig(kind, "guardian")
	if not failed:
		print("Checked ", count, " joint bindings across ", ACTOR.HEIGHTS.size(), " enemy families")
	if failed or "--rigs" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	for rate in [12, 30, 60, 120]:
		_delayed_rush(rate)
		for quiet in [true, false]:
			_rush(rate, quiet)
			for travel in [.48, .55, .57, .68]:
				_moving_rush(rate, quiet, travel)
			_moving_rush(rate, quiet, .55, true)
	if failed or "--rush" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	for rate in [12, 30, 60, 120]:
		for quiet in [true, false]:
			_dive(rate, quiet)
			_dive(rate, quiet, true)
			_howl(rate, quiet)
			for kind in ["bat", "slime", "goblin"]:
				_cast_stun(kind, rate, quiet)
			for shape in ["goblin", "slime"]:
				_spell(shape, rate, quiet)
	if failed:
		quit(1)
		return
	for rate in [12, 30, 60, 120]:
		for kind in ACTOR.PATROL_TURN_RATE:
			for side in [-1., 1.]:
				_enemy_lunge(kind, rate, side)
	for land in ["fenn", "rook"]:
		for kind in ["wolf", "goblin"]:
			for size in [1., 1.52]:
				_raised_crossing(land, kind, size)
	for kind in ["bat", "boss", "archivist", "wolf", "reef_mantis", "kiln_newt", "lockjaw", "tollkeeper", "slime", "goblin"]:
		for rate in [12, 30, 60, 120]:
			_heading(kind, rate, .035, PI / 2.)
			_heading(kind, rate, .3, -3.)
			_heading(kind, rate, .3, 3., true)
	for rate in [30, 60, 120]:
		for size in [1., 1.52, 1.66]:
			for side in [-1., 1.]:
				_crossing_bite(rate, size, side)
			_bite_height(rate, size)
			for land in preload("res://homeland_grade.gd").SHELVES:
				if rate == 60 or land == "kest":
					_grade_bite(rate, size, land)
			_stun(rate, size)
			_track(rate, size)
			_track(rate, size, true)
			_reverse(rate, size)
			_braking_bite(rate, size)
			_bite(rate, size, 0., false)
			_bite(rate, size, 0., true)
			for side in [-1., 1.]:
				_retarget(rate, size, side)
				_bite(rate, size, side, false)
				_bite(rate, size, side, true)
	for kind in ["wolf", "goblin", "lockjaw", "tollkeeper", "bat", "boss", "archivist", "slime"]:
		for size in [1., 1.52]:
			_sequence(kind, 1.2 if kind == "lockjaw" and size > 1. else size)
			if failed:
				quit(1)
				return
	quit(0)


func _check(ok: bool, message: String) -> void:
	if not ok and not failed:
		push_error(message)
		failed = true


func _slime_deck(rate: int, elite: bool) -> void:
	var grid := preload("res://field_footing.gd").new()
	for x in range(-6, 7):
		for z in range(1, 30):
			grid._land[Vector2i(x, z)] = .09
	var dt := 1. / rate
	var drift := 0.
	var error := 0.
	var arcs := 0
	var contacts := 0
	for direction in [-1., 1.]:
		for start in range(10):
			var actor := ACTOR.new()
			root.add_child(actor)
			actor.set_process(false)
			actor.ground = grid
			actor.spawn({"id": "hop", "kind": "slime", "variant": "guardian" if elite else "", "x": 0., "z": 0.}, true)
			actor._livery = "kiln" if elite else ""
			actor.position.z = .0625 - direction * (.65 + start * .095)
			actor.rotation.y = 0. if direction > 0. else PI
			var step: Vector3 = Vector3.BACK * direction * dt * 1.8
			var last := 0.
			var before := 0.
			var flight := 0
			for tick in rate * 2:
				actor.position += step
				actor.position.y = grid.resident_height(actor.position)
				actor.motion = 1.
				actor.phase += dt
				actor._creature.advance(actor, (actor.basis.inverse() * step) / actor._rest_scale, dt, 0., 0., false, 0.)
				var at := actor.rig.global_position
				if actor._creature._hop_time >= actor._creature._hop_duration:
					drift = maxf(drift, absf(at.y - grid.resident_height(at)))
					contacts += 1
					flight = 0
				else:
					flight += 1
					if flight >= 3:
						error = maxf(error, absf((at.y - 2. * last + before) / (dt * dt) + 18.))
						arcs += 1
				before = last
				last = at.y
			actor.free()
	var label := "Slime deck %d Hz elite %s contacts %d flight %d gap %.5f m acceleration error %.4f" % [rate, elite, contacts, arcs, drift, error]
	print(label)
	_check(contacts > 0 and arcs > 0 and drift < .001 and error < .1, label)


func _slime_stride(rate: int, elite: bool) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "stride", "kind": "slime", "x": 0., "z": 0.}, true)
	actor._livery = "kiln" if elite else ""
	var dt := 1. / rate
	var last := Vector3.ZERO
	var grounded := false
	var slip := 0.
	var samples := 0
	for tick in rate * 4:
		var moving := tick < rate * 3
		var travel := Vector3.RIGHT * dt * 1.8 if moving else Vector3.ZERO
		var turn := dt * 2. if tick >= rate and tick < rate * 2 else 0.
		actor.position += travel
		actor.rotation.y += turn
		actor.motion = 1. if moving else 0.
		actor.phase += dt
		var step := (actor.basis.inverse() * travel) / actor._rest_scale
		actor._creature.advance(actor, step, dt, 0., 0., false, turn)
		var here := actor.rig.global_position
		if moving and grounded and here.y == 0.:
			slip = maxf(slip, last.distance_to(here))
			samples += 1
		grounded = here.y == 0.
		last = here
	_check(samples > 5 and slip < .002, "Jelly slid while compressing")
	_check(actor.rig.position.length() < .001, "Jelly stayed offset at rest")
	print("Jelly stride %d Hz elite %s samples %d drift %.6f" % [rate, elite, samples, slip])
	actor.free()


func _slime_stop(rate: int, elite: bool) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "hop", "kind": "slime", "x": 0., "z": 0.}, true)
	actor._livery = "kiln" if elite else ""
	actor.phase = 0.
	var dt := 1. / rate
	var last := 0.
	var velocity := 0.
	var peak := 0.
	var touch := 0.
	var compression := 1.
	for tick in rate:
		var moving := tick * dt < .06
		actor.motion = 1. if moving else actor.motion * exp(-11. * dt)
		actor.phase += dt
		actor._creature.advance(actor, Vector3.BACK * dt * 2.6 if moving else Vector3.ZERO, dt, 0., 0.)
		var y := actor.rig.position.y
		var speed := (y - last) / dt
		_check(absf(speed) < 3.3, "Slime hop snapped")
		if y > 0. and last > 0.:
			_check(absf((speed - velocity) / dt + 18.) < .05, "Slime lost momentum on stop")
		if last > 0. and y == 0.:
			touch = (tick + 1) * dt
		if touch > 0.:
			compression = minf(compression, actor.rig.scale.y)
			_check(y == 0., "Slime relaunched at rest")
		peak = maxf(y, peak)
		last = y
		velocity = speed
	_check(absf(peak - (.19 if elite else .29)) < .025, "Wrong slime clearance")
	_check(touch > .25 and touch < .45 and compression < .965, "Slime skipped landing compression")
	_check(actor.shadow.material_override.get_shader_parameter("strength") == 1., "Slime shadow stayed airborne")
	print("Slime %d Hz elite %s peak %.3f m landing %.3f s compression %.3f" % [rate, elite, peak, touch, compression])
	actor.free()


func _wolf_weights(actor: ACTOR) -> void:
	_check(actor._creature._tracks.size() == 4, "Four wolf legs required")
	for mark in actor._creature._tracks:
		var limb: MeshInstance3D = mark.joint
		_check(limb.get_node(limb.skeleton) == mark.shoulder, "Missing shoulder skin")
		var regions := [0, 0, 0, 0, 0]
		_check(mark.shoulder.get_bone_count() == 6, "Wolf joint count")
		for i in limb.mesh.get_surface_count():
			var data := limb.mesh.surface_get_arrays(i)
			var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
			var weights: PackedFloat32Array = data[Mesh.ARRAY_WEIGHTS]
			var indices: PackedInt32Array = data[Mesh.ARRAY_BONES]
			for j in points.size():
				var torso := weights[j * 4 + 1]
				_check(indices[j * 4] == 3 and indices[j * 4 + 1] == 2, "Wrong shoulder bindings")
				var shin := weights[j * 4 + 2]
				var heel := weights[j * 4 + 3]
				_check(absf(weights[j * 4] + torso + shin + heel - 1.) < .0001, "Unbalanced shoulder weights")
				_check(indices[j * 4 + 2] == 4 and indices[j * 4 + 3] == 5, "Wrong lower limb bindings")
				if shin > .95:
					regions[3] += 1
				if heel > .95:
					regions[4] += 1
				if points[j].y >= .13:
					_check(torso > .999, "Upper fur moves with paw")
					regions[0] += 1
				elif points[j].y <= -.14:
					_check(torso < .001, "Paw pinned to torso")
					regions[2] += 1
				elif torso > .05 and torso < .95:
					regions[1] += 1
		_check(not regions.has(0), "Incomplete leg coverage " + str(regions))


func _wolf_flex(actor: ACTOR) -> void:
	for mark in actor._creature._tracks:
		var pose: Transform3D = mark.shoulder.get_bone_global_pose(2)
		var root_offset: Vector3 = mark.joint.basis * pose.origin
		_check(root_offset.is_equal_approx(Vector3(-.066 * mark.side, 0., 0.)), "Wolf fur left the flank")
		var delta: Basis = mark.joint.basis * pose.basis
		_check(delta.is_equal_approx(Basis.IDENTITY), "Wolf shoulder pulled off chest")
		var rear: bool = mark.direction < 0.
		var upper: Transform3D = mark.shoulder.get_bone_global_pose(3)
		var lower: Transform3D = mark.shoulder.get_bone_global_pose(4)
		var end: Transform3D = mark.shoulder.get_bone_global_pose(5)
		var hinge := Vector3(0., -.206, .113) if rear else Vector3(0., -.183, -.09)
		var wrist := Vector3(0., -.439, -.138) if rear else Vector3(0., -.51, -.01)
		_check((upper * hinge).distance_to(lower * hinge) < .001, "Wolf knee or elbow separated")
		_check((lower * wrist).distance_to(end * wrist) < .001, "Wolf hock or wrist separated")
		_check((end * mark.anchor).distance_to(mark.pad.position) < .001, "Wolf paw separated")
		if not rear:
			var axis: Vector3 = mark.joint.scale * mark.anchor
			var carpus: Vector3 = mark.joint.scale * (end * wrist)
			var bend: Vector3 = mark.joint.scale * (upper * hinge)
			_check(bend.z < carpus.z, "Wolf foreleg bent forward at elbow")
			if mark.joint.scale.y < .85:
				_check(carpus.z > axis.z, "Wolf paw extended instead of folding back")
		for segment in [upper, lower, end]:
			var shape: Basis = mark.joint.basis * segment.basis
			_check(shape.is_equal_approx(shape.orthonormalized()), "Wolf bone changed length")


func _goblin_weights(actor: ACTOR) -> void:
	for side in ["L", "R"]:
		var thigh: MeshInstance3D = actor.body.get_node("Fore" + side)
		var knee: Node3D = thigh.get_node("Knee" + side)
		var leg := thigh.get_node_or_null(thigh.skeleton) as Skeleton3D
		_check(leg != null and thigh.skin != null, "Missing goblin knee skin " + side)
		if failed:
			return
		_check(leg.get_bone_rest(1).origin.is_equal_approx(knee.position), "Offset knee pivot")
		var blended_rows := {}
		for surface in thigh.mesh.get_surface_count():
			var data := thigh.mesh.surface_get_arrays(surface)
			var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
			var weights: PackedFloat32Array = data[Mesh.ARRAY_WEIGHTS]
			var indices: PackedInt32Array = data[Mesh.ARRAY_BONES]
			for j in points.size():
				var slot := j * 4
				var bend := weights[slot + 1]
				_check(absf(weights[slot] + bend - 1.) < .0001, "Unbalanced knee weights")
				if points[j].y > -.06:
					_check(bend == 0., "Knee pulled the waistband")
				elif bend > .001 and bend < .999:
					_check(indices[slot] == 0 and indices[slot + 1] == 1, "Wrong knee binding")
					blended_rows[roundi(points[j].y * 1000.)] = true
		_check(blended_rows.size() >= 3, "Abrupt knee blend " + side)
		var arm: MeshInstance3D = actor.body.get_node("Hand" + side)
		var elbow: Node3D = arm.get_node("Elbow" + side)
		var bones := arm.get_node_or_null(arm.skeleton) as Skeleton3D
		_check(bones != null and arm.skin != null, "Missing goblin arm skin " + side)
		if failed:
			return
		_check(bones.get_bone_count() == 2 and arm.skin.get_bind_count() == 2, "Goblin arm bindings")
		if failed:
			return
		_check(bones.get_bone_rest(1).origin.is_equal_approx(elbow.position), "Offset elbow pivot")
		var fixed := 0
		var blended := 0
		for surface in arm.mesh.get_surface_count():
			var data := arm.mesh.surface_get_arrays(surface)
			var colors: PackedColorArray = data[Mesh.ARRAY_COLOR]
			var weights: PackedFloat32Array = data[Mesh.ARRAY_WEIGHTS]
			var indices: PackedInt32Array = data[Mesh.ARRAY_BONES]
			for j in colors.size():
				var slot := j * 4
				var bend := weights[slot + 1]
				_check(indices[slot] == 0 and (bend == 0. or indices[slot + 1] == 1), "Wrong elbow binding")
				_check(absf(weights[slot] + bend - 1.) < .0001, "Unbalanced elbow weights")
				var color := colors[j]
				if color.g <= maxf(color.r, color.b):
					_check(bend == 0., "Goblin armor bends with elbow " + side)
					fixed += 1
				elif bend > .001 and bend < .999:
					blended += 1
		_check(fixed > 0 and blended > 0, "Incomplete goblin arm coverage " + side)


func _goblin_flex(actor: ACTOR) -> void:
	for side in ["L", "R"]:
		var thigh: MeshInstance3D = actor.body.get_node("Fore" + side)
		var knee: Node3D = thigh.get_node("Knee" + side)
		var leg: Skeleton3D = thigh.get_node(thigh.skeleton)
		_check(leg.get_bone_global_pose(1).is_equal_approx(knee.transform), "Goblin knee detached " + side)
		var arm: MeshInstance3D = actor.body.get_node("Hand" + side)
		var elbow: Node3D = arm.get_node("Elbow" + side)
		var bones: Skeleton3D = arm.get_node(arm.skeleton)
		_check(bones.get_bone_global_pose(0).is_equal_approx(Transform3D.IDENTITY), "Goblin shoulder drift")
		_check(bones.get_bone_global_pose(1).is_equal_approx(elbow.transform), "Goblin elbow detached " + side)


func _goblin_throw(actor: ACTOR) -> void:
	var held_stone: MeshInstance3D = actor.body.get_node("HandR/ElbowR/ThrowStone")
	_check(not held_stone.visible and held_stone == actor._creature._stone, "Unexpected stone in resting fist")
	var glove := held_stone.get_parent() as MeshInstance3D
	_check(glove.find_blend_shape_by_name("Release") == 0, "Missing throwing glove release")
	if failed:
		return
	var spread := 0.
	for surface in glove.mesh.get_surface_count():
		var closed: PackedVector3Array = glove.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]
		var opened: PackedVector3Array = glove.mesh.surface_get_blend_shape_arrays(surface)[0][Mesh.ARRAY_VERTEX]
		for i in closed.size():
			spread = maxf(spread, closed[i].distance_to(opened[i]))
	_check(spread > .02, "Throwing fingers barely move")
	_check(is_zero_approx(glove.get_blend_shape_value(0)), "Goblin starts with open fist")
	var releases: Array[Vector3] = []
	actor.spell_release.connect(func(at: Vector3, _color: Color): releases.append(at))
	actor.gesture("hit", "stone")
	var release_tick := -1
	var arm: MeshInstance3D = actor.body.get_node("HandR")
	var bones: Skeleton3D = arm.get_node(arm.skeleton)
	for tick in 60:
		var held := releases.is_empty()
		actor._process(1. / 60.)
		_goblin_flex(actor)
		_check(held_stone.visible == releases.is_empty(), "Stone visibility did not follow release")
		var grip := glove.get_blend_shape_value(0)
		if actor.attack > .8:
			_check(is_zero_approx(grip), "Stone slipped during windup")
		if release_tick >= 0 and tick == release_tick + 1:
			_check(grip > .8, "Glove snapped shut at release")
		if held and not releases.is_empty():
			release_tick = tick
			_check(is_equal_approx(actor.attack, ACTOR.THROW_PEAK) and is_equal_approx(grip, 1.), "Stone left a closed fist")
			var stone: MeshInstance3D = actor._creature._stone
			var palm := arm.global_transform * bones.get_bone_global_pose(1) * stone.position
			_check(releases[0].distance_to(palm) < .0001, "Stone missed weighted throwing arm")
	_check(releases.size() == 1, "Expected one goblin stone release")
	_check(is_zero_approx(glove.get_blend_shape_value(0)), "Glove stayed open after throw")
	for falling in [false, true]:
		releases.clear()
		actor.gesture("hit", "stone")
		for tick in 60:
			actor._process(1. / 60.)
			if not releases.is_empty():
				break
		_check(glove.get_blend_shape_value(0) > .99, "Missing release before interruption")
		if falling:
			actor._finish_strike()
			for tick in 37:
				actor._creature.fall(actor, 1. / 60.)
			_check(is_zero_approx(glove.get_blend_shape_value(0)), "Fallen goblin kept throwing pose")
			actor._creature.revive(actor.rig, actor._rest_scale)
			_check(is_zero_approx(glove.get_blend_shape_value(0)), "Revived goblin kept throwing pose")
		else:
			actor.gesture("hit")
			for tick in 30:
				actor._process(1. / 60.)
			_check(is_zero_approx(glove.get_blend_shape_value(0)), "Punch kept throwing pose")
		_check(releases.size() == 1 and not held_stone.visible, "Interruption duplicated a stone")


func _tail_segments(actor: ACTOR) -> Array[MeshInstance3D]:
	var parts: Array[MeshInstance3D] = []
	if actor.kind == "lockjaw":
		for j in 3:
			parts.append(actor._creature._guardian._joints["Scull%d" % j])
	else:
		for j in 4:
			parts.append(actor._creature._native.joint["Wake%d" % j])
	return parts


func _tail_weights(actor: ACTOR) -> void:
	for segment in _tail_segments(actor):
		var bones := segment.get_node_or_null(segment.skeleton) as Skeleton3D
		_check(bones != null and segment.skin != null, "Missing tail skin on " + segment.name)
		if failed:
			return
		_check(bones.get_parent() == segment and bones.get_bone_count() == 2 and segment.skin.get_bind_count() == 2, "Wrong tail skeleton")
		if failed:
			return
		for index in 2:
			_check(segment.skin.get_bind_bone(index) == index and segment.skin.get_bind_pose(index).is_equal_approx(Transform3D.IDENTITY), "Wrong tail rest binding")
		var regions := [0, 0, 0]
		var reach := -.42 * segment.mesh.get_aabb().position.z if actor.kind == "lockjaw" else .133
		for i in segment.mesh.get_surface_count():
			var data := segment.mesh.surface_get_arrays(i)
			var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
			var weights: PackedFloat32Array = data[Mesh.ARRAY_WEIGHTS]
			var indices: PackedInt32Array = data[Mesh.ARRAY_BONES]
			_check(weights.size() == points.size() * 4 and indices.size() == weights.size(), "Missing tail influences")
			if failed:
				return
			for k in points.size():
				var slot := k * 4
				var hold := weights[slot + 1]
				_check(indices[slot] == 0 and indices[slot + 1] == 1, "Wrong tail binding")
				_check(absf(weights[slot] + hold - 1.) < .0001 and weights[slot + 2] == 0. and weights[slot + 3] == 0., "Unbalanced tail weights")
				_check(absf(hold - smoothstep(-reach, .047, points[k].z)) < .0001, "Incorrect tail transition on " + segment.name)
				if points[k].z <= -reach:
					regions[0] += 1
				elif points[k].z >= .047:
					regions[2] += 1
				elif hold > .05 and hold < .95:
					regions[1] += 1
		_check(not regions.has(0), "Incomplete tail coverage on " + segment.name + str(regions))


func _tail_flex(actor: ACTOR) -> void:
	for segment in _tail_segments(actor):
		var bones := segment.get_node(segment.skeleton) as Skeleton3D
		var tip := bones.global_transform * bones.get_bone_global_pose(0)
		var base := bones.global_transform * bones.get_bone_global_pose(1)
		_check(tip.is_equal_approx(segment.global_transform), "Tail tip slipped on " + segment.name)
		_check(base.basis.is_equal_approx(segment.get_parent_node_3d().global_basis) and base.origin.is_equal_approx(segment.global_position), "Tail root separated on " + segment.name)


func _group(kind: String) -> void:
	var first := ACTOR.new()
	var second := ACTOR.new()
	root.add_child(first)
	root.add_child(second)
	var info := {"id": "first", "kind": kind, "x": 0., "z": 0.}
	first.spawn(info, true)
	var scene: WeakRef = weakref(first._enemy_scene)
	info.id = "second"
	second.spawn(info, true)
	_check(first._enemy_scene != null and first._enemy_scene == second._enemy_scene, kind + " loaded duplicate scene")
	_check(first.rig != second.rig and first.body != second.body, kind + " shared pose")
	var initial: Transform3D = second.body.transform
	var surface: Material = second.body.get_surface_override_material(0)
	ACTOR.HIDE_KIT.mark(first.rig, true)
	first._creature.advance(first, Vector3.ZERO, 1. / 60., .8, .3)
	first.free()
	_check(scene.get_ref() != null and second.body.transform == initial, kind + " lost surviving pose")
	_check(second.body.get_surface_override_material(0) == surface, kind + " selection leaked")
	second.free()
	_check(scene.get_ref() == null, kind + " retained empty group")


func _arm_surface(arm: MeshInstance3D, bones: Skeleton3D) -> Array:
	var surfaces := []
	var anchored := 0
	var bands := {}
	var blends := 0
	var tip := 0
	for i in arm.mesh.get_surface_count():
		var material := arm.mesh.surface_get_material(i).resource_name
		var data := arm.mesh.surface_get_arrays(i)
		var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
		_check(data[Mesh.ARRAY_TEX_UV] != null and data[Mesh.ARRAY_WEIGHTS] != null, "Missing arm skin data")
		if failed:
			return []
		var tags: PackedVector2Array = data[Mesh.ARRAY_TEX_UV]
		var weights: PackedFloat32Array = data[Mesh.ARRAY_WEIGHTS]
		var indices: PackedInt32Array = data[Mesh.ARRAY_BONES]
		_check(weights.size() == points.size() * 4 and indices.size() == weights.size(), "Missing arm influences")
		if failed:
			return []
		for j in points.size():
			var total := 0.
			var strongest := -1
			for slot in range(j * 4, j * 4 + 4):
				_check(indices[slot] >= 0 and indices[slot] < bones.get_bone_count(), "Invalid arm binding")
				total += weights[slot]
				if weights[slot] > .999:
					strongest = indices[slot]
			_check(absf(total - 1.) < .0001, "Unbalanced arm weights")
			if material == "Salt gold":
				var band := roundi(tags[j].x * 100.)
				_check(strongest >= 0 and strongest == bands.get_or_add(band, strongest), "Brass bands distort on " + arm.name)
			elif material == "Salt gold light":
				_check(strongest == 3, "Detached glowing tip on " + arm.name)
				tip += 1
			elif tags[j].y > .5 and tags[j].x < .001:
				_check(strongest == 0, "Loose root ring on " + arm.name)
				anchored += 1
			elif strongest < 0:
				blends += 1
		surfaces.append(data)
	_check(anchored >= 13 and bands.size() == 2 and tip > 0 and blends > 0, "Missing arm anchors, bands, light or blended skin")
	return surfaces


func _page_clearance(arm: MeshInstance3D, surfaces: Array, poses: Array[Transform3D]) -> float:
	var clearance := INF
	for data in surfaces:
		var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
		var weights: PackedFloat32Array = data[Mesh.ARRAY_WEIGHTS]
		var indices: PackedInt32Array = data[Mesh.ARRAY_BONES]
		for j in points.size():
			var vertex := Vector3.ZERO
			for slot in range(j * 4, j * 4 + 4):
				if weights[slot] > 0.:
					vertex += (poses[indices[slot]] * points[j]) * weights[slot]
			var p := arm.transform * vertex
			var u := absf(p.x) / .693
			var v := (1.218 - p.z) / .374
			if u <= 1. and v >= 0. and v <= 1.:
				var page := .824 + v * .428 + .132 * sin(u * PI)
				clearance = minf(clearance, page - (p.y + 1.4))
	return clearance


func _arm_center(index: int, t: float) -> Vector3:
	var angle := TAU * (index + .5) / 8. + .535 * t + .084 * sin(6. * t + index)
	var radius := .46 + .891 * t + .205 * sin(PI * t)
	var height := 1.085 - 1.493 * t + 1.051 * pow(t, 4.) + .147 * sin(3. * t + 2. * index) * t
	return Vector3(cos(angle) * radius, height - 1.4, sin(angle) * radius)


func _archive_arms(actor: ACTOR, rate: int) -> void:
	var samples := []
	for i in 8:
		var arm: MeshInstance3D = actor.body.get_node("Arm%d" % i)
		var bones := arm.get_node_or_null("Curl") as Skeleton3D
		_check(bones != null and arm.skin != null and arm.get_node(arm.skeleton) == bones, "Missing curl rig " + arm.name)
		if failed:
			return
		_check(bones.get_bone_count() == 4 and arm.skin.get_bind_count() == 4, "Wrong curl joints")
		if DisplayServer.get_name() != "headless":
			var binding := arm.get_skin_reference()
			_check(binding != null and RenderingServer.skeleton_get_bone_count(binding.get_skeleton()) == 4, "Arm missing on first draw " + arm.name)
		if failed:
			return
		for j in 4:
			_check(arm.skin.get_bind_bone(j) == j, "Wrong arm bind order")
		var surfaces := _arm_surface(arm, bones)
		if failed:
			return
		for j in range(1, 4):
			var center := _arm_center(i, [0., .25, .60, .80][j]) - arm.position
			var pivot := bones.get_bone_global_rest(j).origin
			_check(pivot.distance_to(center) < .002, "Off-center joint %d on %s" % [j, arm.name])
		var tip := _arm_center(i, 1.) - arm.position
		samples.append({
			"arm": arm, "bones": bones, "surfaces": surfaces,
			"tip": tip, "travel": 0., "initial": [], "bends": [0., 0., 0.]
		})
	var clearance := INF
	for frame in 3 * rate:
		actor.phase = float(frame) / rate
		actor._show_phase(1 + floori(actor.phase))
		var hit := pow(sin(actor.phase * PI), 8.)
		actor._creature.advance(actor, Vector3.ZERO, 1. / rate, hit, 0.)
		for i in samples.size():
			var sample: Dictionary = samples[i]
			var arm: MeshInstance3D = sample.arm
			var bones: Skeleton3D = sample.bones
			var poses: Array[Transform3D] = []
			for j in 4:
				var pose := bones.get_bone_global_pose(j)
				if j > 0:
					var rotation := bones.get_bone_pose_rotation(j)
					if frame == 0:
						sample.initial.append(rotation)
					var delta := rotation.angle_to(sample.initial[j - 1])
					sample.bends[j - 1] = maxf(sample.bends[j - 1], delta)
				poses.append(bones.transform * pose * arm.skin.get_bind_pose(j))
			_check(poses[0].is_equal_approx(Transform3D.IDENTITY), "Detached arm root " + arm.name)
			var tip: Vector3 = poses[3] * sample.tip
			if frame == 0:
				sample.start = tip
			sample.travel = maxf(sample.travel, tip.distance_to(sample.start))
			if i in [1, 2]:
				clearance = minf(clearance, _page_clearance(arm, sample.surfaces, poses))
	actor._show_phase(1)
	var least := INF
	for sample in samples:
		_check(sample.bends.min() > .005, "Stationary curl joint on " + sample.arm.name)
		least = minf(least, sample.travel)
	_check(least > .02, "Rigid arm tip at %d Hz" % rate)
	_check(is_finite(clearance) and clearance > .01, "Arm reached a page at %d Hz" % rate)
	print("Archivist %d Hz minimum tip travel %.3f m, page clearance %.3f m" % [rate, least, clearance])


func _phase_changes(rate: int) -> void:
	var dt := 1. / rate
	for kind in ["archivist", "reef_mantis", "kiln_newt"]:
		var actor := ACTOR.new()
		root.add_child(actor)
		actor.set_process(false)
		var identity := "cf_boss" if kind == "archivist" else "study"
		actor.spawn({"id": identity, "kind": kind, "model": kind, "x": 0., "z": 0.}, true)
		actor.phase = 100. * PI + PI / 8.
		var pivot: Node3D = actor.rig.find_child("Orbit" if kind == "archivist" else "Crown", true, false)
		actor._creature.advance(actor, Vector3.ZERO, dt, 0., 0.)
		for stage in [2, 3, 1]:
			actor._show_phase(stage)
			for frame in rate:
				var before := pivot.quaternion
				actor.phase += dt
				actor._creature.advance(actor, Vector3.ZERO, dt, 0., 0.)
				if kind == "archivist" and stage > 1:
					var pages: Node3D = actor.rig.get_meta("crownwater")["Phase%d" % stage]
					_check(pages.visible and pages.scale.y > 0., "Inactive orbit marker")
					if frame == 0:
						_check(pages.scale.y < .5, "Orbit marker appeared fully extended")
					if frame == rate - 1:
						_check(is_equal_approx(pages.scale.y, 1.), "Orbit marker stayed folded")
				var limit := 3.4 if kind == "archivist" else .23
				_check(before.angle_to(pivot.quaternion) < limit * dt + .0008, kind + " phase snap at %d Hz" % rate)
			if kind == "archivist":
				var expected: float = actor.phase * .85 + (stage - 1) * .19 * sin(actor.phase * 4.)
				_check(absf(angle_difference(expected, pivot.rotation.y)) < .001, "Orbit lost stage amplitude")
		if kind == "archivist":
			_archive_arms(actor, rate)
			actor.facing_target = true
			for height in [0., 3., -3.]:
				actor.position.y = height
				for gap in [1.25, 2.4]:
					actor.aim = Vector3(.6, 0., .8) * gap
					for frame in rate:
						actor._creature.advance(actor, Vector3.ZERO, dt, 0., 0.)
					var expected := -.64 if gap < 2. else 0.
					_check(absf(actor.rig.position.z - expected) < .003, "Book clearance at height %s" % height)
		actor.free()


func _rig(kind: String, variant := "hunter") -> int:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "study", "kind": kind, "variant": variant, "x": 0., "z": 0.}, true)
	var label := kind + "/" + variant + " "
	_check(actor.body is MeshInstance3D and actor.body.mesh != null, label + "missing body")
	if failed:
		actor.free()
		return 0
	if kind == "wolf":
		_wolf_weights(actor)
	elif kind == "goblin":
		_goblin_weights(actor)
	elif kind in ["kiln_newt", "lockjaw"]:
		_tail_weights(actor)
	if failed:
		actor.free()
		return 0
	var anchors := {}
	for tip in RIG_TIPS[kind]:
		for side in ["L", "R"] if "@" in tip else [""]:
			var path: String = tip.replace("@", side)
			var part := actor.body.get_node_or_null(path) as Node3D
			while part != actor.body:
				if kind == "kiln_newt" and part and part.name.begins_with("Ankle"):
					var bones := part.get_parent().get_node_or_null("KneeFlex") as Skeleton3D
					_check(bones != null and bones.get_bone_count() == 3, label + "missing skin at " + path)
				else:
					_check(part is MeshInstance3D and part.mesh != null, label + "missing mesh chain " + path)
				if failed:
					actor.free()
					return 0
				_check(part.visible == (variant != "hatchling" or part.name != &"Crown"), label + path)
				anchors[part] = part.position
				part = part.get_parent() as Node3D
	actor.phase = 0.
	actor._process(1. / 60.)
	actor.motion = 1.
	var flex: Callable = {"wolf": _wolf_flex, "goblin": _goblin_flex, "kiln_newt": _tail_flex, "lockjaw": _tail_flex}.get(kind, Callable())
	var first_pose := {}
	var moving := {}
	var flexion := Vector2(INF, -INF)
	var fore := Vector2(INF, -INF)
	for tick in 48:
		actor.phase += .079
		var hit := maxf(0., sin((tick - 16) * PI / 16.))
		var flinch := maxf(0., sin((tick - 32) * PI / 16.))
		actor._creature.advance(actor, Vector3(0., 0., .075), .03, hit, flinch)
		if flex.is_valid():
			flex.call(actor)
		if kind == "kiln_newt":
			for bend in actor._creature._bends:
				_check(bend.bones.get_bone_global_pose(1).is_equal_approx(bend.pivot.transform), label + "detached shin")
				var half := Quaternion.IDENTITY.slerp(bend.pivot.quaternion, .5)
				_check(half.angle_to(bend.bones.get_bone_pose_rotation(2)) < .002, label + "kneecap drift")
		if kind == "wolf":
			for mark in actor._creature._tracks:
				var shin: Quaternion = mark.shoulder.get_bone_pose_rotation(4)
				if mark.direction >= 0.:
					var bend := shin.angle_to(mark.shoulder.get_bone_pose_rotation(3))
					fore.x = minf(fore.x, bend)
					fore.y = maxf(fore.y, bend)
					continue
				var angle := shin.angle_to(mark.shoulder.get_bone_pose_rotation(5))
				flexion.x = minf(flexion.x, angle)
				flexion.y = maxf(flexion.y, angle)
		for part: Node3D in anchors:
			var pose := part.global_transform
			_check(pose.is_finite() and pose.basis.determinant() > .001, label + "collapsed " + part.name)
			_check(part.position.is_equal_approx(anchors[part]) and not part.top_level, label + "detached " + part.name)
			if tick == 0:
				first_pose[part] = part.basis
			elif not part.basis.is_equal_approx(first_pose[part]):
				moving[part] = true
	for part: Node3D in anchors:
		_check(moving.has(part), label + "frozen " + part.name)
	if kind == "wolf":
		print(label, "elbow excursion ", rad_to_deg(fore.y - fore.x))
		_check(fore.y - fore.x > .15, label + "rigid elbows")
		print(label, "hock excursion ", rad_to_deg(flexion.y - flexion.x))
		_check(flexion.y - flexion.x > .15, label + "rigid hocks")
	if kind == "goblin":
		_goblin_throw(actor)
	if flex.is_valid():
		for tick in 37:
			actor._creature.fall(actor, 1. / 60.)
			flex.call(actor)
		actor._creature.revive(actor.rig, actor._rest_scale)
		flex.call(actor)
	if kind in ["bat", "wolf", "goblin", "kiln_newt"]:
		_eyelids(actor, label)
	actor.free()
	return anchors.size()


func _eyelids(actor: ACTOR, label: String) -> void:
	var gait = actor._creature
	var eyes: MeshInstance3D = gait._eyes
	_check(is_instance_valid(eyes), label + "missing eyelid mesh")
	if not eyes:
		return
	var movement := Vector2.ZERO
	for surface in eyes.mesh.get_surface_count():
		var rest: PackedVector3Array = eyes.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]
		var shut: PackedVector3Array = eyes.mesh.surface_get_blend_shape_arrays(surface)[0][Mesh.ARRAY_VERTEX]
		for i in rest.size():
			var side := int(rest[i].x > 0.)
			movement[side] = maxf(movement[side], rest[i].y - shut[i].y)
	_check(minf(movement.x, movement.y) > .022, label + "incomplete blink")
	actor.motion = 0.
	for hz in [12, 30, 60, 120]:
		var peak := 0.
		for frame in hz:
			actor.phase = 3.4 + float(frame) / hz
			gait.advance(actor, Vector3.ZERO, 1. / hz, 0., 0.)
			peak = maxf(peak, eyes.get_blend_shape_value(0))
		_check(peak >= .95 and eyes.get_blend_shape_value(0) == 0., label + "blink at " + str(hz))
	if actor.kind == "wolf":
		_wolf_expression(actor, eyes, label)
	gait.advance(actor, Vector3.ZERO, .016, 0., 1.)
	_check(eyes.get_blend_shape_value(0) > .75, label + "no recoil")
	actor.loot_id = "sample"
	for tick in 60:
		gait.fall(actor, 1. / 60.)
	_check(eyes.get_blend_shape_value(0) == 1., label + "eyes open on defeat")
	if actor.kind == "wolf":
		_check(eyes.get_blend_shape_value(1) == 0., label + "held lip on defeat")
		for ear in [gait._parts.PinnaL, gait._parts.PinnaR]:
			_check(ear.rotation.x < -.4, label + "ear stayed upright on defeat")
	gait.revive(actor.rig, actor._rest_scale)
	_check(eyes.get_blend_shape_value(0) == 0., label + "eyes shut on revival")


func _wolf_expression(actor: ACTOR, eyes: MeshInstance3D, label: String) -> void:
	_check(eyes.find_blend_shape_by_name("Snarl") == 1, label + "missing snarl")
	var lift := Vector2.ZERO
	for surface in eyes.mesh.get_surface_count():
		var rest: PackedVector3Array = eyes.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]
		var raised: PackedVector3Array = eyes.mesh.surface_get_blend_shape_arrays(surface)[1][Mesh.ARRAY_VERTEX]
		for i in rest.size():
			var side := int(rest[i].x > 0.)
			lift[side] = maxf(lift[side], raised[i].y - rest[i].y)
	_check(minf(lift.x, lift.y) > .055, label + "lip did not uncover teeth")
	var gait = actor._creature
	for hz in [12, 30, 60, 120]:
		var dt: float = 1. / hz
		for tick in hz:
			gait.advance(actor, Vector3.ZERO, dt, 1. if tick < hz / 3. else 0., 0.)
			if tick == floori(hz / 4.):
				_check(eyes.get_blend_shape_value(1) > .95, label + "missed bite at " + str(hz))
		_check(eyes.get_blend_shape_value(1) == 0., label + "held bite at " + str(hz))
	gait.advance(actor, Vector3.ZERO, .08, 1., 0.)


func _enemy_lunge(kind: String, hz: int, side: float) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "attacker", "kind": kind, "x": 0., "z": 0.}, true)
	var victim := Node3D.new()
	root.add_child(victim)
	var dt := 1. / hz
	var contacts := []
	actor.melee_contact.connect(func(_edge): contacts.append(actor.basis.z.dot(victim.position.normalized())))
	for mode in ["ahead", "behind", "cross", "circle", "hidden", "interrupt", "ground"]:
		contacts.clear()
		actor.rotation.y = 0. if mode in ["ahead", "cross"] else side * 3.1
		actor.facing_target = true
		actor.aim = Vector3.FORWARD
		victim.position = Vector3.BACK * 1.8
		actor.gesture("hit")
		victim.show()
		if mode == "ground":
			actor.strike_at(victim.position, null, true)
		else:
			actor.strike_at(victim.position, victim)
		if mode == "hidden":
			victim.hide()
			victim.position = Vector3.RIGHT
		var peak := 0.
		var contact := 0.
		for tick in hz:
			if mode == "cross":
				victim.position.x += side * 4.6 * dt
			elif mode == "circle":
				victim.position = victim.position.rotated(Vector3.UP, side * 8. * dt)
			if mode == "interrupt" and tick == 1:
				actor.gesture("hit")
			var before := actor.rotation.y
			actor._process(dt)
			peak = maxf(peak, absf(angle_difference(before, actor.rotation.y)) * hz)
			if contacts and contact == 0.:
				contact = (tick + 1) * dt
		var label := "%s %s %d Hz side %d peak %.3f contact %.3f" % [kind, mode, hz, side, peak, contact]
		print(label)
		_check(peak <= ACTOR.LUNGE_TURN_RATE[kind] + .001, label + " snapped")
		_check(contacts.size() == 1 and actor.melee_recipient == null, label + " missed release")
		_check(contact <= (.115 if mode in ["ahead", "ground"] else .6) + dt, label + " late hit")
		if mode == "hidden":
			_check(contacts and absf(contacts[0]) < .001, label + " chased hidden target")
		elif mode == "interrupt":
			_check(contact <= dt * 2.01, label + " pending contact after interruption")
		elif mode not in ["circle", "ground"]:
			_check(contacts and contacts[0] > .999, label + " missed target")
	victim.free()
	actor.free()


func _heading(kind: String, rate: int, distance: float, angle: float, retarget := false) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "actor", "kind": kind, "x": 0., "z": 0.}, true)
	actor.rotation.y = 0.
	actor.goal = actor.position + Vector3.BACK.rotated(Vector3.UP, angle) * distance
	var peak := 0.
	var bank := 0.
	var raised := 0.
	var native := kind in ACTOR.NATIVE_FAUNA
	for tick in rate:
		if retarget and tick == ceili(.1 * rate):
			actor.facing_target = true
			actor.aim = actor.goal + Vector3.LEFT
		var prior := actor.rotation.y
		actor._process(1. / rate)
		peak = maxf(peak, absf(angle_difference(prior, actor.rotation.y)) * rate)
		if native and tick > ceili(.1 * rate):
			for limb in actor._creature._native.limbs:
				var toe: Vector3 = limb.lower.to_global(limb.end)
				raised = maxf(raised, toe.y - actor.position.y - limb.foot.y * actor._rest_scale.y)
		bank = maxf(bank, signf(angle) * actor._creature._draft)
	var error := absf(angle_difference(actor.rotation.y, -PI / 2. if retarget else angle))
	var label := "%s %d Hz %.3fm retarget %s peak %.3f rad/s error %.3f deg" % [
		kind, rate, distance, retarget, peak, rad_to_deg(error)
	]
	print(label)
	_check(error < .01 and peak <= ACTOR.PATROL_TURN_RATE[kind] + .01, label)
	if native and distance > .1 and not retarget:
		_check(raised > .04, label + " toe never lifted during pivot")
		_check(actor._creature._native.pivot < .01, label + " pivot never settled")
	if not CHESTS.has(kind):
		actor.free()
		return
	_check(bank > .1 and absf(actor._creature._draft) < .05, label + " bank or recovery")
	var contacts := []
	actor.melee_contact.connect(func(_edge): contacts.append(actor.basis.z))
	actor.gesture("hit")
	actor.strike_at(actor.position + Vector3.RIGHT)
	for tick in rate:
		actor._process(1. / rate)
	_check(contacts.size() == 1 and contacts[0].dot(Vector3.RIGHT) > .99, label + " missed strike")
	actor.free()


func _wolf_tail(rate: int) -> void:
	var wolves: Array[ACTOR] = []
	for i in 3:
		var actor := ACTOR.new()
		root.add_child(actor)
		actor.set_process(false)
		actor.spawn({"id": "runner", "kind": "wolf", "x": 0., "z": 0.}, true)
		wolves.append(actor)
	var trace := PackedFloat64Array()
	var dt := 1. / rate
	var drift := 0.
	for tick in rate * 2:
		var turn := 3. * dt if tick < rate / 5 else -3. * dt if tick < 2 * rate / 5 else 0.
		var hidden := tick >= rate / 5 and tick < rate / 3
		for i in wolves.size():
			var wolf := wolves[i]
			var change := -turn if i == 0 else turn
			wolf.rotation.y += change
			wolf.phase = tick * dt
			wolf._creature.advance(wolf, Vector3.ZERO, dt, 0., 0., hidden and i == 2, change)
		var facing: float = wolves[1]._creature._parts.Brush.rotation.y
		trace.append(angle_difference(wolves[0]._creature._parts.Brush.rotation.y, facing) * .5)
		if not hidden:
			drift = maxf(drift, absf(angle_difference(facing, wolves[2]._creature._parts.Brush.rotation.y)))
	var lag := trace[rate / 5]
	var reverse := trace[2 * rate / 5 - 1]
	var label := "Wolf %d Hz tail %.3f reverse %.3f rest %.4f reentry %.4f" % [rate, lag, reverse, trace[-1], drift]
	print(label)
	_check(lag < -.10 and reverse > .10 and absf(trace[-1]) < .001 and drift < .001, label)
	for wolf in wolves:
		wolf.free()


func _track(rate: int, size: float, bite := false) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	var record := {"id": "runner", "kind": "wolf", "x": 0., "z": 0.}
	if size == 1.66:
		record.variant = "guardian"
	elif size > 1.:
		record.model = "wolf"
	actor.spawn(record, true)
	var previous := {}
	var plants := {}
	var slip := 0.
	var low := 0.
	var speed := 0.
	var drift := 0.
	var moving := 0
	var peak := ""
	var braking := 0.
	var drag := 0.
	var strike := 0.
	var lunge := 0.
	var offsets := {"ForeL": 0., "ForeR": .5, "HindL": .431, "HindR": -.069}
	var gait = actor._creature
	for tick in rate * 6:
		var time := float(tick) / rate
		if tick % (rate / 10) == 0:
			actor._stride.sample()
			var bearing := clampf((time - 1.) * .85, 0., 1.7)
			if time < 4.:
				actor.goal += Vector3(-cos(bearing), 0., sin(bearing)) * (.14 if time < 2. else .35)
		if bite and tick == rate * 2:
			actor.gesture("attack")
		actor._process(1. / rate)
		lunge = maxf(lunge, actor.rig.position.z)
		_wolf_flex(actor)
		for key in offsets:
			var leg = gait._parts[key]
			var pad: Node3D = gait._pads[leg]
			var sole := pad.to_global(Vector3(0., -.094, .075))
			low = minf(low, sole.y)
			var phase := fposmod(gait._cycle + offsets[key], 1.)
			var planted := phase < lerpf(.59, .32, gait._running)
			if previous.has(key):
				var step := sole.distance_to(previous[key])
				if step * rate > speed:
					speed = step * rate
					peak = "%s %.4f t=%.3f" % [key, time, phase]
				if time >= 4.:
					braking = maxf(braking, step * rate)
					var before: Vector3 = previous[key]
					if maxf(sole.y, before.y) < .005 * size:
						drag = maxf(drag, step * rate)
				if bite and time >= 2. and time < 2.6:
					strike = maxf(strike, step * rate)
				if time > 5.:
					drift = maxf(drift, step * rate)
			if time < .4 or time >= 4. or not planted or (bite and time >= 2. and time < 2.6):
				plants.erase(key)
			elif plants.has(key):
				slip = maxf(slip, sole.distance_to(plants[key]))
				if time >= 1. and time < 3.:
					moving += 1
			else:
				plants[key] = sole
			previous[key] = sole
	var label := "wolf %d Hz scale %.2f" % [rate, size] + (" lunge" if bite else "")
	print("%s slip %.5f low %.5f speed %.3f rest %.5f support %d" % [label, slip, low, speed, drift, moving])
	print("peak ", peak, " brake %.3f bite %.3f drag %.4f" % [braking, strike, drag])
	_check(moving > rate * 2 and slip < .003, label + " sliding in a turn")
	_check(braking < 5. * size and drag < .4 * size, label + " slid during braking")
	_check(lunge > .24 * size if bite else lunge < .001, label + " unexpected lunge distance")
	_check(low > -.002 and speed < 11. * size and drift < .001, label + " uneven stride")
	actor.free()


func _archer(cue: String, rate: int, quiet: bool) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.reduced_windup = quiet
	var scatter := cue == "scatter"
	var duration := 1.65 if scatter else 1.85
	var record := {
		"id": "archer", "kind": "goblin", "livery": "399bc1", "x": 0., "z": 0.,
		"hp": 86, "level": 4, "name": "Toll Archer", "windup_cue": cue,
		"cast": "Scattershot" if scatter else "Toll shot", "duration": duration,
		"radius": 3.1 if scatter else 2.25, "aoe_x": 0., "aoe_z": 6.
	}
	actor.spawn(record, true)
	actor.rotation.y = 0.
	var rig = actor._creature
	var dt := 1. / rate
	var boots: Array[Vector3] = []
	var drift := 0.
	for tick in ceili(duration * rate):
		record.remaining = duration - tick * dt
		actor.update(record, true, 2., Vector3.BACK)
		actor._process(dt)
		var points := _feet(actor)
		if tick == 0:
			boots = points
		for i in points.size():
			drift = maxf(drift, boots[i].distance_to(points[i]))
		_check(rig._bolt.visible and rig._bolt.transform == rig._bow.transform, "Bolt detached before shot")
	_check(drift < .003, "Archer slid while aiming")
	_check(rig._bow.global_basis.z.normalized().dot(Vector3.BACK) > .97, "Crossbow missed aim")
	record.remaining = 0.
	actor.update(record, true, 2., Vector3.BACK)
	for tick in rate:
		actor._process(dt)
	_check(rig._bolt.visible and rig._reloading == 0., "Canceled shot consumed bolt")
	record.remaining = .3
	actor.update(record, true, 2., Vector3.BACK)
	for tick in rate:
		actor._process(dt)
	actor.loose_bolt()
	record.remaining = 0.
	actor.update(record, true, 2., Vector3.BACK)
	actor._process(dt)
	_check(not rig._bolt.visible and rig._string.scale.z < .15, "Shot still loaded")
	for tick in rate:
		actor._process(dt)
	_check(rig._bolt.visible and is_equal_approx(rig._string.scale.z, 1.), "Reload failed")
	record.livery = ""
	actor.update(record, true, 2., Vector3.BACK)
	_check(not rig._bow, "Crossbow leaked into another patrol")
	record.livery = "399bc1"
	actor.update(record, true, 2., Vector3.BACK)
	_check(rig._bow != null and rig._bolt.visible, "Reused archer missing equipment")
	actor.free()


func _bell(cue: String, rate: int, quiet: bool) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.reduced_windup = quiet
	var shards := cue == "toll_shards"
	var duration := 1.9 if shards else 2.3
	var record := {
		"id": "drowned", "kind": "goblin", "x": 0., "z": 0., "hp": 122, "level": 5,
		"cast": "Brass splinters" if shards else "False chime", "name": "Vault Ringer",
		"duration": duration, "radius": 3. if shards else 2.6,
		"aoe_x": 0., "aoe_z": 6., "windup_cue": cue
	}
	actor.spawn(record, true)
	actor.rotation.y = 0.
	var rig = actor._creature
	var boots: Array[Vector3] = []
	var drift := 0.
	var lift := 0.
	var nod := 0.
	var roll := 0.
	var dt := 1. / rate
	for tick in 4 * rate:
		var t := tick * dt
		record.remaining = maxf(0., duration - t)
		actor.update(record, true, 2., Vector3.BACK)
		actor._process(dt)
		var points := _feet(actor)
		if tick == 0:
			boots = points
			_check(actor.warning.material_override.get_shader_parameter("pattern") == (15 if shards else 14), "Wrong chime telegraph")
		for i in points.size():
			drift = maxf(drift, boots[i].distance_to(points[i]))
		if t < duration * .7:
			lift = minf(lift, rig._parts.Cowl.rotation.x)
		elif t < duration:
			nod = maxf(nod, rig._parts.Cowl.rotation.x)
			roll = maxf(roll, actor.body.rotation.z)
	var strength := .48 if quiet else 1.
	_check(drift < .003 and lift < -.19 * strength and nod > .28 * strength, "Chime lost footing or head swing")
	_check((roll > .07 * strength) == shards, "Splinters need a distinct sideways swing")
	_check(rig._bell.is_zero_approx(), "Chime did not settle")
	record.remaining = duration * .4
	actor.update(record, true, 2., Vector3.BACK)
	for tick in rate:
		actor._process(dt)
	_check(absf(rig._bell.x - strength) < .04, "Incorrect chime strength on mid-cast entry")
	record.stun_left = .9
	actor.update(record, true, 2., Vector3.BACK)
	for tick in rate:
		actor._process(dt)
	_check(rig._bell.is_zero_approx(), "Chime continued while stunned")
	record.stun_left = 0.
	record.follow_up = true
	actor.update(record, true, 2., Vector3.BACK)
	actor._process(dt)
	_check(rig._bell.is_zero_approx(), "Aftershock replayed the chime")
	record.follow_up = false
	actor.update(record, true, 2., Vector3.BACK)
	actor._process(dt)
	_check(rig._bell.x > 0., "Chime did not restart")
	rig.revive(actor.rig, actor._rest_scale)
	_check(rig._bell.is_zero_approx() and rig._bell_goal.is_zero_approx(), "Revived into a stale chime")
	print("%s %d Hz quiet=%s lift=%.3f nod=%.3f roll=%.3f drift=%.5f" % [cue, rate, quiet, lift, nod, roll, drift])
	actor.free()


func _hoist(rate: int, quiet: bool) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.reduced_windup = quiet
	var record := {"id": "mine", "kind": "goblin", "x": 0., "z": 0., "hp": 122, "level": 4, "cast": "Drop ore cart", "name": "Copper Thief", "duration": 2.6, "radius": 2.8, "aoe_x": 0., "aoe_z": 6., "windup_cue": "hoist"}
	actor.spawn(record, true)
	actor.rotation.y = 0.
	var rig = actor._creature
	var boots := []
	var drift := 0.
	var top := 0.
	var drop := 0.
	var dt := 1. / rate
	for tick in 4 * rate:
		var t := tick * dt
		record.remaining = maxf(0., 2.6 - t)
		if t >= 2.6:
			record.radius = 0.
			record.cast = ""
		actor.update(record, true, 2., Vector3.BACK)
		actor._process(dt)
		var points := _feet(actor)
		if tick == 0:
			boots = points
			_check(actor.warning.material_override.get_shader_parameter("pattern") == 17, "Missing hoist stripes")
		for i in points.size():
			drift = maxf(drift, boots[i].distance_to(points[i]))
		if tick == rate * 3 / 2:
			top = rig._stone.global_position.y
			_check(rig._stone.global_position.z > .12 and not rig._stone.visible, "Hand crossed the shoulder or carried a stone")
			_check(absf(rig._hoist.x - (.48 if quiet else 1.)) < .04, "Incorrect hoist strength")
		if t >= 2.4 and t < 2.6:
			drop = maxf(drop, top - rig._stone.global_position.y)
	_check(drift < .003 and drop > (.07 if quiet else .32), "Unplanted or incomplete hoist")
	_check(rig._hoist.is_zero_approx(), "Hoist did not settle")
	record.merge({"cast": "Drop ore cart", "radius": 2.8, "remaining": 1.}, true)
	actor.update(record, true, 2., Vector3.BACK)
	actor._process(dt)
	_check(rig._hoist.x > 0., "Mid-cast hoist lost")
	record.stun_left = .9
	actor.update(record, true, 2., Vector3.BACK)
	for tick in rate:
		actor._process(dt)
	_check(rig._hoist.is_zero_approx(), "Hoist continued while stunned")
	print("hoist %d Hz quiet=%s pull=%.3f drift=%.5f" % [rate, quiet, drop, drift])
	actor.free()


func _spell(shape: String, rate: int, quiet: bool) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.reduced_windup = quiet
	var cue := "rockfall" if shape == "goblin" else "acid"
	var record := {"id": "caster", "kind": shape, "x": 0., "z": 0., "hp": 5, "level": 1, "cast": "Windup", "name": "Caster", "duration": 2., "radius": 2., "aoe_x": 0., "aoe_z": 3., "windup_cue": cue}
	actor.spawn(record, true)
	actor.rotation.y = 0.
	var strength := .48 if quiet else 1.
	var boots := []
	var drift := 0.
	var rig = actor._creature
	for tick in range(3 * rate):
		record.remaining = maxf(0., 2. - float(tick) / rate)
		if tick == rate * 2:
			record.cast = ""
			record.radius = 0.
		actor.update(record, true, 2., Vector3.BACK)
		actor._process(1. / rate)
		var points := _feet(actor)
		if tick == 0:
			boots = points
		for i in points.size():
			drift = maxf(drift, boots[i].distance_to(points[i]))
		if shape == "slime":
			_check(absf(actor.rig.basis.determinant() - 1.) < .001, "Acid volume")
		if tick == rate:
			if shape == "slime":
				_check(actor.rig.scale.y < 1. - .09 * strength and absf(rig._parts.PalpL.rotation.y) > .36 * strength, "Acid compression")
			else:
				_check(rig._parts.ElbowR.global_position.y > .72 and rig._parts.ElbowL.global_position.y > .63, "Rockfall arm lift")
			_project(actor, actor.shadow.material_override)
		if tick == 2 * rate - 1:
			_check(rig._spell.y > .65 * strength, "Missing release")
	_check(drift < .003, "Rockfall boot drift %.5f" % drift)
	_check(rig._spell.is_zero_approx(), "Stale spell pose")
	record.remaining = .7
	record.radius = 2.
	record.cast = "Windup"
	for patch in [{"windup_cue": "forge"}, {"stun_left": .4}, {"follow_up": true}]:
		var other := record.duplicate()
		other.merge(patch, true)
		actor.update(other, true, 2., Vector3.BACK)
		actor._process(1. / rate)
		_check(rig._spell.is_zero_approx(), "Unrelated cue")
	actor.free()


func _rush(rate: int, quiet: bool) -> void:
	var wolf := ACTOR.new()
	root.add_child(wolf)
	wolf.set_process(false)
	wolf.reduced_windup = quiet
	var record := {"id": "charger", "kind": "wolf", "x": 0., "z": 0., "hp": 5, "level": 1, "cast": "Rush", "name": "Wolf", "duration": 2.1, "opener_travel": .64}
	wolf.spawn(record, true)
	wolf.rotation.y = 0.
	var feet := {}
	var drift := 0.
	var weight := .45 if quiet else 1.
	for tick in range(rate * 3):
		var now := float(tick) / rate
		record.remaining = maxf(0., 2.1 - now)
		if record.remaining == 0. and record.cast:
			record.cast = ""
			record.erase("opener_travel")
			wolf.gesture("rupture")
		wolf.update(record, true, 2., Vector3.BACK)
		wolf._process(1. / rate)
		if now < 1.46:
			for pad in wolf._creature._pads.values():
				var foot: Vector3 = pad.to_global(Vector3(0., -.094, .075))
				if tick == 0:
					feet[pad] = foot
				drift = maxf(drift, feet[pad].distance_to(foot))
		if tick == rate:
			_check(wolf.rig.position.y < -.08 * weight, "No brace before launch")
			_check(wolf._creature._parts.PinnaL.rotation.x < -.48 * weight, "No ear pin")
		if now > 1.9:
			_check(wolf.rig.position.y > -.008, "Repeated brace at impact")
	_check(feet.size() == 4 and drift < .003, "Rush paw drift %.5f" % drift)
	record.cast = "Rush"
	record.remaining = 1.
	record.opener_travel = .64
	wolf.update(record, true, 2., Vector3.BACK)
	for tick in rate:
		wolf._process(1. / rate)
	_check(wolf.rig.position.y < -.07 * weight, "Missing saved brace")
	record.stun_left = .8
	wolf.update(record, true, 2., Vector3.BACK)
	for tick in rate:
		wolf._process(1. / rate)
	_check(wolf._creature._brace < .001, "Interrupted rush stayed braced")
	wolf.free()


func _delayed_rush(rate: int) -> void:
	var wolf := ACTOR.new()
	root.add_child(wolf)
	wolf.set_process(false)
	var record := {"id": "ravens", "kind": "wolf", "x": 0., "z": 0., "hp": 10, "name": "Wolf", "level": 3, "cast": "Bank rush", "opener_travel": .48, "duration": 1.3, "remaining": .48, "radius": 1.55, "aoe_x": 0., "aoe_z": 5.45}
	wolf.spawn(record, true)
	wolf.rotation.y = 0.
	var dt := 1. / rate
	var next := 0.
	var apex := 0.
	var landed := false
	for tick in range(rate):
		var elapsed := tick * dt
		if elapsed >= next:
			record.z = 4. * minf(1., next / .48)
			record.remaining = maxf(0., .48 - next)
			wolf.update(record, true, 2., Vector3.BACK * 5.45)
			next += .1 if next < .2 else .4
		wolf._process(dt)
		apex = maxf(apex, wolf.rig.position.y)
		if landed:
			_check(wolf._creature._bound == 0., "Stale rush replayed the jump")
		if apex > .1 and wolf._creature._bound == 0.:
			landed = true
	_check(landed and apex < .4, "Missed delayed landing at %d Hz" % rate)
	wolf.free()


func _moving_rush(rate: int, quiet: bool, travel: float, deck := false) -> void:
	var wolf := ACTOR.new()
	root.add_child(wolf)
	wolf.set_process(false)
	wolf.reduced_windup = quiet
	if deck:
		wolf.ground = preload("res://field_footing.gd").new()
		for x in range(-10, 11):
			for z in range(33, 45):
				wolf.ground._land[Vector2i(x, z)] = .09
	var record := {"id": "ravens", "kind": "wolf", "x": 0., "z": 0., "hp": 5, "level": 3, "name": "Wolf", "cast": "Bank rush", "duration": 1.3, "opener_travel": travel, "aoe_x": 0., "aoe_z": 5.45, "radius": 1.55}
	wolf.spawn(record, true)
	wolf.rotation.y = 0.
	var apex := 0.
	var extension := 0.
	var clearance := 0.
	var air := 0
	var first_front := INF
	var first_hind := INF
	var landing_drift := 0.
	var settled_lift := 0.
	var landing_load := 0.
	var airborne := false
	var dt := 1. / rate
	for tick in range(-rate, rate + 1):
		var elapsed := tick * dt
		record.remaining = maxf(0., travel - elapsed)
		record.z = 4. * clampf(elapsed / travel, 0., 1.)
		if elapsed >= travel:
			record.cast = ""
			record.erase("opener_travel")
		wolf.update(record, true, 2., Vector3.BACK * 5.45)
		wolf._process(dt)
		var motion = wolf._creature
		var floor_gap := INF
		for mark in motion._tracks:
			var pad: Vector3 = mark.pad.to_global(Vector3(0., -.094, .075))
			if deck:
				pad.y -= wolf.ground.resident_height(pad)
			floor_gap = minf(floor_gap, pad.y)
			if elapsed >= travel - .045 and pad.y <= .009:
				if mark.direction > 0.:
					first_front = minf(first_front, elapsed)
				else:
					first_hind = minf(first_hind, elapsed)
			if elapsed >= travel + .05 and elapsed <= travel + .21:
				landing_load = maxf(landing_load, -wolf.rig.position.y)
				if mark.direction > 0.:
					var expected: Vector3 = wolf.goal + Vector3.BACK * (mark.base.z + .075) * wolf._rest_scale.y
					landing_drift = maxf(landing_drift, absf(pad.z - expected.z))
			if elapsed >= travel + .17:
				settled_lift = maxf(settled_lift, absf(pad.y))
			if mark.direction > 0. and elapsed > .48 * travel and elapsed < .9 * travel:
				extension = maxf(extension, wolf.to_local(pad).z - mark.base.z)
		if motion._bound > 0. and not airborne:
			air += 1
		airborne = motion._bound > 0.
		apex = maxf(apex, wolf.rig.position.y)
		clearance = maxf(clearance, floor_gap)
	var label := "Wolf rush %.2fs %d Hz quiet=%s deck=%s rise %.3f reach %.3f clearance %.3f" % [travel, rate, quiet, deck, apex, extension, clearance]
	print(label)
	print("Landing front=%.3f hind=%.3f drift=%.4f recoil=%.4f load=%.4f" % [first_front, first_hind, landing_drift, settled_lift, landing_load])
	_check(absf(first_front - travel) <= dt + .014 and first_hind > first_front and first_hind <= travel + .17, label + " forefeet must land first")
	_check(landing_drift < .004 and settled_lift < .006, label + " drift or second step on landing")
	_check(landing_load > (.018 if quiet else .056) and landing_load < (.04 if quiet else .1), label + " landing compression")
	_check(air == 1 and not airborne and absf(wolf.rig.position.y) < .01, label + " failed to settle")
	_check(apex > (.03 if quiet else .18) and apex < (.17 if quiet else .4), label + " arc height")
	_check(extension > (.08 if quiet else .32) and clearance > (.02 if quiet else .16), label + " paw motion")
	wolf.free()


func _howl(rate: int, quiet: bool) -> void:
	var wolf := ACTOR.new()
	root.add_child(wolf)
	wolf.set_process(false)
	wolf.reduced_windup = quiet
	var record := {"id": "scoria", "kind": "wolf", "x": 0., "z": 0., "hp": 5, "level": 4, "cast": "Cinder pounce", "name": "Wolf", "duration": 1.85, "remaining": .1, "radius": 1.7, "opener_travel": .55, "windup_cue": "howl", "aoe_x": 0., "aoe_z": .8}
	wolf.spawn(record, true)
	wolf.rotation.y = 0.
	wolf.update(record, true, 2., Vector3.BACK)
	wolf._process(1. / rate)
	var rig = wolf._creature
	_check(rig._howl == 0., "Howled during pounce")
	record.erase("opener_travel")
	record.merge({"cast": "Cinder howl", "duration": 2.1, "remaining": 2.1, "radius": 2.25}, true)
	wolf.update(record, true, 2., Vector3.BACK)
	wolf.gesture("rupture")
	_check(wolf.attack > 0., "Howl suppressed landing")
	var feet := {}
	var drift := 0.
	for tick in 2 * rate:
		record.remaining = 2.1 - float(tick) / rate
		wolf.update(record, true, 2., Vector3.BACK)
		wolf._process(1. / rate)
		if tick >= rate:
			for pad in rig._pads.values():
				var foot: Vector3 = pad.to_global(Vector3(0., -.094, .075))
				if tick == rate:
					feet[pad] = foot
				drift = maxf(drift, feet[pad].distance_to(foot))
	_check(feet.size() == 4 and drift < .003, "Howl paw drift %.5f" % drift)
	var lift: float = -rig._parts.Snout.rotation.x
	print("Howl %d Hz quiet=%s lift=%.3f drift=%.6f" % [rate, quiet, lift, drift])
	_check(lift > .24 and lift < .5 if quiet else lift > .65, "Howl lift %.3f" % lift)
	_check(rig._parts.Jaw.rotation.x > (.1 if quiet else .38), "Closed howl jaw")
	record.remaining = 0.
	wolf.update(record, true, 2., Vector3.BACK)
	wolf.gesture("rupture")
	_check(wolf.attack == 0., "Howl ended in a bite")
	for tick in rate:
		wolf._process(1. / rate)
	_check(rig._howl < .001, "Howl stuck on release")
	record.remaining = .35
	wolf.update(record, true, 2., Vector3.BACK)
	for tick in rate:
		wolf._process(1. / rate)
	_check(rig.releasing_cast(), "Missing resumed howl")
	record.stun_left = .8
	wolf.update(record, true, 2., Vector3.BACK)
	for tick in rate:
		wolf._process(1. / rate)
	_check(rig._howl < .001, "Interrupted howl stayed active")
	record.stun_left = 0.
	for patch in [{"windup_cue": "dive"}, {"follow_up": true}, {"radius": 0.}]:
		var other := record.duplicate()
		other.merge(patch, true)
		wolf.update(other, true, 2., Vector3.BACK)
		wolf._process(1. / rate)
		_check(rig._howl < .001, "Unrelated warning raised muzzle")
	wolf.free()


func _dive(rate: int, quiet: bool, ferry := false) -> void:
	var bat := ACTOR.new()
	root.add_child(bat)
	bat.set_process(false)
	bat.reduced_windup = quiet
	var record := {"id": "diver", "kind": "bat", "x": 0., "z": 0., "hp": 5, "level": 1, "cast": "Dive", "name": "Bat", "radius": 2., "duration": 2., "aoe_x": 0., "aoe_z": 1.}
	if ferry:
		record.merge({"id": "ferry", "level": 4, "cast": "Rigging dive", "radius": 2.6, "duration": 1.5, "opener_travel": .65}, true)
	var arrival := record.duplicate()
	var duration := float(record.duration)
	var impact := roundi(duration * rate)
	var middle := roundi(duration * .5 * rate)
	bat.spawn(record, true)
	var jaw: Node3D = bat._creature._parts.Mandible
	_check(is_zero_approx(jaw.rotation.x), "Bat arrived with jaw open")
	var strength := .32 if quiet else 1.
	for tick in range(rate * 3):
		record.remaining = maxf(0., duration - float(tick) / rate)
		if tick == impact:
			record.cast = ""
			record.radius = 0.
		bat.update(record, true, 2., Vector3.BACK)
		bat._process(1. / rate)
		if tick == middle:
			var charge := float(middle) / impact
			var paint: ShaderMaterial = bat.warning.material_override
			_check(bat.warning.visible and paint.get_shader_parameter("pattern") == 6, "Dive warning")
			_check(is_equal_approx(bat.warning.scale.x, record.radius) and is_equal_approx(bat.warning.global_position.z, record.aoe_z), "Dive footprint")
			_check(is_equal_approx(paint.get_shader_parameter("charge"), charge), "Dive midpoint")
			bat.update_ground_warning(.25)
			_check(is_equal_approx(paint.get_shader_parameter("charge"), charge + .25 / duration), "Dive timer")
			_check(absf(bat.rig.position.y - .04 - strength * .49) < .025, "Dive climb")
			_check(absf(jaw.rotation.x - .14 * strength) < .016, "Dive climb jaw")
			_check(bat.body.rotation.x < -.14 * strength, "Dive ascent pitch")
		if tick == impact - 1:
			_check(bat._creature._parts.WingL.rotation.y < -.52 * strength, "Dive wing sweep")
			_check(absf(jaw.rotation.x - .51 * strength) < .035, "Dive strike jaw")
			_check(bat.body.rotation.x > .24 * strength, "Dive pitch")
			_project(bat, bat.shadow.material_override)
	_check(absf(bat.rig.position.y - .04) < .001 and absf(bat.body.rotation.x) < .001, "Dive recovery")
	_check(jaw.rotation.x < .001, "Jaw did not relax after dive")
	if ferry:
		record.merge({"cast": "Rigging echo", "windup_cue": "rigging_echo", "radius": 3.1, "duration": 3.4, "remaining": .12}, true)
		bat.update(record, true, 2., Vector3.BACK)
		for tick in rate:
			bat._process(1. / rate)
		_check(jaw.rotation.x > .48 * strength and bat.body.rotation.x < -.18 * strength, "Echo call pose")
		_check(absf(bat.rig.position.y - .04) < .001, "Echo repeated the dive")
	record = arrival
	record.remaining = duration * .5
	bat.update(record, true, 2., Vector3.BACK)
	for tick in rate:
		bat._process(1. / rate)
	_check(absf(bat.rig.position.y - .04 - strength * .49) < .001, "Mid-cast arrival")
	record.stun_left = .8
	record.radius = 0.
	record.cast = ""
	bat.update(record, true, 2., Vector3.BACK)
	_check(not bat.warning.visible, "Interrupted dive left a warning")
	for tick in rate:
		bat._process(1. / rate)
	_check(absf(bat.rig.position.y - .04) < .001, "Interrupted dive stayed aloft")
	_check(jaw.rotation.x < .001, "Interrupted dive held jaw open")
	bat._creature.advance(bat, Vector3.ZERO, 1. / rate, 1., 0.)
	_check(jaw.rotation.x > .3, "Bite did not open")
	for tick in rate / 2:
		bat._creature.fall(bat, 1. / rate)
	_check(jaw.rotation.x < .001, "Fallen bat held bite")
	bat._creature.revive(bat.rig, bat._rest_scale)
	_check(is_zero_approx(jaw.rotation.x), "Revived bat held bite")
	bat.free()


func _wing_vertices(actor: ACTOR, label: String) -> Dictionary:
	var wings := {}
	for side in ["WingL", "WingR"]:
		var wing := actor.body.get_node(side)
		var meshes := wing.find_children("*", "MeshInstance3D", true, false)
		if wing is MeshInstance3D:
			meshes.append(wing)
		_check(not meshes.is_empty(), label + " missing wing mesh")
		for mesh in meshes:
			var vertices := PackedVector3Array()
			for surface in mesh.mesh.get_surface_count():
				vertices.append_array(mesh.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX])
			wings[mesh] = vertices
	return wings


func _check_wings(actor: ACTOR, wings: Dictionary, label: String) -> void:
	for mesh in wings:
		var pose: Transform3D = actor.shadow.global_transform.affine_inverse() * mesh.global_transform
		var lift := clampf(mesh.global_basis.x.normalized().y + float(mesh.get_meta(&"wing_lag", 0.)), -1., 1.)
		for point: Vector3 in wings[mesh]:
			var reach := absf(point.x) - .39
			if reach > 0.:
				var wrist := Vector3(signf(point.x) * .39, .35, point.z)
				point = wrist + (point - wrist).rotated(Vector3.BACK, -lift * reach * 1.37)
			if (pose * point).y + ACTOR.PATCH_HEIGHT < 0.:
				_check(false, label + " wing below ground")
				break


func _bat_turn(rate: int, quiet: bool, direction: float) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "quarry", "kind": "bat", "x": 0., "z": 0., "hp": 10, "level": 5}, true)
	actor.reduced_windup = quiet
	actor.motion = 1.
	actor.phase = 1.
	var dt := 1. / rate
	var flight = actor._creature
	var inside: Node3D = flight._parts.WingR if direction > 0. else flight._parts.WingL
	var outside: Node3D = flight._parts.WingL if direction > 0. else flight._parts.WingR
	var label := "Bat turn %d Hz reduced %s direction %.0f" % [rate, quiet, direction]
	var peak := 0.
	var pitch := 0.
	var stroke := 0.
	var wings := _wing_vertices(actor, label)
	for tick in rate:
		var turn := direction * PI * 1.5 * dt if tick * 3 < rate else 0.
		actor.rotation.y += turn
		actor.phase += 1.33 * dt
		flight.advance(actor, Vector3.BACK * 3. * dt, dt, 0., 0., false, turn)
		var sweep := direction * (inside.rotation.y + outside.rotation.y)
		if tick == 0:
			_check(sweep > .01 and absf(flight._steer) > absf(flight._draft), label + " delayed wing response")
		peak = maxf(peak, sweep)
		pitch = maxf(pitch, absf(outside.rotation.x - inside.rotation.x))
		stroke = maxf(stroke, -direction * actor.body.rotation.z)
		_check_wings(actor, wings, label)
		_project(actor, actor.shadow.material_override)
	print(label, " sweep ", peak, " pitch ", pitch, " bank ", stroke)
	_check(peak > (.08 if quiet else .19) and peak < (.12 if quiet else .25), label + " inside sweep")
	_check(pitch > (.026 if quiet else .06) and stroke > (.10 if quiet else .19), label + " outside thrust or bank")
	_check(absf(inside.rotation.y + outside.rotation.y) < .001 and absf(flight._draft) < .01, label + " trailing turn")
	actor.free()


func _bat_landing(rate: int, quiet: bool) -> void:
	var dt := 1. / rate
	for grade in [-.18778, 0., .18778]:
		var actor := ACTOR.new()
		root.add_child(actor)
		actor.set_process(false)
		actor.reduced_windup = quiet
		var info := {"id": "ferry", "kind": "bat", "x": 0., "z": 0., "hp": 10, "level": 4, "cast": "", "name": "Bat"}
		if grade != 0.:
			info.variant = "guardian"
		actor.spawn(info, true)
		actor.shadow.basis.z.y = grade
		var motion = actor._creature
		var normal := Vector3(0., 1., -grade).normalized()
		var feet := PackedVector3Array()
		var mesh := actor.body as MeshInstance3D
		for index in mesh.mesh.get_surface_count():
			for point in mesh.mesh.surface_get_arrays(index)[Mesh.ARRAY_VERTEX]:
				if point.y < .77:
					feet.append(point)
		_check(not feet.is_empty(), "Missing bat toes")
		var previous := Vector3.ZERO
		var lowest := INF
		var highest := -INF
		for tick in range(-rate / 2, 2 * rate):
			if tick == 0:
				motion.stun_left = 1.6
			motion.prepare_dive({"duration": 2.5, "remaining": -tick * dt, "radius": 2.6}, quiet)
			actor.phase += dt
			var flinch := maxf(0., 1. - absf(tick * dt - .85) * 5.)
			motion.advance(actor, Vector3.ZERO, dt, 0., flinch)
			var low := INF
			var contact := Vector3.ZERO
			for v in (actor.global_transform.affine_inverse() * mesh.global_transform) * feet:
				if normal.dot(v) < low:
					low = normal.dot(v)
					contact = v
			_check(low >= -.001, "Bat feet below slope")
			if tick * dt >= .45 and tick * dt <= 1.18:
				highest = maxf(highest, low)
				lowest = minf(lowest, low)
				_check(low < .023, "Stunned bat hovering %.3f m" % low)
				if previous != Vector3.ZERO:
					_check(absf(previous.z - contact.z) < .01, "Stunned bat sliding")
				previous = contact
			if tick == 2 * rate - 1:
				_check(low > .55, "Bat failed to take off")
		print("Landing ", rate, " Hz reduced ", quiet, " slope ", grade, " feet ", [lowest, highest])
		actor.free()


func _stun_pose(actor: ACTOR) -> float:
	match actor.kind:
		"bat":
			return -actor.rig.position.y
		"slime":
			return -actor.rig.scale.y
		_:
			return actor._creature._parts.Cowl.rotation.x


func _cast_stun(kind: String, rate: int, quiet: bool) -> void:
	var label := "%s stun %d Hz reduced %s" % [kind, rate, quiet]
	var dt := 1. / rate
	var idle := ACTOR.new()
	var actor := ACTOR.new()
	var record := {"id": "study", "kind": kind, "x": 0., "z": 0., "hp": 5, "level": 1, "cast": "", "name": "Caster"}
	for subject in [idle, actor]:
		root.add_child(subject)
		subject.set_process(false)
		subject.reduced_windup = quiet
		subject.spawn(record, true)
		subject.phase = 0.
		subject.update(record, true, 2., Vector3.BACK)
	var cast := record.duplicate()
	cast.merge({"cast": "Dive" if kind == "bat" else "Windup", "duration": 2., "remaining": 1., "radius": 2., "aoe_x": 0., "aoe_z": 3.}, true)
	if kind != "bat":
		cast.windup_cue = "rockfall" if kind == "goblin" else "acid"
	actor.update(cast, true, 2., Vector3.BACK)
	var pattern: int = actor.warning.material_override.get_shader_parameter("pattern")
	_check((pattern == 5) == (kind == "goblin"), label + " rockfall seams")
	for tick in rate:
		idle._process(dt)
		actor._process(dt)
	_check(not is_equal_approx(_stun_pose(actor), _stun_pose(idle)), label + " missing windup")
	cast.stun_left = .8
	actor.update(cast, true, 2., Vector3.BACK)
	var boots := _feet(actor)
	var wings := _wing_vertices(actor, label) if kind == "bat" else {}
	var minimum: float = {"bat": .11, "slime": .09, "goblin": .12}[kind]
	for tick in rate * 2:
		idle._process(dt)
		actor._process(dt)
		if kind == "goblin":
			var feet := _feet(actor)
			for i in feet.size():
				_check(boots[i].distance_to(feet[i]) < .003, label + " boot drift")
		elif kind == "slime":
			_check(absf(actor.rig.basis.determinant() - 1.) < .001, label + " volume drift")
		else:
			_check_wings(actor, wings, label)
		if tick + 1 == ceili(.45 * rate):
			var change := _stun_pose(actor) - _stun_pose(idle)
			_check(change > minimum, label + " missing interruption, pose change %.4f" % change)
			_project(actor, actor.shadow.material_override)
	_check(is_equal_approx(_stun_pose(actor), _stun_pose(idle)), label + " failed to recover")
	var stunned := record.duplicate()
	stunned.stun_left = .8
	actor.update(stunned, true, 2., Vector3.BACK)
	for tick in ceili(.45 * rate):
		idle._process(dt)
		actor._process(dt)
	_check(_stun_pose(actor) - _stun_pose(idle) > minimum, label + " missing resting stun")
	stunned.hp = 0
	actor.update(stunned, true, 2., Vector3.BACK)
	actor._process(dt)
	actor.update(record, true, 2., Vector3.BACK)
	idle._process(dt)
	actor._process(dt)
	_check(is_equal_approx(_stun_pose(actor), _stun_pose(idle)), label + " persisted after revival")
	idle.free()
	actor.free()


func _stun(rate: int, size: float) -> void:
	var wolf := ACTOR.new()
	root.add_child(wolf)
	wolf.set_process(false)
	var record := {"id": "dazed", "kind": "wolf", "x": 0., "z": 0., "hp": 5, "level": 1, "cast": "", "name": "Wolf"}
	if size == 1.66:
		record.variant = "guardian"
	elif size > 1.:
		record.model = "wolf"
	wolf.spawn(record, true)
	var feet := {}
	var drift := 0.
	for tick in range(-rate / 2, rate * 2):
		if tick == 0:
			record.stun_left = .8
			wolf.update(record, true, 2., null)
		wolf._process(1. / rate)
		if tick < 0:
			continue
		for pad in wolf._creature._pads.values():
			var foot: Vector3 = pad.to_global(Vector3(0., -.094, .075))
			if tick == 0:
				feet[pad] = foot
			drift = maxf(drift, feet[pad].distance_to(foot))
		if tick == rate / 2:
			_check(wolf.rig.position.y < -.07 and wolf._creature._parts.Snout.rotation.x > .22, "Missing stagger")
	_check(feet.size() == 4 and drift < .003 * size, "Stun paw drift %.5f" % drift)
	_check(absf(wolf.rig.position.y) < .001 and absf(wolf._creature._parts.Snout.rotation.x) < .061, "Stuck stagger")
	wolf.free()


func _retarget(rate: int, size: float, side: float) -> void:
	var wolf := ACTOR.new()
	root.add_child(wolf)
	wolf.set_process(false)
	var record := {"id": "turn", "kind": "wolf", "x": 0., "z": 0.}
	if size == 1.66:
		record.variant = "guardian"
	elif size > 1.:
		record.model = "wolf"
	wolf.spawn(record, true)
	wolf.rotation.y = 0.
	wolf.facing_target = true
	var contacts := []
	wolf.melee_contact.connect(func(_edge): contacts.append(wolf.basis.z))
	var speed := 0.
	var peak := ""
	var previous := {}
	var drift := 0.
	var next := Vector3.FORWARD.rotated(Vector3.UP, .07 * side)
	for tick in range(-rate / 2, rate * 2):
		var dt := 1. / rate
		wolf.aim = Vector3.BACK if tick < 0 else next
		if tick == 0:
			wolf.gesture("hit")
			wolf.strike_at(Vector3.BACK)
		wolf._process(dt)
		if contacts and wolf.attack > .46:
			drift = maxf(drift, absf(wolf.rotation.y))
		for joint in wolf._creature._pads:
			var pad: Node3D = wolf._creature._pads[joint]
			var foot := pad.to_global(Vector3(0., -.094, .075))
			if previous.has(joint):
				var velocity := foot.distance_to(previous[joint]) / dt
				if velocity > speed:
					speed = velocity
					peak = "%s at %d" % [joint.name, tick]
			previous[joint] = foot
	var label := "retarget %d Hz scale %.2f" % [rate, size]
	print("%s peak %.3f %s drift %.4f" % [label, speed, peak, drift])
	_check(contacts.size() == 1 and contacts[0].dot(Vector3.BACK) > .99, label + " wrong bite")
	_check(wolf.basis.z.dot(next) > .99, label + " ignored next target")
	_check(speed < 12. * size and drift < .05, label + " snapped during recovery")
	wolf.free()


func _braking_bite(rate: int, size: float) -> void:
	var peak := 0.
	var drag := 0.
	var low := 0.
	var dt := 1. / rate
	for packets in [10, 11, 15, 21]:
		var wolf := ACTOR.new()
		root.add_child(wolf)
		wolf.set_process(false)
		var record := {"id": "charge", "kind": "wolf", "x": 0., "z": 0.}
		if size == 1.66:
			record.variant = "guardian"
		elif size > 1.:
			record.model = "wolf"
		wolf.spawn(record, true)
		wolf.rotation.y = 0.
		var contact: int = packets * (rate / 10)
		var previous := {}
		var supports := 0
		var extension := 0.
		for tick in contact + rate:
			if tick % (rate / 10) == 0:
				wolf._stride.sample()
				if tick < contact:
					wolf.goal.z += .325
				elif tick == contact:
					wolf.gesture("hit")
					wolf.strike_at(wolf.position + Vector3.BACK * 1.8)
			wolf._process(dt)
			if tick < contact - 1:
				continue
			extension = maxf(extension, wolf.rig.position.z)
			for paw in wolf._creature._tracks:
				var sole: Vector3 = paw.pad.to_global(Vector3(0., -.094, .075))
				low = minf(low, sole.y)
				if previous.has(paw):
					var before: Vector3 = previous[paw]
					var speed := before.distance_to(sole) * rate
					peak = maxf(peak, speed)
					if paw.direction < 0. and maxf(before.y, sole.y) < .002:
						drag = maxf(drag, speed)
						supports += 1
				previous[paw] = sole
		_check(extension > .25 * size and supports >= rate, "Bite lost extension or rear support")
		wolf.free()
	var label := "Braking bite %d Hz scale %.2f rear drag %.4f m/s peak %.3f m/s low %.5f" % [rate, size, drag, peak, low]
	print(label)
	_check(drag < .3 * size and peak < 8. * size and low > -.002, label)


func _bite(rate: int, size: float, side: float, moving: bool) -> void:
	var wolf := ACTOR.new()
	root.add_child(wolf)
	wolf.set_process(false)
	var record := {"id": "bite", "kind": "wolf", "x": 0., "z": 0.}
	if size == 1.66:
		record.variant = "guardian"
	elif size > 1.:
		record.model = "wolf"
	wolf.spawn(record, true)
	wolf.rotation.y = side * (PI - .07)
	wolf.facing_target = true
	wolf.aim = wolf.basis.z
	var dt := 1. / rate
	for tick in rate:
		if moving and tick % (rate / 10) == 0:
			wolf._stride.sample()
			wolf.goal += wolf.aim * .31
		wolf._process(dt)
	var snout := wolf.rig.find_child("Snout", true, false) as MeshInstance3D
	var bounds := wolf.global_transform.affine_inverse() * snout.global_transform * snout.get_aabb()
	_check(bounds.end.z < 1.4, "Resting wolf muzzle overlaps its opponent")
	var mark := wolf.position + Vector3.BACK * 2.
	var offsets := []
	wolf.melee_contact.connect(func(_edge):
		var contact := wolf.global_transform.affine_inverse() * snout.global_transform * snout.get_aabb()
		_check(contact.end.z > 1.4 and contact.end.z < 1.95, "Wolf bite outside melee contact")
		var jaw: Node3D = wolf._creature._parts.Jaw
		var across := (mark - wolf.position).cross(Vector3.UP).normalized()
		offsets.append(absf(across.dot(jaw.global_position - wolf.position)))
	)
	wolf.phase = 2. if side > 0. else (2.36 if side == 0. else 3.75)
	wolf.gesture("hit")
	wolf.strike_at(mark)
	for tick in rate:
		if moving and tick % (rate / 10) == 0:
			wolf._stride.sample()
			wolf.goal.z += .18
		wolf._process(dt)
	var label := "bite %d Hz scale %.2f side %d moving %s" % [rate, size, side, moving]
	print("%s lateral %s" % [label, offsets])
	_check(offsets.size() == 1 and offsets[0] < .025 * size, label + " jaw missed mark")
	wolf.free()


func _bite_height(rate: int, size: float) -> void:
	var wolf := ACTOR.new()
	var hero := ACTOR.new()
	root.add_child(wolf)
	root.add_child(hero)
	wolf.set_process(false)
	hero.set_process(false)
	var record := {"id": "slope", "kind": "wolf", "x": 0., "z": 0.}
	if size == 1.66:
		record.variant = "guardian"
	elif size > 1.:
		record.model = "wolf"
	wolf.spawn(record, true)
	hero.spawn({"hero_id": "alden", "id": "0", "x": 0., "z": 1.78}, false)
	var dt := 1. / rate
	var heights := []
	var drift := 0.
	var lift := 0.
	var lowest := 0.
	for dy in [-.36, 0., .36]:
		wolf.rotation.y = 0.
		hero.position = Vector3(0., dy, 1.78)
		for i in rate:
			wolf._process(dt)
		var feet := _feet(wolf)
		wolf.gesture("hit")
		wolf.strike_at(hero.position, hero)
		wolf.melee_contact.connect(func(_edge):
			var jaw: Node3D = wolf._creature._parts.Jaw
			heights.append(jaw.to_global(Vector3(0., 0., .29)).y)
		, CONNECT_ONE_SHOT)
		for i in rate:
			hero.position.x += dt * .3
			wolf._process(dt)
			var points := _feet(wolf)
			for j in [1, 3]:
				drift = maxf(drift, feet[j].distance_to(points[j]))
				lift = maxf(lift, points[j].y)
			for point in points:
				lowest = minf(lowest, point.y)
		_check(wolf._creature._bite_adjustment == Vector2.ZERO, "Bite adjustment remained after recovery")
	print("bite-height ", rate, " ", size, " ", heights, " drift ", drift, " lift ", lift, " lowest ", lowest)
	_check(heights.size() == 3 and heights[0] < heights[1] and heights[1] < heights[2], "Bite missed the grade")
	_check(heights.size() == 3 and heights[2] - heights[0] > .45 and absf(heights[1] - .97) < .06, "Bite height did not track the hero")
	_check(drift < .04 and lift < .001 and lowest > -.001, "Wolf lost its footing during a bite")
	hero.free()
	wolf.free()


func _grade_bite(rate: int, size: float, land: String) -> void:
	var grid := preload("res://field_footing.gd").new()
	var bank := preload("res://homeland_grade.gd").new(land, Vector2(-210., 0.))
	grid.grades.append(bank)
	var wolf := ACTOR.new()
	var hero := ACTOR.new()
	for actor in [wolf, hero]:
		root.add_child(actor)
		actor.set_process(false)
		actor.ground = grid
	var record := {"id": "grade", "kind": "wolf", "x": -198., "z": 0.}
	if size == 1.66:
		record.variant = "guardian"
	elif size > 1.:
		record.model = "wolf"
	wolf.spawn(record, true)
	hero.spawn({"hero_id": "alden", "id": "0", "x": -200., "z": 0.}, false)
	var dt := 1. / rate
	var start := bank.offset / bank.gradient.length()
	var end := start + bank.rise / bank.gradient.length()
	var axis := Vector3(bank.gradient.x, 0., bank.gradient.y).normalized()
	for side in [-1., 1.]:
		var worst_gap := 0.
		var rear := 0.
		var front := 0.
		var drift := 0.
		var depth := 0.
		var contact := []
		for x in [start - .3, start, start + .3, start + 1., (start + end) * .5, end - 1., end - .3, end, end + .3]:
			wolf.position = Vector3(bank.center.x, 0., bank.center.y) + axis * x
			wolf.goal = wolf.position
			wolf.rotation.y = atan2(axis.x * side, axis.z * side)
			hero.position = wolf.position + wolf.basis.z * 1.78
			hero.position.y = grid.resident_height(hero.position)
			for i in rate / 2:
				wolf._process(dt)
			var feet := _feet(wolf)
			wolf.gesture("hit")
			wolf.strike_at(hero.position, hero)
			wolf.melee_contact.connect(func(_edge):
				var jaw: Node3D = wolf._creature._parts.Jaw
				contact.append(jaw.to_global(Vector3(0., 0., .29)) - hero.position)
			, CONNECT_ONE_SHOT)
			for i in rate:
				wolf._process(dt)
				var points := _feet(wolf)
				for j in 4:
					var delta := points[j].y - grid.resident_height(points[j])
					depth = maxf(depth, -delta)
					if j % 2:
						drift = maxf(drift, feet[j].distance_to(points[j]))
						rear = maxf(rear, absf(delta))
					else:
						front = maxf(front, delta)
		_check(contact.size() == 9, "Missed ramp contact")
		for offset: Vector3 in contact:
			worst_gap = maxf(worst_gap, Vector2(offset.x, offset.z).length())
		print("grade-bite ", rate, " ", size, " ", side, " gap ", worst_gap, " rear ", rear, " drift ", drift, " depth ", depth, " front ", front, " ", land)
		_check(worst_gap < .39, "Wolf too far from the hero at contact on " + land)
		_check(rear < .003 and drift < .004 and depth < .003, "Wolf lost support on " + land)
		_check(front > .04 and front < .11, "Missing or excessive forepaw lift on " + land)
	hero.free()
	wolf.free()


func _crossing_bite(rate: int, size: float, side: float) -> void:
	var wolf := ACTOR.new()
	root.add_child(wolf)
	wolf.set_process(false)
	var record := {"id": "crossing", "kind": "wolf", "x": 0., "z": 0.}
	if size == 1.66:
		record.variant = "guardian"
	elif size > 1.:
		record.model = "wolf"
	wolf.spawn(record, true)
	var victim := Node3D.new()
	root.add_child(victim)
	var dt := 1. / rate
	for mode in ["cross", "vanish", "circle"]:
		wolf.rotation.y = 0. if mode == "cross" else PI - .02
		victim.position = Vector3.BACK * 1.8
		victim.show()
		wolf.gesture("hit")
		wolf.strike_at(victim.position, victim)
		var errors := []
		wolf.melee_contact.connect(func(_edge):
			var across := victim.position.cross(Vector3.UP).normalized()
			var jaw: Node3D = wolf._creature._parts.Jaw
			errors.append(absf(across.dot(jaw.global_position - wolf.position)))
		, CONNECT_ONE_SHOT)
		for tick in rate:
			if mode == "cross":
				victim.position.x += side * 4.6 * dt
			elif mode == "circle":
				victim.position = victim.position.rotated(Vector3.UP, side * 8. * dt)
			else:
				victim.hide()
				victim.position = Vector3.RIGHT * side
			var before := wolf.rotation.y
			wolf._process(dt)
			_check(absf(angle_difference(before, wolf.rotation.y)) <= ACTOR.WOLF_TURN_RATE * dt + .0001, "Bite snapped to moving hero")
			if tick >= rate * .6:
				_check(errors.size() == 1, "Moving target held contact past the strike window")
		var label := "%s %d Hz scale %.2f side %d" % [mode, rate, size, side]
		if mode == "cross":
			print(label, " lateral ", errors)
			_check(errors.size() == 1 and errors[0] < .025 * size, label + " missed moving hero")
		elif mode == "vanish":
			_check(errors.size() == 1 and errors[0] > .5, label + " chased hidden hero")
		_check(errors.size() == 1 and wolf.melee_recipient == null, label + " stale contact")
	victim.free()
	wolf.free()


func _reverse(rate: int, size: float) -> void:
	var wolf := ACTOR.new()
	root.add_child(wolf)
	wolf.set_process(false)
	var record := {"id": "chase", "kind": "wolf", "x": 0., "z": 0.}
	if size == 1.66:
		record.variant = "guardian"
	elif size > 1.:
		record.model = "wolf"
	wolf.spawn(record, true)
	var previous := {}
	var speed := 0.
	var peak_tick := 0
	var turn := 0.
	var low := 0.
	var narrow := INF
	var attacks := 0
	var striking := false
	var gait = wolf._creature
	for tick in 4 * rate:
		var time := float(tick) / rate
		if tick % (rate / 10) == 0:
			wolf._stride.sample()
			if time < 1. or (time >= 2.1 and time < 3.):
				wolf.goal.x -= .31
			elif time < 2.:
				wolf.goal.x += .31
		if tick in [rate, rate + rate / 2, 2 * rate, 3 * rate]:
			wolf.gesture("attack")
		var before := wolf.rotation.y
		wolf._process(1. / rate)
		turn = maxf(turn, absf(angle_difference(before, wolf.rotation.y)) * rate)
		if wolf.rig.position.z > .2 * size:
			if not striking:
				attacks += 1
			striking = true
		else:
			striking = false
		for key in ["ForeL", "ForeR", "HindL", "HindR"]:
			var pad: Node3D = gait._pads[gait._parts[key]]
			var sole := pad.to_global(Vector3(0., -.094, .075))
			low = minf(low, sole.y)
			narrow = minf(narrow, wolf.to_local(pad.global_position).x * (-1. if key.ends_with("L") else 1.) / size)
			if previous.has(key):
				var velocity := sole.distance_to(previous[key]) * rate
				if velocity > speed:
					speed = velocity
					peak_tick = tick
			previous[key] = sole
		if tick == rate + rate / 2 or tick == 3 * rate:
			_check(wolf.basis.z.x * (1. if time < 2. else -1.) > .98, "wolf missed reversal")
	var label := "chase %d Hz scale %.2f" % [rate, size]
	_check(turn < 9.01 and speed < 12. * size, label + " abrupt reversal")
	_check(low > -.002 and narrow > .08, label + " buried or crossed paws")
	_check(attacks == 4, label + " interrupted lunge")
	print("%s speed %.3f tick %d turn %.3f low %.5f narrow %.4f attacks %d" % [label, speed, peak_tick, turn, low, narrow, attacks])
	wolf.free()


func _wolf_deck_chase(grid: RefCounted, size: float, heading: float) -> void:
	var worst := 0.
	var samples := 0
	for phase in 12:
		var wolf := ACTOR.new()
		root.add_child(wolf)
		wolf.set_process(false)
		wolf.ground = grid
		var info := {"id": "chase", "kind": "wolf", "x": 0., "z": -2. * cos(heading)}
		if size == 1.66:
			info.variant = "guardian"
		elif size > 1.:
			info.model = "wolf"
		wolf.spawn(info, true)
		_check(is_equal_approx(wolf._rest_scale.y, size), "Wrong chase scale")
		wolf.rotation.y = heading
		wolf.motion = 1.
		wolf._creature._cycle = phase / 12.
		var step := Vector3.BACK * (3.25 / 60.)
		for frame in 74:
			wolf.position += wolf.basis * step
			wolf.position.y = wolf._surface_height(wolf.position)
			wolf._creature.advance(wolf, step / wolf._rest_scale, 1. / 60., 0., 0.)
			for mark in wolf._creature._tracks:
				if mark.released:
					continue
				var sole: Vector3 = mark.pad.to_global(Vector3(0., -.094, .075))
				if sole.z < -.15 or sole.z > .275:
					continue
				samples += 1
				worst = maxf(worst, absf(sole.y - grid.resident_height(sole)))
		wolf.free()
	var label := "Vale chase x%.2f heading %.0f contacts %d worst %.2f mm" % [size, rad_to_deg(heading), samples, worst * 1000.]
	print(label)
	_check(samples > 0 and worst < .002, label)


func _vale_deck() -> void:
	var grid := preload("res://field_footing.gd").new()
	for x in range(-12, 13):
		for z in range(1, 37):
			grid._land[Vector2i(x, z)] = .09
	for size in [1., 1.52, 1.66]:
		for heading in [0., PI]:
			_wolf_deck_chase(grid, size, heading)
	for kind in ["wolf", "goblin"]:
		var headings := [0., PI] if kind == "wolf" else [PI * .5, -PI * .5]
		var expected := [true, false, true, false] if kind == "wolf" else [true, true, true, false, false, false]
		var clearance := 2. if kind == "wolf" else 8.
		for angle in headings:
			for center in [0., .5 / grid.SCALE, 1. / grid.SCALE]:
				var actor := ACTOR.new()
				root.add_child(actor)
				actor.set_process(false)
				actor.ground = grid
				actor.spawn({"id": "study", "kind": kind, "x": 0., "z": center}, true)
				actor.rotation.y = angle
				actor.phase = 0.
				actor._process(1. / 60.)
				var soles := _feet(actor)
				_check(soles.size() == expected.size(), kind + " missing deck contacts")
				var gaps: Array[float] = []
				for i in soles.size():
					var height := grid.resident_height(soles[i])
					var on_deck: bool = expected[i] if angle == headings[0] else not expected[i]
					_check(is_equal_approx(height, .09 if on_deck else 0.), kind + " no longer straddles deck")
					gaps.append((soles[i].y - height) * 1000.)
				var label := "Vale %s heading %.0f z %.4f gaps in mm %s" % [kind, rad_to_deg(angle), center, gaps]
				print(label)
				_check(not gaps.is_empty() and gaps.min() > -2. and gaps.max() < clearance, label)
				actor.free()


	for angle in [0., PI]:
		for step in range(-7, 8):
			var actor := ACTOR.new()
			root.add_child(actor)
			actor.set_process(false)
			actor.ground = grid
			var center: float = .5 / grid.SCALE + .026 * step
			actor.spawn({"id": "study", "kind": "goblin", "x": 0., "z": center}, true)
			actor.rotation.y = angle
			actor.phase = 0.
			actor._process(1. / 60.)
			var soles := _feet(actor)
			for side in 2:
				var gap := INF
				for point in soles.slice(side * 3, side * 3 + 3):
					gap = minf(gap, point.y - grid.resident_height(point))
				_check(absf(gap - .006) < .002, "Boot at %.3f heading %.1f gap %.4f" % [center, angle, gap])
			actor.free()


func _raised_crossing(land: String, kind: String, size: float) -> void:
	var grid := preload("res://field_footing.gd").new()
	var bank := preload("res://homeland_grade.gd").new(land, Vector2(-210., 0.))
	grid.grades.append(bank)
	var bare := preload("res://field_footing.gd").new()
	bare.grades.append(bank)
	var peak := 0.
	var drift := 0.
	for distance in [0., 12., 19.]:
		var center: Vector2 = bank.center + bank.gradient.normalized() * distance
		for x in range(-36, 37):
			for z in range(-36, 37):
				grid._land[Vector2i(center * grid.SCALE) + Vector2i(x, z)] = DECK
		for angle in [0., PI * .5, PI, PI * .75]:
			var actor := ACTOR.new()
			root.add_child(actor)
			actor.set_process(false)
			actor.ground = grid
			var info := {"id": "study", "kind": kind, "x": center.x, "z": center.y}
			if size > 1.:
				info.model = kind
			actor.spawn(info, true)
			actor.phase = 0.
			actor.rotation.y = angle
			actor._process(1. / 60.)
			var soles := _feet(actor)
			_check(soles.size() == (4 if kind == "wolf" else 6), "Missing foot contacts")
			for sole in soles:
				peak = maxf(peak, absf(sole.y - grid.resident_height(sole)))
			if distance == 12.:
				var reference := ACTOR.new()
				root.add_child(reference)
				reference.set_process(false)
				reference.ground = bare
				reference.spawn(info, true)
				reference.phase = 0.
				reference.rotation.y = angle
				reference._process(1. / 60.)
				for step in 48:
					for subject in [actor, reference]:
						subject.motion = 1.
						var stride := Vector3.BACK * .045
						subject.position += subject.basis * stride
						subject.position.y = subject._surface_height(subject.position)
						subject._slope()
						var hit := maxf(0., sin(step * TAU / 48.))
						subject._creature.advance(subject, stride / subject._rest_scale, 1. / 60., hit, 0.)
					var actual := _feet(actor)
					var expected := _feet(reference)
					for i in actual.size():
						drift = maxf(drift, actual[i].distance_to(expected[i] + Vector3.UP * DECK))
				reference.free()
			actor.free()
	var label := "%s %s x%.2f raised crossing sole error %.5f m, stride drift %.5f m" % [land, kind, size, peak, drift]
	print(label)
	_check(peak < .008 * size and drift < .001, label)


func _sequence(kind: String, size: float) -> void:
	print("Checking ", kind, " at ", size)
	var grid := preload("res://field_footing.gd").new()
	for x in range(-12, 13):
		for z in range(-12, 13):
			grid._land[Vector2i(x, z)] = DECK
	var a := ACTOR.new()
	root.add_child(a)
	a.set_process(false)
	a.ground = grid
	var info := {"id": "study", "kind": kind, "x": 0., "z": 0.}
	if size > 1.:
		info.model = kind
	a.spawn(info, true)
	a.phase = 0.
	a._process(1. / 60.)
	var mat := a.shadow.material_override as ShaderMaterial
	_check(mat.shader == preload("res://predator_contact.gdshader"), "Missing contact shader")
	_check(is_equal_approx(a._rest_scale.y, size), "Unexpected rig scale")
	_check(is_equal_approx(a.shadow.global_position.y, DECK + ACTOR.PATCH_HEIGHT), "Buried shadow")
	_project(a, mat)
	var weakest := 1.
	var strongest := 0.
	a.motion = 1.
	for tick in 72:
		if failed:
			a.free()
			return
		# Exercise both banks and a level deck with a turning stride and a dive.
		var plane := Basis.IDENTITY
		var bank := sin(tick * TAU / 72.)
		plane.x.y = .17 * bank
		plane.z.y = -.13 * bank
		a.shadow.basis = plane
		a.phase += .079
		var travel := Vector3(sin(a.phase), 0., cos(a.phase)) * .075
		var hit := maxf(0., sin(tick * TAU / 24.))
		a._creature.advance(a, travel, .03, hit, 0.)
		_project(a, mat)
		var strength = mat.get_shader_parameter("strength")
		if not strength is float or not is_finite(strength):
			_check(false, "Missing or invalid shadow strength")
			break
		weakest = minf(weakest, strength)
		strongest = maxf(strongest, strength)
	if kind in CHESTS or kind == "slime":
		_check(weakest < 1. and strongest > weakest, "Shadow did not respond to flight or jump")
	var landed := false
	for tick in 60:
		if a._creature.fall(a, .02):
			landed = true
			break
	_check(landed and mat.get_shader_parameter("support") == 0., "Contacts survived collapse")
	a._creature.revive(a.rig, a._rest_scale)
	a._process(1. / 60.)
	_project(a, mat)
	grid.unload()
	a._process(1. / 60.)
	_check(is_equal_approx(a.shadow.global_position.y, ACTOR.PATCH_HEIGHT), "Retained deck height")
	_project(a, mat)
	a.free()


func _project(a: ACTOR, mat: ShaderMaterial) -> void:
	_check(mat.get_shader_parameter("support") == 1., "Live contacts inactive")
	var center := a.body.to_global(CHESTS.get(a.kind, Vector3.ZERO))
	if a.kind == "slime":
		center = a.rig.global_position
	var local := a.shadow.to_local(center)
	var chest = mat.get_shader_parameter("chest")
	_check(chest is Vector2 and chest.distance_to(Vector2(local.x, local.z)) < .002, "Chest drift")
	if a.kind in ["bat", "boss"]:
		var wings = mat.get_shader_parameter("wings")
		if not wings is PackedVector4Array or wings.size() != 2:
			_check(false, "Missing wing shadows")
			return
		for i in 2:
			var wing := a.body.get_node("WingL" if i == 0 else "WingR") as Node3D
			var p := Vector3(.5, .066, -.094) if a.kind == "bat" else Vector3(.91, .37, -.042)
			if i == 0:
				p.x = -p.x
			var at := a.shadow.to_local(wing.to_global(p))
			var mark: Vector4 = wings[i]
			_check(Vector2(mark.x, mark.y).distance_to(Vector2(at.x, at.z)) < .002, "Wing drift")
			_check(mark.z > 0. and mark.w > 0., "Missing wing span")
	var points := _feet(a)
	var marks = mat.get_shader_parameter("feet")
	if marks == null and points.is_empty():
		return
	if not marks is PackedVector4Array or marks.size() != 6:
		_check(false, "Missing six-slot contact array")
		return
	# Match in world space without requiring a particular leg traversal order.
	for mark: Vector4 in marks:
		if mark == Vector4.ZERO:
			continue
		_check(mark.is_finite() and mark.w > 0., "Invalid contact radius or position")
		var p := a.shadow.to_global(Vector3(mark.x, mark.z - ACTOR.PATCH_HEIGHT, mark.y))
		var found := false
		for i in points.size():
			if points[i].distance_to(p) < .002:
				points.remove_at(i)
				found = true
				break
		_check(found, "Unmatched projected foot at %s" % p)
	_check(points.is_empty(), "Missing contacts at %s" % [points])


func _feet(a: ACTOR) -> Array[Vector3]:
	var points: Array[Vector3] = []
	for s in [-1., 1.]:
		var side := "L" if s < 0. else "R"
		match a.kind:
			"wolf", "lockjaw":
				for d in [1., -1.]:
					var key := ("Fore" if d > 0. else "Hind") + side
					var point := Vector3(.323 * s, -.415, .094 * d + .036)
					if a.kind == "wolf":
						key += "Pad"
						point = Vector3(0., -.094, .075)
					var leg := a.body.find_child(key, true, false) as Node3D
					points.append(leg.to_global(point))
			"goblin":
				var boot := a.body.find_child("Boot" + side, true, false) as Node3D
				for z in [-.056, .056, .16]:
					points.append(boot.to_global(Vector3(0., -.115, z)))
			"tollkeeper":
				for i in 3:
					var key := "Stilt" + str(i) + side
					var leg := a.body.find_child(key, true, false) as Node3D
					var point := Vector3((.692 - .036 * i) * s, -.518, .391 - .446 * i)
					points.append(leg.to_global(point))
	return points

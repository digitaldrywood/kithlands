extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_stride_test.gd"
## Drive exactly spaced snapshots and inspect rendered bone poses.
const Actor := preload("res://field_actor.gd")
var failed := false


func _initialize() -> void:
	call_deferred("run")


func check(ok: bool, issue: String) -> void:
	if not ok:
		failed = true
		push_error(issue)


func stance_mark(boot: Transform3D, leg: Dictionary) -> Vector3:
	if absf(leg.roll) < .0001:
		return boot.origin
	var pivot := Vector3.ZERO
	for vertex: Vector2 in leg.sole_profile:
		var point := Vector3(0., vertex.y, vertex.x)
		if point.rotated(Vector3.RIGHT, leg.roll).y < pivot.rotated(Vector3.RIGHT, leg.roll).y:
			pivot = point
	var flat := boot.basis * Basis(Vector3.RIGHT, -leg.roll)
	return boot * pivot - flat * Vector3(0., -.108, pivot.z)


func walk(id: String, ticks: int) -> void:
	var hero := Actor.new()
	root.add_child(hero)
	hero.set_process(false)
	var sample := {"hero_id": id, "id": "0", "hp": 12, "status": "", "x": 0., "z": 0.}
	hero.spawn(sample, false)
	var bones: Skeleton3D = hero.bones
	var rest := {}
	var worst := 0.
	var max_change := 0.
	var plants := 0
	var lifted := 0
	for frame in range(360):
		if frame % ticks == 0:
			if frame >= 60 and frame < 300:
				sample.x += (4.6 if frame < 180 else 2.2) * ticks / 60.
			hero.update(sample, true, 0., null)
		var before := hero.position
		hero._process(1. / 60.)
		check(hero.position.x <= sample.x + .0001, id + " ran beyond waypoint")
		if frame >= 120 and frame < 175:
			max_change = maxf(max_change, absf((hero.position.x - before.x) * 60. - 4.6))
		for i in hero.bones._legs.size():
			var leg: Dictionary = hero.bones._legs[i]
			var mat := hero.shadow.material_override as ShaderMaterial
			var mark: Vector4 = mat.get_shader_parameter("toe_l" if i == 0 else "toe_r")
			var boot := bones.global_transform * bones.get_bone_global_pose(leg.foot)
			var toe := boot * Vector3(0., -.112, .198 * leg.size)
			var cast := hero.shadow.to_global(Vector3(mark.x, mark.z - Actor.PATCH_HEIGHT, mark.y))
			check(cast.distance_to(toe) < .001, id + " drifting toe shadow")
			if mark.z > .06:
				lifted += 1
			if not leg.fixed:
				rest.erase(leg.foot)
				continue
			var ankle := stance_mark(boot, leg)
			if rest.has(leg.foot):
				worst = maxf(worst, ankle.distance_to(rest[leg.foot]))
				plants += 1
			rest[leg.foot] = ankle
	check(lifted > 8, id + " missing swing clearance")
	check(plants > 55, id + " missing support steps")
	check(worst < .016, id + " stance drift " + str(worst))
	check(max_change < .54, id + " speed ripple " + str(max_change))
	check(hero.position.x == hero.goal.x and hero.motion < .002, id + " did not settle")
	var turned := false
	for frame in 46:
		if frame % 6 == 0:
			hero.update(sample, true, 0., hero.position + Vector3.FORWARD)
		hero._process(1. / 60.)
		for leg in hero.bones._legs:
			turned = turned or bones.get_bone_global_pose(leg.foot).origin.y > .145
	check(turned, id + " pivot dragged both feet")
	print(
		id,
		" ",
		ticks,
		" frames/packet, ",
		plants,
		" samples, drift ",
		snappedf(worst, .0001),
		"m, speed deviation ",
		snappedf(max_change, .0001),
		"m/s"
	)
	hero.free()


# The last packet of a short reversal arrives while the hips still face
# the old heading. The turn should finish in place, without another move.
func short_turn(hz: int) -> void:
	var hero := Actor.new()
	root.add_child(hero)
	hero.set_process(false)
	var sample := {"hero_id": "alden", "id": "0", "hp": 12, "status": "", "x": 0., "z": 0.}
	hero.spawn(sample, false)
	var dt := 1. / hz
	var label := "short reversal at %d Hz" % hz
	hero._process(dt)
	sample.x = -.3
	var raised := false
	for frame in hz:
		if frame % (hz / 10) == 0:
			hero.update(sample, true, 0., null)
		var prior := hero.rotation.y
		hero._process(dt)
		check(absf(angle_difference(prior, hero.rotation.y)) <= 12.01 * dt, label + " snapped")
		if frame >= hz / 5:
			check(hero.position.is_equal_approx(hero.goal), label + " moved after arrival")
			for leg in hero.bones._legs:
				raised = raised or hero.bones.get_bone_global_pose(leg.foot).origin.y > .145
	check(absf(angle_difference(hero.rotation.y, -PI / 2)) < .02, label + " stopped early")
	check(raised, label + " dragged both feet")
	# A target directly above a boot has no horizontal bearing.
	hero.update(sample, true, 0., hero.position + Vector3.UP)
	for frame in hz:
		hero._process(dt)
	check(absf(angle_difference(hero.rotation.y, -PI / 2)) < .02, label + " turned toward height")
	# Let a target take over halfway through the next reversal. Losing
	# the target should leave us facing it, not resume an old turn.
	sample.x = 0.
	hero.update(sample, true, 0., null)
	for frame in range(ceili(hz * .12)):
		hero._process(dt)
	hero.update(sample, true, 0., hero.goal + Vector3.BACK)
	for frame in hz:
		hero._process(dt)
	hero.update(sample, true, 0., null)
	for frame in hz:
		hero._process(dt)
	check(absf(angle_difference(hero.rotation.y, 0.)) < .02, label + " resumed stale turn")
	hero.free()


func support(id: String) -> void:
	var actor := Actor.new()
	root.add_child(actor)
	actor.spawn({"hero_id": id, "id": "test", "x": 0., "z": 0.}, false)
	actor.set_process(false)
	actor.rotation.y = .46
	var bones: Skeleton3D = actor.bones
	var ramp := func(p: Vector3) -> float: return .077 + .116 * p.x - .097 * p.z
	bones.footing = ramp
	for i in 30:
		actor._process(1. / 60.)
	var surface := Vector3(-.116, 1., .097).normalized()
	for leg in bones._legs:
		var t := bones.global_transform * bones.get_bone_global_pose(leg.foot)
		var n: Vector3 = t.basis.z.cross(t.basis.x).normalized()
		check(n.distance_to(surface) < .009, id + " ankle normal on scaled slope " + str(n))
		for z in [-.085, .0, .185]:
			var sole := t * Vector3(0., -.112, z * leg.size)
			check(absf(sole.y - ramp.call(sole)) < .009, id + " offset on slope " + str(sole))
	check(bones._ground > .038, id + " hips did not rise on raised deck")
	# The heel remains on soil while only the toe reaches the riser.
	bones.footing = func(p: Vector3) -> float: return .104 if actor.to_local(p).z > .141 else 0.
	for i in 28:
		actor._process(1. / 60.)
	for leg in bones._legs:
		var t := bones.global_transform * bones.get_bone_global_pose(leg.foot)
		var toe := t * Vector3(0., -.112, .198 * leg.size)
		check(toe.y > .097, id + " toe sunk into edge " + str(toe.y))
	bones.footing = Callable()
	for i in 30:
		actor._process(1. / 60.)
	check(bones._ground < .001, id + " old footing not released")
	actor.free()


func crossing(id: String, hz: int, reverse: bool, strafe := 0.) -> void:
	var field := preload("res://field_footing.gd").new()
	var grade := preload("res://homeland_grade.gd").new(id, Vector2(-210., 0.))
	field.grades.append(grade)
	var direction := grade.gradient.normalized()
	var start: Vector2 = grade.center + direction * (grade.offset / grade.gradient.length() - 1.)
	if reverse:
		start += direction * (grade.rise / grade.gradient.length() + 2.)
		direction = -direction
	direction = direction.rotated(.64 if strafe == 0. else .34)
	var sample := {"hero_id": id, "id": "0", "hp": 12, "x": start.x, "z": start.y}
	var actor := Actor.new()
	root.add_child(actor)
	actor.ground = field
	actor.spawn(sample, false)
	actor.set_process(false)
	actor.rotation.y = atan2(direction.x, direction.y) + strafe * PI * .5
	var bones: Skeleton3D = actor.bones
	bones.footing = actor.shoe
	var soles := {}
	for leg in bones._legs:
		var points := PackedVector3Array()
		for i in leg.full_boot.get_surface_count():
			var vertices: PackedVector3Array = leg.full_boot.surface_get_arrays(i)[Mesh.ARRAY_VERTEX]
			for vertex in vertices:
				var local: Vector3 = vertex - leg.lower
				if local.y <= -.075 and not points.has(local):
					points.append(local)
		check(points.size() >= 3, id + " missing sole vertices")
		soles[leg.foot] = points
	var low := 0.
	var high := 0.
	var drift := 0.
	var plants := 0
	var anchors := {}
	var hillside := 0
	var heading := actor.rotation.y
	for frame in 7 * hz:
		if strafe != 0.:
			actor.manual_heading = Vector3(sin(heading), 0., cos(heading))
		if frame % (hz / 10) == 0:
			if frame >= hz / 2 and frame < hz * 6 and (frame < hz * 2 or frame >= hz * 3):
				var step := direction * (.15 if frame < hz * 3 else .46)
				if strafe != 0. and frame >= 4 * hz and frame < 4 * hz + hz / 5:
					step = -step
				sample.x += step.x
				sample.z += step.y
			var aim = null
			if strafe == 0. and frame >= hz * 2 and frame < hz * 3:
				aim = actor.position - Vector3(direction.x, 0., direction.y)
			actor.update(sample, true, 0., aim, strafe != 0.)
		actor._process(1. / hz)
		if strafe != 0.:
			check(absf(angle_difference(heading, actor.rotation.y)) < .01, id + " strafe heading")
		if frame == hz * 3 - 1:
			if strafe == 0.:
				check(absf(angle_difference(heading, actor.rotation.y)) > 3., id + " missed reversal")
			check(actor.motion < .01, id + " failed to stop on slope")
		for leg in bones._legs:
			var boot := bones.global_transform * bones.get_bone_global_pose(leg.foot)
			var gap := INF
			for sole in boot * soles[leg.foot]:
				gap = minf(gap, sole.y - field.height(sole))
			low = minf(low, gap)
			if not leg.fixed:
				anchors.erase(leg.foot)
				continue
			high = maxf(high, gap)
			var mark := stance_mark(boot, leg)
			plants += 1
			if actor.position.y > .05 and actor.position.y < grade.rise - .05:
				hillside += 1
			if anchors.has(leg.foot):
				drift = maxf(drift, mark.distance_to(anchors[leg.foot]))
			else:
				anchors[leg.foot] = mark
	var label := "%s %d Hz downhill=%s strafe=%.0f" % [id, hz, reverse, strafe]
	var destination := 0. if reverse else grade.rise
	check(absf(actor.position.y - destination) < .001, label + " missed far landing")
	check(hillside > hz and plants > hz * 2, label + " insufficient supporting steps")
	check(low > -.002, label + " buried sole " + str(low))
	check(high < .01, label + " hovering foot " + str(high))
	check(drift < .003, label + " sliding ankle " + str(drift))
	print("%s support %d low %.4f high %.4f drift %.4f" % [label, plants, low, high, drift])
	actor.free()


func creature(kind: String) -> void:
	var actor := Actor.new()
	root.add_child(actor)
	actor.set_process(false)
	var record := {
		"id": "test",
		"kind": kind,
		"model": kind,
		"name": kind,
		"x": 0.,
		"z": 0.,
		"hp": 7,
		"cast": "",
		"level": 1
	}
	actor.spawn(record, true)
	actor.update(record, false, 1., null)
	var scale_at_rest := actor.rig.scale
	for i in 36:
		actor._process(1. / 60.)
	check(actor._creature._cycle == 0., kind + " walked during rest")
	for i in 36:
		if i % 6 == 0:
			record.x -= .12
			actor.update(record, true, 1., null)
		actor._process(1. / 60.)
	check(actor._creature._cycle > 0., kind + " stride stalled")
	record.hp = 0
	for i in 80:
		if i % 6 == 0:
			actor.update(record, false, 1., null)
		actor._process(1. / 60.)
		if i == 15:
			check(
				actor.visible and not actor.badge.visible and not actor.ring.visible,
				kind + " no fall"
			)
	check(not actor.visible, kind + " defeated model remained")
	record.hp = 7
	actor.update(record, false, 1., null)
	check(
		actor.visible and actor.rig.scale.is_equal_approx(scale_at_rest),
		kind + " failed to respawn"
	)
	actor.free()


func brisk_start(id: String, hz: int) -> void:
	var actor := Actor.new()
	root.add_child(actor)
	actor.spawn({"hero_id": id, "id": "0", "hp": 40, "x": 0., "z": 0.}, false)
	actor.set_process(false)
	actor.rotation.y = PI * .5
	actor._stride.reset(actor.position)
	for frame in hz / 2:
		actor._process(1. / hz)
	var plants := [0, 0]
	var gaps := 0
	for frame in hz:
		if frame % (hz / 10) == 0:
			actor._stride.sample()
			actor.goal += Vector3.RIGHT * .23
		actor._process(1. / hz)
		var feet: Array = actor.bones._legs
		for i in 2:
			plants[i] += int(feet[i].fixed)
		gaps += int(not feet[0].fixed and not feet[1].fixed)
	var label := "%s %d Hz brisk start, %s plants, %d gaps" % [id, hz, plants, gaps]
	print(label)
	check(gaps == 0 and plants.min() > hz / 5 and plants.max() < hz * .8, label)
	actor.free()


func deck(id: String) -> void:
	var actor := Actor.new()
	var floor_grid := preload("res://field_footing.gd").new()
	for x in range(-12, 13):
		for z in range(-12, 13):
			floor_grid._land[Vector2i(x, z)] = .104
	actor.ground = floor_grid
	root.add_child(actor)
	actor.spawn({"hero_id": id, "id": "test", "x": 0., "z": 0.}, false)
	actor.set_process(false)
	actor.bones.footing = actor.shoe
	var mat := actor.shadow.material_override as ShaderMaterial
	for tick in 45:
		actor._process(1. / 60.)
	check(is_equal_approx(actor.ring.position.y, .104 + .07), id + " buried selection")
	check(is_equal_approx(actor.shadow.position.y, .104 + Actor.PATCH_HEIGHT), id + " buried")
	var left: Vector4 = mat.get_shader_parameter("heel_l")
	var right: Vector4 = mat.get_shader_parameter("heel_r")
	check(absf(left.x - right.x) > .07 and left.w > 0. and right.w > 0., id + " merged contacts")
	if id != "fenn":
		check(absf(left.z) < .012 and absf(right.z) < .012, id + " floating on deck")
	floor_grid.unload()
	actor._process(1. / 60.)
	check(is_equal_approx(actor.ring.position.y, .07), id + " retained deck selection")
	check(is_equal_approx(actor.shadow.position.y, Actor.PATCH_HEIGHT), id + " retained deck")
	actor.down = true
	for tick in 48:
		actor._process(1. / 60.)
	check(mat.get_shader_parameter("standing") == 0., id + " retained fallen soles")
	var grade := preload("res://homeland_grade.gd").new(id, Vector2(-210., 0.))
	floor_grid.grades.append(grade)
	var direction := grade.gradient.normalized()
	for distance: float in [0., grade.rise]:
		var corner := grade.center + direction * ((grade.offset + distance) / grade.gradient.length())
		actor.position = Vector3(corner.x, distance, corner.y)
		actor._slope()
		for patch in [actor.ring, actor.shadow]:
			var plane := patch.mesh as PlaneMesh
			var material := patch.material_override as ShaderMaterial
			check(material.get_shader_parameter("footprint_grade") == grade.parameters(), id + " missing incline")
			var spacing := Vector2(plane.size.x / (plane.subdivide_width + 1), plane.size.y / (plane.subdivide_depth + 1))
			check(spacing.length() * grade.gradient.length() * .25 < Actor.PATCH_HEIGHT, id + " buried at crest")
	actor.position = Vector3.ZERO
	actor._slope()
	for patch in [actor.ring, actor.shadow]:
		check(patch.basis == Basis.IDENTITY and patch.mesh.subdivide_width == 0 and patch.mesh.subdivide_depth == 0, id + " retained incline geometry")
		check(patch.material_override.get_shader_parameter("footprint_grade") == Vector4.ZERO, id + " retained incline")
	actor.free()


func first_turn(id: String, hz: int, side: float) -> void:
	var hero := Actor.new()
	root.add_child(hero)
	hero.set_process(false)
	hero.spawn({"hero_id": id, "id": "0", "hp": 12, "status": "", "x": 0., "z": 0.}, false)
	var dt := 1. / hz
	var peaks := Vector2.ZERO
	var previous := {}
	var slip := 0.
	var unsupported := 0
	var hip_range := Vector2(INF, -INF)
	var start := hero.position
	for frame in hz * 2:
		var elapsed := frame * dt
		if elapsed >= .25 and elapsed < 1.25:
			hero.manual_heading = Vector3.RIGHT.rotated(Vector3.UP, (elapsed - .25) * 2.4 * side)
		hero._process(dt)
		var hips: Vector3 = hero.bones.get_bone_global_pose(hero.bones._ids.Traveler) * (Vector3.UP * hero.bones._hip)
		hip_range.x = minf(hip_range.x, hips.y)
		hip_range.y = maxf(hip_range.y, hips.y)
		var low := INF
		for i in 2:
			var leg: Dictionary = hero.bones._legs[i]
			var ankle: Vector3 = hero.bones.get_bone_global_pose(leg.foot).origin
			peaks[i] = maxf(peaks[i], ankle.y)
			low = minf(low, ankle.y)
			if ankle.y <= .12:
				var at: Vector3 = hero.bones.to_global(ankle)
				if previous.has(i):
					slip = maxf(slip, at.distance_to(previous[i]))
				previous[i] = at
			else:
				previous.erase(i)
		if low > .12:
			unsupported += 1
	var label := "%s %d Hz %+.0f first turn" % [id, hz, side]
	print(label, " ankle peaks ", peaks, " hip travel ", hip_range.y - hip_range.x, " unsupported ", unsupported, " slip ", slip)
	check(maxf(peaks.x, peaks.y) < .16, label + " raised the knees too high")
	check(hip_range.y - hip_range.x < .016, label + " bounced the hips")
	check(slip < .006, label + " sliding ankle")
	check(minf(peaks.x, peaks.y) > .145, label + " dragged a foot")
	check(unsupported == 0 and hero.position == start, label + " lost support")
	check(hero.bones._pivot_step == 1. and hero.bones._guard < .01, label + " did not settle")
	hero.free()


func opposition(id: String, hz: int, speed: float) -> void:
	var hero := Actor.new()
	root.add_child(hero)
	hero.set_process(false)
	var sample := {"hero_id": id, "id": "0", "hp": 12, "status": "", "x": 0., "z": 0.}
	hero.spawn(sample, false)
	var skeleton: Skeleton3D = hero.bones
	var wrists := [skeleton.find_bone("WristL"), skeleton.find_bone("WristR")]
	var sums := [Vector2.ZERO, Vector2.ZERO]
	var squares := [Vector2.ZERO, Vector2.ZERO]
	var products := [0., 0.]
	var shoulders := [skeleton.find_bone("GloveL"), skeleton.find_bone("GloveR")]
	var shoulder_energy := 0.
	var hip_energy := 0.
	var coupled := 0.
	var lead := 0.
	var strike := 0.
	var push := 0.
	var level := 0
	var head := skeleton.find_bone("Cowl")
	var midstance := Vector2.ZERO
	var transfer := Vector2.ZERO
	var double_support := 0
	var suspended := 0
	var high := -INF
	var low := INF
	var samples := hz * (6 if absf(speed) < 1.2 else 2)
	for frame in hz + samples:
		hero.manual_heading = Vector3.RIGHT
		if frame % (hz / 10) == 0:
			sample.x += speed * .1
			hero.update(sample, true, 0., null, true)
		hero._process(1. / hz)
		if frame < hz:
			continue
		var height := (skeleton.global_transform * skeleton.get_bone_global_pose(head)).origin.y
		high = maxf(high, height)
		low = minf(low, height)
		var chest := skeleton.get_bone_global_pose(shoulders[1]).origin.z - skeleton.get_bone_global_pose(shoulders[0]).origin.z
		var hips := skeleton.get_bone_global_pose(skeleton._legs[1].thigh).origin.z - skeleton.get_bone_global_pose(skeleton._legs[0].thigh).origin.z
		var pelvis := .5 * (skeleton.get_bone_global_pose(skeleton._legs[0].thigh).origin + skeleton.get_bone_global_pose(skeleton._legs[1].thigh).origin)
		var phase := absf(wrapf(skeleton._phase - skeleton._contact * .5, -.25, .25))
		if phase < .045:
			midstance += Vector2((skeleton.global_transform * pelvis).y, 1.)
		elif phase > .205:
			transfer += Vector2((skeleton.global_transform * pelvis).y, 1.)
		var planted := int(skeleton._legs[0].fixed) + int(skeleton._legs[1].fixed)
		double_support += int(planted == 2)
		suspended += int(planted == 0)
		var feet := skeleton.get_bone_global_pose(skeleton._legs[1].foot).origin.z - skeleton.get_bone_global_pose(skeleton._legs[0].foot).origin.z
		shoulder_energy += chest * chest
		hip_energy += hips * hips
		coupled += chest * hips
		lead += feet * hips
		for i in 2:
			var wrist := skeleton.get_bone_global_pose(wrists[i]).origin.z
			var leg: Dictionary = skeleton._legs[i]
			var pose := skeleton.get_bone_global_pose(leg.foot)
			if leg.fixed:
				var tilt := pose.basis.z.y * signf(speed)
				if leg.touch < leg.support * .25:
					strike = maxf(strike, tilt)
				elif leg.touch > leg.support * .7:
					push = maxf(push, -tilt)
				elif absf(tilt) < .005:
					level += 1
			var boot := pose.origin.z
			var pair := Vector2(wrist, boot)
			sums[i] += pair
			squares[i] += pair * pair
			products[i] += wrist * boot
	check(midstance.y > 0. and transfer.y > 0., id + " missing gait samples")
	var rise := midstance.x / midstance.y - transfer.x / transfer.y
	var loading := "support %s %d %.2f %.4f %d %d" % [id, hz, speed, rise, double_support, suspended]
	print(loading)
	if absf(speed) < 1.7:
		check(rise > .03 and double_support > 0 and suspended == 0, loading)
	elif absf(speed) <= 2.3:
		check(rise > 0. and suspended == 0, loading)
	elif absf(speed) >= 4.2:
		check(rise < -.05 and double_support == 0 and suspended > 0, loading)
	var travel := high - low
	var bounds := Vector2(.02, .1)
	if absf(speed) < 1.7:
		bounds = Vector2(.04, .08)
	elif absf(speed) >= 4.2:
		bounds = Vector2(.08, .12)
	var head_report := "head travel %s %d %.2f %.4f" % [id, hz, speed, travel]
	print(head_report)
	check(travel > bounds.x and travel < bounds.y, head_report)
	var roll_report := "sole %s %d %.2f %.4f %.4f %d" % [id, hz, speed, strike, push, level]
	print(roll_report)
	check(strike > .01 and push > .03 and level > 0, roll_report)
	var opposition_score := coupled / sqrt(maxf(1.e-10, shoulder_energy * hip_energy))
	var swing := sqrt(hip_energy / samples)
	print("pelvis %s %d %.2f %.5f %.4f" % [id, hz, speed, swing, opposition_score])
	check(swing > .003 and opposition_score < -.72 and lead > 0., id + " hips must follow the leading leg")
	for i in 2:
		var variation: Vector2 = squares[i] - sums[i] * sums[i] / samples
		var covariance: float = products[i] - sums[i].x * sums[i].y / samples
		var correlation := covariance / sqrt(maxf(1.e-9, variation.x * variation.y))
		print("opposition %s %d %.2f %d %.4f" % [id, hz, speed, i, correlation])
		check(correlation < -.85, id + " arm and boot moving together")
	hero.free()


func sidestep(id: String, hz: int, speed: float) -> void:
	var hero := Actor.new()
	root.add_child(hero)
	hero.set_process(false)
	var sample := {"hero_id": id, "id": "0", "hp": 12, "status": "", "x": 0., "z": 0.}
	hero.spawn(sample, false)
	var bones: Skeleton3D = hero.bones
	var air := 0
	var longest := 0
	var contacts := [0, 0]
	var drift := 0.
	var anchors := {}
	var spacing := INF
	var push_off := 0.
	var peak := 0.
	for tick in 6 * hz:
		var forward := tick < 5 * hz / 2
		hero.manual_heading = Vector3.RIGHT
		if tick % (hz / 10) == 0:
			if tick < 5 * hz:
				sample.z += speed * (.1 if forward else -.1)
			hero.update(sample, true, 0., null, true)
		var start := hero.position.z
		hero._process(1. / hz)
		var lateral := (start - hero.position.z) * hz
		if tick == 5 * hz / 2:
			push_off = lateral / speed
		peak = maxf(peak, lateral / speed)
		var support := false
		var steady := tick >= hz and tick < 5 * hz and (forward or tick >= 7 * hz / 2)
		var width := 0.
		for i in 2:
			var leg: Dictionary = bones._legs[i]
			var ankle := bones.get_bone_global_pose(leg.foot).origin
			width += ankle.x * (-1. if i == 0 else 1.)
			if not leg.fixed:
				anchors.erase(i)
				continue
			support = true
			if steady:
				contacts[i] += 1
			var world := bones.to_global(ankle)
			if anchors.has(i):
				drift = maxf(drift, world.distance_to(anchors[i]))
			else:
				anchors[i] = world
		spacing = minf(spacing, width)
		air = air + 1 if steady and not support else 0
		longest = maxi(longest, air)
	var label := "%s %d Hz strafe %.1f air %.3f support %s drift %.4f spacing %.3f" % [id, hz, speed, float(longest) / hz, contacts, drift, spacing]
	label += " push %.3f peak %.3f" % [push_off, peak]
	print(label)
	check(push_off > 0. and push_off < .52 and peak < 1.17, label + " abrupt reversal")
	check(longest <= ceili((.018 if speed < 2. else .135) * hz), label)
	check(contacts.min() > hz * (.95 if speed < 2. else .46), label)
	check(drift < .003 and spacing > .08 and hero.position == hero.goal, label)
	hero.free()


func target_turn(hz: int) -> void:
	var hero := Actor.new()
	root.add_child(hero)
	hero.set_process(false)
	var sample := {"hero_id": "alden", "id": "0", "hp": 12, "status": "", "x": 0., "z": 0.}
	hero.spawn(sample, false)
	var focus := Vector3.LEFT * 3.
	var dt := 1. / hz
	for frame in hz:
		if frame % (hz / 10) == 0:
			sample.x += .46
			hero.update(sample, true, 0., focus, true)
		hero.manual_heading = Vector3.RIGHT
		hero._process(dt)
	var label := "%d Hz " % hz
	check(hero.basis.z.x > .99, label + "target overrode steering")
	check(hero.facing_target and hero.aim == focus, label + "steering dropped the target")
	for frame in hz:
		hero._process(dt)
	check(hero.basis.z.x < -.99, label + "did not face target on release")
	for mode in ["follower", "channel", "attack", "mend", "rescue"]:
		if mode == "rescue":
			hero.update(sample, true, 0., Vector3.RIGHT * 8., false, focus)
		else:
			hero.update(sample, mode != "follower", 0., focus)
		hero.channel("", {}, mode == "channel")
		if mode == "attack":
			hero.gesture("strike")
		if mode == "mend":
			hero.gesture("mend")
		for frame in hz / 5:
			hero.manual_heading = Vector3.RIGHT
			hero._process(dt)
			check(hero.basis.z.x < -.99, label + "steering interrupted " + mode)
		for frame in hz:
			hero._process(dt)
	hero.update(sample, true, 0., focus)
	for frame in hz:
		hero.manual_heading = Vector3.RIGHT
		hero._process(dt)
	check(hero.basis.z.x > .99, label + "could not turn in place after rescue")
	hero.free()


func manual_stop(id: String, hz: int) -> void:
	var hero := Actor.new()
	root.add_child(hero)
	hero.set_process(false)
	var sample := {"hero_id": id, "id": "0", "hp": 12, "status": "", "x": 0., "z": 0.}
	hero.spawn(sample, false)
	var dt := 1. / hz
	var worst := 0.
	for travel in [Vector3.LEFT, Vector3.FORWARD, Vector3.BACK]:
		for frame in hz * 2:
			var held := frame < hz
			if held:
				hero.manual_heading = Vector3.RIGHT
			if frame % (hz / 10) == 0:
				var direct := frame <= hz
				if direct:
					sample.x += travel.x * .42
					sample.z += travel.z * .42
				hero.update(sample, true, 0., null, direct)
			hero._process(dt)
			worst = maxf(worst, absf(angle_difference(hero.rotation.y, PI / 2)))
	print("%s %d Hz manual stop yaw %.2f degrees" % [id, hz, rad_to_deg(worst)])
	check(worst < .01, id + " rotated on manual release")
	sample.x -= .35
	hero.update(sample, true, 0., null)
	for frame in hz:
		hero._process(dt)
	check(absf(angle_difference(hero.rotation.y, -PI / 2)) < .02, id + " ignored next path")
	hero.free()


func changing_gait(id: String, hz: int) -> void:
	var hero := Actor.new()
	root.add_child(hero)
	hero.set_process(false)
	var sample := {"hero_id": id, "id": "0", "hp": 12, "status": "", "x": 0., "z": 0.}
	hero.spawn(sample, false)
	var bones: Skeleton3D = hero.bones
	var anchors := {}
	var drift := 0.
	var plants := 0
	var next := 0
	var packet := 0
	var stalls := 0
	for tick in 6 * hz:
		if tick == next:
			if tick >= hz and tick < 5 * hz:
				var distance := .46 * (.22 if packet % 24 < 12 else 1.)
				var yaw := .25 * PI if packet % 6 < 3 else 0.
				sample.x += sin(yaw) * distance
				sample.z += cos(yaw) * distance
			hero.update(sample, false, 1., null)
			next += (2 if packet % 2 == 0 else 4) * hz / 30
			packet += 1
		var before := hero.position
		hero._process(1. / hz)
		if tick >= 2 * hz and tick < 5 * hz:
			stalls += int(before.distance_to(hero.position) * hz < .05)
		for leg in bones._legs:
			if not leg.fixed:
				anchors.erase(leg.foot)
				continue
			var ankle := stance_mark(bones.global_transform * bones.get_bone_global_pose(leg.foot), leg)
			if anchors.has(leg.foot):
				plants += 1
				drift = maxf(drift, ankle.distance_to(anchors[leg.foot]))
			else:
				anchors[leg.foot] = ankle
	var label := "%s %d Hz bends plants %d slip %.5f stalls %d" % [id, hz, plants, drift, stalls]
	print(label)
	check(stalls == 0 and hero.position == hero.goal, label)
	if id != "fenn":
		check(plants > hz and drift < .003, label)
	hero.free()


func brake_turn(id: String, rate: int, side: float, delay: int, packets: int, angle: float) -> void:
	var actor := Actor.new()
	root.add_child(actor)
	actor.set_process(false)
	var sample := {"hero_id": id, "id": "0", "hp": 12, "status": "", "x": 0., "z": 0.}
	actor.spawn(sample, false)
	var highest := 0.
	var kick := 0.
	var last := Vector2.ZERO
	for tick in rate * 2:
		if tick % (rate / 10) == 0:
			if tick >= rate - packets * (rate / 10) and tick < rate:
				sample.z += .42
			actor.update(sample, true, 0., null, true)
		var turning := tick >= rate + delay
		actor.manual_heading = Vector3.BACK.rotated(Vector3.UP, side * deg_to_rad(angle) if turning else 0.)
		actor._process(1. / rate)
		var ankles := Vector2.ZERO
		for i in 2:
			var leg: Dictionary = actor.bones._legs[i]
			ankles[i] = actor.bones.get_bone_global_pose(leg.foot).origin.y
		if turning:
			highest = maxf(highest, minf(ankles.x, ankles.y))
			kick = maxf(kick, maxf(ankles.x - last.x, ankles.y - last.y))
		last = ankles
	var label := "%s %d Hz brake %+.0f delay %d" % [id, rate, side, delay]
	label += " packets %d angle %d" % [packets, angle]
	print(label, " support ", highest, " rise ", kick)
	check(highest <= .122, label + " lost support")
	check(kick * rate < 4., label + " restarted swing")
	check(actor.bones._pivot_step == 1., label + " did not settle")
	actor.free()


func run() -> void:
	if "--first-turn" in OS.get_cmdline_user_args():
		for founder in ["alden", "brin", "sol", "kest", "mira", "rook", "vara", "oren"]:
			for rate in [30, 60, 120]:
				first_turn(founder, rate, 1.)
				first_turn(founder, rate, -1.)
		quit(int(failed))
		return
	for founder in ["alden", "brin", "sol", "kest", "mira", "rook", "vara", "oren"]:
		for rate in [30, 60, 120]:
			brisk_start(founder, rate)
	if "--brisk" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	if "--deck" in OS.get_cmdline_user_args():
		for id in preload("res://homeland_grade.gd").SHELVES:
			deck(id)
		quit(int(failed))
		return
	for hz in [30, 60, 120]:
		target_turn(hz)
	if "--target-turn" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	if "--brake-turn" in OS.get_cmdline_user_args():
		for id in ["alden", "brin", "sol", "kest", "mira", "rook", "vara", "oren"]:
			for rate in [30, 60, 120]:
				for side in [-1., 1.]:
					for delay in [0, rate / 10, rate / 5]:
						brake_turn(id, rate, side, delay, 5, 90.)
		for packets in range(1, 10):
			for side in [-1., 1.]:
				for angle in [45., 90., 135., 178.]:
					for delay in [0, 6, 12, 18]:
						brake_turn("alden", 60, side, delay, packets, angle)
		quit(int(failed))
		return
	if "--sidestep" not in OS.get_cmdline_user_args():
		for founder in ["alden", "brin", "sol", "kest", "mira", "rook", "vara", "oren"]:
			for rate in [30, 60, 120]:
				for side in [-1., 1.]:
					for downhill in [false, true]:
						crossing(founder, rate, downhill, side)
		if "--side-hills" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	for founder in ["alden", "brin", "sol", "kest", "mira", "rook", "vara", "oren", "fenn"]:
		if founder != "fenn":
			for rate in [30, 60, 120]:
				for speed in [1.5, 4.2]:
					sidestep(founder, rate, speed)
		if "--sidestep" in OS.get_cmdline_user_args():
			continue
		if founder != "fenn":
			for speed in [1.012, 2.2, 2.3, 2.35, 2.5, 4.6]:
				opposition(founder, 60, speed)
		for rate in [30, 60, 120]:
			if founder != "fenn":
				for speed in [-4.2, -1.5, 1.5, 4.2]:
					opposition(founder, rate, speed)
			changing_gait(founder, rate)
			manual_stop(founder, rate)
			if founder != "fenn":
				first_turn(founder, rate, 1.)
				first_turn(founder, rate, -1.)
		for rate in [30, 60]:
			contacts(founder, rate)
	if "--sidestep" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	for hz in [30, 60, 120]:
		short_turn(hz)
	deck("fenn")
	for id in ["alden", "brin", "sol", "kest", "mira", "rook", "vara", "oren"]:
		walk(id, 6)
		deck(id)
		support(id)
		for hz in [30, 60]:
			crossing(id, hz, false)
			crossing(id, hz, true)
	walk("alden", 18)
	for kind in ["wolf", "goblin", "slime", "bat", "boss", "archivist"]:
		creature(kind)
	if not failed:
		print("Stride passed: foot support, cadence, pivots, six falls and respawn")
	quit(int(failed))


func contacts(id: String, hz: int) -> void:
	var actor := Actor.new()
	root.add_child(actor)
	actor.set_process(false)
	var sample := {"hero_id": id, "id": "0", "hp": 12, "x": 0., "z": 0.}
	actor.spawn(sample, false)
	var bones = actor.bones
	var marks: Array[Vector3] = []
	var swimmer := id == "fenn"
	bones.footfall.connect(
		func(at: Vector3, swimming: bool):
			check(swimming == swimmer, id + " wrong locomotion cue")
			if not swimming:
				var touching := false
				for leg in bones._legs:
					if leg.fixed and leg.pivot.distance_to(at) < .06:
						touching = true
				check(touching, id + " sound away from supporting ankle")
			marks.append(at)
	)
	var dt := 1. / hz
	for frame in 4 * hz:
		if frame % (hz / 10) == 0:
			if frame >= hz and frame < hz * 3:
				sample.x += .45
			actor.update(sample, true, 0., null)
		var before := marks.size()
		actor._process(dt)
		if frame < hz or frame >= 3 * hz:
			check(before == marks.size(), id + " stationary step")
	var count := marks.size()
	check(count >= 4 and count <= 14, "%s %dHz unexpected contacts %d" % [id, hz, count])
	sample.x += 50.
	actor.update(sample, true, 0., null)
	for tick in hz:
		actor._process(dt)
	check(marks.size() == count, id + " sounded during warp")
	print(id, " at ", hz, " Hz, ", count, " contacts in nine metres")
	actor.free()

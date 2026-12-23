extends SceneTree
## Run headless for numerical checks or supply STUDIO_OUT with a display
## to see the walk, run, stop and support exchange on a turn.
const ACTOR := preload("res://field_actor.gd")
const VIEWS := [54, 102, 120, 125, 130, 135, 146, 174, 182, 185, 186, 190, 195, 203, 216, 250, 255, 260, 265]
var out := OS.get_environment("STUDIO_OUT")
var take := OS.get_environment("STUDIO_TAKE")
var redirect := OS.get_environment("STUDIO_REDIRECT")
var stage := SubViewport.new()
var camera := Camera3D.new()
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, issue: String) -> void:
	if not ok:
		push_error(issue)
		failed = true


func _run() -> void:
	stage.size = Vector2i(512, 392)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	stage.msaa_3d = Viewport.MSAA_4X
	root.add_child(stage)
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	if out:
		DirAccess.make_dir_recursive_absolute(out)
		preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("273240"))
	var shared: String = get_script().resource_path.get_base_dir().get_base_dir().path_join("shared")
	var roster: Array = JSON.parse_string(
		FileAccess.get_file_as_string(shared.path_join("field_roster.json"))
	)
	for row in roster:
		if out and OS.get_environment("STUDIO_TIMING"):
			if row.id == take:
				await _timing(row)
			continue
		var slow_only := OS.get_environment("STUDIO_AMBLE")
		if slow_only or (not out and not redirect):
			if row.id != "fenn" and (not take or row.id == take):
				for hz in [30, 60, 120, 240]:
					_slow_turn(row, hz)
				for hz in [30, 60, 120]:
					for speed in [.44, .48, .62, 1.0]:
						await _amble(row, hz, speed)
			if slow_only:
				continue
		if OS.get_environment("STUDIO_SHORT"):
			if row.id == OS.get_environment("STUDIO_SHORT"):
				await _short(row)
			continue
		for hz in [30, 60]:
			if not redirect:
				await _route(row, hz, 1.)
				await _route(row, hz, -1.)
				_departures(row, hz)
			await _redirect(row, hz)
	quit(int(failed))


func _spawn(row: Dictionary, sample: Dictionary) -> ACTOR:
	var hero := ACTOR.new()
	stage.add_child(hero)
	hero.spawn(sample, false)
	hero.set_process(false)
	hero.rotation = Vector3.ZERO
	row.hero_id = row.id
	row.starter_armor = row.get("starter_armor", row.armor_type)
	hero.attire.refresh([], row.role, row.title, row)
	hero.bones._time = 0.
	return hero


func _route(row: Dictionary, hz: int, direction: float) -> void:
	var id: String = row.id
	var sample := {"hero_id": id, "id": "0", "x": 0., "z": 0., "hp": 9}
	var hero := _spawn(row, sample)
	var skeleton: Skeleton3D = hero.bones
	var lost := 0.
	var sweep := 0.
	var foot_yaw := 0.
	var peak_shin := 0.
	var peak_bend := 0.
	var peak_at := 0
	var minimum_gap := INF
	var sample_count := 0
	var previous := {}
	var rate := 60 / hz
	var dt := 1. / hz
	for frame in range(0, 324, rate):
		if frame % 6 == 0:
			if frame >= 30 and frame < 120:
				sample.z += .15 if frame < 66 else .46
			var aim = null
			if frame >= 180:
				aim = Vector3(sample.x + direction * (3. if frame < 246 else -3.), .0, sample.z)
			hero.update(sample, false, 0., aim)
			hero.badge.hide()
		hero._process(dt)
		if frame in [174, 240, 318]:
			check(hero.position.distance_to(hero.goal) < .001, id + " moved after stop")
		if frame in [240, 318]:
			check(hero.bones._pivot_step == 1., id + " continued to shuffle at rest")
			var angle := PI * .5 if frame == 240 else -PI * .5
			check(absf(angle_difference(hero.rotation.y, angle * direction)) < .01, id + " failed to turn")
		if frame >= 120:
			var planted := false
			if frame >= 180 and skeleton._legs.size() == 2:
				var left := skeleton.get_bone_global_pose(skeleton._legs[0].shin).origin
				var right := skeleton.get_bone_global_pose(skeleton._legs[1].shin).origin
				minimum_gap = minf(minimum_gap, right.x - left.x)
			for leg in hero.bones._legs:
				var p: Transform3D = skeleton.global_transform * skeleton.get_bone_global_pose(leg.foot)
				var clearance: float = leg.last_goal.y - .114
				var on_floor := clearance < .006
				if frame >= 180 and on_floor:
					var hip := skeleton.get_bone_global_pose(leg.thigh).origin
					var knee := skeleton.get_bone_global_pose(leg.shin).origin
					var shoe := skeleton.get_bone_global_pose(leg.foot)
					var axis := hip.direction_to(shoe.origin)
					var bend := (knee - hip).slide(axis)
					if bend.length() > .04:
						sample_count += 1
						var shin := skeleton.get_bone_global_pose(leg.shin)
						var normal := knee.direction_to(shoe.origin)
						var twist := shin.basis.z.slide(normal).angle_to(shoe.basis.z.slide(normal))
						peak_shin = maxf(peak_shin, rad_to_deg(twist))
						var deviation := rad_to_deg(bend.angle_to(shoe.basis.z.slide(axis)))
						if deviation > peak_bend:
							peak_at = frame
							peak_bend = deviation
				planted = planted or on_floor
				if on_floor and previous.has(leg.foot):
					var prior: Transform3D = previous[leg.foot]
					var travel := p.origin.distance_to(prior.origin)
					if frame >= 180:
						sweep = maxf(sweep, travel)
						var delta := angle_difference(prior.basis.get_euler().y, p.basis.get_euler().y)
						foot_yaw = maxf(foot_yaw, absf(delta))
				if on_floor:
					previous[leg.foot] = p
				else:
					previous.erase(leg.foot)
			if not planted and not hero.bones._legs.is_empty() and frame >= 126:
				lost += dt
		var still := take.is_empty() and frame in VIEWS and id in ["alden", "brin", "kest", "sol"]
		var sequence := take == id and frame >= 94 and frame < 300 and frame % 2 == 0
		if out and direction > 0. and hz == 60 and (still or sequence):
			var center := hero.position + Vector3.UP * .98 * hero.rig.scale.y
			camera.size = 2.53 * hero.rig.scale.y
			camera.position = center + Vector3(4.3, 1.34, 3.8)
			camera.look_at(center)
			for tick in 2:
				await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("%s-%03d.png" % [id, frame])
			check(stage.get_texture().get_image().save_png(path) == OK, path)
	if not hero.bones._legs.is_empty():
		print(id, " ", hz, " bend deg ", peak_bend, " frame ", peak_at, " gap ", minimum_gap, " samples ", sample_count, " shin ", peak_shin, " direction ", direction)
		check(sample_count >= hz, id + " missing planted bend samples")
		check(peak_shin < 26., id + " shin twisted away from planted boot")
		check(peak_bend < 18., id + " knee twisted away from planted boot")
		check(is_finite(minimum_gap) and minimum_gap > .10, id + " knees crossed on turn")
		check(lost == 0., id + " two boots in flight during a planted step")
		check(sweep < .006, id + " sliding ankle on pivot")
		check(foot_yaw < .10, id + " spinning heel on pivot")
	print("%s %d ungrounded %.3f slide %.4f pivot %.2f" % [id, hz, lost, sweep, foot_yaw])
	hero.free()


# Probe actual ankle positions instead of relying on leg.fixed, since
# slip on the first step happens before the walking blend is complete.
func _departures(row: Dictionary, hz: int) -> void:
	var id: String = row.id
	var sample := {"hero_id": id, "id": "0", "x": 0., "z": 0., "hp": 9}
	var hero := _spawn(row, sample)
	var skeleton: Skeleton3D = hero.bones
	var previous := {}
	var contacts := [0, 0]
	var rate := 60 / hz
	var dt := 1. / hz
	var start := .0
	var stop := .0
	var track := .0
	for frame in range(0, 241, rate):
		if frame % 6 == 0:
			if frame >= 30 and frame < 90:
				sample.z += .15
			elif frame >= 132 and frame < 198:
				sample.z += .46
			hero.update(sample, false, 0., null)
		hero._process(dt)
		for leg in hero.bones._legs:
			var sole: Transform3D = skeleton.global_transform * skeleton.get_bone_global_pose(leg.foot)
			var ankle := sole.origin
			if ankle.y > .121 * hero.rig.scale.y:
				previous.erase(leg.foot)
				continue
			if previous.has(leg.foot):
				var step := ankle.distance_to(previous[leg.foot])
				if (frame >= 30 and frame < 50) or (frame >= 132 and frame < 152):
					contacts[0 if frame < 50 else 1] += 1
					start = maxf(start, step)
				elif (frame >= 95 and frame < 132) or frame >= 203:
					stop = maxf(stop, step)
				else:
					track = maxf(track, step)
			previous[leg.foot] = ankle
	check(absf(hero.position.z - sample.z) < .001, id + " missed stop")
	if not hero.bones._legs.is_empty():
		check(contacts.min() >= 2, id + " missed first plant")
		check(start < .012, id + " sliding start")
		check(stop < .008, id + " sliding stop")
		check(track < .010, id + " sliding landing")
		print("%s %d start %.4f stop %.4f travel %.4f" % [id, hz, start, stop, track])
	hero.free()


# Run into a stationary turn, restart across it, then change direction
# twice with just one or two network ticks between departures.
func _redirect(row: Dictionary, hz: int) -> void:
	var id: String = row.id
	var sample := {"hero_id": id, "id": "0", "x": 0., "z": 0., "hp": 9}
	var hero := _spawn(row, sample)
	var skeleton: Skeleton3D = hero.bones
	var prior := {}
	var slip := 0.
	var knee_gap := INF
	var leap := 0.
	var kick := 0.
	var contacts := 0
	var dt := 1. / hz
	for frame in range(0, 252, 60 / hz):
		if frame % 6 == 0:
			var aim = null
			if frame >= 30 and frame < 60:
				sample.z += .36
			elif frame >= 60 and frame < 72:
				aim = Vector3(3., 0., sample.z)
			elif frame >= 72 and frame < 96:
				sample.x += .41
			elif frame >= 102 and frame < 120:
				sample.z -= .43
			elif frame >= 132 and frame < 156:
				sample.x -= .34
			elif frame >= 162 and frame < 180:
				aim = Vector3(sample.x + 3., 0., sample.z)
			elif frame >= 180 and frame < 198:
				sample.x += .25
			hero.update(sample, false, 0., aim)
			hero.badge.hide()
		hero._process(dt)
		if skeleton._pivot_landing and skeleton._legs.size() == 2:
			var left := skeleton.get_bone_global_pose(skeleton._legs[0].shin).origin
			var right := skeleton.get_bone_global_pose(skeleton._legs[1].shin).origin
			knee_gap = minf(knee_gap, right.x - left.x)
		for leg in skeleton._legs:
			var ankle: Vector3 = skeleton.to_global(skeleton.get_bone_global_pose(leg.foot).origin)
			var low := ankle.y <= .121 * hero.rig.scale.y
			if prior.has(leg.foot):
				var last: Dictionary = prior[leg.foot]
				var delta: Vector3 = ankle - last.p
				if frame >= 60:
					if low and last.low:
						contacts += 1
						slip = maxf(slip, delta.length())
					leap = maxf(leap, delta.length())
					kick = maxf(kick, delta.distance_to(last.v))
				prior[leg.foot] = {"p": ankle, "v": delta, "low": low}
			else:
				prior[leg.foot] = {"p": ankle, "v": Vector3.ZERO, "low": low}
		if out and id == redirect and hz == 60 and frame >= 50 and frame <= 219:
			var center := hero.position + Vector3.UP * .98 * hero.rig.scale.y
			camera.size = 2.53 * hero.rig.scale.y
			camera.position = center + Vector3(4.3, 1.34, 3.8)
			camera.look_at(center)
			await RenderingServer.frame_post_draw
			var path := out.path_join("%s-%03d.png" % [id, frame])
			check(stage.get_texture().get_image().save_png(path) == OK, path)
	check(hero.position.distance_to(hero.goal) < .001, id + " missed final stop")
	if not skeleton._legs.is_empty():
		check(contacts > hz, id + " lost ground contact")
		check(slip < .012, id + " sliding restart")
		check(is_finite(knee_gap) and knee_gap > .10, id + " missed pivot or crossed knees")
		check(leap < (.39 if hz == 30 else .24), id + " skipped swing")
		check(kick < (.39 if hz == 30 else .24), id + " abrupt ankle reversal")
		print(
			"%s %d redirect contacts %d slip %.1f step %.1f change %.1f mm"
			% [id, hz, contacts, slip * 1000, leap * 1000, kick * 1000]
		)
	hero.free()


# Hold the camera still so the direction after a single command is clear.
func _short(row: Dictionary) -> void:
	var sample := {"hero_id": row.id, "id": "0", "x": 0., "z": 0., "hp": 9}
	var hero := _spawn(row, sample)
	hero.rotation.y = PI / 2.
	var center := Vector3(-.15, .96 * hero.rig.scale.y, 0.)
	camera.size = 2.62 * hero.rig.scale.y
	camera.position = center + Vector3(.38, 1.1, 4.6)
	camera.look_at(center)
	for frame in range(-24, 61):
		if frame == 0:
			sample.x = -.3
		if frame % 6 == 0:
			hero.update(sample, true, 0., null)
			hero.badge.hide()
			hero.ring.hide()
		hero._process(1. / 60.)
		if out and frame in [-1, 6, 12, 18, 24, 30, 40, 60]:
			await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("%s-%03d.png" % [row.id, frame + 1])
			check(stage.get_texture().get_image().save_png(path) == OK, path)
			print(frame, " x=", hero.position.x, " yaw=", rad_to_deg(hero.rotation.y))
	hero.free()

# A small analog input during a channel moves about 48 mm per snapshot.
# Measure drift over the whole contact, including frames before an IK lock.
func _slow_turn(row: Dictionary, hz: int) -> void:
	var sample := {"hero_id": row.id, "id": "0", "x": 0., "z": 0., "hp": 9}
	var hero := _spawn(row, sample)
	var skeleton: Skeleton3D = hero.bones
	var planted := {}
	var drift := 0.
	var pivots := 0
	var supports := 0
	for frame in 4 * hz:
		var time := float(frame) / hz
		var heading := Vector3.BACK.rotated(Vector3.UP, .52 * sin(time * 2.))
		if frame % (hz / 10) == 0:
			sample.x += heading.x * .048
			sample.z += heading.z * .048
			hero.update(sample, false, 0., null)
		hero.manual_heading = heading
		hero._process(1. / hz)
		if frame < hz:
			continue
		if hero.bones._pivot_step < 1.:
			pivots += 1
		for i in 2:
			var leg: Dictionary = hero.bones._legs[i]
			if not leg.fixed:
				planted.erase(i)
				continue
			var boot := skeleton.global_transform * skeleton.get_bone_global_pose(leg.foot)
			if not planted.has(i):
				planted[i] = boot.origin
				supports += 1
			drift = maxf(drift, boot.origin.distance_to(planted[i]))
	var label := "%s slow turn at %d Hz" % [row.id, hz]
	print(label, " pivots ", pivots, " supports ", supports, " drift ", drift)
	check(pivots == 0, label + " started a stationary pivot")
	check(supports >= 3 and drift < .016, label + " lost a planted foot")
	hero.free()


func _amble(row: Dictionary, hz: int, speed: float) -> void:
	var sample := {"hero_id": row.id, "id": "0", "x": 0., "z": 0., "hp": 9}
	var hero := _spawn(row, sample)
	var skeleton: Skeleton3D = hero.bones
	var launch := 0.
	var previous := {}
	var marks := {}
	var spans := [0, 0]
	var drift := 0.
	var stop := 0.
	var contacts: Array[Vector3] = []
	hero.bones.footfall.connect(func(at: Vector3, _swim: bool): contacts.append(at))
	for frame in 7 * hz:
		if frame % (hz / 10) == 0:
			if frame >= hz and frame < 6 * hz:
				sample.z += speed * .1
			hero.update(sample, false, 0., null)
			hero.badge.hide()
			hero.ring.hide()
		hero._process(1. / hz)
		if frame < 2 * hz:
			contacts.clear()
		for i in 2:
			var leg: Dictionary = hero.bones._legs[i]
			var boot := skeleton.global_transform * skeleton.get_bone_global_pose(leg.foot)
			if frame >= hz and frame < hz * 2:
				launch = maxf(launch, boot.origin.distance_to(previous[i]) * hz)
			previous[i] = boot.origin
			if frame < 2 * hz:
				continue
			if boot.origin.y > .121 * hero.rig.scale.y:
				marks.erase(i)
				continue
			if not marks.has(i):
				marks[i] = boot.origin
				spans[i] += 1
			var distance := boot.origin.distance_to(marks[i])
			if frame < 6 * hz:
				drift = maxf(drift, distance)
			else:
				stop = maxf(stop, distance)
		if out and hz == 60 and speed == .48 and frame in [141, 149, 157, 165, 173, 181, 189, 197]:
			camera.size = 1.72
			var subject := Vector3(.0, .56, 1.)
			camera.position = subject + Vector3(4., .52, 1.35)
			camera.look_at(subject)
			await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("%s-%03d.png" % [row.id, frame])
			check(stage.get_texture().get_image().save_png(path) == OK, path)
	var label := "%s %d %.2f" % [row.id, hz, speed]
	print("AMBLE %s drift %.5f stop %.5f steps %s cues %s start %.3f" % [label, drift, stop, spans, contacts.size(), launch])
	check(launch < 5.2, label + " abrupt first step")
	for i in range(1, contacts.size()):
		check(contacts[i].x * contacts[i - 1].x < 0., label + " repeated footfall")
	check(spans.min() >= 2 and contacts.size() >= 4, label + " lost steps")
	check(drift < .016 and stop < .016, label + " skating")
	check(hero.position.distance_to(hero.goal) < .001 and marks.size() == 2, label + " missed rest")
	hero.free()


# Follow an ideal steady path to make deviations from an even run visible.
func _timing(row: Dictionary) -> void:
	var sample := {"hero_id": row.id, "id": "0", "x": 0., "z": 0., "hp": 9}
	var hero := _spawn(row, sample)
	camera.size = 2.9
	for frame in 270:
		if frame % 12 in [0, 4]:
			if frame < 240:
				sample.z += .46
			hero.update(sample, false, 0., null)
			hero.badge.hide()
		hero._process(1. / 60.)
		if frame < 120:
			continue
		var center := Vector3(0., 1., mini(frame, 240) * 4.6 / 60.)
		camera.position = center + Vector3(5., 1., 1.45)
		camera.look_at(center)
		await process_frame
		await RenderingServer.frame_post_draw
		var path := out.path_join("%03d.png" % frame)
		check(stage.get_texture().get_image().save_png(path) == OK, path)
	hero.free()

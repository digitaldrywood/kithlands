extends SceneTree
## Run headless for numerical checks or supply STUDIO_OUT with a display
## to inspect each founder at all the gait and combat transitions.
const ACTOR := preload("res://field_actor.gd")
const POSES := {
	42: "idle", 68: "start", 94: "walk", 164: "run", 189: "brake", 227: "rest",
	238: "turn", 302: "ready", 312: "load", 319: "dodge", 330: "catch", 367: "recover",
	384: "fall", 422: "down", 444: "rise", 501: "revive",
}
var out := OS.get_environment("STUDIO_OUT")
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
		await _route(row)
	quit(int(failed))


func _route(row: Dictionary) -> void:
	var id: String = row.id
	var sample := {"hero_id": id, "id": "0", "x": 0., "z": 0., "hp": 9}
	var hero := ACTOR.new()
	stage.add_child(hero)
	hero.spawn(sample, false)
	hero.set_process(false)
	hero.rotation = Vector3.ZERO
	row.hero_id = id
	row.starter_armor = row.get("starter_armor", row.armor_type)
	hero.attire.refresh([], row.role, row.title, row)
	var skeleton: Skeleton3D = hero.bones
	var hazard := {"aoe_x": .0, "aoe_z": .0, "radius": 2.6, "remaining": .91}
	var drift := 0.
	var checks := 0
	var plants := {}
	var root_bone := skeleton.find_bone("Traveler")
	var loaded := .0
	for frame in 504:
		if frame % 6 == 0:
			var focus = null
			if frame >= 60 and frame < 180:
				sample.z += .135 if frame < 120 else .462
			elif frame >= 228:
				focus = Vector3(sample.x - 3.6, 0., sample.z)
			if frame >= 306 and frame < 348:
				sample.z += .421
			if frame == 294:
				hazard.aoe_z = sample.z
			sample.hp = 0 if frame >= 372 and frame < 432 else 9
			hero.update(sample, false, 0., focus)
			hero.watch_hazards([hazard] if frame >= 294 and frame < 354 else [])
			hero.badge.hide()
		hero._process(1. / 60.)
		if frame == 94:
			check(hero.motion > .75 and hero.bones.running() < .5, id + " missed walk")
		if frame == 164:
			check(hero.bones.running() > .7, id + " missed run")
		if frame == 227:
			check(hero.motion < .01, id + " did not stop")
		if frame == 302:
			check(hero.bones._guard > .94 and hero.bones._evade_time == 0., id + " idle in warning")
			check(absf(angle_difference(hero.rotation.y, -PI * .5)) < .02, id + " failed turn")
		if frame == 319:
			loaded = skeleton.get_bone_pose_rotation(root_bone).get_euler().z
			check(hero.bones._evade_time > .2 and loaded < -.21, id + " missing dodge")
		if frame == 342:
			check(hero.bones._evade_time == 0., id + " repeated dodge")
		if frame == 367:
			check(hero.position.distance_to(hero.goal) < .001, id + " missed endpoint")
		if frame == 391:
			check(hero.bones.push_up == 0., id + " braced on descent")
		if frame == 422:
			check(hero.bones.fallen > .99 and hero.rig.rotation.z < -1.5, id + " no fall")
		if frame == 448:
			check(hero.bones.push_up > .72, id + " failed to brace on ascent")
		if frame == 501:
			check(hero.bones.fallen == 0. and absf(hero.rig.rotation.z) < .001, id + " no rise")
		if frame >= 306 and frame < 348:
			for leg in hero.bones._legs:
				if leg.fixed:
					var joint := skeleton.get_bone_global_pose(leg.foot).origin
					var p := skeleton.to_global(joint)
					if plants.has(leg.foot):
						checks += 1
						drift = maxf(drift, p.distance_to(plants[leg.foot]))
					plants[leg.foot] = p
				else:
					plants.erase(leg.foot)
		if out and POSES.has(frame):
			var center := hero.position + Vector3.UP * .97 * hero.rig.scale.y
			camera.size = maxf(3.0, 3.36 * hero.rig.scale.y)
			var angle := Vector3(-3.4, 1.23, 5.22) if frame < 228 else Vector3(-4.87, 1.42, 1.49)
			camera.position = center + angle
			camera.look_at(center)
			for _tick in 3:
				await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join(id + "-%03d-" % frame + POSES[frame] + ".png")
			check(stage.get_texture().get_image().save_png(path) == OK, path)
	print("%s roll %.3f stance drift %.4f m" % [id, loaded, drift])
	check(id == "fenn" or checks >= 3, id + " no dodge stance samples")
	check(drift < .018, id + " slides while dodging")
	# Approaching a hazard and moving in a cleared ring are normal steps.
	sample.z += .31
	hazard.aoe_z = sample.z + .3
	hero.update(sample, false, 0., null)
	hero.watch_hazards([hazard])
	check(hero.bones._evade_time == 0., id + " dodged toward a hazard")
	sample.z -= .31
	hazard.remaining = 0.
	hero.update(sample, false, 0., null)
	hero.watch_hazards([hazard])
	check(hero.bones._evade_time == 0., id + " dodged an expired ring")
	hazard.remaining = .51
	sample.z -= .31
	hero.update(sample, false, 0., hero.position + Vector3.LEFT)
	hero.watch_hazards([hazard])
	for tick in 13:
		hero._process(1. / 60.)
	check(skeleton.get_bone_pose_rotation(root_bone).get_euler().z > .13, id + " reversed dodge")
	hero.update(sample, false, 0., null)
	for tick in 90:
		hero._process(1. / 60.)
	hero.bones.greet(true, 0.)
	for tick in 60:
		hero._process(1. / 60.)
	check(hero.bones.salute_pitch > 1., id + " failed post-combat cheer")
	hero.free()

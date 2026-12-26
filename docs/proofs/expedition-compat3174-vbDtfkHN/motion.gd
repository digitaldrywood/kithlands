extends SceneTree

const Actor := preload("res://field_actor.gd")
const FOUNDERS := ["hero", "brin", "fenn", "mira", "oren", "kest", "sol", "rook", "vara"]
const CREATURES := ["wolf", "goblin", "kiln_newt", "lockjaw"]

func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(384, 384)
	stage.own_world_3d = true
	stage.transparent_bg = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	stage.add_child(camera)
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color.TRANSPARENT)
	var output := OS.get_environment("STUDIO_OUT")
	var timings: Array[int] = []
	for kind in FOUNDERS + CREATURES:
		var hero: bool = kind in FOUNDERS
		var actor := Actor.new()
		stage.add_child(actor)
		actor.set_process(false)
		var info := {"id":"study","hero_id":"alden" if kind == "hero" else kind,"kind":kind,"variant":"hunter","x":0.,"z":0.,"hp":40,"level":1,"name":kind,"cast":""}
		actor.spawn(info, not hero)
		if not hero:
			actor.update(info, true, 1., null)
		actor.phase = 0.
		if hero:
			actor.bones._time = 0.
		actor.rotation.y = .18
		actor.ring.hide()
		actor.badge.hide()
		actor.shadow.hide()
		for tick in 18:
			actor._process(1./60.)
		var center := actor.global_position + Vector3.UP * (1. if hero else .60)
		camera.position = center + Vector3(1.68,.4,3.)
		camera.look_at(center)
		camera.size = 3.15 if kind == "sol" else 2.52
		for frame in 3:
			await RenderingServer.frame_post_draw
		for tick in 34:
			if tick == 2:
				if hero:
					actor.emote("laugh")
				else:
					actor.gesture("attack")
			if tick == 14:
				actor.hide()
			if tick == 16:
				actor.show()
			if tick == 18:
				if hero:
					actor.gesture("attack")
				else:
					info.hp = 0
					info.loot_id = "trial"
					actor.update(info, false, 1., null)
			var start := Time.get_ticks_usec()
			actor._process(1./30.)
			await RenderingServer.frame_post_draw
			timings.append(Time.get_ticks_usec() - start)
			if tick in [0, 8, 15, 17, 23, 33]:
				var path := output.path_join("%s-%02d.png" % [kind, tick])
				var image := stage.get_texture().get_image()
				assert(not FileAccess.file_exists(path) and image.save_png(path) == OK)
				assert(image.get_used_rect().has_area() == (tick != 15))
		actor.free()
	timings.sort()
	print("Frames ", timings.size(), " median us ", timings[timings.size() >> 1], " p95 us ", timings[int(timings.size() * .95)])
	stage.free()
	quit()

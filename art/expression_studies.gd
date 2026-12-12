extends SceneTree
## From the repository root after import:
## STUDIO_OUT="$(mktemp -d)" godot --path godot --script "$PWD/art/expression_studies.gd"
## These are the live character rigs in relaxed and casting poses. No player data is read.
const ACTOR := preload("res://field_actor.gd")
const CAMEO := preload("res://cameo.gd")
var out := ""
var stage := SubViewport.new()
var camera := Camera3D.new()


func _initialize() -> void:
	out = OS.get_environment("STUDIO_OUT")
	if not out.is_absolute_path() or DirAccess.make_dir_recursive_absolute(out) != OK:
		push_error("Provide an absolute STUDIO_OUT for the expression studies.")
		quit(1)
		return
	call_deferred("run")


func run() -> void:
	_lights()
	stage.size = Vector2i(512, 512)
	for hero in CAMEO.HEADS:
		var options = CAMEO.HEADS[hero]
		var model := ACTOR.new()
		stage.add_child(model)
		model.spawn({"hero_id": hero, "id": "actor", "x": 0., "z": 0.}, false)
		model.set_process(false)
		model.badge.hide()
		model.ring.hide()
		var cowl := model.rig.find_child("Cowl", true, false) as Node3D
		var height: float = options[0] - cowl.global_position.y / model.rig.scale.y
		var hand := model.rig.find_child("WristL", true, false) as Node3D
		model.bones._blink_due = 3.
		model.bones._time = 1.21
		for frame in 27:
			model.bones.animate(.016, 0., 0., false, false, true)
		await process_frame
		model.bones._apply()
		for angle in ["front", "side", "hands", "cast"]:
			model.rotation.y = -.28 if angle != "side" else -.99
			var target := cowl.to_global(Vector3.UP * height)
			camera.size = options[1] * maxf(model.rig.scale.x, model.rig.scale.y)
			if angle in ["hands", "cast"]:
				model.rotation.y = -.98
				if angle == "cast":
					for frame in 23:
						model.bones.animate(.016, 0., 1., false, true, true)
					await process_frame
					model.bones._apply()
				target = hand.to_global(Vector3(-.024, -.324, .132))
				camera.size = .35 * model.rig.scale.x
			camera.position = target + Vector3(0, .17, 4.5)
			camera.look_at(target)
			await _capture(hero + "-" + angle)
		model.free()
	quit()


func _lights() -> void:
	stage.size = Vector2i(640, 640)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	stage.msaa_3d = Viewport.MSAA_4X
	root.add_child(stage)
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	var env := Environment.new()
	env.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	env.ambient_light_color = Color("c8ddff")
	env.ambient_light_energy = .61
	env.background_mode = Environment.BG_COLOR
	env.background_color = Color("273240")
	camera.environment = env
	for i in 3:
		var lamp := DirectionalLight3D.new()
		stage.add_child(lamp)
		lamp.rotation_degrees = [Vector3(-25, -39, 0), Vector3(-34, 132, 0), Vector3(-6, 56, 0)][i]
		lamp.light_color = [Color("fff2d6"), Color("ffd798"), Color("9acaff")][i]
		lamp.light_energy = [1.54, 2.56, .65][i]
		lamp.shadow_enabled = i == 0
		lamp.directional_shadow_max_distance = 8


func _capture(label: String) -> void:
	for tick in 4:
		await process_frame
	await RenderingServer.frame_post_draw
	var status := stage.get_texture().get_image().save_png(out.path_join(label + ".png"))
	assert(status == OK)
	print(label)

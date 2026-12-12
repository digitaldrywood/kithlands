extends SceneTree
## From the repository root after import:
## STUDIO_OUT="$(mktemp -d)" godot --path godot --script "$PWD/art/expression_studies.gd"
## Set STUDIO_HEADWEAR=1 for front and side comparisons with each accessory.
## Set STUDIO_LIDS=1 for eye studies and optionally STUDIO_APPEARANCE for a founder code.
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
		var info := {"hero_id": hero, "id": "actor", "x": 0., "z": 0.}
		if OS.has_environment("STUDIO_APPEARANCE"):
			info.appearance = OS.get_environment("STUDIO_APPEARANCE")
		model.spawn(info, false)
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
		if OS.get_environment("STUDIO_HEADWEAR") == "1":
			await _headwear(model, hero, cowl, height, options[1])
			model.free()
			continue
		var lids := OS.get_environment("STUDIO_LIDS") == "1"
		var angles := ["front", "half", "shut", "look"] if lids else ["front", "side", "hands", "cast"]
		for angle in angles:
			if lids:
				var eyes: MeshInstance3D = model.bones._eyes
				eyes.set_blend_shape_value(0, .55 if angle == "half" else float(angle == "shut"))
				eyes.set_blend_shape_value(2, 0.)
				eyes.set_blend_shape_value(3, float(angle == "look"))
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


func _headwear(model: Node3D, hero: String, cowl: Node3D, height: float, span: float) -> void:
	var shared: String = get_script().resource_path.get_base_dir().get_base_dir().path_join(
		"shared"
	)
	var styles: Array = JSON.parse_string(
		FileAccess.get_file_as_string(shared.path_join("field_headwear.json"))
	)
	styles.push_front({"id": ""})
	camera.size = span * 1.22 * maxf(model.rig.scale.x, model.rig.scale.y)
	for style in styles:
		model.set_headwear(style.id)
		for i in 2:
			model.rotation.y = -.21 if i == 0 else -.99
			var target := cowl.to_global(Vector3.UP * height)
			camera.position = target + Vector3(0, .17, 4.5)
			camera.look_at(target)
			await _capture("%s-%d-%s" % [hero, i, style.id if style.id else "bare"])


func _lights() -> void:
	stage.size = Vector2i(640, 640)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	stage.msaa_3d = Viewport.MSAA_4X
	root.add_child(stage)
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("273240"))


func _capture(label: String) -> void:
	for tick in 4:
		await process_frame
	await RenderingServer.frame_post_draw
	var status := stage.get_texture().get_image().save_png(out.path_join(label + ".png"))
	assert(status == OK)
	print(label)

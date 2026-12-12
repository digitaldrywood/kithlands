extends SceneTree
## STUDIO_OUT="$(mktemp -d)" godot --path godot --script "$PWD/art/civic_studies.gd"
const WARDROBE = preload("res://region_residents.gd")
const POSE = preload("res://pose.gd")
var stage := SubViewport.new()
var lens := Camera3D.new()


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var out := OS.get_environment("STUDIO_OUT")
	assert(out.is_absolute_path())
	DirAccess.make_dir_recursive_absolute(out)
	stage.size = Vector2i(1440, 480)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	stage.msaa_3d = Viewport.MSAA_2X
	root.add_child(stage)
	stage.add_child(lens)
	lens.projection = Camera3D.PROJECTION_ORTHOGONAL
	preload("res://hero_stage.gd").portrait_lights(stage, lens, Color("273240"))
	lens.size = 2.75
	lens.position = Vector3(0, 1.72, 7.)
	lens.look_at(Vector3(0, 1.23, 0))
	var residents := WARDROBE.new()
	stage.add_child(residents)
	for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
		var x := -3.37
		for role in WARDROBE.CUTS:
			residents._person(id, Vector3(x, 0, 0), 0, role)
			x += 1.35
		for angle in ["work", "profile", "wave"]:
			for person in residents.locals:
				var rig: Node3D = person.rig
				rig.rotation.y = 1.29 if angle == "profile" else .21
				person.greeted = 1.0 if angle == "wave" else -100.
				POSE.pose(rig, 2., false, 0., false)
				residents._gesture(person, 2.)
			for tick in 3:
				await process_frame
			await RenderingServer.frame_post_draw
			var status := stage.get_texture().get_image().save_png(
				out.path_join(id + "-" + angle + ".png")
			)
			assert(status == OK)
			print(id, " ", angle)
		for person in residents.locals:
			person.rig.free()
		residents.locals.clear()
	quit()

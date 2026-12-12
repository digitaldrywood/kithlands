extends SceneTree
## STUDIO_OUT=/absolute/new/path godot --path godot --script "$PWD/art/sightline_studies.gd"
## Real Alderbank meshes under the default, melee and portrait lenses.
## No server, save or gameplay state required.
const VIEWS := {
	"roof": Vector3(5.15, 0, -10.98),
	"gate": Vector3(3.77, 0, -8.2),
	"tow": Vector3(-10., .024, 1.87),
	"rail": Vector3(9., 0., 5.4),
	"bridge": Vector3(0, .097, -.57),
	"stall": Vector3(-5.8, 0, -3.7),
	"trees": Vector3(10., 0, -13.),
	"clear": Vector3(-3.05, 0, 1.8)
}


func _initialize() -> void:
	call_deferred("run")


func run() -> void:
	var out := OS.get_environment("STUDIO_OUT")
	assert(out.is_absolute_path())
	DirAccess.make_dir_recursive_absolute(out)
	var stage := SubViewport.new()
	stage.size = Vector2i(960, 600)
	stage.own_world_3d = true
	stage.msaa_3d = Viewport.MSAA_2X
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var lens := Camera3D.new()
	lens.fov = 37
	stage.add_child(lens)
	var mill = preload("res://assets/mill.glb").instantiate()
	var weather = preload("res://atmosphere.gd").new()
	var camp = preload("res://assets/camp.glb").instantiate()
	var region = preload("res://region.gd").new()
	for obj in [mill, camp, weather, region]:
		stage.add_child(obj)
	for n in ["Earth", "Grove", "Basalt"]:
		mill.find_child(n, true, false).hide()
	camp.position = Vector3(-6, 0, -1.65)
	weather.setup(mill, lens, true)
	weather.fit_camp(camp)
	var path := ProjectSettings.globalize_path("res://../shared/field_world.json")
	var world: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(path))
	region.setup(world, weather)
	# Isolate both alignment and occlusion in a clear location using the
	# actual homeland rail meshes. This is a render fixture, not a new site.
	region.place("TowSpan", -10., .1, 1., PI / 2.)
	region.place("CopperRail", 9., 3.7, 1., PI / 2.)
	region.flush()
	weather.set_look(1)
	var actors := {}
	var party := []
	for hero in ["alden", "rook", "mira", "wolf"]:
		var actor = preload("res://field_actor.gd").new()
		stage.add_child(actor)
		actor.spawn(
			(
				{"id": hero, "kind": "wolf", "x": 0., "z": 0.}
				if hero == "wolf"
				else {"hero_id": hero, "id": hero, "x": 0., "z": 0.}
			),
			hero == "wolf"
		)
		actor.set_process(false)
		actors[hero] = actor
		if hero != "wolf":
			party.append({"id": hero})
	var sample = {"target": "wolf", "leader": 0, "party": party}
	for view in VIEWS:
		var spot: Vector3 = VIEWS[view]
		actors.alden.position = spot
		actors.mira.position = spot + Vector3(-1, 0, .51)
		actors.rook.position = spot + Vector3(-1.3, 0, -.92)
		actors.wolf.position = spot + Vector3(1.7, 0, 0)
		weather.track(sample, actors)
		region.follow(spot)
		for zoom in [1., .51, .315]:
			var close := 1. - smoothstep(.315, .73, zoom)
			var focus := spot + Vector3(0, .52, -.45).lerp(Vector3.UP * 1.05, close)
			lens.position = focus + Vector3(-4.4, lerpf(8.25, 1.95, close), 11.65) * zoom
			lens.look_at(focus)
			for i in 4:
				await process_frame
			await RenderingServer.frame_post_draw
			var status := stage.get_texture().get_image().save_png(
				out.path_join(view + "-" + str(zoom) + ".png")
			)
			assert(status == OK)
	quit()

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
	if OS.has_environment("STUDIO_FLIGHT"):
		await _flight(out)
		quit()
		return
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


func _flight(out: String) -> void:
	var birds := preload("res://plaza_fauna.gd").new()
	stage.add_child(birds)
	stage.size = Vector2i(448, 360)
	lens.size = .78
	for id in birds.INSECTS.TYPES:
		birds.populate(id, Vector2.ZERO)
		var flock: Dictionary = birds._flocks.back()
		var animal: Dictionary = flock.animals[0]
		var body: MeshInstance3D = animal.body
		var origin := Vector3(0., 0., -.04)
		for i in range(1, flock.animals.size()):
			flock.animals[i].body.hide()
		var triangles := 0
		for mesh in [body] + body.get_children():
			triangles += mesh.mesh.surface_get_arrays(0)[Mesh.ARRAY_INDEX].size() / 3
		print(id, " triangles per insect ", triangles)
		for i in 5:
			var t := 1.5 + i * .05
			var land := 1. if i == 4 else 0.
			body.global_position = Vector3.ZERO
			body.rotation = Vector3.ZERO
			birds.INSECTS.fly(animal, id, t, -land, land, 0.)
			lens.position = (
				origin + Vector3(1.46, 1.1, 2.) if i < 3 else origin + Vector3(.23, 2.4, 1.)
			)
			lens.look_at(origin)
			await process_frame
			await RenderingServer.frame_post_draw
			var result := stage.get_texture().get_image().save_png(
				out.path_join(id + "-%d.png" % i)
			)
			assert(result == OK)
		birds.unload(id)

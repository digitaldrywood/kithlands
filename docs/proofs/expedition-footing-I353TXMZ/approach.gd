extends SceneTree


func _initialize() -> void:
	var output := OS.get_environment("OUT")
	if not output.is_absolute_path() or DirAccess.make_dir_absolute(output) != OK:
		push_error("Set OUT to an unused absolute output directory.")
		quit(1)
		return
	call_deferred("_study")


func _study() -> void:
	var residents := preload("res://region_residents.gd").new()
	root.add_child(residents)
	var floor_mesh := MeshInstance3D.new()
	floor_mesh.mesh = PlaneMesh.new()
	floor_mesh.mesh.size = Vector2(22, 12)
	var earth := StandardMaterial3D.new()
	earth.albedo_color = Color("bcaa8c")
	floor_mesh.material_override = earth
	root.add_child(floor_mesh)
	var sun := DirectionalLight3D.new()
	root.add_child(sun)
	sun.rotation_degrees = Vector3(-58, -36, 0)
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.size = 2.03
	camera.position = Vector3(0, 3.3, 4.5)
	camera.look_at(Vector3(0, .35, 0))
	for grade in [0., .22]:
		floor_mesh.rotation.z = atan(grade)
		camera.rotation.z = atan(grade)
		camera.position = Vector3(0, 3.3, 4.5).rotated(Vector3.BACK, atan(grade))
		residents.elevation = func(at: Vector3) -> float: return grade * at.x
		for i in 9:
			var id: String = ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"][i]
			residents._person(id, Vector3((i - 4) * 1.7, 0, 0), 0, "Warden")
			var actor: Dictionary = residents.locals.back()
			actor.rig.rotation.y = -.62
			preload("res://pose.gd").pose(actor.rig, .13, true, 0., false)
		var last: Image
		for step in range(27):
			var distance := 12.1 - .1 * step
			for actor in residents.locals:
				var point: Vector3 = actor.rig.position
				point.y = grade * point.x
				residents._ground(actor, point + Vector3.BACK * distance)
			await RenderingServer.frame_post_draw
			var shot := root.get_texture().get_image()
			if step in [0, 1, 2, 13, 26]:
				var file := OS.get_environment("OUT").path_join("g%d-%02d.png" % [int(grade * 100), step])
				if shot.save_png(file) != OK:
					push_error("Could not save " + file)
					quit(1)
					return
			if last:
				var total := 0
				var peak := 0
				var a := shot.get_data()
				var b := last.get_data()
				for k in range(0, a.size(), 16):
					var diff := absi(a[k] - b[k])
					total += diff
					peak = maxi(peak, diff)
				print("DELTA ",grade," ",step," ",total," ",peak)
			last = shot
		for actor in residents.locals:
			actor.rig.queue_free()
		residents.locals.clear()
		await process_frame
	quit()

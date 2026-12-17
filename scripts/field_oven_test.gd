extends SceneTree

const Shutters := preload("res://oven_shutters.gd")
var failed := false


func check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failed = true


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var library: Node = load("res://assets/region_origins.glb").instantiate()
	var wood := StandardMaterial3D.new()
	wood.vertex_color_use_as_albedo = true
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.position = Vector3(1.45, 3.35, 7.6)
	camera.look_at(Vector3(0, 2.12, -.63))
	camera.fov = 37.
	var sun := DirectionalLight3D.new()
	root.add_child(sun)
	sun.rotation_degrees = Vector3(-39., -34., 0.)
	sun.shadow_enabled = true
	sun.light_energy = 1.48
	var samples := OS.get_environment("OVEN_PROOF")
	for n in range(1, 4):
		var base := MeshInstance3D.new()
		base.mesh = library.get_node("aldenYard").mesh
		base.material_override = wood
		root.add_child(base)
		var peel := MeshInstance3D.new()
		peel.mesh = library.get_node("aldenSignal").mesh
		peel.material_override = wood
		base.add_child(peel)
		var shutters := Shutters.new()
		base.add_child(shutters)
		shutters.build(n)
		check(shutters.leaves.size() == 2 and shutters.get_child_count() == 4, "Expected four batches")
		var spill := shutters.spill
		check(spill.distance_fade_enabled and not spill.shadow_enabled, "Unbounded window light")
		for step: int in [0, 1, 2, 1, 0]:
			var t := step * .5
			peel.position = Vector3(0, 1., .62 + .49 * t)
			shutters.pose(t)
			check(shutters.panes.visible == (step > 0), "Incorrect lit state")
			check(spill.is_visible_in_tree() == (step > 0), "Light escaped closed shutters")
			check(is_equal_approx(spill.light_energy, 3.9 * (1. - maxf(0., cos(2.79 * t)))), "Window light out of step")
			for leaf in shutters.leaves:
				var tip: Vector3 = leaf.to_global(Vector3(.611, 0., 0.))
				check(tip.y > base.get_aabb().end.y, "Chimney blocks shutters")
				check(tip.z >= leaf.position.z, "Wing entered wall")
				check((absf(tip.x) < .02) == (step == 0), "Centre seam incorrect")
			if samples and not FileAccess.file_exists(samples.path_join("%d-%d.png" % [n, step])):
				await RenderingServer.frame_post_draw
				check(root.get_texture().get_image().save_png(samples.path_join("%d-%d.png" % [n, step])) == OK, "Capture failed")
		base.free()
	library.free()
	if not failed:
		print("Three bakehouses verified through delivery and reset")
	quit(1 if failed else 0)

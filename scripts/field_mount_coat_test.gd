extends SceneTree

const Mount := preload("res://field_mount.gd")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var seen := {}
	var maps := {"drake": "plumage", "ram": "fleece", "groveback": "hide", "nightfin": "hide"}
	var folder := OS.get_environment("STUDIO_OUT")
	var stage := SubViewport.new()
	stage.size = Vector2i(860, 540)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	stage.add_child(camera)
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("283041"))
	for model in Mount.GAITS:
		var mount := Mount.new()
		stage.add_child(mount)
		assert(mount.setup(model))
		var layers := {}
		var bounds := AABB()
		for part: MeshInstance3D in mount.find_children("*", "MeshInstance3D", true, false):
			for i in part.mesh.get_surface_count():
				var source := part.mesh.surface_get_material(i) as StandardMaterial3D
				if not source:
					continue
				var surface := source.resource_name
				var finish := part.get_surface_override_material(i)
				if not Mount.COATS.has(surface):
					assert(finish == null)
					continue
				assert(not source.emission_enabled and source.vertex_color_use_as_albedo)
				assert(finish is ShaderMaterial and finish.shader == preload("res://mount_coat.gdshader"))
				var grain := finish.get_shader_parameter("grain") as Texture2D
				var expected: String = maps.get(model, "pelt")
				assert(grain.resource_path == "res://surfaces/%s.png" % expected, model)
				assert(finish.get_shader_parameter("finish_mean") == Mount.FINISH_MEANS[expected])
				assert(layers.get(surface, finish) == finish)
				var box := part.global_transform * part.get_aabb()
				bounds = bounds.merge(box) if not layers.is_empty() else box
				layers[surface] = finish
				seen[surface] = true
		assert(layers.size() == 1, model)
		if not folder.is_empty():
			var center := bounds.get_center()
			var framing := maxf(bounds.size.y, bounds.size.z * .64) * 1.37
			camera.position = center + Vector3(4., 1., 1.8)
			camera.look_at(center)
			for view in ["body", "detail"]:
				camera.size = framing * (.36 if view == "detail" else 1.32 if model == "moonclaw" else 1.18)
				await RenderingServer.frame_post_draw
				var path := folder.path_join(model + "-" + view + ".png")
				assert(stage.get_texture().get_image().save_png(path) == OK)
		mount.free()
	stage.free()
	assert(seen.size() == Mount.GAITS.size())
	print("Checked ", seen.size(), " mount coats, separate tack and light sources")
	quit()

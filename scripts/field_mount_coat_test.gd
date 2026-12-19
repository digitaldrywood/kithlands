extends SceneTree

const Mount := preload("res://field_mount.gd")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var seen := {}
	for model in Mount.GAITS:
		var mount := Mount.new()
		root.add_child(mount)
		assert(mount.setup(model))
		var layers := {}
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
				assert(finish.get_shader_parameter("grain") is Texture2D)
				assert(layers.get(surface, finish) == finish)
				layers[surface] = finish
				seen[surface] = true
		assert(layers.size() == 1, model)
		mount.free()
	assert(seen.size() == Mount.GAITS.size())
	print("Checked ", seen.size(), " mount coats, separate tack and light sources")
	quit()

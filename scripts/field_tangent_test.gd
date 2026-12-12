extends SceneTree
## Run after staging the native or browser project. Khronos reports three
## source wardrobe primitives relying on the importer for tangent space.

func _initialize() -> void:
	var wardrobe := load("res://assets/wardrobe.glb") as PackedScene
	var rig := wardrobe.instantiate()
	var count := 0
	var failed := false
	for part in rig.find_children("*", "MeshInstance3D", true, false):
		var mesh: Mesh = part.mesh
		for i in mesh.get_surface_count():
			var mat := mesh.surface_get_material(i) as StandardMaterial3D
			if not mat or not mat.normal_enabled:
				continue
			var arrays := mesh.surface_get_arrays(i)
			var tangents: Variant = arrays[Mesh.ARRAY_TANGENT]
			if not tangents or tangents.size() != arrays[Mesh.ARRAY_VERTEX].size() * 4:
				push_error("Missing imported tangents on " + part.name)
				failed = true
				continue
			for component in tangents:
				if not is_finite(component):
					push_error("Invalid imported tangent on " + part.name)
					failed = true
					break
			count += 1
	rig.free()
	if count < 3:
		push_error("Expected normal maps on at least three garment surfaces.")
		failed = true
	print("Normal-mapped wardrobe surfaces with imported tangents: ", count)
	quit(1 if failed else 0)

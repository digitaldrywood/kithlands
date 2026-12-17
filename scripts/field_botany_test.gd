extends SceneTree

class TestWeather extends Node3D:
	var noise: Texture2D
	var surfaces := []


const BUDGET := {"Cinder": 1800, "Coral": 1650, "Fan": 1700, "Kelp": 900}


func _initialize() -> void:
	var scene := preload("res://assets/region_origins.glb").instantiate()
	var counts := {}
	for kind in BUDGET:
		var instance := scene.find_child(kind, true, false) as MeshInstance3D
		if not instance or not instance.mesh:
			return fail("Missing growth form " + kind)
		var mesh := instance.mesh
		var triangles := 0
		for surface in mesh.get_surface_count():
			var data := mesh.surface_get_arrays(surface)
			var vertices: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
			var normals: PackedVector3Array = data[Mesh.ARRAY_NORMAL]
			var colors: PackedColorArray = data[Mesh.ARRAY_COLOR]
			if vertices.size() != normals.size() or colors.size() != vertices.size():
				return fail("Incomplete vertex data on " + kind)
			for i in vertices.size():
				if not vertices[i].is_finite() or not normals[i].is_finite() or normals[i].length() < 0.9:
					return fail("Broken geometry on " + kind)
			triangles += data[Mesh.ARRAY_INDEX].size() / 3
		if triangles <= 0 or triangles > BUDGET[kind]:
			return fail("%s has %d triangles" % [kind, triangles])
		counts[kind] = triangles
	scene.free()
	var weather := TestWeather.new()
	var materials := {}
	preload("res://region_materials.gd").create(materials, weather)
	var masks := {"Colony": "thicket", "Kelp": "foliage", "Cinder": "canopy", "Spring": "natural_rock"}
	for kind in masks:
		if not materials[kind].get_shader_parameter(masks[kind]) or materials[kind] not in weather.surfaces:
			return fail("Lost sightline mask or weather on " + kind)
		for key in materials:
			if (materials[key].get_shader_parameter(kind.to_lower()) == true) != (key == kind):
				return fail("Wrong %s shader setting on %s" % [kind, key])
	weather.free()
	print("Verified vegetation geometry and isolated materials ", counts)
	quit()


func fail(message: String) -> void:
	push_error(message)
	quit(1)

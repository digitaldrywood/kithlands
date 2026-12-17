extends SceneTree

class TestWeather extends Node3D:
	var noise: Texture2D
	var surfaces := []


const BUDGET := {"Basalt": 800, "Cinder": 1800, "Coral": 1650, "Fan": 1700, "Kelp": 900}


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
	if not _reef_clearance():
		return fail("Kelp crossed a shelf or lost its root")
	var weather := TestWeather.new()
	var materials := {}
	preload("res://region_materials.gd").create(materials, weather)
	for kind in ["Shelf", "Colony"]:
		var surface: ShaderMaterial = materials[kind]
		if (
			surface not in weather.surfaces
			or surface.get_shader_parameter("thicket")
			or surface.get_shader_parameter("foliage")
		):
			return fail("Reef surfaces need weather without canopy fading on " + kind)
	if not materials.Thicket.get_shader_parameter("thicket"):
		return fail("Lost thicket fading")
	var masks := {"Colony": "colony", "Kelp": "foliage", "Cinder": "canopy", "Spring": "natural_rock", "Basalt": "natural_rock"}
	for kind in masks:
		if not materials[kind].get_shader_parameter(masks[kind]) or materials[kind] not in weather.surfaces:
			return fail("Lost sightline mask or weather on " + kind)
		for key in materials:
			var active: bool = key == kind or (kind == "Basalt" and key == "HotBasalt")
			if (materials[key].get_shader_parameter(kind.to_lower()) == true) != active:
				return fail("Wrong %s shader setting on %s" % [kind, key])
	for key in materials:
		if (materials[key].get_shader_parameter("lava_bounce") == true) != (key == "HotBasalt"):
			return fail("Lava reflection leaked onto " + key)
	weather.free()
	print("Verified vegetation, basalt and isolated materials ", counts)
	quit()


func _reef_clearance() -> bool:
	var rock := BoxMesh.new()
	rock.size = Vector3(2., 1., 4.)
	var kelp := BoxMesh.new()
	var shelf := Transform3D(Basis(Vector3.UP, PI / 2.), Vector3(10., 0., 0.))
	var buried := Transform3D(Basis.IDENTITY, Vector3(11.9, 0., 0.))
	var exposed := Transform3D(Basis(Vector3.UP, .6), Vector3(12.85, 0., 0.))
	var clear := Transform3D(Basis.IDENTITY, Vector3(13.2, 0., 0.))
	for reverse in [false, true]:
		var batches := {}
		var reef := ["Atoll", 0, 0]
		var bed := ["Kelp", 1, 0]
		var blocked := ["Kelp", 0, 0]
		if reverse:
			batches[reef] = [shelf]
		batches[bed] = [buried, exposed, clear]
		batches[blocked] = [buried]
		batches[reef] = [shelf]
		preload("res://homeland_shelves.gd").fit_kelp(batches, rock, kelp)
		if batches.has(blocked) or batches[bed].size() != 2 or batches[bed][1] != clear:
			return false
		var fit: Transform3D = batches[bed][0]
		if fit.origin != exposed.origin or not fit.basis.orthonormalized().is_equal_approx(exposed.basis):
			return false
		var scale := fit.basis.x.length()
		if scale <= .5 or scale * sqrt(.5) + scale * scale * Vector2(.21, .086).length() >= .85:
			return false
	return true


func fail(message: String) -> void:
	push_error(message)
	quit(1)

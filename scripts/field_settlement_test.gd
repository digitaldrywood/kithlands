extends SceneTree
## Check the market geometry on the unmodified visitor path. One mesh and
## one material per active homeland, with a clear three-metre central cross.
const Market := preload("res://settlement_architecture.gd")


class Plaza:
	extends Node3D
	var materials := {"Market": StandardMaterial3D.new()}

	func _scenery(model: MeshInstance3D) -> void:
		add_child(model)


func _initialize() -> void:
	var town := Plaza.new()
	var ok := _inspect(town)
	town.free()
	quit(0 if ok else 1)


func _inspect(town: Plaza) -> bool:
	var center := Vector2(-824., 0.)
	const F := Market.Finish
	var required := {
		"fenn": [F.NACRE, F.LAMP, F.ALLOY],
		"rook": [F.IRON, F.ALLOY, F.LAMP, F.STONE],
		"alden": [F.OAK, F.ALLOY, F.LINEN],
		"mira": [F.PETAL, F.OAK, F.ALLOY],
		"brin": [F.OAK, F.ALLOY, F.IRON],
		"kest": [F.LINEN, F.OAK, F.ALLOY],
		"oren": [F.PETAL, F.OAK, F.LAMP, F.ALLOY],
		"sol": [F.STONE, F.LAMP, F.ALLOY],
		"vara": [F.ICE, F.LAMP, F.ALLOY],
	}
	var peak := 0
	for id in ["fenn", "rook", "alden", "mira", "brin", "kest", "oren", "sol", "vara"]:
		Market.build(town, id, center)
		assert(town.get_child_count() == 1, id)
		var model: MeshInstance3D = town.get_child(0)
		assert(model.material_override == town.materials.Market, id)
		assert(model.position == Vector3(center.x, 0., center.y), id)
		var geom := model.mesh.surface_get_arrays(0)
		assert(model.mesh.get_surface_count() == 1, id)
		var tags: PackedVector2Array = geom[Mesh.ARRAY_TEX_UV]
		assert(tags.size() == geom[Mesh.ARRAY_VERTEX].size(), id)
		var found := {}
		var tips := 0
		var indices: PackedInt32Array = geom[Mesh.ARRAY_INDEX]
		for index in range(0, indices.size(), 3):
			var first := tags[indices[index]]
			found[int(first.x)] = true
			var loose := 0
			for corner in 3:
				var tag := tags[indices[index + corner]]
				assert(tag.x == first.x, id)
				if tag.y > 0.:
					assert(tag.x == F.LINEN and tag.y == 1., id)
					loose += 1
			assert(loose <= 1, id)
			tips += loose
		for kind in required[id]:
			assert(found.has(kind), id + " missing " + str(kind))
		assert(tips == {"kest": 10, "alden": 11}.get(id, 0), id)
		var triangles := int(geom[Mesh.ARRAY_INDEX].size() / 3.)
		peak = maxi(peak, triangles)
		assert(triangles > 0 and triangles < 3200, id)
		for point: Vector3 in geom[Mesh.ARRAY_VERTEX]:
			assert(point.is_finite(), id)
			assert(maxf(absf(point.x), absf(point.z)) <= 7., id)
			assert(point.y <= .04 or minf(absf(point.x), absf(point.z)) >= 1.5, id)
		for normal: Vector3 in geom[Mesh.ARRAY_NORMAL]:
			assert(normal.is_normalized(), id)
		model.free()
	print("9 streamed market meshes, peak ", peak, " triangles")
	return true

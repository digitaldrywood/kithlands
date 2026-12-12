extends SceneTree
## Check the market geometry on the unmodified visitor path. One mesh and
## one material per active homeland, with a clear three-metre central cross.
const Market := preload("res://settlement_architecture.gd")


class Plaza:
	extends Node3D
	var materials := {"ExteriorRock": StandardMaterial3D.new()}

	func _scenery(model: MeshInstance3D) -> void:
		add_child(model)


func _initialize() -> void:
	var town := Plaza.new()
	var ok := _inspect(town)
	town.free()
	quit(0 if ok else 1)


func _inspect(town: Plaza) -> bool:
	var center := Vector2(-824., 0.)
	var peak := 0
	for id in ["fenn", "rook", "alden", "mira", "brin", "kest", "oren", "sol", "vara"]:
		Market.build(town, id, center)
		assert(town.get_child_count() == 1, id)
		var model: MeshInstance3D = town.get_child(0)
		assert(model.material_override == town.materials.ExteriorRock, id)
		assert(model.position == Vector3(center.x, 0., center.y), id)
		var geom := model.mesh.surface_get_arrays(0)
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

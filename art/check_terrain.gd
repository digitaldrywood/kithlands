extends SceneTree
## Exercise imported props, road clearance and the shared bank/water mask.
const REGION := preload("res://region.gd")
const TERRAIN := preload("res://homeland_terrain.gd")


func _initialize() -> void:
	call_deferred("run")


func run() -> void:
	var kit := preload("res://assets/verge.glb").instantiate()
	for id in REGION.BIOMES:
		var cover := kit.get_node_or_null(REGION.VERGE[id]) as MeshInstance3D
		if not cover or not cover.mesh or not _check(id):
			push_error("Missing ground cover, obstructed trail or mismatched shoreline for " + id)
			kit.free()
			quit(1)
			return
	kit.free()
	print("Checked cover and bank geometry for %d homelands." % REGION.BIOMES.size())
	quit()


func _check(id: String) -> bool:
	var region := REGION.new()
	root.add_child(region.residents)
	region.rng.seed = id.hash()
	region.materials = {
		id: ShaderMaterial.new(), "Pool": ShaderMaterial.new(), "Lava": ShaderMaterial.new()
	}
	var water := id in ["alden", "sol", "rook", "oren"]
	var chapter := {
		"center": Vector2.ZERO,
		"rooms":
		[
			{"key": "refuge", "rect": Rect2(-7, -7, 14, 14)},
			{"key": "path_0", "rect": Rect2(0, -2.5, 25, 5)},
			{"key": "door", "rect": Rect2(-1, -9, 2, 2)},
			{"key": "hall", "rect": Rect2(-3, -14, 6, 5)}
		]
	}
	TERRAIN.build(region, id, chapter, water)
	var valid := _clear_path(region) and _shore(region, water)
	region.residents.free()
	region.free()
	return valid


func _clear_path(region: Node3D) -> bool:
	if region.batches.is_empty():
		return false
	for batch in region.batches.values():
		for pose: Transform3D in batch:
			var p := Vector2(pose.origin.x, pose.origin.z)
			if (
				Rect2(-3, -14, 6, 5).has_point(p)
				or Rect2(-1, -9, 2, 2).has_point(p)
				or Rect2(0, -1.3, 25, 2.6).has_point(p)
			):
				return false
	return true


func _shore(region: Node3D, water: bool) -> bool:
	if region.get_child_count() != (2 if water else 1):
		return false
	var surface: Array = region.get_child(0).mesh.surface_get_arrays(0)
	var points: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
	var mask: PackedVector2Array = surface[Mesh.ARRAY_TEX_UV]
	if points.size() != mask.size() or mask.is_empty():
		return false
	if water and region.get_child(1).mesh.surface_get_arrays(0)[Mesh.ARRAY_TEX_UV] != mask:
		return false
	var below := false
	for i in points.size():
		if not is_equal_approx(mask[i].y, points[i].y):
			return false
		if points[i].y < -.244:
			below = true
			if absf(points[i].x) <= 7 and absf(points[i].z) <= 7:
				return false
	return below == water

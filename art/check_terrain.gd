extends SceneTree
## Exercise imported props, road clearance and the shared bank/water mask.
const REGION := preload("res://region.gd")
const TERRAIN := preload("res://homeland_terrain.gd")


class SurfaceFixture:
	extends Node3D
	var surfaces: Array[ShaderMaterial] = []
	var noise := NoiseTexture2D.new()


func _initialize() -> void:
	call_deferred("run")


func run() -> void:
	if not _materials():
		push_error("Expected dressed paving, timber decks and a shared mipmapped relief map")
		quit(1)
		return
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
	var valid := _clear_path(region) and _shore(region, water, id)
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


func _shore(region: Node3D, water: bool, id: String) -> bool:
	if region.get_child_count() != (2 if water else 1):
		return false
	var surface: Array = region.get_child(0).mesh.surface_get_arrays(0)
	var points: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
	var mask: PackedVector2Array = surface[Mesh.ARRAY_TEX_UV]
	if points.size() != mask.size() or mask.is_empty():
		return false
	if water:
		var pool: Array = region.get_child(1).mesh.surface_get_arrays(0)
		if pool[Mesh.ARRAY_TEX_UV] != mask:
			return false
		for vertex: Vector3 in pool[Mesh.ARRAY_VERTEX]:
			if not is_equal_approx(vertex.y, -.244):
				return false
	return _bank(points, mask, water, id)


func _bank(points: PackedVector3Array, mask: PackedVector2Array, water: bool, id: String) -> bool:
	# Dry hollows and the Glasshouse trench can descend below basin level.
	# The refuge and its walkable apron must remain clear in every biome.
	var floor_limit := -3.1 if id == "fenn" else -.94
	var below := false
	for i in points.size():
		var p := points[i]
		if not p.is_finite() or p.y < floor_limit or p.y > 18.:
			return false
		if not mask[i].is_finite() or mask[i].x < 0. or mask[i].x > 1.:
			return false
		if not is_equal_approx(mask[i].y, p.y):
			return false
		if p.y < -.244:
			below = true
			if absf(p.x) <= 7 and absf(p.z) <= 7:
				return false
	return not water or below


func _materials() -> bool:
	var region := REGION.new()
	root.add_child(region.residents)
	var weather := SurfaceFixture.new()
	region._terrain_materials(weather)
	var rows := ["Planks", "Paving", "Flag2", "Flag3", "Sun", "Tide", "Boulder"]
	for kind in rows:
		region.library[kind] = BoxMesh.new()
		region.library[kind].resource_name = kind
		region.batches[[kind]] = [Transform3D.IDENTITY]
	region.flush()
	var texture: Texture2D = region.materials.Ground.get_shader_parameter("lithic")
	var valid := texture != null and texture.get_image().has_mipmaps()
	for node in region.get_children():
		var kind: String = node.multimesh.mesh.resource_name
		var material: ShaderMaterial = node.material_override
		var stone: bool = kind not in ["Planks", "Boulder"]
		valid = valid and material.get_shader_parameter("lithic") == texture
		valid = valid and (material.get_shader_parameter("dressed") == true) == stone
		valid = valid and material.get_shader_parameter("deck") == (kind == "Planks")
		rows.erase(kind)
	region.residents.free()
	region.free()
	weather.free()
	return valid and rows.is_empty()

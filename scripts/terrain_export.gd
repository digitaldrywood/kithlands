extends SceneTree
## Bake the imported valley surface into independent render tiles in staging.
## Preserve source triangle order, normals and tints, including shared borders.
## No sampling or simplification. The terrain shader uses world coordinates.
const SOURCE := "res://assets/region_ground.glb"
const TARGET := "res://assets/valley_tiles.scn"
const SPAN := 24.


class Tile:
	var assigned := {}
	var positions := PackedVector3Array()
	var normals := PackedVector3Array()
	var colors := PackedColorArray()
	var indices := PackedInt32Array()

	func append(
		index: int, v: PackedVector3Array, n: PackedVector3Array, c: PackedColorArray
	) -> void:
		if not assigned.has(index):
			assigned[index] = positions.size()
			positions.append(v[index])
			normals.append(n[index])
			colors.append(c[index])
		indices.append(assigned[index])

	func finish() -> ArrayMesh:
		var arrays := []
		arrays.resize(Mesh.ARRAY_MAX)
		arrays[Mesh.ARRAY_VERTEX] = positions
		arrays[Mesh.ARRAY_NORMAL] = normals
		arrays[Mesh.ARRAY_COLOR] = colors
		arrays[Mesh.ARRAY_INDEX] = indices
		var tile := ArrayMesh.new()
		# Avoid independent position quantisation and LOD cracks at boundaries.
		tile.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, arrays)
		return tile


func _initialize() -> void:
	var soil: Node = load(SOURCE).instantiate()
	var meshes := soil.find_children("*", "MeshInstance3D", true, false)
	if meshes.size() != 1 or meshes[0].mesh.get_surface_count() != 1:
		push_error("Expected one indexed valley surface.")
		soil.free()
		quit(1)
		return
	var original: MeshInstance3D = meshes[0]
	var mesh := original.mesh
	var a := mesh.surface_get_arrays(0)
	var v: PackedVector3Array = a[Mesh.ARRAY_VERTEX]
	var n: PackedVector3Array = a[Mesh.ARRAY_NORMAL]
	var c: PackedColorArray = a[Mesh.ARRAY_COLOR]
	var indices: PackedInt32Array = a[Mesh.ARRAY_INDEX]
	if (
		mesh.surface_get_primitive_type(0) != Mesh.PRIMITIVE_TRIANGLES
		or v.size() != n.size()
		or v.size() != c.size()
		or indices.is_empty()
		or indices.size() % 3
	):
		push_error("Expected valley triangles, normals and colours.")
		soil.free()
		quit(1)
		return
	var chunks := {}
	for k in range(0, indices.size(), 3):
		var mid := (v[indices[k]] + v[indices[k + 1]] + v[indices[k + 2]]) / 3.
		var key := Vector2i(floori(mid.x / SPAN), floori(mid.z / SPAN))
		if not chunks.has(key):
			chunks[key] = Tile.new()
		var tile: Tile = chunks[key]
		for corner in 3:
			tile.append(indices[k + corner], v, n, c)
	var root_node := Node3D.new()
	root_node.name = "Valley"
	var count := 0
	for tile: Tile in chunks.values():
		var node := MeshInstance3D.new()
		node.mesh = tile.finish()
		count += node.mesh.surface_get_array_index_len(0)
		root_node.add_child(node, true)
		node.owner = root_node
		var transform := original.transform
		var parent := original.get_parent()
		while parent is Node3D:
			transform = parent.transform * transform
			parent = parent.get_parent()
		node.transform = transform
	var scene := PackedScene.new()
	var ok := (
		count == indices.size()
		and scene.pack(root_node) == OK
		and ResourceSaver.save(scene, TARGET, ResourceSaver.FLAG_COMPRESS) == OK
	)
	root_node.free()
	soil.free()
	if not ok:
		push_error("Could not export valley tiles")
		quit(1)
		return
	print("Valley: ", chunks.size(), " tiles, ", count / 3, " triangles")
	quit()

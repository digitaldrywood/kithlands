extends RefCounted

var points := PackedVector3Array()
var weights := PackedFloat32Array()
var indices := PackedInt32Array()
var skeleton: Skeleton3D
var skin: Skin


func _init(node: MeshInstance3D) -> void:
	skin = node.skin
	if skin:
		skeleton = node.get_node(node.skeleton)
	for surface in node.mesh.get_surface_count():
		var data := node.mesh.surface_get_arrays(surface)
		points.append_array(data[Mesh.ARRAY_VERTEX])
		if skin:
			weights.append_array(data[Mesh.ARRAY_WEIGHTS])
			indices.append_array(data[Mesh.ARRAY_BONES])


func posed() -> PackedVector3Array:
	if not skin:
		return points
	var poses: Array[Transform3D] = []
	for i in skin.get_bind_count():
		var bone := skin.get_bind_bone(i)
		if bone < 0:
			bone = skeleton.find_bone(skin.get_bind_name(i))
		poses.append(skeleton.get_bone_global_pose(bone) * skin.get_bind_pose(i))
	var vertices := PackedVector3Array()
	vertices.resize(points.size())
	var stride := weights.size() / points.size()
	for i in points.size():
		var position := Vector3.ZERO
		for slot in stride:
			var index := i * stride + slot
			if weights[index] > 0.:
				position += (poses[indices[index]] * points[i]) * weights[index]
		vertices[i] = position
	return vertices

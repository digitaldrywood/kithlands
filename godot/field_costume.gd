extends RefCounted
## Preserve all joint transforms while swapping the mesh on each animated pivot.
const OUTFITS := preload("res://assets/wardrobe.glb")
static var shapes := {}
var original := {}
var pieces := {}
var mantle: Node3D


func bind(root: MeshInstance3D) -> void:
	if shapes.is_empty():
		var dummy := OUTFITS.instantiate()
		for part in dummy.find_children("*", "MeshInstance3D", true, false):
			for i in part.mesh.get_surface_count():
				var mat := part.mesh.surface_get_material(i) as StandardMaterial3D
				if mat:
					mat.vertex_color_use_as_albedo = true
			shapes[str(part.name)] = part.mesh
		dummy.free()
	mantle = root.get_node("Mantle")
	var shoulder: Vector3 = root.get_node("GloveR").position
	var width := clampf(absf(shoulder.x) / .26, .81, 1.32)
	var height := shoulder.y / 1.492
	_attach(root, "Coat", Vector3(width, height, sqrt(width)))
	for side in ["Left", "Right"]:
		var arm: MeshInstance3D = root.get_node("Glove" + side.left(1))
		_attach(arm, side, Vector3(sqrt(width), height, sqrt(width)))


func _attach(part: MeshInstance3D, label: String, fit: Vector3) -> void:
	original[part] = part.mesh
	var garment := MeshInstance3D.new()
	garment.name = label
	part.add_child(garment)
	garment.scale = fit
	pieces[label] = garment


func dress(fabric: String, swimmer: bool) -> void:
	var active := shapes.has(fabric + "Coat")
	for joint in original:
		joint.mesh = null if active else original[joint]
	mantle.visible = not active or fabric in ["Plate", "Mail"]
	for label in pieces:
		var piece: MeshInstance3D = pieces[label]
		piece.mesh = shapes.get(fabric + label)
		if label == "Coat" and swimmer and active:
			piece.mesh = _tail_cut(fabric, piece.mesh)


# Only shorten the fabric below the sash. A whole-coat scale moves the
# neckline, squeezes clasps and leaves the crest hovering above the chest.
static func _tail_cut(fabric: String, source: Mesh) -> Mesh:
	var key := fabric + "Tail"
	if shapes.has(key):
		return shapes[key]
	var result := ArrayMesh.new()
	var taper := .38 if fabric == "Cloth" else .68
	for i in source.get_surface_count():
		var surface := source.surface_get_arrays(i)
		var points: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		var normals: PackedVector3Array = surface[Mesh.ARRAY_NORMAL]
		for j in points.size():
			if points[j].y < .97:
				points[j].y = .97 + (points[j].y - .97) * taper
				normals[j].y /= taper
				normals[j] = normals[j].normalized()
		surface[Mesh.ARRAY_VERTEX] = points
		surface[Mesh.ARRAY_NORMAL] = normals
		result.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, surface)
		result.surface_set_material(i, source.surface_get_material(i))
	shapes[key] = result
	return result

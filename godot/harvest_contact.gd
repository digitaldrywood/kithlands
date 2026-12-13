extends RefCounted
## Shadow only the base of the pickable mesh. A croft's produce can be
## several metres from its parent and the foliage canopy may overhang it.
const SIDE := 40
const BORDER := .38


static func footprint(source: Mesh) -> Texture2D:
	var box := source.get_aabb()
	var width := maxf(box.size.x, box.size.z) + 2. * BORDER
	# Keep the mask with its source so streamed kits release both together.
	if not source.has_meta(&"root_mask"):
		var mask := _mask(source, box.get_center(), width)
		source.set_meta(&"root_mask", ImageTexture.create_from_image(mask))
	return source.get_meta(&"root_mask")


static func attach(prop: MeshInstance3D, bank: RefCounted = null) -> void:
	var box := prop.mesh.get_aabb()
	var width := maxf(box.size.x, box.size.z) + 2. * BORDER
	var shade := ShaderMaterial.new()
	shade.shader = preload("res://harvest_contact.gdshader")
	shade.set_shader_parameter(&"footprint", footprint(prop.mesh))
	shade.set_shader_parameter(&"shelf", bank.parameters() if bank else Vector4.ZERO)
	var plane := PlaneMesh.new()
	plane.size = Vector2.ONE * width
	# The grid is needed only where the footprint can span a grade break.
	if bank:
		plane.subdivide_width = 9
		plane.subdivide_depth = 9
	var patch := MeshInstance3D.new()
	patch.name = "GroundContact"
	patch.mesh = plane
	patch.position = Vector3(box.get_center().x, 0., box.get_center().z)
	patch.material_override = shade
	patch.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	patch.visibility_range_end = prop.visibility_range_end
	patch.extra_cull_margin = .35
	prop.add_child(patch)


static func _mask(source: Mesh, center: Vector3, width: float) -> Image:
	var scale := SIDE / width
	var pixels := PackedFloat32Array()
	pixels.resize(SIDE * SIDE)
	pixels.fill(INF)
	# Use indexed vertices directly for dense organic meshes. Sparse
	# planks need extra samples along long edges so seams stay continuous.
	var base := maxf(0., source.get_aabb().position.y)
	for surface in source.get_surface_count():
		var data := source.surface_get_arrays(surface)
		var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
		for p in points:
			if p.y < base + .27:
				_seed(pixels, p, center, scale, base)
		var indices: PackedInt32Array = data[Mesh.ARRAY_INDEX]
		if indices.size() > 3200:
			continue
		for i in range(0, indices.size(), 3):
			for j in 3:
				var a := points[indices[i + j]]
				var b := points[indices[i + (j + 1) % 3]]
				if minf(a.y, b.y) > base + .27:
					continue
				var steps := ceili(Vector2(a.x - b.x, a.z - b.z).length() * scale)
				for k in range(1, steps):
					_seed(pixels, a.lerp(b, float(k) / steps), center, scale, base)
	# Two chamfer sweeps approximate distance in pixels to the nearest
	# support. Leave the outside ring transparent for mipmapped edges.
	for step in [1, -1]:
		for row in range(1, SIDE - 1):
			for col in range(1, SIDE - 1):
				var i := row * SIDE + col
				if step < 0:
					i = pixels.size() - 1 - i
				var prev: int = i - step * SIDE
				var straight := minf(pixels[prev], pixels[i - step]) + 1.
				var diagonal := minf(pixels[prev - 1], pixels[prev + 1]) + 1.4142
				pixels[i] = minf(pixels[i], minf(straight, diagonal))
	var data := PackedByteArray()
	data.resize(pixels.size())
	for i in pixels.size():
		var d := pixels[i] / scale
		var tight := 1. - smoothstep(.018, .145, d)
		var broad := 1. - smoothstep(0., BORDER, d)
		data[i] = roundi(255. * (.47 * tight + .36 * broad))
	var image := Image.create_from_data(SIDE, SIDE, false, Image.FORMAT_R8, data)
	image.generate_mipmaps()
	return image


static func _seed(
	pixels: PackedFloat32Array, p: Vector3, center: Vector3, scale: float, base: float
) -> void:
	var x := floori((p.x - center.x) * scale + SIDE * .5)
	var y := floori((p.z - center.z) * scale + SIDE * .5)
	var index := y * SIDE + x
	pixels[index] = minf(pixels[index], maxf(p.y - base, 0.) * scale * 1.12)

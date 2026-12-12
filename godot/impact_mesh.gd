extends RefCounted
## Shared two-layer geometry for combat responses. Each shader shapes the
## segmented ribbons and camera-facing spark quads at draw time.


static func make(ribbons: int, segments: int, sparks: int) -> ArrayMesh:
	var surface := SurfaceTool.new()
	surface.begin(Mesh.PRIMITIVE_TRIANGLES)
	for i in ribbons:
		_strip(surface, 0, float(i) / ribbons, segments)
	for i in sparks:
		_strip(surface, 1, float(i) / sparks, 1)
	return surface.commit()


# UV2 stores the layer and a stable phase per strip.
static func _strip(surface: SurfaceTool, layer: int, phase: float, segments: int) -> void:
	for i in segments:
		for offset in [0, 1, 2, 1, 3, 2]:
			var uv := Vector2(float(i + (offset >> 1)) / segments, offset & 1)
			surface.set_uv(uv)
			surface.set_uv2(Vector2(layer, phase))
			surface.add_vertex(Vector3(uv.x, uv.y, phase))

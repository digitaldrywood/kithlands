extends RefCounted

const PROGRAM := preload("res://toll.gdshader")
const TYPES := {"toll": 0, "toll_shards": 1, "toll_final": 2}
const SECTORS := 24
static var _bell: ArrayMesh


static func _strip(surface: SurfaceTool, start: int, sector: int, fragment: bool) -> int:
	var seed := fposmod((sector + 1) * .618034, 1.)
	var rows := 1 if fragment else 9
	var columns := 1 if fragment else 6
	for row in rows + 1:
		var v := float(row) / rows
		for col in columns + 1:
			var u := float(col) / columns
			var angle := TAU * (sector + u) / SECTORS
			var r := .91 - .19 * v + .052 * exp(-v * 12.)
			surface.set_uv(Vector2(u, v))
			surface.set_uv2(Vector2(1. if fragment else 0., seed))
			surface.set_normal(Vector3.UP)
			surface.add_vertex(Vector3(cos(angle) * r, v, sin(angle) * r))
			if row and col:
				var k := start + row * (columns + 1) + col
				for index in [k - columns - 2, k - 1, k, k, k - columns - 1, k - columns - 2]:
					surface.add_index(index)
	return start + (rows + 1) * (columns + 1)


static func bell() -> ArrayMesh:
	if _bell:
		return _bell
	var surface := SurfaceTool.new()
	surface.begin(Mesh.PRIMITIVE_TRIANGLES)
	var start := 0
	for i in SECTORS:
		start = _strip(surface, start, i, false)
	for i in SECTORS * 3:
		start = _strip(surface, start, i, true)
	for i in 145:
		var u := i / 144.
		for edge in 2:
			var r := .29 + .7 * edge
			surface.set_uv(Vector2(u, edge))
			surface.set_uv2(Vector2(2., 0.))
			surface.set_normal(Vector3.UP)
			surface.add_vertex(Vector3(cos(u * TAU) * r, 0., sin(u * TAU) * r))
		if i:
			var k := start + 2 * i
			for index in [k - 2, k - 1, k, k, k - 1, k + 1]:
				surface.add_index(index)
	_bell = surface.commit()
	return _bell

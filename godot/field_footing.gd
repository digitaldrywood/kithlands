extends RefCounted
## The server surface is flat. Cache the visible deck skin above that plane
## for ankle placement without duplicating decorative rails as physics bodies.
const DECKS := [
	"Planks",
	"Paving",
	"Flag2",
	"TowSpan",
	"RootSpan",
	"NacreSpan",
	"KilnSpan",
	"RuneRoad",
	"PilgrimSpan"
]
const SCALE := 8.
var _town := {}
var _land := {}


func unload() -> void:
	_land.clear()


func place(mesh: Mesh, transform: Transform3D, transient: bool) -> void:
	if not mesh:
		return
	var grid := _land if transient else _town
	var faces := transform * mesh.get_faces()
	for i in range(0, faces.size(), 3):
		var a := faces[i]
		var b := faces[i + 1]
		var c := faces[i + 2]
		var normal := (b - a).cross(c - a).normalized()
		if absf(normal.y) < .76:
			continue
		var v := Vector2(a.x, a.z) * SCALE
		var u := Vector2(b.x, b.z) * SCALE
		var w := Vector2(c.x, c.z) * SCALE
		var area := Rect2(v, Vector2.ZERO).expand(u).expand(w)
		var triangle := PackedVector2Array([v, u, w])
		for x in range(ceili(area.position.x), floori(area.end.x) + 1):
			for z in range(ceili(area.position.y), floori(area.end.y) + 1):
				if Geometry2D.is_point_in_polygon(Vector2(x, z), triangle):
					var p := Vector3(x / SCALE, 0, z / SCALE)
					p.y = normal.dot(a - p) / normal.y
					if p.y > 0. and p.y < .14:
						var cell := Vector2i(x, z)
						grid[cell] = maxf(p.y, grid.get(cell, 0.))


func _height(cell: Vector2i) -> float:
	return maxf(_land.get(cell, 0.), _town.get(cell, 0.))


func sample(at: Vector3) -> float:
	var xy := Vector2(at.x, at.z) * SCALE
	var cell := Vector2i(xy.floor())
	var f := xy - Vector2(cell)
	var near := lerpf(_height(cell), _height(cell + Vector2i.RIGHT), f.x)
	cell += Vector2i.DOWN
	return lerpf(near, lerpf(_height(cell), _height(cell + Vector2i.RIGHT), f.x), f.y)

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
const SADDLE_WEIGHTS := [1., 3., 6., 10., 14., 17., 18., 17., 14., 10., 6., 3., 1.]
const SADDLE_RADIUS := 6
const SADDLE_TOTAL := 120.
const SUPPORT_SPAN := [Vector2i(3, 0), Vector2i(0, 3)]
const MAX_SUPPORT_CELLS := 8192
const MAX_RESIDENT_SAMPLES := 2048
var _arenas: Array[Rect2] = []
var grades: Array[RefCounted] = []
var dressing: RefCounted
var _town := {}
var _repaired := {}
var _land := {}
var _pending_town := {}
var _pending_land := {}
var _saddle: Dictionary[Vector2i, float] = {}
var _rows: Dictionary[Vector2i, float] = {}
var _support: Dictionary[Vector2i, float] = {}
var _resident_heights: Dictionary[Vector2, float] = {}


class Deck:
	var mesh: Mesh
	var transform: Transform3D

	func _init(source: Mesh, placement: Transform3D) -> void:
		mesh = source
		transform = placement


func _invalidate() -> void:
	_resident_heights.clear()
	_support.clear()
	_rows.clear()
	_saddle.clear()


func unload() -> void:
	_invalidate()
	_land.clear()
	_pending_land.clear()


func place(mesh: Mesh, transform: Transform3D, transient: bool) -> void:
	if not mesh:
		return
	# Faraway bridge triangles have no effect on the party's feet. A
	# placement can overlap several four-metre tiles, but rasterizes once.
	_invalidate()
	var bounds := (transform * mesh.get_aabb()).grow(.001)
	var pending := _pending_land if transient else _pending_town
	var deck := Deck.new(mesh, transform)
	for x in range(floori(bounds.position.x / 4.), floori(bounds.end.x / 4.) + 1):
		for z in range(floori(bounds.position.z / 4.), floori(bounds.end.z / 4.) + 1):
			var tile := Vector2i(x, z)
			if not pending.has(tile):
				pending[tile] = []
			pending[tile].append(deck)


func _resolve(tile: Vector2i, pending: Dictionary, grid: Dictionary) -> void:
	for deck: Deck in pending[tile]:
		if deck.mesh:
			_rasterize(deck.mesh, deck.transform, grid)
			deck.mesh = null
	pending.erase(tile)


func _rasterize(mesh: Mesh, transform: Transform3D, grid: Dictionary) -> void:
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


func repair(boards: Array, restored: bool) -> void:
	_invalidate()
	var cells := {}
	for board: MeshInstance3D in boards:
		_rasterize(board.mesh, board.transform, cells)
	if restored:
		_repaired.merge(cells, true)
	else:
		for cell in cells:
			_repaired.erase(cell)


func _height(cell: Vector2i) -> float:
	var tile := Vector2i(floori(cell.x / (4. * SCALE)), floori(cell.y / (4. * SCALE)))
	if _pending_town.has(tile):
		_resolve(tile, _pending_town, _town)
	if _pending_land.has(tile):
		_resolve(tile, _pending_land, _land)
	return maxf(_repaired.get(cell, 0.), maxf(_land.get(cell, 0.), _town.get(cell, 0.)))


func _supported(cell: Vector2i) -> float:
	if _support.has(cell):
		return _support[cell]
	var level := _height(cell)
	if level == 0.:
		for axis in [Vector2i.RIGHT, Vector2i.DOWN]:
			var left := _height(cell - axis)
			if left > 0.:
				level = maxf(level, minf(left, _height(cell + axis)))
	_support[cell] = level
	return level


func sample(at: Vector3) -> float:
	var xy := Vector2(at.x, at.z) * SCALE
	var cell := Vector2i(xy.floor())
	var f := xy - Vector2(cell)
	var near := lerpf(_supported(cell), _supported(cell + Vector2i.RIGHT), f.x)
	cell += Vector2i.DOWN
	var far := lerpf(_supported(cell), _supported(cell + Vector2i.RIGHT), f.x)
	return lerpf(near, far, f.y)


func _span(cell: Vector2i) -> float:
	var high := _supported(cell)
	for axis in SUPPORT_SPAN:
		high = maxf(high, maxf(_supported(cell + axis), _supported(cell - axis)))
	return high


func _row(cell: Vector2i) -> float:
	if not _rows.has(cell):
		var sum := 0.
		for i in SADDLE_WEIGHTS.size():
			sum += _span(cell + Vector2i(i - SADDLE_RADIUS, 0)) * SADDLE_WEIGHTS[i]
		_rows[cell] = sum / SADDLE_TOTAL
	return _rows[cell]


func _saddle_cell(cell: Vector2i) -> float:
	if not _saddle.has(cell):
		var sum := 0.
		for i in SADDLE_WEIGHTS.size():
			sum += _row(cell + Vector2i(0, i - SADDLE_RADIUS)) * SADDLE_WEIGHTS[i]
		_saddle[cell] = sum / SADDLE_TOTAL
	return _saddle[cell]


func _quadratic_weights(offset: float) -> Vector3:
	var left := .5 - offset
	var right := .5 + offset
	return Vector3(.5 * left * left, .75 - offset * offset, .5 * right * right)


func saddle_deck(at: Vector3) -> float:
	if _support.size() > MAX_SUPPORT_CELLS:
		_invalidate()
	var xy := Vector2(at.x, at.z) * SCALE
	var cell := Vector2i(xy.round())
	var x := _quadratic_weights(xy.x - cell.x)
	var z := _quadratic_weights(xy.y - cell.y)
	var sum := 0.
	for i in 3:
		var row := cell + Vector2i(0, i - 1)
		sum += z[i] * x.dot(Vector3(_saddle_cell(row + Vector2i.LEFT), _saddle_cell(row), _saddle_cell(row + Vector2i.RIGHT)))
	return sum


func resident_height(at: Vector3) -> float:
	var point := Vector2(at.x, at.z)
	if _resident_heights.has(point):
		return _resident_heights[point]
	if _resident_heights.size() >= MAX_RESIDENT_SAMPLES:
		_resident_heights.clear()
	var level := height(at) + sample(at)
	_resident_heights[point] = level
	return level


func configure(world: Dictionary, residents: Node3D) -> void:
	# The den is reached through a portal, with no adjoining corridor.
	# Its low front wall can otherwise leave the spell floating over rubble.
	_resident_heights.clear()
	_arenas.clear()
	for room in world.get("vault", []):
		if room.id in ["hound", "belfry"]:
			var size := Vector2(room.w, room.d)
			_arenas.append(Rect2(Vector2(room.x, room.z) - size * .5, size))
	for land in world.get("origins", []):
		grades.append(preload("res://homeland_grade.gd").new(land.id, Vector2(land.x, land.z)))
	residents.elevation = resident_height
	residents._wildlife.elevation = height
	residents._critters.elevation = resident_height
	residents.fellow.elevation = height


func cast_lift(at: Vector3, radius: float) -> float:
	var peak := sample(at)
	for spoke in 8:
		var direction := Vector3.RIGHT.rotated(Vector3.UP, spoke * TAU / 8.)
		peak = maxf(peak, sample(at + direction * (.92 * radius)))
		peak = maxf(peak, sample(at + direction * (.48 * radius)))
	return maxf(0., peak - .035)


func cast_bounds(at: Vector3) -> Vector4:
	for arena in _arenas:
		if arena.has_point(Vector2(at.x, at.z)):
			return Vector4(arena.position.x, arena.position.y, arena.end.x, arena.end.y)
	return Vector4.ZERO


func grade(at: Vector3) -> RefCounted:
	if at.x < -150:
		for bank in grades:
			if absf(bank.center.x - at.x) < 48:
				return bank
	return null


func height(at: Vector3) -> float:
	var bank := grade(at)
	return bank.height(Vector2(at.x, at.z)) if bank else 0.


func pick(origin: Vector3, direction: Vector3) -> Variant:
	var bank := grade(origin)
	return (
		bank.pick(origin, direction)
		if bank
		else Plane(Vector3.UP).intersects_ray(origin, direction)
	)


func add(
	batches: Dictionary, key: Array, mesh: Mesh, transform: Transform3D, transient: bool
) -> Transform3D:
	if not batches.has(key):
		batches[key] = []
	var kind: String = key[0]
	if dressing:
		kind = kind.get_slice("@", 0)
	if kind in DECKS:
		place(mesh, transform, transient)
	var pose: Transform3D = dressing.surface(transform, kind) if dressing else transform
	batches[key].append(pose)
	return pose

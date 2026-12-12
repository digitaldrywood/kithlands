extends RefCounted
## Use sight lines across the main approach. Keep posts and foundations off
## every walkable rectangle including alternate routes and the high districts.
const PASS := {
	"alden": Vector2(12.5, 0),
	"rook": Vector2(25, 12.5),
	"mira": Vector2(-25, -12.5),
	"brin": Vector2(12.5, 0),
	"kest": Vector2(12.5, 0),
	"fenn": Vector2(12.5, 0),
	"vara": Vector2(-24, 35.5),
	"oren": Vector2(24, -12.5),
	"sol": Vector2(-12.5, 24),
}


static func build(region: Node3D, id: String, chapter: Dictionary, houses: Array[Vector2]) -> void:
	preload("res://homeland_passage.gd").new(id).mount(region, id, chapter, houses)
	var road: Vector2 = region.footing.dressing.gradient.normalized()
	var side := Vector2.UP if road.x else Vector2.RIGHT
	var p: Vector2 = chapter.center + PASS[id]
	var lit := Color(region.BIOMES[id][2])
	var tower := _anchor(region, chapter.rooms, houses, p, road, side)
	if tower != Vector2.ZERO:
		houses.append(tower)
		var toward := (p - tower).normalized()
		region.place(id + "Vista", tower.x, tower.y, .91, atan2(toward.x, toward.y))
		var glow := tower + toward * 1.92
		region.lamp(glow.x, glow.y, lit, 2.12, 2.69)
	preload("res://homeland_crosscuts.gd").new(id).mount(region, id, chapter, houses)
	for room in chapter.rooms:
		if not room.key.begins_with("path_"):
			continue
		var r: Rect2 = room.rect
		if minf(r.size.x, r.size.y) >= 10:
			continue
		if (r.size.x > r.size.y) != bool(road.x):
			continue
		var middle := r.get_center()
		if absf((middle - p).dot(road)) > 2.45:
			continue
		for approach in [-1., 1.]:
			var edge: Vector2 = middle + road * (2.56 * approach)
			var normal := side * float(approach)
			var q := edge + normal * (absf(r.size.dot(side)) * .5 + .29)
			if region.distance_to_floor(q, chapter.rooms) < .21 or not _clear(houses, q, 2.84):
				continue
			region.place(id + "Post", q.x, q.y, 1., atan2(-normal.x, -normal.y))
			if middle.distance_squared_to(p) < 8:
				region.lamp(q.x, q.y, lit, 1.17, 1.58)


static func _anchor(
	region: Node3D, rooms: Array, houses: Array[Vector2], p: Vector2, road: Vector2, side: Vector2
) -> Vector2:
	for offset in [
		5.46, 6.63, 7.92, -5.46, -6.63, -7.92, 10.1, -10.1, 11.66, -11.66, 13.55, -13.55
	]:
		for along in [1.04, 0., -1.04, 2., -2., -2.4, 3.1, -3.1]:
			var q: Vector2 = p + road * along + side * offset
			if region.distance_to_floor(q, rooms) >= 2.24 and _clear(houses, q, 4.83):
				return q
	return Vector2.ZERO


static func _clear(houses: Array[Vector2], q: Vector2, gap: float) -> bool:
	for house in houses:
		if q.distance_squared_to(house) < gap * gap:
			return false
	return true

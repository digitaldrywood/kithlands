extends RefCounted
## Clip the server polyline, never draw a straight line from a waypoint across
## impassable terrain. Each pair may cross the inset even with both ends outside.
const GOLD := Color("ffdf76")
const INK := Color("151f27ec")


static func clip(box: Rect2, round_map: bool, p: Vector2, q: Vector2) -> Vector2:
	var d := q - p
	var sq := d.length_squared()
	if sq < .01:
		return Vector2.ZERO
	if round_map:
		var from_center := p - box.get_center()
		var b := from_center.dot(d)
		var delta := b * b - sq * (from_center.length_squared() - box.size.x * box.size.x * .25)
		if delta <= 0:
			return Vector2.ZERO
		var root := sqrt(delta)
		return Vector2(maxf(0., (-b - root) / sq), minf(1., (-b + root) / sq))
	var t := Vector2(0., 1.)
	for axis in 2:
		var lo: float = box.position[axis] - p[axis]
		var hi: float = box.end[axis] - p[axis]
		if absf(d[axis]) < .0001:
			if lo > 0 or hi < 0:
				return Vector2.ZERO
			continue
		var k := lo / d[axis]
		var j := hi / d[axis]
		t.x = maxf(t.x, minf(k, j))
		t.y = minf(t.y, maxf(k, j))
	return t


static func draw(a):
	if a.waypoint != null and a.compass.is_resource_point(a.waypoint):
		return
	_path(a, a.frame.get("path", []), false)
	if a.waypoint != null:
		var dest: Vector2 = a.project(a.waypoint)
		if a.compass._visible(a, dest, 8):
			a.draw_circle(dest, 7, INK, false, 4, true)
			a.draw_circle(dest, 7, a.IVORY, false, 2, true)


static func _path(a, route: Array, spirit_path: bool):
	var box: Rect2 = a.map.grow(-6)
	var previous: Vector2 = a.project(a.center)
	var length := 0.
	var next := 32.
	for step in route:
		var world: Vector2 = a.world_point(step)
		if not spirit_path and a.compass.is_resource_point(world):
			break
		var p: Vector2 = a.project(world)
		var t := clip(box, not a.expanded, previous, p)
		if t.x < t.y:
			var start := previous.lerp(p, t.x)
			var end := previous.lerp(p, t.y)
			a.draw_line(start, end, INK, 5.4, true)
			a.draw_line(start, end, GOLD, 2.6, true)
			var dir := start.direction_to(end)
			var piece := start.distance_to(end)
			while next <= piece + length:
				var at := start + dir * (next - length)
				var left := at - dir * 3.5 + dir.orthogonal() * 4.
				var right := at - dir * 3.5 - dir.orthogonal() * 4.
				var chevron := PackedVector2Array([left, at + dir * 2.5, right])
				a.draw_polyline(chevron, INK, 5.5, true)
				a.draw_polyline(chevron, a.IVORY, 2.7, true)
				next += 52.
			length += piece
		previous = p


static func spirit(a) -> void:
	var info: Dictionary = a.frame.recovery
	var body: Vector2 = a.world_point(info)
	var route: Array = info.get("route", [])
	var radius: Vector2 = (body - a.center).abs() * .5
	for point in route:
		radius = radius.max((a.world_point(point) - a._map_center()).abs())
	var fit: Vector2 = (a.map.size * .5 - Vector2(54, 52)) / radius.max(Vector2.ONE)
	a.factor = minf(12., minf(fit.x, fit.y))
	a.draw_rect(Rect2(Vector2.ZERO, a.size), Color("07111abe"))
	a.draw_rect(a.window, a.INK)
	a.draw_rect(a.window.grow(-2), a.AQUA, false, 1.5)
	a._backdrop()
	a.fog.draw(a)
	a.draw_rect(a.map, Color("477279"), false, 1.5)
	_path(a, route, true)
	var here: Vector2 = a.project(a.center)
	var there: Vector2 = a.project(body)
	var near: bool = here.distance_to(there) < 82.
	a.draw_circle(there, 17, INK, true, -1, true)
	a.draw_circle(there, 16, GOLD, false, 2., true)
	a.draw_line(there - Vector2.UP * 9, there + Vector2.UP * 9, GOLD, 4., true)
	a.draw_line(there - Vector2.RIGHT * 9, there + Vector2.RIGHT * 9, GOLD, 4., true)
	a._caption(there + Vector2(0, -23), "Your body", 16, GOLD)
	if not info.can_reclaim:
		a.compass.icon(a, "leader", here, 27)
		a._caption(here + Vector2(0, 34 if not near or here.y >= there.y else -22), "You", 16, a.AQUA)
	a._caption(a.window.position + Vector2(a.window.size.x * .5, 38), "Spirit walk", 23, a.IVORY)
	a._caption(a.close.get_center() + Vector2(0, 8), "×", 28, a.AQUA)
	var footer := "Reclaim body" if info.can_reclaim else "Walk to body   ·   %d m" % ceili(info.get("distance", body.distance_to(a.center)))
	a._caption(Vector2(a.map.get_center().x, a.map.end.y + 35), footer, 18, a.AQUA)

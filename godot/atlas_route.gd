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
	var box: Rect2 = a.map.grow(-6)
	var previous: Vector2 = a.project(a.center)
	var length := 0.
	var next := 32.
	for step in a.frame.get("path", []):
		var world: Vector2 = a.world_point(step)
		if a.compass.is_resource_point(world):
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
	if a.waypoint != null:
		var dest: Vector2 = a.project(a.waypoint)
		if a.compass._visible(a, dest, 8):
			a.draw_circle(dest, 7, INK, false, 4, true)
			a.draw_circle(dest, 7, a.IVORY, false, 2, true)

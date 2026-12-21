extends RefCounted


static func draw(sheet: CanvasItem, r: Rect2, fraction: float, rim: Color) -> void:
	var c := r.get_center()
	# Walk the square's perimeter. A full turn would revisit the first point
	# and create a self-intersecting fan during the first cooldown frame.
	var shade := Color("050711cf")
	var edge := Vector2(c.x, r.position.y)
	if fraction >= .9999:
		sheet.draw_rect(r, shade)
	elif fraction > .0001:
		var points := sector(r, fraction)
		sheet.draw_colored_polygon(points, shade)
		edge = points[-1]
	sheet.draw_line(c, edge, rim, 1.5, true)


static func sector(r: Rect2, fraction: float) -> PackedVector2Array:
	var c := r.get_center()
	var edge := Vector2(c.x, r.position.y)
	var turn := Vector2.UP.rotated(TAU * fraction)
	var stop := c + turn * (r.size * .5 / maxf(absf(turn.x), absf(turn.y)))
	var points := PackedVector2Array([c, edge])
	var corners := [
		Vector2(r.end.x, r.position.y), r.end, Vector2(r.position.x, r.end.y), r.position
	]
	for i in 4:
		if fraction <= .125 + .25 * i:
			break
		points.append(corners[i])
	if stop.distance_squared_to(points[-1]) > .000001:
		points.append(stop)
	return points

extends RefCounted
## Label the active pin first. Trail tiles share a chapter name and aren't landmarks.


static func draw(chart, used: Array[Rect2]) -> void:
	var focused_name := ""
	for pin in chart.pins:
		if pin.site.id == chart.compass.target_id:
			var label: String = pin.site.name if chart.service else "Objective"
			_place(chart, used, pin.at, label, chart.GOLD, true)
	for pin in chart.pins:
		if pin.site.id == chart.landmark_id:
			focused_name = pin.site.name
			_place(chart, used, pin.at, focused_name, chart.AQUA, true)
	# Reserve both named walks before fitting the decorative district text.
	var areas: Array = chart.world.areas
	for i in areas.size():
		var area: Dictionary = areas[i]
		if area.get("story") != chart.story.id or not area.get("trail_label"):
			continue
		var stop := approach(areas, i)
		if (
			not stop.is_empty()
			and chart.fog.scouted(chart.world_point(area))
			and chart.fog.known(chart.world_point(stop))
		):
			_trail(chart, used, stop)
	for area in areas:
		if area.get("story") != chart.story.id or area.name == chart.story.name or area.name == focused_name:
			continue
		var id: String = area.id
		if not (
			"_terrace_" in id
			or "_landing_" in id
			or id.ends_with("_hall")
			or id.ends_with("_gallery")
		):
			continue
		var point: Vector2 = chart.project(chart.world_point(area))
		if chart.map.has_point(point) and chart.fog.known(chart.world_point(area)):
			_place(chart, used, point, area.name, chart.IVORY, false)


# Named landings share a center with a gathering site. Walk to the
# preceding stretch of road instead, without issuing a site interaction.
static func approach(areas: Array, i: int) -> Dictionary:
	var label: Dictionary = areas[i]
	var at := Vector2(label.x, label.z)
	for j in range(i - 1, -1, -1):
		var tile: Dictionary = areas[j]
		if tile.get("story") != label.story or tile.name != label.name:
			break
		if at.distance_to(Vector2(tile.x, tile.z)) >= 5.:
			return {"id": "@trail", "name": label.name, "x": tile.x, "z": tile.z}
	return {}


# Keep the road visible between the two trail buttons, even in portrait.
static func _trail(chart, used: Array[Rect2], stop: Dictionary) -> void:
	var at: Vector2 = chart.project(chart.world_point(stop))
	var edge: Rect2 = chart.map.grow(-9)
	if not edge.has_point(at):
		return
	var right := at.x > edge.get_center().x
	var width := ThemeDB.fallback_font.get_string_size(stop.name, HORIZONTAL_ALIGNMENT_LEFT, -1, 14).x + 42.
	var dim := Vector2(minf(width, edge.size.x * .46), 38. if chart.portrait else 34.)
	var x := edge.end.x - dim.x if right else edge.position.x
	for dy in [0, -32, 32, -64, 64, -96, 96]:
		var y := clampf(at.y + dy - dim.y * .5, edge.position.y, edge.end.y - dim.y)
		var box := Rect2(Vector2(x, y), dim)
		if used.any(func(other): return other.intersects(box.grow(3.))):
			continue
		used.append(box)
		chart.shortcuts[box] = stop
		var hot := box.has_point(chart.mouse)
		var p := box.get_center()
		var end := Vector2(box.position.x if right else box.end.x, p.y)
		chart.draw_line(at, end, chart.INK, 3., true)
		chart.draw_line(at, end, chart.AQUA, 1.5, true)
		chart.draw_circle(at, 4., chart.INK)
		chart.draw_circle(at, 2.5, chart.AQUA)
		chart.draw_rect(box, Color("224948") if hot else Color("102c30"))
		chart.draw_rect(box, chart.IVORY if hot else chart.AQUA, false, 1.5)
		var arrow := Vector2(box.position.x + 15, p.y)
		for dx in [-3., 3.]:
			var q := arrow + Vector2(dx, 0.)
			var chevron := PackedVector2Array([q - Vector2(3, 5), q + Vector2(2, 0), q - Vector2(3, -5)])
			chart.draw_polyline(chevron, chart.AQUA, 2., true)
		var pt := clampi(floori(14. * (dim.x - 42.) / (width - 42.)), 10, 14)
		chart._caption(p + Vector2(11., 5.), stop.name, pt, chart.AQUA)
		return


static func _place(
	chart, used: Array[Rect2], at: Vector2, word: String, color: Color, active: bool
):
	var font := ThemeDB.fallback_font
	var size := 16 if active else 14
	var width := font.get_string_size(word, HORIZONTAL_ALIGNMENT_LEFT, -1, size).x + 12
	var inset: Rect2 = chart.map.grow(-5)
	for dy in [31, -31, 47, -47, 0, 62, -62]:
		var p := at + Vector2(0, dy)
		p.x = clampf(p.x, inset.position.x + width * .5, inset.end.x - width * .5)
		var box := Rect2(p - Vector2(width * .5, 12), Vector2(width, 24))
		if not inset.encloses(box) or used.any(func(other): return other.intersects(box)):
			continue
		used.append(box)
		chart._caption(p + Vector2.DOWN * 5, word, size, color, 5)
		return

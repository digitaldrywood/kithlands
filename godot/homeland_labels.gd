extends RefCounted
## Label the active pin first. Trail tiles share a chapter name and aren't landmarks.


static func draw(chart, used: Array[Rect2]) -> void:
	for pin in chart.pins:
		if pin.site.id == chart.compass.target_id:
			_place(chart, used, pin.at, "Objective", chart.GOLD, true)
	for area in chart.world.areas:
		if area.get("story") != chart.story.id or area.name == chart.story.name:
			continue
		var id: String = area.id
		if not (
			"_terrace_" in id
			or "_landing_" in id
			or area.get("trail_label", false)
			or id.ends_with("_hall")
			or id.ends_with("_gallery")
		):
			continue
		var point: Vector2 = chart.project(chart.world_point(area))
		if chart.map.has_point(point):
			_place(chart, used, point, area.name, chart.IVORY, false)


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

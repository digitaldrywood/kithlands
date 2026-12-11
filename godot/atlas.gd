extends Control
## Navigation overlay projected in the same orientation as the play camera.
signal destination(point: Vector2)
const GOLD := Color("efcc87")
const TEAL := Color("36554f")
const SCALE := 3.45
const COMPASS := -0.361
var world: Dictionary = {}
var frame: Dictionary = {}
var center := Vector2.ZERO
var expanded := false
var heading := ""
var waypoint: Variant = null
var factor := SCALE
var mouse := Vector2.ZERO
var hover := ""


func _ready() -> void:
	mouse_filter = Control.MOUSE_FILTER_STOP
	focus_mode = Control.FOCUS_NONE
	get_viewport().size_changed.connect(layout)
	layout()


func layout() -> void:
	var screen := get_viewport_rect().size
	var edge := minf(screen.x - 50, screen.y - 72) if expanded else 170.0
	size = Vector2.ONE * edge
	position = (screen - size) / 2 if expanded else Vector2(screen.x - edge - 17, 12)
	factor = edge / 162.0 if expanded else SCALE
	queue_redraw()


func toggle() -> void:
	expanded = not expanded
	layout()


func world_point(obj: Dictionary) -> Vector2:
	return Vector2(obj.x, obj.z)


func origin() -> Vector2:
	return Vector2(252, 0) if center.x > 150 else Vector2.ZERO


func project(p: Vector2) -> Vector2:
	if expanded:
		return size / 2 + (p - origin()) * factor
	return size / 2 + (p - center).rotated(COMPASS) * factor


func update_state(data: Dictionary) -> void:
	frame = data
	var old_zone := origin()
	center = world_point(data.party[int(data.leader)])
	if old_zone != origin():
		waypoint = null
	heading = ""
	for area in world.areas:
		if (
			(world_point(area) - center).abs().x <= area.w / 2
			and absf(area.z - center.y) <= area.d / 2
		):
			heading = area.name
			break
	if waypoint != null and center.distance_to(waypoint) < 0.85:
		waypoint = null
	queue_redraw()


func _gui_input(event: InputEvent) -> void:
	if event is InputEventMouseMotion:
		mouse = event.position
	if event is InputEventMouseButton and event.pressed:
		if event.button_index == MOUSE_BUTTON_RIGHT or not expanded:
			toggle()
		elif event.button_index == MOUSE_BUTTON_LEFT:
			var pos: Vector2 = (event.position - size / 2) / factor + origin()
			for site in world.sites:
				if event.position.distance_to(project(world_point(site))) < 9:
					pos = world_point(site)
					break
			destination.emit(pos)
			toggle()
		accept_event()


func caption(at: Vector2, word: String, font_size: int, color: Color) -> void:
	var font := ThemeDB.fallback_font
	var p := (
		at - Vector2(font.get_string_size(word, HORIZONTAL_ALIGNMENT_LEFT, -1, font_size).x / 2, 0)
	)
	draw_string_outline(font, p, word, HORIZONTAL_ALIGNMENT_LEFT, -1, font_size, 5, Color("101418"))
	draw_string(font, p, word, HORIZONTAL_ALIGNMENT_LEFT, -1, font_size, color)


func _draw() -> void:
	if frame.is_empty():
		return
	var mid := size / 2
	var box := Rect2(Vector2.ZERO, size)
	draw_rect(box, Color("091719ed"))
	# Clip paths to the panel manually; the title and legend still extend outside.
	for area in world.areas:
		var origin := world_point(area)
		var half := Vector2(area.w, area.d) * 0.5
		var poly := PackedVector2Array()
		for corner in [Vector2(-1, -1), Vector2(1, -1), Vector2(1, 1), Vector2(-1, 1)]:
			poly.append(project(origin + corner * half))
		for part in Geometry2D.intersect_polygons(
			poly, PackedVector2Array([Vector2.ZERO, Vector2(size.x, 0), size, Vector2(0, size.y)])
		):
			if part.size() >= 3:
				draw_colored_polygon(part, TEAL)
	for block in world.blocks:
		var spot := project(world_point(block))
		if box.grow(-6).has_point(spot):
			draw_circle(spot, clampf(block.w * factor * 0.35, 2, 6), Color("122726"))
	hover = ""
	for site in world.sites:
		var p := project(world_point(site))
		if not box.grow(-4).has_point(p):
			continue
		var color := GOLD
		if site.kind in ["gather", "herbs", "mine", "plant", "fish"]:
			color = Color("80d9ab")
		if site.kind == "dungeon":
			color = Color("cc9eff")
		var r := 5 if expanded else 3
		draw_colored_polygon(
			PackedVector2Array(
				[
					p + Vector2.UP * r,
					p + Vector2.RIGHT * r,
					p + Vector2.DOWN * r,
					p + Vector2.LEFT * r
				]
			),
			color
		)
		if mouse.distance_to(p) < 10:
			hover = site.name
		if expanded and site.kind in ["sigil", "dungeon", "rest", "npc", "fish"]:
			caption(p + Vector2(0, -9), site.name, 13, color)
	for foe in frame.enemies:
		var p := project(world_point(foe))
		if foe.hp > 0 and box.grow(-4).has_point(p):
			draw_circle(p, 3.5, Color("ff7159"))
	if waypoint != null:
		var end := project(waypoint)
		if not expanded:
			var rel := end - mid
			end = mid + rel * minf(1, 78 / maxf(1, maxf(absf(rel.x), absf(rel.y))))
		draw_arc(end, 6, 0, TAU, 20, GOLD, 2)
	for actor in frame.party:
		draw_circle(project(world_point(actor)), 4, Color("b3f4ff"))
	draw_circle(project(center), 5, Color.WHITE)
	draw_rect(box, GOLD, false, 1.5)
	if expanded:
		caption(
			Vector2(mid.x, 23), "SUNKEN VAULT" if center.x > 150 else "KINGFISHER VALE", 18, GOLD
		)
		caption(
			Vector2(mid.x, size.y - 11),
			hover if hover else "Click to travel    ·    M to close",
			15,
			GOLD
		)
	else:
		caption(mid + Vector2.UP.rotated(COMPASS) * 72, "N", 12, GOLD)
		caption(Vector2(mid.x, 190), heading if heading else "Kingfisher Vale", 15, GOLD)

extends Control
## Two projections of the same server map. Only cosmetic discoveries live here.
signal destination(point: Vector2)
signal interact(id: String)

const DISTRICTS := {
	"reef": Color("30a6b9"),
	"grove": Color("76ae60"),
	"ember": Color("ce6240"),
	"archive": Color("9783c1"),
	"delta": Color("f2b473")
}

const GOLD := Color("eac17b")
const INK := Color("101c21")
const IVORY := Color("ffedc8")
const AQUA := Color("82e5e0")
const COMPASS := -0.361
const TITLE_AREAS := [
	"apiary",
	"village",
	"hermit",
	"farm",
	"mine",
	"academy",
	"fort",
	"altar",
	"glen",
	"tomb",
	"lowland",
	"moors",
	"mill",
	"wild",
	"vault"
]
# Outside shade, highlight, pathway and clearing for each chart.
const PARCHMENTS := {
	"alden": ["123c4b", "3d8193", "bea265", "617d48"],
	"rook": ["4d1723", "e46124", "a76339", "482d38"],
	"mira": ["1c4332", "548751", "d8ae7b", "8d9f53"],
	"brin": ["252732", "514e65", "b9a69d", "726661"],
	"kest": ["0c362e", "426447", "b9925a", "4e6d45"],
	"fenn": ["072e50", "157b88", "c1b177", "5b9495"],
	"vara": ["374765", "729bc3", "b7cfe1", "8497b5"],
	"oren": ["163d37", "356e68", "ae774b", "758342"],
	"sol": ["402d44", "487e87", "d2a459", "937456"]
}
var world: Dictionary = {}
var frame: Dictionary = {}
var center := Vector2.ZERO
var wide_chart := false
var chart_switch := Rect2()
var expanded := false
var mini_scale := 1.0
var portrait := false
var heading := ""
var waypoint: Variant = null
var factor := 4.0
var mouse := Vector2.ZERO
var map := Rect2()
var window := Rect2()
var story: Dictionary = {}
var expedition: Dictionary = {}
var sketches: Array[Vector3] = []
var terrain: Dictionary = {}
var pins: Array[Dictionary] = []
var found: Dictionary = {}
var shortcuts: Dictionary = {}
var close := Rect2()
var hover: Dictionary = {}
var tracked: Dictionary = {}
var compass := preload("res://wayfinder.gd").new()
var options := preload("res://compass_options.gd").new()


func _ready() -> void:
	add_child(options)
	options.changed.connect(queue_redraw)
	mouse_filter = Control.MOUSE_FILTER_STOP
	focus_mode = Control.FOCUS_NONE
	get_viewport().size_changed.connect(layout)
	layout()


func layout() -> void:
	options.hide()
	var screen := get_viewport_rect().size
	portrait = expanded and screen.y > screen.x * 1.18
	scale = Vector2.ONE * (1.8 if portrait else 1.0)
	if portrait:
		size = screen / scale
		position = Vector2.ZERO
		var w := minf(size.x - 28, (size.y - 390) * 1.12)
		var h := (w - 20) / 1.12
		var dim := Vector2(w, h + 365)
		window = Rect2(((size - dim) * 0.5).round(), dim.round())
		map = Rect2(window.position + Vector2(10, 79), Vector2(w - 20, h))
	elif expanded:
		size = screen
		position = Vector2.ZERO
		var h := minf(screen.y - 44, minf((screen.x - 260) / 1.135, 920))
		var dimensions := Vector2(h * 1.135 + 230, h)
		window = Rect2(((screen - dimensions) / 2).round(), dimensions.round())
		map = Rect2(window.position + Vector2(10, 10), window.size - Vector2(240, 20))
	else:
		size = Vector2(320 if screen.y > screen.x * 1.25 else 200, 220)
		scale = Vector2.ONE * mini_scale
		position = Vector2(screen.x - size.x * mini_scale - 16, 13)
		window = Rect2(Vector2.ZERO, size)
		map = Rect2(18, 18, 164, 164)
	queue_redraw()


func toggle() -> void:
	expanded = not expanded
	wide_chart = false
	chart_switch = Rect2()
	hover = {}
	layout()
	mouse = get_local_mouse_position()


func world_point(obj: Dictionary) -> Vector2:
	return Vector2(obj.x, obj.z)


func _in_frontier(p: Vector2) -> bool:
	var frontier = world.get("frontier")
	if not frontier or not frontier.get("w", 0):
		return false
	var d: Vector2 = (p - world_point(frontier)).abs()
	return d.x <= frontier.w * 0.5 and d.y <= frontier.d * 0.5


func _dungeon(at: Vector2) -> String:
	if at.x > 310:
		return "Amber Court"
	return "Ninth Lock" if at.x > 150 and at.y < -75 else "Sunken Vault"


func _on_layer(site: Dictionary) -> bool:
	if site.get("wild", false) or expedition.get("id") == "wild":
		return (
			site.get("wild", false)
			and expedition.get("id") == "wild"
			and site.kind != "secret"
			and site.id in frame.available
		)
	if expedition:
		return site.kind == "frontier" or _in_frontier(world_point(site))
	if site.kind == "frontier":
		return false
	if story:
		return site.get("story", "") == story.id
	if site.x > 150 or center.x > 150:
		return site.x > 150 and center.x > 150 and _dungeon(world_point(site)) == _dungeon(center)
	return not site.get("story", "") and (site.x > 150) == (center.x > 150)


func _span() -> float:
	return maxf(expedition.w, expedition.d) * 1.4 if expedition else 192.0


func origin() -> Vector2:
	if expedition:
		return world_point(expedition)
	if not story.is_empty():
		return world_point(story) + Vector2(0, story.get("offset", 0))
	if center.x > 310:
		return Vector2(350, -10)
	if _dungeon(center) == "Ninth Lock":
		return Vector2(246, -150)
	return Vector2(252, 0) if center.x > 150 else Vector2.ZERO


func project(p: Vector2) -> Vector2:
	if expanded:
		return map.get_center() + (p - origin()) * factor
	return map.get_center() + (p - center).rotated(COMPASS) * factor


func unproject(p: Vector2) -> Vector2:
	var delta := (p - map.get_center()) / factor
	return origin() + delta if expanded else center + delta.rotated(-COMPASS)


func _wild_chart() -> Dictionary:
	return world.wilderness if wide_chart else _district_at(center.y)


func _district_at(z: float) -> Dictionary:
	for sheet in world.wilderness.get("charts", []):
		if z <= sheet.south:
			return sheet
	return world.wilderness


func _switch_at(box: Rect2) -> void:
	chart_switch = box
	draw_rect(box, Color("49534b") if box.has_point(mouse) else Color("283e47"))
	draw_rect(box, GOLD, false, 1.2)
	_caption(
		box.get_center() + Vector2.DOWN * 6,
		"Local map" if wide_chart else "All Far Roads",
		18 if portrait else 15,
		GOLD
	)


func update_state(data: Dictionary) -> void:
	frame = data
	options.permission(data.get("can_track_enemies", false))
	options.surveys(data)
	var old := origin()
	center = world_point(data.party[int(data.leader)])
	story = {}
	expedition = world.frontier if _in_frontier(center) else {}
	if (
		world.has("wilderness")
		and absf(center.y - world.wilderness.z) < world.wilderness.d / 2
		and absf(center.x - world.wilderness.x) < world.wilderness.w / 2
	):
		expedition = _wild_chart()
	for section in world.get("origins", []):
		if absf(center.x - section.x) < 48:
			story = section
			break
	if old != origin():
		sketches.clear()
		waypoint = null
	heading = expedition.get("name", "")
	for area in world.areas:
		var d := (world_point(area) - center).abs()
		if d.x <= area.w * 0.5 and d.y <= area.d * 0.5:
			heading = area.name
			break
	for site in world.sites:
		if site.kind == "chest" and center.distance_to(world_point(site)) < 10:
			found[site.id] = true
	if waypoint != null and center.distance_to(waypoint) < 0.85:
		waypoint = null
	queue_redraw()


func _hit(p: Vector2) -> Dictionary:
	for box: Rect2 in shortcuts:
		if box.has_point(p):
			return shortcuts[box]
	var pick: Dictionary = {}
	var best := 21.0 if portrait else 13.0
	for pin in pins:
		var d := p.distance_to(pin.at)
		if d < best:
			pick = pin.site
			best = d
	return pick


func _gui_input(event: InputEvent) -> void:
	if event is InputEventMouseMotion:
		mouse = event.position
		if expanded:
			queue_redraw()
	if event is InputEventMouseButton and event.pressed:
		if compass.menu.has_point(event.position):
			options.display()
		elif event.button_index == MOUSE_BUTTON_RIGHT or not expanded:
			toggle()
		elif event.button_index == MOUSE_BUTTON_LEFT:
			var p: Vector2 = event.position
			var selected := _hit(p)
			if close.has_point(p) or not window.has_point(p):
				toggle()
			elif expedition.get("id") == "wild" and chart_switch.has_point(p):
				wide_chart = not wide_chart
				expedition = _wild_chart()
				queue_redraw()
			elif not selected.is_empty():
				waypoint = world_point(selected)
				interact.emit(selected.id)
				toggle()
			elif (
				map.has_point(p)
				and not compass.in_region(p)
				and not compass.is_resource_point(unproject(p))
			):
				destination.emit(unproject(p))
				toggle()
		accept_event()


# A small painted relief generated once per layer. The exact floor mask is sampled
# before shading, keeping branches and crossings aligned with the navmesh.
func _relief() -> ImageTexture:
	const N := 384
	var below := center.x > 150 and expedition.is_empty()
	var millriver := not below and story.is_empty() and expedition.is_empty()
	var mask := Image.create_empty(N, N, false, Image.FORMAT_L8)
	var tint := Image.create_empty(N, N, false, Image.FORMAT_RGB8)
	var density := N / _span()
	for area in world.areas:
		if story and area.get("story", "") != story.id:
			continue
		if below and _dungeon(world_point(area)) != _dungeon(center):
			continue
		if (
			area.get("wild" if expedition.get("id") == "wild" else "frontier", false)
			== expedition.is_empty()
		):
			continue
		var extent := Vector2(area.w, area.d)
		var corner := (world_point(area) - origin() - extent * 0.5) * density + Vector2.ONE * N / 2
		var r := Rect2i(corner.round(), (extent * density).round())
		r = r.intersection(Rect2i(0, 0, N, N))
		if r.has_area():
			mask.fill_rect(r, Color.WHITE)
			if expedition:
				tint.fill_rect(r, DISTRICTS.get(area.get("district", ""), Color("e3b978")))
	# Blur a second shoreline, keeping narrow paths in the original mask.
	var coast := mask.duplicate() as Image
	coast.resize(64, 64, Image.INTERPOLATE_TRILINEAR)
	coast.resize(N, N, Image.INTERPOLATE_CUBIC)
	var noise := FastNoiseLite.new()
	noise.seed = 432
	noise.frequency = 0.045
	var layer := Image.create_empty(N, N, false, Image.FORMAT_RGB8)
	var forest := Color("193b36") if not below else Color("0e2232")
	var bright := Color("4c6651") if not below else Color("163a4c")
	var field := Color("a8905c") if not below else Color("556e78")
	var clearing := Color("5b7d54") if not below else Color("31536c")
	if story and PARCHMENTS.has(story.id):
		var colors: Array = PARCHMENTS[story.id]
		forest = Color(colors[0])
		bright = Color(colors[1])
		field = Color(colors[2])
		clearing = Color(colors[3])
	if expedition:
		forest = Color("0c2535")
		bright = Color("205365")
	var river := Color("327580")
	for j in N:
		for i in N:
			var n := noise.get_noise_2d(i, j)
			var delta := Vector2(i - N / 2, j - N / 2) / density
			var color := forest.lerp(bright, clampf(0.47 + n, 0, 1))
			var land := mask.get_pixel(i, j).r
			var level := land
			var margin := 0.0
			if not below:
				var x := clampi(i + roundi(n * 4), 0, N - 1)
				var y := clampi(j + roundi(noise.get_noise_2d(j, i) * 4), 0, N - 1)
				margin = coast.get_pixel(x, y).r
				level = maxf(land * 0.50, smoothstep(0.30, 0.61, margin))
			if level > 0.0:
				var dirt := field.lerp(clearing, clampf(0.51 + n * 0.84, 0, 1))
				if expedition and land > 0:
					dirt = tint.get_pixel(i, j)
				color = color.lerp(dirt, level)
			elif millriver and delta.x - delta.y > 52:
				color = color.lerp(Color("725e5c"), 0.62 + n * 0.17)
			if not below:
				# Double ink line where the painted bank meets the dark ground.
				if margin > 0.12 and margin < 0.58:
					var ink := Color("102430") if margin < 0.35 else Color("ffdda0")
					color = color.lerp(ink, 0.44 if margin < 0.35 else 0.59)
				elif margin <= 0.12 and land == 0.0:
					var hill := noise.get_noise_2d(i * 0.41, j * 0.41)
					var contour := absf(fposmod(hill * 6.0, 1.0) - 0.5)
					var weight := 1.0 - smoothstep(0.0, 0.09, contour)
					color = color.lerp(Color("e7d59e"), weight * 0.18)
			if millriver and absf(delta.x) < 1.9:
				color = river.lerp(Color("6bc2bd"), 0.48 if absf(delta.x) > 1.4 else n * 0.51)
			layer.set_pixel(
				i, j, color * (0.97 + n * 0.31 + noise.get_noise_2d(i * 11, j * 11) * 0.14)
			)
	return ImageTexture.create_from_image(layer)


func _backdrop() -> void:
	if not terrain.has(origin()):
		terrain[origin()] = _relief()
	var pts := PackedVector2Array(
		[
			map.position,
			Vector2(map.end.x, map.position.y),
			map.end,
			Vector2(map.position.x, map.end.y)
		]
	)
	if not expanded:
		pts.clear()
		for i in 72:
			pts.append(map.get_center() + Vector2.from_angle(TAU * i / 72) * 83)
	var uv := PackedVector2Array()
	for pt in pts:
		uv.append((unproject(pt) - origin()) / _span() + Vector2.ONE * 0.5)
	var opacity := 1.0 if expanded else options.opacity
	draw_colored_polygon(pts, Color(Color.WHITE, opacity), uv, terrain[origin()])
	if opacity == 0:
		return
	if expedition:
		if expanded:
			_roads()
		return
	if center.x > 150:
		if expanded:
			for area in world.vault:
				if _dungeon(world_point(area)) != _dungeon(center):
					continue
				var extent := Vector2(area.w, area.d) * factor
				draw_rect(
					Rect2(project(world_point(area)) - extent / 2, extent),
					Color("96b5b487"),
					false,
					1.25
				)
		return
	if expanded:
		_woodlands()
		_roads()
	else:
		for block in world.blocks:
			var p := project(world_point(block))
			if p.distance_to(map.get_center()) < 72:
				draw_circle(p, clampf(block.w * 0.98, 2, 8), Color(Color("27352e"), opacity))
	for z in [-36, 0, 36]:
		var p := project(Vector2(0, z))
		if map.grow(-14).has_point(p) and (expanded or p.distance_to(map.get_center()) < 63):
			var axis := Vector2.RIGHT.rotated(0 if expanded else COMPASS)
			draw_line(p - axis * 2.6 * factor, p + axis * 2.6 * factor, Color(INK, opacity), 8)
			draw_line(p - axis * 2.6 * factor, p + axis * 2.6 * factor, Color(GOLD, opacity), 5)


func _roads() -> void:
	# Link the centres of adjacent clearings through their shared openings.
	var zones: Array = []
	for area in world.areas:
		if expedition:
			if not area.get("wild" if expedition.get("id") == "wild" else "frontier", false):
				continue
		elif area.get("wild") or area.get("story", "") != story.get("id", "") or area.x > 150:
			continue
		var extent := Vector2(area.w, area.d)
		zones.append(Rect2(world_point(area) - extent / 2, extent))
	for i in zones.size():
		var a: Rect2 = zones[i]
		for j in i:
			var b: Rect2 = zones[j]
			if not a.intersects(b, true):
				continue
			var join := a.grow(0.02).intersection(b.grow(0.02)).get_center()
			for zone: Rect2 in [a, b]:
				var start := project(zone.get_center())
				var end := project(join)
				if not map.has_point(start) or not map.has_point(end):
					continue
				var mid := (start + end) / 2 + (start - end).orthogonal() * 0.09
				draw_polyline(
					PackedVector2Array([start, mid, end]),
					Color("dbba79c0"),
					maxf(1.6, factor * 0.52),
					true
				)


func _sketch() -> void:
	var scale_factor := 0.59 if story else 1.0
	var rng := RandomNumberGenerator.new()
	rng.seed = 584
	var bounds: Array[Rect2] = []
	for area in world.areas:
		if area.get("story", "") != story.get("id", "") or area.x > 150:
			continue
		var extent := Vector2(area.w, area.d)
		bounds.append(Rect2(world_point(area) - extent / 2, extent).grow(0.6))
	for i in 870 if not story else 470:
		var p := (
			origin() + Vector2(rng.randf_range(-75, 75), rng.randf_range(-65, 65)) * scale_factor
		)
		if absf(p.x) < 3.5:
			continue
		var covered := false
		for rect in bounds:
			if rect.has_point(p):
				covered = true
				break
		if covered:
			continue
		sketches.append(Vector3(p.x, p.y, rng.randf_range(0.92, 1.95) * scale_factor))


func _woodlands() -> void:
	if sketches.is_empty():
		_sketch()
	var culture: String = story.get("id", "")
	for item in sketches:
		var p := Vector2(item.x, item.y)
		var peak: bool = p.x - p.y > 50 or culture in ["brin", "rook", "vara"]
		var q := project(p)
		var s := factor * item.z * (1.55 if peak else 1.0)
		if not map.grow(-s * 2).has_point(q):
			continue
		if culture in ["alden", "sol"] or (culture == "fenn" and item.z < 0.94):
			if culture != "fenn" and item.z < 0.85:
				continue
			var line := PackedVector2Array()
			for k in 9:
				line.append(q + Vector2(s * (k - 4) * 0.27, sin(PI * k * 0.5) * s * 0.21))
			draw_polyline(line, Color("80dad8ad"), 1, true)
			continue
		if culture == "fenn":
			for offset in [-1, 1]:
				var twig := q + Vector2(offset * 0.57, -1.07) * s
				var coral := Color("e99874") if offset == 1 else Color("c284c6")
				draw_line(q, twig, coral, 1.5, true)
				draw_line(twig, twig - Vector2(0, 0.65 * s), coral, 1.6, true)
				draw_line(twig, twig + Vector2(offset * s * 0.51, -0.16 * s), coral, 1.4, true)
			continue
		if culture in ["mira", "oren"]:
			draw_line(q, q - Vector2(0, s * 0.81), Color("49332b"), 1.6)
			draw_circle(q - Vector2(0, s * 0.91), s * 0.74, Color("283e34"))
			draw_circle(
				q - Vector2(s * 0.23, s * 1.14),
				s * 0.56,
				Color("d88796" if culture == "mira" else "8da863")
			)
			continue
		var w := s * (1.17 if peak else 0.64)
		var left := q - Vector2(w, 0)
		var right := q + Vector2(w, 0)
		var tip := q - Vector2(0, s * 1.82)
		draw_colored_polygon(
			PackedVector2Array([left, right, tip]), Color("323342") if peak else Color("122f2a")
		)
		draw_colored_polygon(
			PackedVector2Array([left, q, tip]), Color("98917c") if peak else Color("678155")
		)
		if peak:
			draw_colored_polygon(
				PackedVector2Array(
					[tip.lerp(left, 0.36), tip.lerp(q, 0.28), tip.lerp(right, 0.4), tip]
				),
				Color("ffc147" if culture == "rook" else "e1dcc9")
			)


func _badge(kind: String) -> String:
	if kind in ["npc", "merchant", "recruit", "rescue", "escort"]:
		return "folk"
	if (
		kind
		in ["flower", "ore", "gather", "herbs", "mine", "plant", "fish", "trail", "boss", "watch"]
	):
		return "quest"
	if (
		kind
		in [
			"gate",
			"Arch",
			"Skiff",
			"altar",
			"dungeon",
			"sigil",
			"dial",
			"exit",
			"return",
			"crossing",
			"bridge",
			"signal"
		]
	):
		return "portal"
	if kind in ["chest", "treasure", "salvage", "archive"]:
		return "chest"
	return "house"


func _diamond(p: Vector2, r: float, c: Color) -> void:
	draw_colored_polygon(
		PackedVector2Array(
			[p + Vector2.UP * r, p + Vector2.RIGHT * r, p + Vector2.DOWN * r, p + Vector2.LEFT * r]
		),
		c
	)


func _symbol(p: Vector2, kind: String) -> void:
	compass.icon(self, kind, p, 23)


func _arrange() -> void:
	pins.clear()
	shortcuts.clear()
	for site in world.sites:
		if not _on_layer(site) or compass.resource(site):
			continue
		var pos := project(world_point(site))
		if not map.grow(-5).has_point(pos) or (site.kind == "chest" and not found.has(site.id)):
			continue
		var candidate := pos
		var free := false
		for k in 140:
			if k > 0:
				candidate = pos + Vector2.from_angle(k * 2.4) * sqrt(k) * 6.5
			if not map.grow(-12).has_point(candidate):
				free = false
				continue
			free = true
			for marker in compass.destinations:
				if marker.distance_to(candidate) < 23:
					free = false
					break
			for pin in pins:
				if candidate.distance_to(pin.at) < 24:
					free = false
					break
			if free:
				break
		if not free:
			continue
		pins.append({"site": site, "at": candidate})
		draw_line(pos, candidate, Color("f9de9fbd"), 1.3, true)


func _caption(at: Vector2, word: String, pt: int, c: Color, outline: int = 4) -> void:
	var font := ThemeDB.fallback_font
	var limit := 196 if at.x > map.end.x or not expanded else 260
	if portrait and at.y > map.end.y:
		limit = window.size.x - 34
	while pt > 10 and font.get_string_size(word, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > limit:
		pt -= 1
	var p := (
		(at - Vector2(font.get_string_size(word, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x / 2, 0))
		. round()
	)
	if outline:
		draw_string_outline(
			font,
			p,
			word,
			HORIZONTAL_ALIGNMENT_LEFT,
			-1,
			pt,
			outline,
			Color("10161d"),
			3,
			TextServer.DIRECTION_AUTO,
			TextServer.ORIENTATION_HORIZONTAL,
			1.5 if portrait else 0.0
		)
	draw_string(
		font,
		p,
		word,
		HORIZONTAL_ALIGNMENT_LEFT,
		-1,
		pt,
		c,
		3,
		TextServer.DIRECTION_AUTO,
		TextServer.ORIENTATION_HORIZONTAL,
		1.5 if portrait else 0.0
	)


func _route() -> Dictionary:
	if expedition.get("id") == "wild":
		var local := _district_at(center.y)
		for quest in frame.get("quests", []):
			if quest.id == local.get("quest") and not quest.done:
				return {"progress": heading, "next_site": quest.action.trim_prefix("use:")}
		return {"progress": heading}
	return frame.frontier if frame.get("frontier") else {}


func _titles() -> void:
	if wide_chart and expedition.get("id") == "wild":
		var side := -1
		for sheet in world.wilderness.charts:
			var point := project(world_point(sheet))
			var edge := point + Vector2(side * 0.21 * map.size.x, 0)
			var label := point + Vector2(side * 0.35 * map.size.x, 0)
			draw_line(point, edge, Color("ecd69099"), 1.4, true)
			_diamond(edge, 3, GOLD)
			_caption(label + Vector2.DOWN * 5, sheet.name, 14 if portrait else 16, IVORY)
			side *= -1
		return
	if story:
		for pin in pins:
			var current: bool = compass.target_id == pin.site.id
			if current:
				draw_circle(pin.at, 16, GOLD, false, 2, true)
				var title: Vector2 = pin.at + Vector2(0, 30)
				title.x = clampf(title.x, map.position.x + 55, map.end.x - 55)
				if title.y > map.end.y - 6:
					title.y -= 50.
				_caption(title, "Objective", 14, IVORY)
		return
	var used: Array[Rect2] = []
	for pin in pins:
		if pin.site.id == compass.target_id:
			draw_circle(pin.at, 16, GOLD, false, 3, true)
		used.append(Rect2(pin.at - Vector2.ONE * 11, Vector2.ONE * 22))
	used.append(Rect2(project(center) - Vector2.ONE * 10, Vector2.ONE * 20))
	for spot in compass.hostiles:
		used.append(Rect2(spot - Vector2.ONE * 10, Vector2.ONE * 20))
	for region in compass.regions:
		used.append(Rect2(region.emblem - Vector2.ONE * 10, Vector2.ONE * 20))
	var font := ThemeDB.fallback_font
	for area in world.areas:
		if not expedition and _dungeon(world_point(area)) != _dungeon(center):
			continue
		if expedition:
			if (
				not area.get("wild" if expedition.get("id") == "wild" else "frontier", false)
				or maxf(area.w, area.d) > minf(area.w, area.d) * 2.25
				or not area.get("name", "")
				or area.get("kind", "") in ["path", "passage", "road"]
			):
				continue
		elif (
			not area.has("story")
			and not area.id in TITLE_AREAS
			and (area.x < 150 or area.get("kind", "") == "passage")
		):
			continue
		var pos := project(world_point(area))
		if not map.has_point(pos):
			continue
		var title: String = area.name if area.id != "vault" else "Sunken Vault"
		var pt := 15 if portrait else clampi(roundi(factor * 3), 13, 16)
		var width := font.get_string_size(title, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x + 9
		for offset in [-20, 20, -32, 32, -46, 46, 0, -60, 60]:
			var p := pos + Vector2.DOWN * float(offset)
			p.x = clampf(p.x, map.position.x + width / 2 + 5, map.end.x - width / 2 - 5)
			var box := Rect2(p - Vector2(width / 2, 12), Vector2(width, 24))
			if not map.grow(-5).encloses(box):
				continue
			var clear := true
			for reserved in used:
				if reserved.intersects(box):
					clear = false
					break
			if clear:
				used.append(box)
				_caption(p + Vector2.DOWN * 5, title, pt, IVORY, 5)
				break


func _compass(p: Vector2, s: float) -> void:
	draw_circle(p, s * 0.8, Color("0b171d"))
	draw_circle(p, s * 0.8, GOLD, false, 1, true)
	draw_circle(p, s * 0.61, Color("866d45"), false, 1, true)
	for k in 8:
		var d := Vector2.UP.rotated(k * PI / 4)
		var tip := p + d * s * (0.55 if k % 2 == 1 else 0.97)
		var arm := d.orthogonal() * s * 0.16
		draw_colored_polygon(PackedVector2Array([p, p + arm, tip]), IVORY)
		draw_colored_polygon(PackedVector2Array([p, p - arm, tip]), Color("b68b4c"))
	_diamond(p, 4, GOLD)
	_caption(p - Vector2(0, s + 3), "N", 12, GOLD)


func _portrait_panel(rows: PackedStringArray, below: bool) -> void:
	var x := window.get_center().x
	var y := window.position.y
	var name: String = (
		expedition.name
		if expedition
		else (story.name if story else (_dungeon(center) if below else "Kingfisher Vale"))
	)
	_caption(Vector2(x, y + 34), name, 24, IVORY)
	var subtitle: String = frame.get("story", {}).get("progress", "") if story else heading
	_caption(Vector2(x, y + 61), subtitle, 17, AQUA)
	close = Rect2(window.end.x - 66, y + 8, 57, 57)
	_caption(close.get_center() + Vector2.DOWN * 9, "×", 31, GOLD)
	_compass(Vector2(window.position.x + 43, y + 44), 19)
	y = map.end.y
	hover = _hit(mouse)
	var tip: String = (
		frame.get("story", {}).get("objective", "") if story else "Tap a marker to travel"
	)
	_caption(Vector2(x, y + 33), hover.name if hover else tip, 18, GOLD)
	var width := map.size.x * 0.5 - 5
	for i in rows.size():
		for site in world.sites:
			if site.id != rows[i] or compass.resource(site):
				continue
			var pos := Vector2(
				map.position.x + (width + 10) * (i % 2), y + 53 + 71 * floori(i / 2.0)
			)
			var box := Rect2(pos, Vector2(width, 61))
			shortcuts[box] = site
			draw_rect(box, Color("405653") if box.has_point(mouse) else Color("22343a"))
			draw_rect(box, Color("716445"), false, 1)
			_symbol(
				box.get_center() - Vector2(width / 2 - 22, 0), _badge(site.get("prop", site.kind))
			)
			var label: String = (
				"Track objective"
				if (
					frame.get("story", {}).get("action", "") == "use:" + site.id
					or site.id == _route().get("next_site", "")
				)
				else site.name
			)
			_caption(box.get_center() + Vector2(10, 6), label, 18, IVORY)
	if expedition.get("id") == "wild":
		_switch_at(Rect2(map.position.x, y + 198, map.size.x, 59))
	elif rows.size() <= 4:
		_caption(Vector2(x, y + 233), "Tap the map to travel", 17, IVORY)


func _panel() -> void:
	var x := map.end.x + 115
	var y := map.position.y
	var below := center.x > 150 and expedition.is_empty()
	var rows: PackedStringArray = (
		["vault_exit", "dawn", "dusk", "vault_seal", "vault_return"]
		if below
		else ["camp", "warden", "market", "recruit", "gateway", "roads"]
	)
	if below and _dungeon(center) == "Ninth Lock":
		rows.clear()
		for id in [frame.get("flotilla", {}).get("site", ""), "amber_lock_dock", "amber_lock_exit"]:
			if id and id not in rows:
				rows.append(id)
	elif below and center.x > 310:
		rows = ["amber_exit", "elm_key", "ash_key", "yew_key", "amber_arch"]
		if center.y < -34:
			rows = ["amber_return"]
	if expedition.get("id") == "wild":
		rows.clear()
		var goal: String = _route().get("next_site", "")
		var local := _district_at(center.y)
		for site in world.sites:
			if not site.get("wild") or not site.id in frame.available:
				continue
			if site.id == goal and not compass.resource(site):
				rows.insert(0, site.id)
			elif site.get("to") and _district_at(site.z) == local:
				rows.append(site.id)
	elif expedition:
		rows.clear()
		var route := _route()
		for id in [route.get("next_site", ""), route.get("checkpoint", ""), "cf00"]:
			if id and not id in rows:
				rows.append(id)
	elif story:
		rows.clear()
		for pin in pins:
			if (
				pin.site.get("prop", "") == "gate"
				or pin.site.id.ends_with("_-2")
				or pin.site.id == frame.get("detour", {}).get("destination", "")
				or frame.get("story", {}).get("action", "") == "use:" + pin.site.id
			):
				rows.append(pin.site.id)
	if portrait:
		_portrait_panel(rows, below)
		return
	close = Rect2(window.end.x - 37, window.position.y + 7, 30, 30)
	_caption(close.get_center() + Vector2.DOWN * 6, "×", 21, GOLD)
	_compass(Vector2(x, y + 55), 30)
	_caption(
		Vector2(x, y + 116),
		(
			expedition.name
			if expedition
			else (story.name if story else (_dungeon(center) if below else "Kingfisher Vale"))
		),
		18 if story else 22,
		IVORY
	)
	_caption(
		Vector2(x, y + 139),
		(
			_route().get("progress", "")
			if expedition
			else frame.get("story", {}).get("progress", "") if story else heading
		),
		14,
		AQUA
	)
	var h := (map.size.y - 204) / 13.5
	for i in 2:
		var at := Vector2(x, y + 155 + (0 if i == 0 else h * 6.7))
		draw_line(at - Vector2(93, 0), at + Vector2(93, 0), Color("886936"), 1)
		_diamond(at, 4, GOLD)
		_caption(
			at + Vector2.DOWN * h * 0.8, "T R A V E L" if i == 0 else "M A P   K E Y", 12, GOLD
		)
	for i in rows.size():
		for site in world.sites:
			if site.id != rows[i] or compass.resource(site):
				continue
			var box := Rect2(x - 94, y + 155 + (i + 1.14) * h, 188, h - 3)
			shortcuts[box] = site
			draw_rect(box, Color("405653") if box.has_point(mouse) else Color("22343a"))
			draw_rect(box, Color("716445"), false, 1)
			_symbol(box.get_center() - Vector2(78, 0), _badge(site.get("prop", site.kind)))
			_caption(
				box.get_center() + Vector2(9, 5),
				(
					"Track objective"
					if (
						(story and frame.get("story", {}).get("action", "") == "use:" + site.id)
						or (expedition and site.id == _route().get("next_site", ""))
					)
					else site.name
				),
				14,
				IVORY,
				0
			)
	if expedition.get("id") == "wild":
		_switch_at(Rect2(x - 94, y + 155 + 5.31 * h, 188, h))
	elif expedition:
		_caption(Vector2(x, y + 155 + 5.34 * h), "Current district", 13, AQUA)
		_caption(Vector2(x, y + 155 + 6.0 * h), heading, 14, IVORY)
	elif story and not frame.get("story", {}).get("objective", "").is_empty():
		_caption(Vector2(x, y + 155 + 5.34 * h), "Active objective", 13, AQUA)
		_caption(Vector2(x, y + 155 + 6.0 * h), frame.story.objective, 14, IVORY)
	var keys := ["house", "folk", "leader", "portal", "chest", "quest"]
	var labels := [
		"Camp & trade", "People", "Party leader", "Gates & bells", "Found treasure", "Objectives"
	]
	if expedition and expedition.get("id") != "wild":
		labels = ["Stations", "Crews", "Party leader", "Crossings", "Salvage", "Objectives"]
	for i in keys.size():
		var p := Vector2(x, y + 155 + (8.25 + i * 0.87) * h)
		_symbol(p - Vector2(76, 0), keys[i])
		draw_string(
			ThemeDB.fallback_font,
			p + Vector2(-55, 5),
			labels[i],
			HORIZONTAL_ALIGNMENT_LEFT,
			-1,
			14,
			IVORY
		)
	hover = _hit(mouse)
	_caption(Vector2(x, map.end.y - 20), hover.name if hover else "Click map to travel", 15, GOLD)
	_caption(Vector2(x, map.end.y), "M  ·  Close map", 13, Color("acb9b6"))


func _tracks() -> void:
	var prev := project(center)
	if waypoint == null or not compass.is_resource_point(waypoint):
		for step in frame.get("path", []):
			var point := world_point(step)
			var p := project(point)
			if compass.is_resource_point(point):
				break
			if compass._visible(self, prev, 2) and compass._visible(self, p, 2):
				draw_line(prev, p, Color("ffe389"), 2.4, true)
			prev = p
		if waypoint != null:
			var end := project(waypoint)
			if not expanded:
				end = map.get_center() + (end - map.get_center()).limit_length(72)
			draw_circle(end, 7, IVORY, false, 2, true)
	for spot in compass.hostiles:
		compass.icon(self, "claw", spot, 19)
	compass.party(self)


func _draw() -> void:
	if frame.is_empty():
		return
	var extent: float = (
		maxf(expedition.w, expedition.d) * 1.08
		if expedition
		else (story.d if story else (116.0 if center.x > 150 else 138.0))
	)
	factor = map.size.y / extent if expanded else 3.2
	compass.inspect(self)
	if expanded:
		draw_rect(Rect2(Vector2.ZERO, size), Color("07111abd"))
		draw_rect(window, INK)
		draw_rect(window.grow(-1), GOLD, false, 1.5)
		draw_rect(window.grow(-4), Color("836b41"), false, 1)
	_backdrop()
	compass.gathering(self)
	if expanded:
		_arrange()
		draw_rect(map, Color("b29a6e"), false, 1.5)
		_panel()
		_titles()
		for pin in pins:
			if pin.site == hover:
				draw_circle(pin.at, 13, IVORY, false, 2, true)
			_symbol(pin.at, _badge(pin.site.get("prop", pin.site.kind)))
	else:
		compass.local(self)
	_tracks()
	if not expanded:
		compass.rim(self)
	compass.controls(self)

extends Control

signal open_journal
signal expansion_changed(is_expanded: bool)
signal track_supply(action: String)
signal destination(point: Vector2)

const PANEL := preload("res://atlas_panel.gd")
const DISTRICTS := {
	"reef": Color("30a6b9"),
	"grove": Color("76ae60"),
	"ember": Color("ce6240"),
	"archive": Color("9783c1"),
	"delta": Color("f2b473")
}

const HOST_LABELS := {"offer": "Quest available", "active": "In progress", "ready": "Turn in"}
const GOLD := Color("eac17b")
const INK := Color("101c21")
const IVORY := Color("ffedc8")
const AQUA := Color("82e5e0")
const COMPASS := -0.361
const DISTRICT_CELL := 32.
var bearing := COMPASS
var leader_yaw := PI
var _next_heading_draw := 0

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
var fog := preload("res://atlas_fog.gd").new()
var coaches := preload("res://coach_board.gd").new()
var patrol_ranges := {}
var _site_count := -1
var _story_sites := {}
var _wild_sites := []
var _chests := []
var _districts := {}
var _area_count := -1
var world: Dictionary = {}:
	set(value):
		world = value
		patrol_ranges.clear()
		_site_count = -1
		_area_count = -1
		_districts.clear()
var frame: Dictionary = {}
var center := Vector2.ZERO
var wide_chart := false
var nearby_chart := false
var preview: Dictionary = {}
var district_tabs: Dictionary = {}
var journal := Rect2()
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
var landmark_id := ""
var service: Dictionary = {}
var choice_pin: Dictionary = {}
var pin_button := Rect2()
var guide_arrow := Vector2.INF
var compass := preload("res://wayfinder.gd").new()
var options := preload("res://compass_options.gd").new()


func refresh_heading() -> void:
	var now := Time.get_ticks_msec()
	if now >= _next_heading_draw:
		_next_heading_draw = now + 40
		queue_redraw()


func _ready() -> void:
	add_child(options)
	options.changed.connect(queue_redraw)
	mouse_filter = Control.MOUSE_FILTER_STOP
	focus_mode = Control.FOCUS_NONE
	get_viewport().size_changed.connect(layout)
	layout()


const PORTRAIT_SIZE := Vector2(320, 251)
const MINI_TOP := 13.


func portrait_bottom() -> float:
	return MINI_TOP + PORTRAIT_SIZE.y * mini_scale


func layout() -> void:
	options.hide()
	var screen := get_viewport_rect().size
	portrait = expanded and screen.y > screen.x * 1.18
	scale = Vector2.ONE * (1.8 if portrait else 1.0)
	if _spirit_chart():
		position = Vector2.ZERO
		scale = Vector2.ONE * minf(1.6 if portrait else 1., minf(screen.x / 360., screen.y / 330.))
		size = screen / scale
		var dim := (size - Vector2(28, 28)).min(Vector2(870, 810))
		window = Rect2(((size - dim) * .5).round(), dim.round())
		map = Rect2(window.position + Vector2(10, 62), window.size - Vector2(20, 122))
		close = Rect2(window.end.x - 56, window.position.y + 5, 50, 50)
	elif portrait:
		size = screen / scale
		position = Vector2.ZERO
		var w := minf(size.x - 28, (size.y - 485) * 1.12)
		var h := (w - 20) / 1.12
		var dim := Vector2(w, h + 465)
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
		size = PORTRAIT_SIZE if screen.y > screen.x * 1.25 else Vector2(200, 225)
		scale = Vector2.ONE * mini_scale
		position = Vector2(screen.x - size.x * mini_scale - 16, MINI_TOP)
		window = Rect2(Vector2.ZERO, size)
		map = Rect2(18, 18, 164, 164)
	queue_redraw()


func training_site() -> Dictionary:
	var best := INF
	var camp := {}
	for site in world.get("sites", []):
		if site.get("kind") not in ["rest", "recruit"] or not _on_layer(site):
			continue
		var point := world_point(site)
		var distance := center.distance_squared_to(point)
		if distance < best and fog.known(point):
			best = distance
			camp = site
	return camp


func _map_site(site: Dictionary) -> Dictionary:
	if _verse_guard(site) and tracked.get("label"):
		var guard := site.duplicate()
		guard.name = tracked.label
		return guard
	var chapter = frame.get("story")
	if chapter and site.id == chapter.get("choice_site"):
		var choice := site.duplicate()
		choice.name = chapter.choice_name
		choice.prop = "quest"
		return choice
	if (
		chapter and chapter.get("objective") and site.get("story") == chapter.get("id")
		and site.get("kind") == "story" and chapter.get("action") == "use:" + site.id
		and (site.get("prop") != "npc" or chapter.get("promise"))
	):
		var current := site.duplicate()
		current.name = chapter.objective
		return current
	return site


func _active_choice(id: String) -> bool:
	var chapter = frame.get("story")
	return (
		id != "" and chapter and chapter.get("choice_site") == id
		and frame.get("guidance") == "@story" and options.objective
		and not frame.get("hide_objective") and not frame.get("recovery")
	)


func can_pin_choice() -> bool:
	return expanded and not service.is_empty() and _active_choice(service.id)


func toggle(requested: Dictionary = {}, prefer_pin := true) -> void:
	coaches.reset()
	expanded = not expanded
	landmark_id = ""
	nearby_chart = false
	pin_button = Rect2()
	if expanded and prefer_pin and not requested and choice_pin and _active_choice(choice_pin.id):
		requested = choice_pin
	if expanded and requested.get("kind") == "rest" and expedition.get("id") == "wild" and not requested.get("wild", false):
		for site in layer_sites():
			if site.id == requested.id and site.kind == "rest":
				requested = site
				break
	service = _map_site(requested) if expanded and requested and _on_layer(requested) and not compass.resource(requested) else {}
	wide_chart = false
	preview = {}
	district_tabs.clear()
	if expedition.get("id") == "wild":
		expedition = _wild_chart()
	chart_switch = Rect2()
	hover = {}
	layout()
	mouse = get_local_mouse_position()
	expansion_changed.emit(expanded)


func world_point(obj: Dictionary) -> Vector2:
	return preload("res://field_journal.gd").site_point(frame, obj.get("id", ""), Vector2(obj.x, obj.z))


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


func _across_seal(at: Vector2) -> bool:
	if center.x > 310 and center.x < 400:
		return (at.y < -34) != (center.y < -34)
	return (
		center.x > 150 and _dungeon(center) == "Sunken Vault"
		and (at.x >= 285) != (center.x >= 285)
	)


func _verse_guard(site: Dictionary) -> bool:
	return (
		site.get("kind") == "chest"
		and options.objective
		and not frame.get("hide_objective")
		and tracked.get("local", false)
		and tracked.get("id") == "bell_diver"
		and tracked.get("action") == "use:" + site.id
	)


func _puzzle_station(site: Dictionary) -> bool:
	var detour = frame.get("detour")
	return site.kind == "detour" and detour != null and site.id in detour.get("stations", [])


func supply_name(id: String) -> String:
	if not options.objective or frame.get("hide_objective") or not tracked.get("action", "").begins_with("use:aid_"):
		return ""
	for source in frame.get("fellow", {}).get("sources", []):
		if source.id == id:
			return source.name
	return ""


func _tracked_station(site: Dictionary) -> bool:
	if site.kind == "aid" and supply_name(site.id):
		return fog.known(world_point(site))
	return (
		_puzzle_station(site)
		and options.objective and not frame.get("hide_objective")
		and tracked.get("id") == "detour_" + str(story.get("id", ""))
		and fog.known(world_point(site))
	)


func _district_cell(at: Vector2) -> Vector2i:
	return Vector2i((at / DISTRICT_CELL).floor())


func district_name(at: Vector2) -> String:
	if _area_count != world.areas.size():
		_districts.clear()
		_area_count = world.areas.size()
		for area in world.areas:
			if not area.name:
				continue
			var midpoint := Vector2(area.x, area.z)
			var half := Vector2(area.w, area.d) * .5 + Vector2.ONE * .001
			var start := _district_cell(midpoint - half)
			var end := _district_cell(midpoint + half)
			for x in range(start.x, end.x + 1):
				for z in range(start.y, end.y + 1):
					_districts.get_or_add(Vector2i(x, z), []).append(area)
	var cell := _district_cell(at)
	return preload("res://wayfinder.gd").area_name(_districts.get(cell, []), at)


func _index_sites() -> void:
	if _site_count == world.sites.size():
		return
	_site_count = world.sites.size()
	_story_sites.clear()
	_wild_sites.clear()
	_chests.clear()
	for site in world.sites:
		if site.get("wild", false):
			_wild_sites.append(site)
		else:
			_story_sites.get_or_add(site.get("story", ""), []).append(site)
		if site.kind == "chest":
			_chests.append(site)


func layer_sites() -> Array:
	_index_sites()
	if expedition.get("id") == "wild":
		return _wild_sites
	if expedition or (not story and center.x > 150):
		return world.sites
	return _story_sites.get(story.get("id", ""), [])


func _on_layer(site: Dictionary) -> bool:
	if (
		site.kind == "secret"
		or (site.kind == "chest" and not found.has(site.id) and not _verse_guard(site))
		or (site.kind == "frontier" and not expedition)
	):
		return false
	if site.get("wild", false) or expedition.get("id") == "wild":
		return (
			site.get("wild", false)
			and expedition.get("id") == "wild"
			and (site.id in frame.available or site.kind == "search" and site.id == tracked.get("next_site"))
		)
	if expedition:
		return site.kind == "frontier" or _in_frontier(world_point(site))
	if story:
		if site.kind == "aid" and site.get("story") == story.id and site.id in frame.available:
			for source in frame.get("fellow", {}).get("sources", []):
				if source.id == site.id:
					var current: bool = tracked.get("action") == "use:" + site.id
					return not supply_name(site.id).is_empty() and (current or fog.known(world_point(site)))
		if _puzzle_station(site) and not fog.known(world_point(site)):
			return false
		return site.get("story", "") == story.id and site.id in frame.available
	if site.x > 150 or center.x > 150:
		if site.x <= 150 or center.x <= 150 or _dungeon(world_point(site)) != _dungeon(center):
			return false
		return not _across_seal(world_point(site))
	return not site.get("story", "") and (site.x > 150) == (center.x > 150)


func _span(chart: Dictionary) -> float:
	return maxf(chart.w, chart.d) * 1.4 if chart else 192.0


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


func _spirit_chart() -> bool:
	return expanded and frame.get("recovery", {}).get("stage") == "spirit"


func _map_center() -> Vector2:
	if _spirit_chart():
		return (center + world_point(frame.recovery)) * .5
	if nearby_chart and story:
		return center
	return origin()


func leader_direction() -> Vector2:
	return Vector2.DOWN.rotated((0. if expanded else bearing) - leader_yaw)


func project(p: Vector2) -> Vector2:
	if expanded:
		return map.get_center() + (p - _map_center()) * factor
	return map.get_center() + (p - center).rotated(bearing) * factor


func unproject(p: Vector2) -> Vector2:
	var delta := (p - map.get_center()) / factor
	return _map_center() + delta if expanded else center + delta.rotated(-bearing)


func _wild_chart() -> Dictionary:
	if preview:
		return preview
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
		("Region map" if nearby_chart else "Nearby map") if story else ("Local map" if wide_chart else "All Far Roads"),
		18 if portrait else 15,
		GOLD
	)


func update_state(data: Dictionary) -> void:
	if expanded and data.get("combat", false) and not frame.get("combat", false):
		toggle()
	frame = data
	if choice_pin and not _active_choice(choice_pin.id):
		if service == choice_pin:
			service = {}
		choice_pin = {}
	fog.receive(data)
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
	else:
		preview = {}
		wide_chart = false
	for section in world.get("origins", []):
		if absf(center.x - section.x) < 48:
			story = section
			break
	if landmark_id not in frame.get("available", []) or landmark_id == compass.target_id:
		landmark_id = ""
	if old != origin():
		landmark_id = ""
		nearby_chart = false
		chart_switch = Rect2()
		service = {}
		choice_pin = {}
		sketches.clear()
		if expedition.get("id") != "wild":
			waypoint = null
	heading = expedition.get("name", "")
	if not heading:
		heading = story.get("name", _dungeon(center) if center.x > 150 else "Kingfisher Vale")
	var district := district_name(center)
	if district:
		heading = district
	if data.get("available") is Array:
		_index_sites()
		for site in _chests:
			if site.id not in data.available:
				found.erase(site.id)
			elif center.distance_to(world_point(site)) < 10:
				found[site.id] = true
	if waypoint != null and center.distance_to(waypoint) < 0.85:
		waypoint = null
	queue_redraw()


func _hit(p: Vector2) -> Dictionary:
	for box: Rect2 in shortcuts:
		if box.has_point(p):
			return shortcuts[box]
	var pick: Dictionary = {}
	var best := 23.0 if portrait else 17.0
	for pin in pins:
		var d := p.distance_to(pin.at)
		if d < best:
			pick = pin.site
			best = d
	return pick


func _inspect_district(at: Vector2) -> bool:
	if wide_chart and expedition.get("id") == "wild":
		var ground := unproject(at)
		var revealed := map.has_point(at) and fog.known(ground)
		for rect: Rect2 in district_tabs:
			var sheet: Dictionary = district_tabs[rect]
			if rect.has_point(at) or (revealed and _district_at(ground.y) == sheet):
				preview = {} if sheet == _district_at(center.y) else sheet
				wide_chart = false
				expedition = _wild_chart()
				return true
	return false


# Godot dispatches the emulated mouse press before the matching touch.
# Keep the chart above the HUD until both have been delivered. Otherwise
# a button under the selected road can replace the movement command.
func _close_chart(event: InputEventMouseButton) -> void:
	if event.device == InputEvent.DEVICE_ID_EMULATION:
		_finish_close.call_deferred()
	else:
		_finish_close()


func _finish_close() -> void:
	if expanded:
		toggle()


func _gui_input(event: InputEvent) -> void:
	if event is InputEventMagnifyGesture:
		accept_event()
		return
	if event is InputEventMouseMotion:
		mouse = event.position
		if expanded:
			queue_redraw()
	if event is InputEventMouseButton and event.pressed:
		accept_event()
		if event.canceled or event.button_index not in [MOUSE_BUTTON_LEFT, MOUSE_BUTTON_RIGHT]:
			return
		if _spirit_chart():
			if event.button_index == MOUSE_BUTTON_RIGHT or close.has_point(event.position) or not window.has_point(event.position):
				_close_chart(event)
			return
		if coaches.opened:
			if event.button_index == MOUSE_BUTTON_LEFT:
				coaches.click(self, event.position)
		elif compass.menu.has_point(event.position):
			options.display()
		elif not expanded:
			toggle()
		elif event.button_index == MOUSE_BUTTON_RIGHT:
			_close_chart(event)
		elif event.button_index == MOUSE_BUTTON_LEFT:
			var p: Vector2 = event.position
			var selected := _hit(p)
			if close.has_point(p) or not window.has_point(p):
				_close_chart(event)
			elif pin_button.has_point(p) and can_pin_choice():
				choice_pin = {} if choice_pin else service
				_close_chart(event)
			elif journal.has_point(p):
				open_journal.emit()
			elif _inspect_district(p):
				queue_redraw()
			elif story and chart_switch.has_point(p):
				landmark_id = ""
				nearby_chart = not nearby_chart
				pins.clear()
				shortcuts.clear()
				queue_redraw()
			elif expedition.get("id") == "wild" and chart_switch.has_point(p):
				preview = {}
				wide_chart = not wide_chart
				expedition = _wild_chart()
				queue_redraw()
			elif selected.get("id", "") == "@local":
				preview = {}
				expedition = _wild_chart()
				queue_redraw()
			elif selected.get("id", "") == "@coach":
				coaches.opened = true
				queue_redraw()
			elif selected and selected.id != compass.target_id and supply_name(selected.id):
				track_supply.emit("guide:track:" + selected.id)
				mouse = p
				queue_redraw()
			elif selected and selected.id != compass.target_id and (homeland_service(selected) or puzzle_landmark(selected)):
				landmark_id = "" if landmark_id == selected.id else selected.id
				if landmark_id and nearby_chart and not map.grow(-5).has_point(project(world_point(selected))):
					nearby_chart = false
					pins.clear()
					shortcuts.clear()
				mouse = p
				queue_redraw()
			elif not selected.is_empty() or p.distance_to(guide_arrow) < 18:
				mouse = p
				queue_redraw()
			elif (
				not wide_chart and preview.is_empty()
				and map.has_point(p)
				and fog.known(unproject(p))
				and (expedition.get("id") != "wild" or _district_at(unproject(p).y) == expedition)
				and not compass.in_region(p)
				and not compass.is_resource_point(unproject(p))
				and not _across_seal(unproject(p))
			):
				destination.emit(unproject(p))
				_close_chart(event)


func prepare_crossing(z: float) -> bool:
	var chart := _district_at(z)
	var anchor := world_point(chart)
	if terrain.has(anchor):
		return false
	terrain[anchor] = _relief(chart, {}, anchor)
	return true


# A small painted relief generated once per layer. The exact floor mask is sampled
# before shading, keeping branches and crossings aligned with the navmesh.
func _relief(chart: Dictionary, homeland: Dictionary, anchor: Vector2) -> ImageTexture:
	const N := 384
	var below := center.x > 150 and chart.is_empty()
	var millriver := not below and homeland.is_empty() and chart.is_empty()
	var mask := Image.create_empty(N, N, false, Image.FORMAT_L8)
	var tint := Image.create_empty(N, N, false, Image.FORMAT_RGB8)
	var density := N / _span(chart)
	var channel := Rect2i()
	for area in world.areas:
		if homeland and area.get("story", "") != homeland.id:
			continue
		if below and _dungeon(world_point(area)) != _dungeon(center):
			continue
		if (
			area.get("wild" if chart.get("id") == "wild" else "frontier", false)
			== chart.is_empty()
		):
			continue
		var extent := Vector2(area.w, area.d)
		var corner := (world_point(area) - anchor - extent * 0.5) * density + Vector2.ONE * N / 2
		var r := Rect2i(corner.round(), (extent * density).round())
		r = r.intersection(Rect2i(0, 0, N, N))
		if area.get("id") == "shoal_run":
			channel = r
			continue
		if r.has_area():
			mask.fill_rect(r, Color.WHITE)
			if chart:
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
	if homeland and PARCHMENTS.has(homeland.id):
		var colors: Array = PARCHMENTS[homeland.id]
		forest = Color(colors[0])
		bright = Color(colors[1])
		field = Color(colors[2])
		clearing = Color(colors[3])
	if chart:
		forest = Color("0c2535")
		bright = Color("205365")
	var river := Color("327580")
	var shoreline := coast.get_data()
	var ground := mask.get_data()
	var strength := PackedFloat32Array()
	for value in 256:
		strength.append(value / 255.)
	for j in N:
		for i in N:
			var n := noise.get_noise_2d(i, j)
			var delta := Vector2(i - N / 2, j - N / 2) / density if millriver else Vector2.ZERO
			var color := forest.lerp(bright, clampf(0.47 + n, 0, 1))
			var land := strength[ground[j * N + i]]
			var level := land
			var margin := 0.0
			if not below:
				var x := clampi(i + roundi(n * 4), 0, N - 1)
				var y := clampi(j + roundi(noise.get_noise_2d(j, i) * 4), 0, N - 1)
				margin = strength[shoreline[y * N + x]]
				level = maxf(land * 0.50, smoothstep(0.30, 0.61, margin))
			if level > 0.0:
				var dirt := field.lerp(clearing, clampf(0.51 + n * 0.84, 0, 1))
				if chart and land > 0:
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
	if channel.has_area():
		_paint_channel(layer, channel, anchor, density)
	return ImageTexture.create_from_image(layer)


func _paint_channel(layer: Image, channel: Rect2i, anchor: Vector2, density: float) -> void:
	for y in range(channel.position.y, channel.end.y):
		for x in range(channel.position.x, channel.end.x):
			var ripple := .35 + .18 * sin(y * 2.7 + .8 * sin(x * .46))
			if y == channel.position.y or y == channel.end.y - 1:
				ripple = .88
			layer.set_pixel(x, y, Color("15556e").lerp(Color("57bcbc"), ripple))
	for block in world.get("blocks", []):
		if block.get("house") != "RaftSnag":
			continue
		var at := (world_point(block) - anchor) * density + Vector2(layer.get_size()) * .5
		var size_px := Vector2(block.w, block.d) * density
		var ledge := Rect2i((at - size_px * .5).round(), size_px.round()).intersection(channel)
		if ledge.has_area():
			layer.fill_rect(ledge, Color("f7c48d"))
			if ledge.size.x > 2 and ledge.size.y > 2:
				layer.fill_rect(ledge.grow(-1), Color("463936"))


static func breaker(size_px: Vector2, offset: float) -> PackedVector2Array:
	var ridge := PackedVector2Array()
	for i in 13:
		var sway := .065 * sin(i * 1.135 + offset * 4.)
		ridge.append(size_px * Vector2(offset + sway, i / 12. - .5))
	return ridge


func _breakers(opacity: float) -> void:
	var launch: Dictionary = frame.get("launch", {})
	var lines := PackedVector2Array()
	var rotation := 0. if expanded else bearing
	for zone in launch.get("spray", []):
		var midpoint := project(world_point(zone))
		var size_px := Vector2(zone.w, zone.d) * factor
		if not map.grow(size_px.length() * .5).has_point(midpoint):
			continue
		for side in [-.33, 0., .33]:
			var ridge := breaker(size_px, side)
			var a := midpoint + ridge[0].rotated(rotation)
			for i in range(1, ridge.size()):
				var b := midpoint + ridge[i].rotated(rotation)
				var ends := preload("res://atlas_route.gd").clip(map.grow(-2), not expanded, a, b)
				if ends.x < ends.y:
					lines.append(a.lerp(b, ends.x))
					lines.append(a.lerp(b, ends.y))
				a = b
	if not lines.is_empty():
		draw_multiline(lines, Color(Color("d5ffff"), opacity), clampf(factor * .7, 1., 2.5), true)


func _backdrop() -> void:
	if not terrain.has(origin()):
		terrain[origin()] = _relief(expedition, story, origin())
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
		uv.append((unproject(pt) - origin()) / _span(expedition) + Vector2.ONE * 0.5)
	var opacity := 1.0 if expanded else options.opacity
	draw_colored_polygon(pts, Color(Color.WHITE, opacity), uv, terrain[origin()])
	if opacity == 0:
		return
	if expedition:
		if expanded:
			_roads()
		if frame.has("launch"):
			_breakers(opacity)
		return
	if center.x > 150:
		if expanded:
			for area in world.vault:
				if _dungeon(world_point(area)) != _dungeon(center):
					continue
				var extent := Vector2(area.w, area.d) * factor
				var floor_box := Rect2(project(world_point(area)) - extent / 2, extent)
				if _across_seal(world_point(area)):
					draw_rect(floor_box, Color("06111bc4"))
				else:
					draw_rect(floor_box, Color("96b5b487"), false, 1.25)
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
			var axis := Vector2.RIGHT.rotated(0 if expanded else bearing)
			draw_line(p - axis * 2.6 * factor, p + axis * 2.6 * factor, Color(INK, opacity), 8)
			draw_line(p - axis * 2.6 * factor, p + axis * 2.6 * factor, Color(GOLD, opacity), 5)


func _roads() -> void:
	# Link the centres of adjacent clearings through their shared openings.
	var zones: Array = []
	for area in world.areas:
		if expedition:
			if area.get("id") == "shoal_run" or not area.get("wild" if expedition.get("id") == "wild" else "frontier", false):
				continue
		elif area.get("wild") or area.get("story", "") != story.get("id", "") or area.x > 150:
			continue
		var extent := Vector2(area.w, area.d)
		zones.append(Rect2(world_point(area) - extent / 2, extent))
	var width := maxf(1.6, factor * .52)
	var inset := map.grow(-maxf(2., width * .5))
	for i in zones.size():
		var a: Rect2 = zones[i]
		for j in i:
			var b: Rect2 = zones[j]
			var join := _road_join(a, b)
			if not join.is_finite():
				continue
			for zone: Rect2 in [a, b]:
				var start := project(zone.get_center())
				var mid := project(_road_bend(zone, join, width * .5 / factor))
				var end := project(join)
				if inset.has_point(start) and inset.has_point(mid) and inset.has_point(end):
					draw_polyline(PackedVector2Array([start, mid, end]), Color("dbba79c0"), width, true)
				else:
					_road_edge(start, mid, inset, width)
					_road_edge(mid, end, inset, width)


static func _road_join(a: Rect2, b: Rect2) -> Vector2:
	var low := a.position.max(b.position)
	var high := a.end.min(b.end)
	if low.x > high.x or low.y > high.y or low == high:
		return Vector2.INF
	return (low + high) * .5


static func _road_bend(zone: Rect2, join: Vector2, padding: float) -> Vector2:
	var start := zone.get_center()
	var mid := (start + join) * .5 + (start - join).orthogonal() * .09
	var span := minf(zone.size.x, zone.size.y)
	var lane := zone.grow(-clampf(padding, span * .22, span * .5))
	return mid.clamp(lane.position, lane.end)


func _road_edge(start: Vector2, end: Vector2, inset: Rect2, width: float) -> void:
	var limits := preload("res://atlas_route.gd").clip(inset, false, start, end)
	if limits.x < limits.y:
		draw_line(start.lerp(end, limits.x), start.lerp(end, limits.y), Color("dbba79c0"), width, true)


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


func _host_status(site: Dictionary) -> String:
	if not options.objective or frame.get("hide_objective") or not site.has("x"):
		return ""
	var hosts = frame.get("quest_hosts")
	var status: String = hosts.get(site.id, "") if hosts else ""
	var detour = frame.get("detour")
	if status != "ready" and detour and detour.get("host") == site.id:
		status = detour.get("status", "")
	if status in HOST_LABELS and fog.known(world_point(site)):
		return status
	return ""


func _site_badge(site: Dictionary) -> String:
	var status := _host_status(site)
	if status == "ready":
		return status
	if site.get("kind") == "ferry":
		return "ferry" if site.id in frame.get("open_ferries", []) else "ferry_closed"
	if site.get("prop") == "quest" or (site.id == compass.target_id and tracked.get("next_site") == site.id):
		return "quest"
	if status == "offer" and site.id == compass.target_id and tracked.get("action") == "use:" + site.id:
		return "quest"
	if status:
		return status
	if site.kind == "aid" and supply_name(site.id):
		return "quest"
	if _puzzle_station(site):
		return "quest" if _tracked_station(site) else "house"
	return "quest" if _verse_guard(site) else _badge(site.get("prop", site.kind))


func _badge(kind: String) -> String:
	if kind == "legacy":
		return "heritage"
	if kind in ["npc", "merchant", "recruit", "rescue", "escort"]:
		return "folk"
	if (
		kind
		in [
			"flower",
			"ore",
			"gather",
			"herbs",
			"mine",
			"plant",
			"fish",
			"trail",
			"boss",
			"watch",
			"search"
		]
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


func puzzle_landmark(site: Dictionary) -> bool:
	return story and site.get("kind") == "detour" and _tracked_station(site) and _on_layer(site)


func homeland_service(site: Dictionary) -> bool:
	return (
		story and site.get("story") == story.id
		and (
			site.get("prop") == "gate"
			or site.id.ends_with("_-2")
			or (site.id == "side_alarm_mast" and frame.get("side", {}).get("side_alarm", {}).get("raised", false))
		)
		and _on_layer(site) and fog.known(world_point(site))
	)


func _arrange() -> void:
	pins.clear()
	shortcuts.clear()
	var visible_sites: Array = []
	var hosts: Array = []
	if compass.field_target and fog.known(world_point(compass.field_target)):
		hosts.append(compass.field_target)
	for site in world.sites:
		if site.id == landmark_id and not (homeland_service(site) or puzzle_landmark(site)):
			landmark_id = ""
		if (wide_chart or site.kind in ["search", "ceremony"]) and site.id != compass.target_id:
			continue
		if _on_layer(site) and fog.known(world_point(site)) and not compass.resource(site):
			if site.id == compass.target_id:
				hosts.push_front(site)
			elif site.id == landmark_id:
				hosts.push_front(site)
			elif _host_status(site) == "ready":
				hosts.push_front(site)
			elif _host_status(site) or _tracked_station(site) or site.kind == "ferry":
				hosts.append(site)
			else:
				visible_sites.append(site)
	for site in hosts + visible_sites:
		var pos := project(world_point(site))
		if not map.grow(-5).has_point(pos):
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
		pins.append({"site": _map_site(site), "at": candidate})
		draw_line(pos, candidate, Color("f9de9fbd"), 1.3, true)


func _caption(at: Vector2, word: String, pt: int, c: Color, outline: int = 4) -> void:
	var font := ThemeDB.fallback_font
	var limit := 196 if at.x > map.end.x else 260
	if not expanded:
		limit = int(size.x) - 10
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


func _titles() -> void:
	district_tabs.clear()
	for pin in pins:
		var focused: bool = pin.site.id == landmark_id
		if focused or pin.site.id == compass.target_id or _tracked_station(pin.site):
			draw_circle(pin.at, 16, INK, false, 6, true)
			draw_circle(pin.at, 16, AQUA if focused else GOLD, false, 3, true)
	if wide_chart and expedition.get("id") == "wild":
		PANEL.districts(self)
		return
	var used: Array[Rect2] = []
	if guide_arrow != Vector2.INF:
		used.append(Rect2(guide_arrow - Vector2.ONE * 15, Vector2.ONE * 30))
	for pin in pins:
		used.append(Rect2(pin.at - Vector2.ONE * 11, Vector2.ONE * 22))
	used.append(Rect2(project(center) - Vector2.ONE * 10, Vector2.ONE * 20))
	for spot in compass.hostiles:
		used.append(Rect2(spot - Vector2.ONE * 10, Vector2.ONE * 20))
	for region in compass.regions:
		used.append(Rect2(region.emblem - Vector2.ONE * 10, Vector2.ONE * 20))
	if story:
		preload("res://homeland_labels.gd").draw(self, used)
		return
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
		if not map.has_point(pos) or not fog.known(world_point(area)):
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
				var tint := Color("8a9ba6") if _across_seal(world_point(area)) else IVORY
				_caption(p + Vector2.DOWN * 5, title, pt, tint, 5)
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


func _draw() -> void:
	if frame.is_empty():
		return
	var extent: float = (
		maxf(expedition.w, expedition.d) * 1.08
		if expedition
		else (story.d if story else (116.0 if center.x > 150 else 138.0))
	)
	if expanded and nearby_chart and story:
		extent = 96.
	factor = map.size.y / extent if expanded else [2.1, 3.2, 5.2][options.magnification]
	if _spirit_chart():
		preload("res://atlas_route.gd").spirit(self)
		return
	compass.inspect(self)
	if expanded:
		draw_rect(Rect2(Vector2.ZERO, size), Color("07111abd"))
		draw_rect(window, INK)
		draw_rect(window.grow(-1), GOLD, false, 1.5)
		draw_rect(window.grow(-4), Color("836b41"), false, 1)
	_backdrop()
	compass.gathering(self)
	preload("res://atlas_route.gd").draw(self)
	if expanded:
		fog.draw(self)
		guide_arrow = Vector2.INF
		var goal := center + compass.bearing
		if compass.target_id and not preview and (not fog.known(goal) or not map.grow(-5).has_point(project(goal))):
			if not service and map.grow(-20).has_point(project(goal)):
				compass.highlight(self, project(goal), 19.)
			var dir := compass.bearing.normalized()
			var arrow := project(center) + dir * clampf(factor * 7., 27., 44.)
			if map.grow(-14).has_point(arrow):
				guide_arrow = arrow
				compass.destinations.append(arrow)
				draw_set_transform(arrow, dir.angle() + PI * .5)
				compass.icon(self, "route", Vector2.ZERO, 26)
				draw_set_transform(Vector2.ZERO)
		_arrange()
		draw_rect(map, Color("b29a6e"), false, 1.5)
		hover = _hit(mouse)
		PANEL.draw(self)
		if not coaches.opened:
			PANEL.ferry_trail(self)
		_titles()
		for pin in pins:
			if pin.site == hover:
				draw_circle(pin.at, 13, IVORY, false, 2, true)
			if pin.site.id == compass.target_id:
				compass.highlight(self, pin.at)
			_symbol(pin.at, _site_badge(pin.site))
	else:
		compass.local(self)
	for spot in compass.hostiles:
		compass.icon(self, "claw", spot, 19)
	compass.party(self)
	if not expanded:
		compass.rim(self)
	compass.controls(self)
	if expanded and coaches.opened:
		coaches.draw(self)
	elif expanded:
		PANEL.ferry_card(self)

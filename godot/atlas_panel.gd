extends RefCounted
## Commands stay tied to the server site, even when a pin has been displaced
## to clear another symbol or a search circle. Never derive a command from text.


static func _rows(a, below: bool) -> Array[Dictionary]:
	var wild: bool = a.expedition.get("id") == "wild"
	var entries: Array[Dictionary] = []
	var ids: Array = []
	if wild:
		var local: Dictionary = a.preview if a.preview else a._district_at(a.center.y)
		for site in a.world.sites:
			if site.get("wild") and site.get("to") and a._district_at(site.z) == local:
				ids.append(site.id)
	elif a.expedition:
		ids = [a.frame.get("frontier", {}).get("checkpoint", ""), "cf00"]
	elif a.story:
		for source in a.frame.get("fellow", {}).get("sources", []):
			if a.supply_name(source.id):
				ids.append(source.id)
		ids.append(a.frame.get("detour", {}).get("destination", ""))
	elif not below:
		ids = ["camp", "warden", "market", "recruit", "gateway", "roads"]
	elif a._dungeon(a.center) == "Ninth Lock":
		ids = [a.frame.get("flotilla", {}).get("site", ""), "amber_lock_dock", "amber_lock_exit"]
	elif a.center.x > 310:
		ids = (
			["amber_return"]
			if a.center.y < -34
			else ["amber_exit", "elm_key", "ash_key", "yew_key", "amber_arch"]
		)
	else:
		ids = ["vault_exit", "dawn", "dusk", "vault_seal", "vault_return"]
	if not a.preview:
		ids.push_front(a.compass.target_id)
	var sites := {}
	if a.compass.field_target and not a.preview:
		sites[a.compass.field_target.id] = a.compass.field_target
	var services := []
	for site in a.world.sites:
		if a.puzzle_landmark(site):
			ids.append(site.id)
		elif a.homeland_service(site):
			services.append(site.id)
		if (site.id in ids or site.id in services) and a._on_layer(site) and not a.compass.resource(site):
			if not a.expanded or site.id == a.compass.target_id or a.fog.known(a.world_point(site)):
				sites[site.id] = site
	ids.append_array(services)
	for id in ids:
		if sites.has(id):
			entries.append(sites[id])
			sites.erase(id)
	if a.preview:
		entries.push_front({"id": "@local", "name": "Show my party", "kind": "gate"})
	if a.frame.get("coaches"):
		entries = entries.filter(func(s): return s.id != "camp")
		entries.push_front({"id": "@coach", "name": "Far Roads coaches", "kind": "gate"})
	return entries


static func _label(a, pos: Vector2, word: String, pt: int, width: float, color: Color):
	var font := ThemeDB.fallback_font
	while pt > 12 and font.get_string_size(word, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > width:
		pt -= 1
	var left := (pos - Vector2(width * .5, -pt * .35)).round()
	a.draw_string(font, left, word, HORIZONTAL_ALIGNMENT_CENTER, width, pt, color)


static func _card(a, rect: Rect2):
	a.pin_button = Rect2()
	if a.service:
		a.journal = Rect2()
		if a.can_pin_choice():
			a.pin_button = rect
		a.draw_rect(rect, Color("254346") if a.pin_button.has_point(a.mouse) else Color("152831"))
		a.draw_rect(rect, a.GOLD, false)
		var middle := rect.get_center()
		var pt := 20 if a.portrait else 16
		var width := rect.size.x - 14
		var spacing := 21 if a.pin_button.has_area() else 13
		_label(a, middle - Vector2(0, spacing), a.service.name, pt, width, a.GOLD)
		var point: Vector2 = a.world_point(a.service)
		var status := "Unexplored"
		if a.fog.known(point):
			status = "Marked on map" if a.map.grow(-5).has_point(a.project(point)) else "Outside view"
		if a.pin_button.has_area():
			_label(a, middle, status, pt - 2, width, a.IVORY)
			status = "Unpin from minimap" if a.choice_pin else "Pin to minimap"
		_label(a, middle + Vector2(0, spacing), status, pt - 1, width, a.AQUA if a.pin_button.has_area() else a.IVORY)
		return
	a.journal = rect
	var hot: bool = rect.has_point(a.mouse)
	var active: bool = a.options.objective and not a.tracked.is_empty()
	a.draw_rect(rect, Color("243c43") if hot else Color("152831"))
	a.draw_rect(rect, a.GOLD if hot else Color("516c70"), false)
	var heading := "Journal"
	var task := ""
	if active:
		if a.tracked.get("hunt"):
			heading = "Lv %d" % a.tracked.level
		var progress: String = preload("res://field_journal.gd").story_progress(a.tracked).trim_suffix(" steps complete")
		if a.tracked.get("offer"):
			progress = "Quest available"
		if progress:
			heading += "   ·   " + progress
		task = a.tracked.get("objective", "")
		if a.tracked.get("offer"):
			task = preload("res://field_journal.gd").tracker_line(a.tracked, a.frame)
		elif preload("res://field_journal.gd").has_stations(a.frame, a.tracked) and a.frame.detour.get("map_clue"):
			task = a.frame.detour.map_clue
		elif a.tracked.get("ready", false) and a.tracked.get("label", ""):
			task = a.tracked.label
	var pos := rect.get_center()
	var width := rect.size.x - 16
	var pt := 20 if a.portrait else 15
	_label(
		a,
		Vector2(pos.x, rect.position.y + pt) if task else pos,
		heading + "   ›",
		pt,
		width,
		a.AQUA
	)
	if task:
		var font := ThemeDB.fallback_font
		var lines: PackedStringArray = []
		var body := 19 if a.portrait else 15
		while body >= 12:
			lines.clear()
			var line := ""
			for word in task.split(" ", false):
				var test := (line + " " + word).strip_edges()
				if (
					line
					and font.get_string_size(test, HORIZONTAL_ALIGNMENT_LEFT, -1, body).x > width
				):
					lines.append(line)
					line = word
				else:
					line = test
			lines.append(line)
			if lines.size() <= 2:
				break
			body -= 1
		if lines.size() > 2:
			lines[1] = lines[1] + "…"
		var y := rect.position.y + pt + body + 7
		if lines.size() == 1:
			y += body * .48
		for i in mini(2, lines.size()):
			_label(a, Vector2(pos.x, y + i * (body + 2)), lines[i], body, width, a.IVORY)


static func _tree_status(site: Dictionary, lights: int) -> String:
	var bit := preload("res://amber_court.gd").TREES.find(site.id)
	if bit < 0:
		return ""
	var status := "Lit" if lights & (1 << bit) else "Off"
	return "%s  ·  %s" % [site.name, status]


static func _button(a, box: Rect2, site: Dictionary):
	a.shortcuts[box] = site
	var active: bool = site.id == a.compass.target_id
	var fill := Color("554328") if active else Color("22343a")
	var edge: Color = a.GOLD if active else Color("716445")
	var focused: bool = site.id == a.landmark_id
	if focused:
		edge = a.AQUA
		fill = Color("17454a")
	a.draw_rect(box, Color("405653") if box.has_point(a.mouse) else fill)
	a.draw_rect(box, edge, false, 1)
	var inset := 23 if a.portrait else 17
	var ip := Vector2(box.position.x + inset, box.get_center().y)
	var text: String = site.name
	var supply: String = a.supply_name(site.id)
	if supply:
		text = "Track " + supply
	if site.id == a.frame.get("mount", {}).get("vendor", ""):
		text = "Trade & stable"
	var icon: String = "leader" if site.id == "@local" else a._site_badge(site)
	if active:
		text = preload("res://quest_route.gd").bearing(a.compass.bearing)
		if not a.service and icon not in a.HOST_LABELS:
			icon = "quest"
	if focused:
		var direction := preload("res://quest_route.gd").bearing(a.world_point(site) - a.center)
		if box.size.y >= 38:
			var center := box.get_center() + Vector2.RIGHT * (inset - 3)
			var width := box.size.x - inset * 2 - 6
			a.compass.icon(a, icon, ip, 29 if a.portrait else 22)
			_label(a, center - Vector2(0, box.size.y * .22), text, 17 if a.portrait else 14, width, a.AQUA)
			_label(a, center + Vector2(0, box.size.y * .22), direction, 15 if a.portrait else 12, width, a.IVORY)
			return
		text = direction
	if active and not a.service and a.tracked.get("search_nearby") and site.id == a.tracked.get("next_site"):
		text = site.name if a.fog.known(a.world_point(site)) else "Search area"
	if site.kind == "dial" and a.fog.known(a.world_point(site)):
		var tree := _tree_status(site, int(a.frame.get("lights", 0)))
		if tree:
			if active and box.size.y >= 38:
				var center := box.get_center() + Vector2.RIGHT * (inset - 3)
				var width := box.size.x - inset * 2 - 6
				a.compass.icon(a, icon, ip, 29 if a.portrait else 22)
				_label(a, center - Vector2(0, box.size.y * .22), tree, 17 if a.portrait else 14, width, a.GOLD)
				_label(a, center + Vector2(0, box.size.y * .22), text, 15 if a.portrait else 12, width, a.IVORY)
				return
			text = tree + "   " + text if active else tree
	a.compass.icon(a, icon, ip, 29 if a.portrait else 22)
	_label(
		a,
		box.get_center() + Vector2.RIGHT * (inset - 3),
		text,
		18 if a.portrait else 15,
		box.size.x - inset * 2 - 6,
		a.GOLD if active else a.IVORY
	)


static func _key_mark(a, key: String, at: Vector2, extent: float) -> void:
	match key:
		"rock":
			var box := Rect2(at - Vector2(.32, .4) * extent, Vector2(.64, .8) * extent)
			a.draw_rect(box, Color("f7c48d"))
			a.draw_rect(box.grow(-2.), Color("463936"))
		"spray":
			for offset in [-.33, 0., .33]:
				var ridge: PackedVector2Array = a.breaker(Vector2.ONE * extent * .83, offset)
				for i in ridge.size():
					ridge[i] += at
				a.draw_polyline(ridge, Color("d5ffff"), 1.45, true)
		_:
			a.compass.icon(a, key, at, extent)


static func _legend(a, start: Vector2, height: float):
	var keys := ["house", "folk", "leader", "portal", "chest", "quest"]
	var labels := [
		"Camp & trade", "People", "Party leader", "Gates & bells", "Found treasure", "Objectives"
	]
	if a.expedition and a.expedition.get("id") != "wild":
		labels = ["Stations", "Crews", "Party leader", "Crossings", "Salvage", "Objectives"]
	if a.story:
		keys[4] = "heritage"
		labels[4] = "Heritage puzzle"
	if a.pins.any(func(pin): return not a._host_status(pin.site).is_empty()):
		if a.portrait or height < 214:
			keys = ["folk", "leader", "portal"]
			labels = ["People", "Party leader", "Gates & bells"]
		for status in a.HOST_LABELS:
			keys.append(status)
			labels.append(a.HOST_LABELS[status])
	if a.frame.get("launch", {}).get("boating") and not a.preview and not a.wide_chart:
		keys = ["leader", "rock", "quest", "portal", "folk"]
		labels = ["Party leader", "Reef rocks", "Objectives", "Ferries & bells", "People"]
		if a.frame.launch.get("spray"):
			keys.insert(2, "spray")
			labels.insert(2, "White water")
	if a.portrait:
		var columns := 2 if height > 102 else 3
		var stride := minf(40., height / ceilf(6. / columns))
		var span: float = a.map.size.x / columns
		for i in keys.size():
			var at := (
				start
				+ Vector2(
					(i % columns + .5 - columns * .5) * span,
					(floori(i / float(columns)) + .5) * stride
				)
			)
			_key_mark(a, keys[i], at - Vector2(span * .5 - 22, 0), 24)
			_label(a, at + Vector2.RIGHT * 14, labels[i], 16, span - 43, a.IVORY)
		return
	a.draw_line(start - Vector2(96, 0), start + Vector2(96, 0), Color("886936"), 1)
	a._caption(start + Vector2.DOWN * 18, "M A P   K E Y", 12, a.GOLD)
	var stride := minf(29., (height - 25.) / keys.size())
	for i in keys.size():
		var p := start + Vector2.DOWN * (25. + (i + .5) * stride)
		_key_mark(a, keys[i], p - Vector2(76, 0), minf(23., stride - 1.))
		a.draw_string(
			ThemeDB.fallback_font,
			p + Vector2(-55, 5),
			labels[i],
			HORIZONTAL_ALIGNMENT_LEFT,
			-1,
			14,
			a.IVORY
		)


static func _levels(a) -> String:
	return _range_text(_patrol_range(a, a.expedition))


static func _range_text(span: Vector2i) -> String:
	if span.y <= 0:
		return ""
	return "Lv %d" % span.y if span.x == span.y else "Lv %d–%d" % [span.x, span.y]


static func district_range(a, sheet: Dictionary) -> Vector2i:
	var id: String = sheet.get("quest", "")
	if not id:
		return Vector2i.ZERO
	if not a.patrol_ranges.has(id):
		a.patrol_ranges[id] = _patrol_range(a, sheet)
	return a.patrol_ranges[id]


static func _patrol_range(a, bounds: Dictionary) -> Vector2i:
	var low := 1000
	var high := 0
	for patrol in a.world.get("patrols", []):
		var pos: Vector2 = a.world_point(patrol)
		if a.story and not bounds:
			if absf(pos.x - a.story.x) >= 48:
				continue
		elif bounds:
			if bounds.get("quest") and a._district_at(pos.y) != bounds:
				continue
			var delta: Vector2 = (pos - a.world_point(bounds)).abs()
			if delta.x > bounds.w * .5 or delta.y > bounds.d * .5:
				continue
		elif a.center.x > 150:
			if pos.x <= 150 or a._in_frontier(pos) or a._dungeon(pos) != a._dungeon(a.center):
				continue
		elif absf(pos.x) > 150 or absf(pos.y) > 118:
			continue
		low = mini(low, int(patrol.level))
		high = maxi(high, int(patrol.level))
	return Vector2i(low, high) if high else Vector2i.ZERO


static func destination(a, middle: Vector2, title: String, width: float, ink: Color, sheet: Dictionary) -> void:
	var span := district_range(a, sheet)
	var pt := 18 if a.portrait else 16
	if span.y == 0:
		_label(a, middle, title, pt, width, ink)
		return
	var hero := int(a.frame.get("level", 1))
	var nearest := clampi(hero, span.x, span.y)
	var tint := preload("res://field_journal.gd").level_color(nearest, hero)
	_label(a, middle - Vector2(0, 10), title, pt, width, ink)
	_label(a, middle + Vector2(0, 10), _range_text(span), pt - 1, width, tint)


static func draw(a):
	var below: bool = a.center.x > 150 and a.expedition.is_empty()
	var rows := _rows(a, below)
	var title: String = (
		a.expedition.name
		if a.expedition
		else (a.story.name if a.story else (a._dungeon(a.center) if below else "Kingfisher Vale"))
	)
	if a.frame.get("visiting") and a.story:
		title = a.frame.story.name
	var place: String = a.heading if a.heading != title else ""
	if a.preview:
		place = "Party in " + str(a._district_at(a.center.y).name)
	elif a.wide_chart:
		place = "Select a district to inspect"
	var levels := "You · Lv %d" % a.frame.get("level", 1) if a.wide_chart else _levels(a)
	if levels:
		place = levels + ("  ·  " + place if place else "")
	var wild: bool = a.expedition.get("id") == "wild"
	var nearby: bool = not a.story.is_empty() and a.story.get("d", 0.) > 96.
	a.chart_switch = Rect2()
	if a.portrait:
		var x: float = a.window.get_center().x
		var y: float = a.window.position.y
		a.close = Rect2(a.window.end.x - 66, y + 8, 57, 57)
		a._caption(a.close.get_center() + Vector2.DOWN * 9, "×", 31, a.GOLD)
		a._compass(Vector2(a.window.position.x + 38, y + 44), 19)
		_label(a, Vector2(x, y + 26), title, 24, a.window.size.x - 262, a.IVORY)
		_label(
			a,
			Vector2(x, y + 56),
			_hint(a) if a.hover or a.mouse.distance_to(a.guide_arrow) < 18. else (place if place else "Tap open ground to move"),
			17,
			a.window.size.x - 262,
			a.AQUA
		)
		y = a.map.end.y + 11
		_card(a, Rect2(a.map.position.x, y, a.map.size.x, 80))
		var width: float = a.map.size.x * .5 - 5
		for i in rows.size():
			var pos := Vector2(
				a.map.position.x + (width + 10) * (i % 2), y + 92 + 68 * floori(i / 2.)
			)
			_button(a, Rect2(pos, Vector2(width, 59)), rows[i])
		var slots := ceili(rows.size() / 2.)
		if wild:
			slots = maxi(2, slots)
			if rows.size() <= 2:
				var hint := "Tap open ground to move"
				if a.wide_chart:
					hint = "Tap a district to inspect"
				elif a.preview:
					hint = "District preview"
				_label(a, Vector2(x, y + 188), hint, 17, a.map.size.x, a.AQUA)
		if wild or nearby:
			a._switch_at(Rect2(a.map.position.x, y + 92 + 68 * slots, a.map.size.x, 59))
		var footer := y + 92 + 68 * (slots + int(wild or nearby))
		var free: float = a.window.end.y - footer - 12
		if free >= 65:
			_legend(a, Vector2(x, footer), free)
	else:
		var x: float = a.map.end.x + 115
		var y: float = a.map.position.y
		a.close = Rect2(a.window.end.x - 49, a.window.position.y + 5, 44, 44)
		a._caption(a.close.get_center() + Vector2.DOWN * 7, "×", 24, a.GOLD)
		a._compass(Vector2(x, y + 37), 26)
		_label(a, Vector2(x, y + 86), title, 21, 204, a.IVORY)
		_label(
			a, Vector2(x, y + 110), place if place else "Click open ground to move", 14, 204, a.AQUA
		)
		_card(a, Rect2(x - 100, y + 129, 200, 68))
		var count := maxi(4, rows.size()) + 1 if wild else rows.size() + int(nearby)
		var height: float = a.map.size.y
		var stride := minf(48., (height - 407.) / maxi(count, 1))
		var top := y + 207.
		for i in rows.size():
			_button(a, Rect2(x - 100, top + i * stride, 200, stride - 4), rows[i])
		if wild or nearby:
			a._switch_at(Rect2(x - 100, top + (count - 1) * stride, 200, stride - 4))
		var line := top + stride * count + 9.
		_legend(a, Vector2(x, line), a.map.end.y - line - 39.)
		_label(
			a,
			Vector2(x, a.map.end.y - 18),
			_hint(a),
			15,
			202,
			a.GOLD
		)


static func ferry_details(a, site: Dictionary) -> Dictionary:
	if site.get("kind") != "ferry" or not a.fog.known(a.world_point(site)):
		return {}
	if site.id in a.frame.get("open_ferries", []):
		for landing in a.world.sites:
			if landing.id == site.destination:
				return {"to": landing.id, "status": "Free passage", "detail": "Sail to " + landing.name}
	var lead: Dictionary = a.frame.get("ferry_leads", {}).get(site.requires, {})
	if lead:
		return {"to": lead.id, "status": "Closed · " + lead.label, "detail": lead.preview, "route": lead.get("bank_route", {})}
	return {"to": "", "status": "Ferry closed", "detail": "Visit the landing"}


static func bank_dots(a, route: Dictionary) -> PackedVector2Array:
	var dots := PackedVector2Array()
	var waypoints: Array = route.get("via", [])
	for i in range(1, waypoints.size()):
		var start := Vector2(waypoints[i - 1].x, waypoints[i - 1].z)
		var end := Vector2(waypoints[i].x, waypoints[i].z)
		var steps := maxi(1, ceili(a.project(start).distance_to(a.project(end)) / 8.))
		for j in steps:
			var at := start.lerp(end, float(j) / steps)
			var screen: Vector2 = a.project(at)
			if a.map.grow(-4.).has_point(screen) and a.fog.known(at):
				dots.append(screen)
	return dots


static func ferry_trail(a) -> void:
	var route: Dictionary = ferry_details(a, a.hover).get("route", {})
	for dot in bank_dots(a, route):
		a.draw_circle(dot, 3.2, Color("0b1722"), true, -1., true)
		a.draw_circle(dot, 2., a.GOLD, true, -1., true)


static func ferry_card(a) -> void:
	var details := ferry_details(a, a.hover)
	if not details:
		return
	var origin := Vector2.INF
	var target := Vector2.INF
	for pin in a.pins:
		if pin.site.id == a.hover.id:
			origin = pin.at
		elif pin.site.id == details.to:
			target = pin.at
	if not origin.is_finite():
		return
	var color: Color = a.AQUA if a.hover.id in a.frame.get("open_ferries", []) else a.GOLD
	if target.is_finite():
		a.draw_arc(target, 16, 0, TAU, 36, color, 2.5, true)
	var width := minf(262., a.map.size.x - 8.)
	var x := clampf(origin.x - width * .5, a.map.position.x + 4., a.map.end.x - width - 4.)
	var route: Dictionary = details.get("route", {})
	var height := 134. if route else 85.
	var above := origin.y - height - 22.
	var below := origin.y + 22.
	var y := above if above >= a.map.position.y and (target.y >= origin.y or below + height > a.map.end.y) else below
	var box := Rect2(x, y, width, height)
	a.draw_rect(box, Color("0b1722fa"))
	a.draw_rect(box, color, false, 1.5, true)
	var mid := box.position + Vector2(width * .5, 19.)
	_label(a, mid, a.hover.name, 18, width - 14., a.IVORY)
	_label(a, mid + Vector2.DOWN * 25., details.status, 16, width - 14., color)
	_label(a, mid + Vector2.DOWN * 49., details.detail, 15, width - 14., a.IVORY)
	if route:
		a.draw_line(box.position + Vector2(14., 84.), box.position + Vector2(width - 14., 84.), Color("4c6269"))
		_label(a, mid + Vector2.DOWN * 79., route.bridge, 15, width - 14., a.AQUA)
		_label(a, mid + Vector2.DOWN * 100., route.shore, 15, width - 14., a.AQUA)


static func _hint(a) -> String:
	if a.hover:
		if a.hover.id == a.compass.target_id and not a.fog.known(a.world_point(a.hover)):
			return a.service.name if a.service else "Tracked objective"
		var supply: String = a.supply_name(a.hover.id)
		if supply:
			return supply if a.hover.id == a.compass.target_id else "Track " + supply
		var status: String = a._host_status(a.hover)
		if status:
			return a.hover.name + " · " + a.HOST_LABELS[status]
		return a.hover.name
	if a.mouse.distance_to(a.guide_arrow) < 18.:
		var label: String = a.service.name if a.service else "Objective"
		return label + "  ·  " + preload("res://quest_route.gd").bearing(a.compass.bearing)
	if a.map.has_point(a.mouse) and not a.fog.known(a.unproject(a.mouse)):
		return "Unexplored"
	if a.preview:
		return "District preview"
	if a.wide_chart:
		return "Choose a district"
	return "Explore to reveal the map"


static func districts(a):
	var side := -1
	var width: float = minf(a.map.size.x * .29, 183.)
	var local: Dictionary = a._district_at(a.center.y)
	var visited: Dictionary = a.fog.districts(a)
	for sheet in a.world.wilderness.charts:
		if sheet != local and not visited.has(sheet.name):
			continue
		var point: Vector2 = a.project(a.world_point(sheet))
		var middle := point + Vector2(side * .335 * a.map.size.x, 0.)
		var size := Vector2(width, 53 if a.portrait else 44)
		var box := Rect2(middle - size * .5, size)
		var edge := middle - Vector2.RIGHT * side * width * .5
		a.district_tabs[box] = sheet
		a.draw_line(point, edge, Color("ecd69099"), 1.4, true)
		var current: bool = sheet == local
		var ink: Color = a.GOLD if current else a.IVORY
		a.draw_rect(box, Color("375650") if box.has_point(a.mouse) else Color("13232cf2"))
		a.draw_rect(box, a.GOLD if current else Color("7e9490"), false, 1.5)
		a._diamond(edge, 3, a.GOLD)
		destination(a, middle, sheet.name + "   ›", width - 12, ink, sheet)
		side *= -1

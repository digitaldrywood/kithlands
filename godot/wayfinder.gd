extends RefCounted

const MAP_RADIUS := 82.0
const ASSETS := preload("res://compass_options.gd").TEXTURES
const RESOURCE_KINDS := ["mine", "fish", "gather", "herbs", "plant"]
const MOSS := Color("bbef76")
const GOLD := Color("fff0ab")
const INK := Color("0e1720")

var menu := Rect2()
var zoom := Rect2()
var regions: Array[Dictionary] = []
var resource_points: Array[Vector2] = []
var field_target: Dictionary = {}
var target_id := ""
var bearing := Vector2.ZERO
var hostiles: Array[Vector2] = []
var destinations: Array[Vector2] = []
var allies: Array[Dictionary] = []
const ROLE_MARKS := {"Tank": "defender", "Healer": "mender", "DPS": "striker"}


static func area_name(areas: Array, point: Vector2) -> String:
	for area in areas:
		var delta := (Vector2(area.x, area.z) - point).abs()
		if area.name and delta.x <= area.w * 0.5 and delta.y <= area.d * 0.5:
			return area.name
	return ""


func resource(site: Dictionary) -> bool:
	return site.get("resource", false) or site.kind in RESOURCE_KINDS


func in_region(point: Vector2) -> bool:
	for region in regions:
		if point.distance_to(region.at) < region.radius:
			return true
	return false


func is_resource_point(point: Vector2) -> bool:
	for node in resource_points:
		if node.distance_to(point) < .9:
			return true
	return false


func inspect(a) -> void:
	resource_points.clear()
	hostiles.clear()
	if a.options.enemies and a.options.allowed and a.frame.get("enemies"):
		for foe in a.frame.enemies:
			if a.expanded and not a.fog.known(a.world_point(foe)):
				continue
			var location: Vector2 = a.project(a.world_point(foe))
			if foe.hp > 0 and foe.id in a.frame.get("animal_tracks", []) and _visible(a, location, 9):
				hostiles.append(location)
	target_id = ""
	bearing = Vector2.ZERO
	var action: String = a.tracked.get("action", "")
	var next: String = (
		action.substr(4) if action.begins_with("use:") else a.tracked.get("next_site", "")
	)
	if a.tracked.get("search_nearby") and not a.expanded:
		next = ""
	field_target = {}
	if a.options.objective and not a.frame.get("hide_objective"):
		field_target = a.tracked.get("beacon", a.tracked.get("trophy_site", {}))
	var locating: bool = a.expanded and not a.service.is_empty()
	if not a.expanded and a.choice_pin and a._active_choice(a.choice_pin.id):
		field_target = {}
		next = a.choice_pin.id
	if locating:
		field_target = a.service if a.service.get("kind") == "evidence" else {}
		next = a.service.id
	if field_target:
		next = ""
		target_id = field_target.id
		bearing = a.world_point(field_target) - a.center
	if not locating and (not a.options.objective or a.frame.get("hide_objective")):
		next = ""
	for site in a.layer_sites():
		if resource(site):
			if a._on_layer(site):
				resource_points.append(a.world_point(site))
		elif next and next == site.id and a._on_layer(site):
			target_id = next
			bearing = a.world_point(site) - a.center
	var turn: Dictionary = a.frame.get("guide_turn", {})
	if not a.expanded and target_id and turn.get("site") == target_id:
		var leg: Vector2 = a.world_point(turn) - a.center
		if leg.length_squared() > .0001:
			bearing = leg.normalized() * maxf(2., leg.length())


func highlight(a, at: Vector2, radius := 14.) -> void:
	var amber := Color("ffcd39")
	a.draw_circle(at, radius, Color(amber, .26), true, -1, true)
	a.draw_circle(at, radius, Color(INK, .8), false, 4., true)
	a.draw_circle(at, radius, amber, false, 2., true)


func _leader(a, p: Vector2, d: float, forward: Vector2) -> void:
	var tip := p + forward * d * .52
	var base := p - forward * d * .36
	var notch := p - forward * d * .15
	var wing := forward.orthogonal() * d * .35
	var edge := PackedVector2Array([tip, base + wing, notch, base - wing, tip])
	a.draw_polyline(edge, INK, 5., true)
	a.draw_colored_polygon(PackedVector2Array([tip, base + wing, notch]), Color("8bffff"))
	a.draw_colored_polygon(PackedVector2Array([tip, notch, base - wing]), Color("27b6e0"))
	a.draw_polyline(edge, Color("caffff"), 1.2, true)


func icon(a, kind: String, p: Vector2, d: float, tint := Color.WHITE) -> void:
	if kind == "leader":
		_leader(a, p, d, Vector2.UP)
		return
	if kind == "ferry_closed":
		icon(a, "ferry", p, d, Color("abb2bf"))
		var seal := p + Vector2(.34, .32) * d
		a.draw_circle(seal, d * .25, INK, true, -1, true)
		a.draw_line(seal - Vector2.RIGHT * d * .15, seal + Vector2.RIGHT * d * .15, GOLD, 2., true)
		return
	if kind in ["offer", "active", "ready"]:
		var ink := Color("c1d0df") if kind == "active" else Color("ffdb55")
		var radius := d * .5
		a.draw_circle(p, radius, INK, true, -1, true)
		if kind == "ready":
			a.draw_circle(p, radius * .84, ink, true, -1, true)
			ink = INK
		else:
			a.draw_circle(p, radius * .86, ink, false, maxf(1., d * .06), true)
		var mark := "!" if kind == "offer" else "?"
		var font := ThemeDB.fallback_font
		var pt := roundi(d * .79)
		var offset := Vector2(-radius, pt * .36)
		a.draw_string_outline(font, p + offset, mark, HORIZONTAL_ALIGNMENT_CENTER, d, pt, 1, ink)
		a.draw_string(font, p + offset, mark, HORIZONTAL_ALIGNMENT_CENTER, d, pt, ink)
		return
	a.draw_texture_rect(
		ASSETS.get(kind, ASSETS.quest), Rect2(p - Vector2.ONE * d / 2, Vector2.ONE * d), false, tint
	)


func _visible(a, p: Vector2, r: float) -> bool:
	if a.expanded:
		return a.map.grow(-r).has_point(p)
	return a.map.get_center().distance_to(p) < MAP_RADIUS - r


func _avoid(pos: Vector2, occupied: Array[Vector2], gap: float, a) -> Vector2:
	for i in 28:
		var candidate := pos + Vector2.from_angle(i * 2.4) * sqrt(i) * 5.5
		if not _visible(a, candidate, gap * .55):
			continue
		var free := true
		for p in occupied:
			if candidate.distance_to(p) < gap:
				free = false
				break
		if free:
			return candidate
	return Vector2.INF


# Reserve the same screen space in every layer. Interactive map pins
# must remain clickable when a party enters a gathering search area.
func _reserve(a) -> void:
	destinations.clear()
	allies.clear()
	destinations.append(a.project(a.center))
	if not a.expanded and a.options.objective and bearing.length() > 1.2:
		destinations.append(a.map.get_center() + bearing.rotated(a.bearing).normalized() * 72)
	if a.options.party:
		for i in a.frame.party.size():
			if i == a.frame.leader:
				continue
			var pos: Vector2 = a.project(a.world_point(a.frame.party[i]))
			if not _visible(a, pos, 10):
				continue
			var at := _avoid(pos, destinations, 21, a)
			if at != Vector2.INF:
				var role: String = a.frame.party[i].get("role", "")
				allies.append({"at": at, "icon": ROLE_MARKS.get(role, "ally")})
				destinations.append(at)
				a.draw_line(pos, at, INK, 1.5, true)
	for p in hostiles:
		destinations.append(p)


func party(a) -> void:
	for ally in allies:
		icon(a, ally.icon, ally.at, 20)
	if not a.preview or _visible(a, a.project(a.center), 12):
		_leader(a, a.project(a.center), 24, a.leader_direction())


func gathering(a) -> void:
	regions.clear()
	_reserve(a)
	if not a.options.gathering or not a.frame.get("trackable"):
		return
	var visited := {}
	for site in a.layer_sites():
		if not resource(site) or not a._on_layer(site) or not site.id in a.frame.trackable:
			continue
		var point: Vector2 = a.world_point(site)
		if point.distance_to(a.center) > 28:
			continue
		# Fixed search cells stay put as the observer moves.
		var cell: Vector2 = (point / 12).floor() * 12 + Vector2(6, 6)
		if a.expanded and (not a.fog.known(point) or not a.fog.known(cell)):
			continue
		var symbol: String = a.frame.get("survey_icons", {}).get(site.id, "leaf")
		if not visited.has(cell):
			visited[cell] = []
		if symbol not in visited[cell]:
			visited[cell].append(symbol)
	for cell: Vector2 in visited:
		var at: Vector2 = a.project(cell)
		var r: float = a.factor * 9
		if a.expanded:
			if not a.map.has_point(at):
				continue
		else:
			var offset: Vector2 = at - a.map.get_center()
			if offset.length() > 110:
				continue
			at = a.map.get_center() + offset.limit_length(55)
			r = 26
		var away: Vector2 = at - a.project(a.center)
		var emblem := at
		if away.length() < 23:
			emblem += (
				away.normalized() * minf(r, 23.0 - away.length())
				if away.length() > 1
				else Vector2.UP * r
			)
		regions.append({"at": at, "radius": r, "emblem": emblem})
		for i in 4:
			a.draw_circle(at, r * (1.0 - .19 * i), Color(MOSS, .07), true, -1, true)
		for i in 14:
			a.draw_arc(at, r, TAU * i / 14, TAU * (i + .58) / 14, 6, Color(MOSS, .87), 1.8, true)
		var symbols: Array = visited[cell]
		for i in symbols.size():
			var desired := emblem + Vector2.RIGHT * (i - (symbols.size()-1)*0.5) * 20
			var marker := _avoid(desired, destinations, 21, a)
			if marker == Vector2.INF:
				continue
			destinations.append(marker)
			if i == 0:
				regions.back().emblem = marker
			a.draw_circle(marker, 10, INK, true, -1, true)
			icon(a, symbols[i], marker, 19)


func local_sites(a) -> Array:
	var radius: float = MAP_RADIUS / a.factor
	var ordinary: Array[Dictionary] = []
	var hosts: Array[Dictionary] = []
	if field_target and _visible(a, a.project(a.world_point(field_target)), 8):
		hosts.append(field_target)
	for site in a.layer_sites():
		if site.kind in ["search", "ceremony"] and site.id != target_id:
			continue
		var point: Vector2 = a.world_point(site)
		if point.distance_squared_to(a.center) > radius * radius:
			continue
		var pos: Vector2 = a.project(point)
		if not _visible(a, pos, 8) or resource(site) or not a._on_layer(site):
			continue
		if site.kind == "ferry" and not a.fog.known(point):
			continue
		var status: String = a._host_status(site)
		if site.id == target_id or status == "ready":
			hosts.push_front(site)
		elif status or site.kind == "ferry":
			hosts.append(site)
		else:
			ordinary.append(site)
	return hosts + ordinary


func local(a) -> void:
	var houses: Array[Vector2] = []
	for site in local_sites(a):
		var pos: Vector2 = a.project(a.world_point(site))
		var badge: String = a._site_badge(site)
		# The round map indicates a cluster of stores with one house. The
		# expanded map still exposes every individual destination.
		if badge == "house" and site.id != target_id:
			if houses.any(func(p: Vector2): return p.distance_to(pos) < 25):
				continue
			houses.append(pos)
		var at := _avoid(pos, destinations, 22, a)
		if at == Vector2.INF:
			continue
		destinations.append(at)
		if at.distance_to(pos) > 12:
			a.draw_line(pos, at, Color("efcd866b"), 1, true)
		if site.id == target_id:
			highlight(a, at, 12.)
		icon(a, badge, at, 21)


func rim(a) -> void:
	var p: Vector2 = a.map.get_center()
	icon(a, "rose", p, 200, Color(Color.WHITE, .4 + .6 * a.options.opacity))
	var north := p + Vector2.UP.rotated(a.bearing) * 87
	a._caption(north + Vector2.DOWN * 5, "N", 15, GOLD)
	if a.options.objective and bearing.length() > 1.2:
		var direction := bearing.rotated(a.bearing).normalized()
		a.draw_set_transform(p + direction * 72, direction.angle() + PI * .5)
		icon(a, "route", Vector2.ZERO, 26)
		a.draw_set_transform(Vector2.ZERO)
	var label: String = a.heading if a.heading else "Kingfisher Vale"
	if a.choice_pin and target_id == a.choice_pin.id:
		label = "%s  ·  %d m" % [a.choice_pin.name, ceili(bearing.length())]
	var tall: bool = a.size.x > 250
	var height := 36 if tall else 24
	var plate := Rect2(0, a.size.y - height, a.size.x, height)
	a.draw_rect(plate, Color("0b111be6"))
	a.draw_rect(plate, Color("926c40"), false)
	a._caption(plate.get_center() + Vector2.DOWN * (7 if tall else 5), label, 21 if tall else 14, a.GOLD, 0)


func controls(a) -> void:
	if a.expanded:
		menu = (
			Rect2(a.window.position + Vector2(70, 10), Vector2(58, 58))
			if a.portrait
			else Rect2(a.map.end.x + 15, a.window.position.y + 13, 46, 46)
		)
	elif a.size.x > 250:
		menu = Rect2(214, 5, 103, 103)
		zoom = Rect2(214, 111, 103, 103)
	else:
		menu = Rect2(-2, 152, 44, 44)
		zoom = Rect2(158, 152, 44, 44)
	icon(a, "tune", menu.get_center(), menu.size.x)
	if not a.expanded:
		icon(a, "lens", zoom.get_center(), zoom.size.x)

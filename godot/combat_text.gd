extends Node2D
## Project every hit once at impact, in canvas units. Reserve the entire ascent
## so simultaneous impacts on the front line don't overwrite each other.

const Bloom := preload("res://support_bloom.gd")
const CastImpact := preload("res://cast_impact.gd")
const INK := Color("130d19")
const LIFETIME := .94
var active: Array[Dictionary] = []
var font: Font = ThemeDB.fallback_font
var canvas := Vector2.ZERO


func _process(delta: float) -> void:
	if active.is_empty():
		return
	for i in range(active.size() - 1, -1, -1):
		active[i].age += delta
		if active[i].age >= LIFETIME:
			active.remove_at(i)
	queue_redraw()


static func _incoming(actors: Dictionary, hit: Dictionary, target: Node3D, contact: bool) -> Vector3:
	if not contact and hit.kind != "slash" and not hit.get("projectile", ""):
		return Vector3.ZERO
	var source: Node3D = actors.get(hit.get("bounce_from", hit.actor))
	if not is_instance_valid(source):
		return Vector3.ZERO
	var offset := source.global_position - target.global_position
	return -source.global_basis.z if contact and offset.is_zero_approx() else offset


func impact(game, hit: Dictionary, target, tint: Color, contact := false, contact_point := Vector3.INF) -> void:
	var at: Vector3 = target.global_position + Vector3.UP * target.anchor_height * .92
	if game.camera.is_position_behind(at):
		return
	var point: Vector2 = game.camera.unproject_position(at)
	var view := get_viewport_rect()
	if not view.grow(90).has_point(point):
		return
	if view.size != canvas:
		active.clear()
		canvas = view.size
	var scale_ui: float = game.hud.sheet.scale.x
	var reduced: bool = game.shelf.settings.values.motion > 0
	if not hit.has("recipients"):
		Bloom.land(target, hit, reduced, game.state.party)
	var incoming := _incoming(game.actors, hit, target, contact)
	CastImpact.land(target, hit, game.state.party, reduced, incoming, contact_point)
	var word: String = hit.kind.capitalize() if hit.amount == 0 else "%+d" % -int(hit.amount)
	if hit.kind == "technique":
		word = hit.label
		tint = Color("92eaff")
	var amount: int = int(hit.amount)
	var absorbed := int(hit.get("absorbed", 0)) if hit.kind == "hit" else 0
	if amount == 0 and absorbed > 0:
		word = "%d blocked" % absorbed
		tint = Color("86edff")
	elif amount == 0:
		for item in active:
			if (
				item.word == word
				and item.age < .11
				and point.distance_to(item.point) < 145 * scale_ui
			):
				return
	var base := 25 if game.shelf.settings.values.numbers else 18
	var pixels := roundi((base if amount else base - 2) * scale_ui)
	var extent := font.get_string_size(word, HORIZONTAL_ALIGNMENT_LEFT, -1, pixels)
	var detail := ""
	var small := maxi(12, roundi(pixels * .82))
	if amount > 0 and absorbed > 0:
		detail = "%d blocked" % absorbed
	elif hit.get("stopped_cast"):
		detail = "Stopped " + str(hit.stopped_cast)
	if detail:
		var line := font.get_string_size(detail, HORIZONTAL_ALIGNMENT_LEFT, -1, small)
		extent.x = maxf(extent.x, line.x)
		extent.y += line.y
	var travel := 0. if reduced else 17. * scale_ui
	var room := extent + Vector2(14 * scale_ui, travel + 4 * scale_ui)
	var subjects: Array = [game.state.party[int(game.state.leader)]]
	if game.hud.foe:
		subjects.append(game.hud.foe)
	var silhouettes := preload("res://field_sign.gd").clearances(game.camera, subjects, game.actors)
	var location := _slot(point, room, game, scale_ui, silhouettes)
	if location == Vector2.INF:
		return
	active.append(
		{
			"point": point,
			"box": Rect2(location, room),
			"word": word,
			"detail": detail,
			"small": small,
			"pixels": pixels,
			"age": 0.,
			"tint": tint,
			"travel": travel,
			"stroke": roundi(5 * scale_ui),
			"baseline": font.get_ascent(pixels) + 2 * scale_ui
		}
	)
	queue_redraw()


# Actor captions are world-space billboards, while the numbers live in a
# canvas. Measure a camera-facing unit at the actual caption depth so zoom
# and portrait framing reserve the full name, including a cast or level.
func _reserve_badges(game, forbidden: Array[Rect2]) -> void:
	var camera: Camera3D = game.camera
	for actor in game.actors.values():
		var tag: Label3D = actor.badge
		if not tag.is_visible_in_tree() or tag.text.is_empty():
			continue
		var bounds := preload("res://field_sign.gd").caption_bounds(camera, tag)
		if bounds.has_area():
			# Leave breathing room for camera follow during the short ascent.
			forbidden.append(bounds.grow(10.))


func _notices(hud) -> Array[Rect2]:
	var areas: Array[Rect2] = []
	if not hud.get("overlay_areas") or not hud.sheet.is_visible_in_tree():
		return areas
	var screen: Transform2D = hud.sheet.get_global_transform_with_canvas()
	for area: Rect2 in hud.overlay_areas:
		areas.append(screen * area.grow(5.))
	return areas


func clear_casts(game, reserved: Array[Rect2], first: int) -> void:
	if active.is_empty():
		return
	var notices := _notices(game.hud)
	if not notices.is_empty():
		reserved = reserved + notices
	if first >= reserved.size():
		return
	var unit: float = game.hud.sheet.scale.x
	for i in range(active.size() - 1, -1, -1):
		var item := active[i]
		var box: Rect2 = item.box
		for j in range(first, reserved.size()):
			if not box.intersects(reserved[j]):
				continue
			var point := Vector2(box.get_center().x, item.point.y)
			var pos := _slot(point, box.size, game, unit, [], reserved)
			if pos.is_finite():
				item.box = Rect2(pos, box.size)
			else:
				active.remove_at(i)
			queue_redraw()
			break


func _slot(
	point: Vector2, room: Vector2, game, unit: float, silhouettes: Array[Rect2] = [],
	reserved: Array[Rect2] = []
) -> Vector2:
	var hud = game.hud
	var inset := 12 * unit
	var low := 12 * unit
	var high := canvas.y - 155 * unit - room.y
	var x := clampf(point.x - room.x * .5, inset, canvas.x - room.x - inset)
	var y := clampf(point.y - room.y, low, high)
	var focus: Rect2 = hud.pursue.get_rect().merge(hud.target.get_rect()).grow(7).grow_side(
		SIDE_BOTTOM, 37
	)
	var forbidden: Array[Rect2] = [
		Rect2(
			0,
			0,
			305 * unit,
			(preload("res://field_reticle.gd").guide_edge(hud) + 6.) * unit
		),
		Rect2(canvas.x - 247 * unit, 0, 247 * unit, 231 * unit),
		Rect2(focus.position * unit, focus.size * unit)
	]
	forbidden.append_array(_notices(hud) if reserved.is_empty() else reserved)
	_reserve_badges(game, forbidden)
	var marker := preload("res://field_reticle.gd").marker_rect(game)
	if marker.has_area():
		forbidden.append(marker.grow(8 * unit))
	for mark in preload("res://field_reticle.gd").cast_marks(game):
		forbidden.append(mark.box.grow(6 * unit))
	for item in active:
		forbidden.append(item.box)
	var fallback := Vector2.INF
	if not reserved.is_empty():
		for dy in [-1, -2, 1, 2]:
			var pos := Vector2(x, y + dy * room.y)
			if pos.y < low or pos.y > high:
				continue
			if not forbidden.any(func(block: Rect2): return block.intersects(Rect2(pos, room))):
				return pos
	var nearest := Vector2.INF
	var cost := INF
	for dy in [0, -1, 1, -2, 2, -3, 3, -4, 4]:
		if absf(dy * room.y) >= cost:
			break
		for dx in [0, -1, 1, -2, 2]:
			var offset := Vector2(dx, dy) * room
			var distance := absf(offset.x) + absf(offset.y)
			if distance >= cost:
				continue
			var pos := Vector2(x, y) + offset
			if pos.x < inset or pos.x + room.x > canvas.x - inset or pos.y < low or pos.y > high:
				continue
			var rect := Rect2(pos, room)
			if forbidden.any(func(block: Rect2): return block.intersects(rect)):
				continue
			if fallback == Vector2.INF:
				fallback = pos
			if not silhouettes.any(func(body: Rect2): return body.grow(12. * unit).intersects(rect)):
				cost = distance
				nearest = pos
	return nearest if nearest.is_finite() else fallback


func _draw() -> void:
	if get_viewport_rect().size != canvas:
		return
	for item in active:
		var p: Vector2 = item.box.position
		var t: float = item.age / LIFETIME
		p.y += item.baseline + item.travel * (1 - t) * (1 - t)
		var opacity := 1. - smoothstep(.59, 1., t)
		var width: float = item.box.size.x
		draw_string_outline(
			font,
			p,
			item.word,
			HORIZONTAL_ALIGNMENT_CENTER,
			width,
			item.pixels,
			item.stroke,
			Color(INK, opacity)
		)
		draw_string(
			font,
			p,
			item.word,
			HORIZONTAL_ALIGNMENT_CENTER,
			width,
			item.pixels,
			Color(item.tint, opacity)
		)
		if item.get("detail", "") != "":
			p.y += font.get_height(item.small)
			draw_string_outline(font, p, item.detail, HORIZONTAL_ALIGNMENT_CENTER, width, item.small, item.stroke, Color(INK, opacity))
			draw_string(font, p, item.detail, HORIZONTAL_ALIGNMENT_CENTER, width, item.small, Color("86edff", opacity))

extends Label3D
## Non-resource landmarks use the same emblems as the map. Only build badges
## for sites reached by the player, keeping unseen areas free of extra nodes.

const CAST_COLUMNS := [0., -.25, .25, -.5, .5, -1., 1.]
const NAME_COLUMNS := [0., -1., 1.]
const CAPTION_ROWS := [0, -1, -2, -3, 1, 2]
const HUD_LAYER := 20
const HUD_MASK := 1 << (HUD_LAYER - 1)
const PERSON := preload("res://compass/folk.svg")
const TRAVEL := preload("res://compass/portal.svg")
const TRADER := preload("res://compass/chest.svg")
const POINTER := preload("res://compass/route.svg")
const OBJECTIVE := preload("res://compass/quest.svg")

const QuestMark := preload("res://quest_hosts.gd")
var quest_mark: QuestMark
var host_bounds := AABB()
var badge: Sprite3D


# Keep the surrounding cells in server order. Visible signs can be 7.4 m
# away, and invisible click targets follow the camera up to 10 m behind.
class Index:
	const CELL := 18.
	var _cells := {}
	var _current := Vector2i.MAX

	func _cell(point: Vector3) -> Vector2i:
		return Vector2i(floori(point.x / CELL), floori(point.z / CELL))

	func add(site: Dictionary) -> void:
		var center := _cell(Vector3(site.x, 0., site.z))
		for x in range(center.x - 1, center.x + 2):
			for z in range(center.y - 1, center.y + 2):
				var key := Vector2i(x, z)
				if not _cells.has(key):
					_cells[key] = []
				_cells[key].append(site.id)

	func follow(point: Vector3, game: Node) -> void:
		var key := _cell(point)
		if key == _current:
			return
		_current = key
		var previous: Dictionary = game.markers
		var nearby := {}
		for id in _cells.get(key, []):
			nearby[id] = previous[id] if previous.has(id) else game.make_marker(game.sites[id])
		for id in previous:
			if not nearby.has(id):
				previous[id].hide()
				previous[id].queue_free()
		game.markers = nearby


func prepare(site: Dictionary) -> void:
	position = Vector3(site.x, 1.5, site.z)
	if site.id.begins_with("toll_pier_basin_") and site.prop == "Planks":
		position.y = 2.55
	elif site.id in ["toll_pier_shelf_locker", "toll_pier_shelf_bowls", "toll_pier_wood_floodmark", "toll_pier_wood_seedbed"]:
		position.y = 2.97
	no_depth_test = true
	font_size = 28
	outline_size = 8
	pixel_size = 0.0062
	billboard = BaseMaterial3D.BILLBOARD_ENABLED
	modulate = Color("ffe2a1")
	hide()


func _icon(site: Dictionary) -> Texture2D:
	if site.kind == "merchant":
		return TRADER
	if site.kind == "npc" or site.get("prop") == "npc":
		return PERSON
	return TRAVEL


class Caption extends Label3D:
	var _face: Font
	var _text: String
	var _pixels := 0
	var _size: Vector2

	func _invalidate() -> void:
		_pixels = 0

	func measure() -> Vector2:
		var current := font if font else ThemeDB.fallback_font
		if current != _face:
			if _face:
				_face.changed.disconnect(_invalidate)
			_face = current
			_face.changed.connect(_invalidate)
			_invalidate()
		if _text != text or _pixels != font_size:
			_text = text
			_pixels = font_size
			_size = _face.get_multiline_string_size(_text, HORIZONTAL_ALIGNMENT_LEFT, -1, _pixels)
		return _size


static func _projected_caption(tag: Label3D, center: Vector2, factor: float) -> Rect2:
	var size: Vector2
	if tag is Caption:
		size = tag.measure()
	else:
		var face := tag.font if tag.font else ThemeDB.fallback_font
		size = face.get_multiline_string_size(tag.text, HORIZONTAL_ALIGNMENT_LEFT, -1, tag.font_size)
	size = (size + Vector2.ONE * tag.outline_size * 2) * factor
	return Rect2(center - size * .5, size)


static func _pixel_density(camera: Camera3D, at: Vector3, center: Vector2) -> float:
	return center.distance_to(camera.unproject_position(at + camera.global_basis.x.normalized()))


static func caption_bounds(camera: Camera3D, tag: Label3D, shifted := true) -> Rect2:
	var at := tag.global_position
	if camera.is_position_behind(at):
		return Rect2()
	var center := camera.unproject_position(at)
	var factor := _pixel_density(camera, at, center) * tag.pixel_size * tag.global_basis.y.length()
	if shifted:
		center += tag.offset * Vector2(1., -1.) * factor
	return _projected_caption(tag, center, factor)


# Project one loose silhouette per active member. Reuse it across
# nearby signs, avoiding per-pixel tests or scene searches.
static func raised_head(camera: Camera3D, actor: Node3D) -> Rect2:
	return _head_bounds(camera, actor) if actor.mount or actor.jumping else Rect2()


static func _head_bounds(camera: Camera3D, actor: Node3D) -> Rect2:
	if not actor.visible:
		return Rect2()
	var crown: Vector3 = actor.rig.global_position + Vector3.UP * actor.anchor_height
	if camera.is_position_behind(crown):
		return Rect2()
	var top := camera.unproject_position(crown)
	var shoulders := camera.unproject_position(crown - Vector3.UP * .92)
	var width := maxf(14., top.distance_to(shoulders) * .56)
	return Rect2(top, Vector2.ZERO).expand(shoulders).grow_individual(width, 5., width, 5.)


static func clearances(camera: Camera3D, party: Array, actors: Dictionary) -> Array[Rect2]:
	var areas: Array[Rect2] = []
	for member in party:
		var actor = actors.get(member.id)
		if not actor or not actor.visible or camera.is_position_behind(actor.position):
			continue
		var foot := camera.unproject_position(actor.position)
		var head := camera.unproject_position(actor.position + Vector3.UP * actor.anchor_height)
		var radius := clampf(
			foot.distance_to(head) * .21, 11., camera.get_viewport().get_visible_rect().size.y * .18
		)
		areas.append(Rect2(foot, Vector2.ZERO).expand(head).grow_individual(radius, 3., radius, 4.))
	return areas


static func _place_caption(tag: Label3D, offset: Vector2) -> void:
	if tag.offset != offset:
		tag.offset = offset
	tag.show()


static func cast_caption(
	camera: Camera3D, tag: Label3D, areas: Array[Rect2], touch: bool, caster: Node3D = null
) -> void:
	var at := tag.global_position
	if camera.is_position_behind(at):
		tag.hide()
		return
	var anchor := camera.unproject_position(at)
	var viewport := camera.get_viewport().get_visible_rect()
	if not viewport.has_point(anchor):
		var visible_body := (
			caster != null and anchor.y < 0.
			and not camera.is_position_behind(caster.global_position)
			and viewport.has_point(camera.unproject_position(caster.global_position))
		)
		if not visible_body:
			tag.hide()
			return
	var units := _pixel_density(camera, at, anchor) * tag.global_basis.y.length()
	var factor := (16. if touch else 14.) / tag.font_size
	tag.pixel_size = factor / maxf(.001, units)
	var bounds := _projected_caption(tag, anchor, tag.pixel_size * units)
	var screen := viewport.grow(-4.)
	if screen.encloses(bounds) and _clear(bounds, areas):
		_place_caption(tag, Vector2.ZERO)
		areas.append(bounds)
		return
	var step := bounds.size + Vector2(4., 3.)
	var origin := bounds.position
	var columns := CAST_COLUMNS if tag.text.contains("\n") else NAME_COLUMNS
	for side in columns:
		for row in CAPTION_ROWS:
			bounds.position = (origin + Vector2(side, row) * step).clamp(screen.position, screen.end - bounds.size)
			if _clear(bounds, areas):
				_place_caption(tag, (bounds.position - origin) * Vector2(1., -1.) / factor)
				areas.append(bounds)
				return
	_place_caption(tag, Vector2.ZERO)
	areas.append(Rect2(origin, bounds.size))


static func enemy_caption(camera: Camera3D, tag: Label3D, areas: Array[Rect2]) -> void:
	var at := tag.global_position
	if camera.is_position_behind(at):
		tag.hide()
		return
	var center := camera.unproject_position(at)
	var screen := camera.get_viewport().get_visible_rect().grow(-3.)
	if not screen.has_point(center):
		tag.hide()
		return
	var factor := _pixel_density(camera, at, center) * tag.pixel_size * tag.global_basis.y.length()
	var bounds := _projected_caption(tag, center, factor)
	var row := bounds.size.y + 2.
	if not bounds.has_area() or factor <= 0.:
		tag.hide()
		return
	var origin := bounds.position
	if bounds.size.x > screen.size.x:
		tag.hide()
		return
	bounds.position.x = clampf(origin.x, screen.position.x, screen.end.x - bounds.size.x)
	for index in 4:
		if not screen.encloses(bounds):
			break
		if _clear(bounds, areas):
			var offset := Vector2.ZERO
			if bounds.position != origin:
				offset = (bounds.position - origin) * Vector2(1., -1.) / maxf(.001, factor)
			_place_caption(tag, offset)
			areas.append(bounds)
			return
		bounds.position.y -= row
	tag.hide()


static func _clear(bounds: Rect2, areas: Array[Rect2]) -> bool:
	for area in areas:
		if area.intersects(bounds):
			return false
	return true


# Hold a nearby instructor's name to the same scale as landmark labels.
# Don't leave half a word above the viewport when the camera dips.
static func arrange_captions(camera: Camera3D, tags: Array[Label3D], leader: Node3D, speaker := Rect2()) -> void:
	var areas: Array[Rect2] = []
	if speaker.has_area():
		areas.append(speaker)
	var head := _head_bounds(camera, leader)
	if head.has_area():
		var waist: Vector3 = leader.rig.global_position + Vector3.UP * .82 * leader.rig.scale.y
		if not camera.is_position_behind(waist):
			head = head.expand(camera.unproject_position(waist))
		areas.append(head)
	if leader.mount:
		var muzzle: Vector3 = leader.mount._poll.global_position
		var shoulder: Vector3 = leader.mount._barrel.global_position
		if not camera.is_position_behind(muzzle) and not camera.is_position_behind(shoulder):
			var center := camera.unproject_position(muzzle)
			var ear := camera.unproject_position(muzzle + Vector3.UP * .68)
			areas.append(Rect2(center, Vector2.ZERO).expand(camera.unproject_position(shoulder)).grow(maxf(18., center.distance_to(ear))))
	for tag in tags:
		instructor(tag, camera, areas)


static func instructor(tag: Label3D, camera: Camera3D, areas: Array[Rect2] = []) -> void:
	if not camera:
		return
	var depth := -camera.to_local(tag.global_position).z
	if depth <= camera.near:
		tag.hide()
		return
	var screen := camera.get_viewport().get_visible_rect()
	var point := camera.unproject_position(tag.global_position)
	var px := 2.0 * depth * tan(deg_to_rad(camera.fov * .5)) / screen.size.y
	var scale_y := tag.global_basis.y.length()
	tag.pixel_size = minf(.007, px * 18. / (tag.font_size * scale_y))
	var bounds := caption_bounds(camera, tag, false)
	var limit := screen.grow(-7.)
	if not limit.encloses(bounds):
		tag.hide()
		return
	var safe := bounds
	var offset := Vector2.ZERO
	if not _clear(bounds, areas):
		var nearest := INF
		for area in areas:
			var gap := area.grow(5.)
			for origin: Vector2 in [
				Vector2(bounds.position.x, gap.position.y - bounds.size.y),
				Vector2(gap.end.x, bounds.position.y),
				Vector2(gap.position.x - bounds.size.x, bounds.position.y),
			]:
				var candidate := Rect2(origin, bounds.size)
				var distance := origin.distance_squared_to(bounds.position)
				if distance < nearest and limit.encloses(candidate) and _clear(candidate, areas):
					safe = candidate
					nearest = distance
		var shift := safe.get_center() - point
		offset = shift * Vector2(1., -1.) * px / (tag.pixel_size * scale_y)
	var raised := not offset.is_zero_approx()
	if tag.no_depth_test != raised:
		tag.no_depth_test = raised
	_place_caption(tag, offset)
	areas.append(safe)


# Resolve the actual visible caption before nearby ground markers. Actor
# bodies remain passable click targets when a conversation is unavailable.
static func resident_hit(people: Array, camera: Camera3D, cursor: Vector2) -> Dictionary:
	var hit := {}
	var nearest := INF
	for person in people:
		var speaker: Dictionary = person.get("partner", person)
		var tag: Label3D = speaker.get("nameplate", speaker.get("cue"))
		if not tag or not tag.is_visible_in_tree() or not (tag.layers & camera.cull_mask) or camera.is_position_behind(tag.global_position):
			continue
		var caption := caption_bounds(camera, tag)
		var delta := (caption.get_center() - cursor).abs()
		var score := delta.length_squared()
		if delta.y <= 22. and delta.x <= maxf(42., caption.size.x * .5):
			score = -1. / (1. + score)
		else:
			var rig: Node3D = person.get("rig")
			if not rig or not rig.is_visible_in_tree() or (person.has("body") and not person.body.visible):
				continue
			var feet := rig.global_position
			var height := rig.global_basis * tag.position if person.has("partner") else tag.global_position - feet
			if camera.is_position_behind(feet):
				continue
			var low := camera.unproject_position(feet + height * .08)
			var high := camera.unproject_position(feet + height * .74)
			var radius := clampf(low.distance_to(high) * .23, 14., 54.)
			score = cursor.distance_squared_to(Geometry2D.get_closest_point_to_segment(cursor, low, high))
			if score > radius * radius:
				continue
		if score >= nearest:
			continue
		nearest = score
		var page := "mentor" if person.has("nameplate") else "circle"
		if speaker.get("exchange", false):
			page = "exchange"
		hit = {"page": page, "resident": person}
	return hit


func click_point() -> Vector3:
	if quest_mark and quest_mark.visible:
		return quest_mark.global_position
	return badge.global_position if badge and badge.visible else global_position


func _emblem(texture: Texture2D) -> void:
	if not badge:
		badge = Sprite3D.new()
		badge.layers = layers
		badge.billboard = BaseMaterial3D.BILLBOARD_ENABLED
		badge.shaded = false
		add_child(badge)
	badge.texture = texture
	badge.flip_v = texture == POINTER


func point_to(camera: Camera3D, anchor: Vector3, touch: bool, areas: Array[Rect2]) -> void:
	text = ""
	if quest_mark:
		quest_mark.hide()
	if badge:
		badge.hide()
	var depth := -camera.to_local(anchor).z
	if depth <= camera.near:
		return
	var screen := camera.get_viewport().get_visible_rect()
	var point := camera.unproject_position(anchor)
	var radius := 18. if touch else 14.
	for gap: float in [5., 15., 28., -28., -54., -80., -106., -132.]:
		var target := point + Vector2.UP * (radius + gap)
		var box := Rect2(target, Vector2.ZERO).grow(radius)
		if not screen.grow(-4.).encloses(box) or not _clear(box, areas):
			continue
		_emblem(POINTER)
		var pixels := 2. * depth * tan(deg_to_rad(camera.fov * .5)) / screen.size.y
		badge.pixel_size = pixels * 2. * radius / POINTER.get_width()
		badge.global_position = camera.project_position(target, depth)
		badge.no_depth_test = true
		badge.show()
		areas.append(box)
		return


func present(
	camera: Camera3D, site: Dictionary, objective: String, touch: bool,
	areas: Array[Rect2] = [], head := Rect2(), errand: Dictionary = {}, over_body := false
) -> void:
	var previous_target := click_point()
	if quest_mark:
		quest_mark.hide()
	var depth := -camera.to_local(position).z
	if depth <= camera.near:
		hide()
		return
	var world_height := 2.0 * depth * tan(deg_to_rad(camera.fov * .5))
	var viewport := camera.get_viewport()
	var screen := viewport.get_visible_rect()
	var anchor := camera.unproject_position(position)
	var point := anchor
	var tracked_prop: bool = not objective.is_empty() and errand.is_empty() and site.kind == "story" and host_bounds.has_volume()
	if (errand or tracked_prop) and site.kind == "story" and site.get("prop") != "npc" and host_bounds.has_volume():
		var middle := host_bounds.get_center()
		middle.y = host_bounds.end.y
		if not camera.is_position_behind(middle):
			point = camera.unproject_position(middle)
			if tracked_prop:
				for i in 8:
					var corner := host_bounds.get_endpoint(i)
					if not camera.is_position_behind(corner):
						point.y = minf(point.y, camera.unproject_position(corner).y)
				point.y -= maxf(15. if touch else 12., screen.size.y * .02) + 5.
	var portrait_offer: bool = (
		touch and screen.size.y > screen.size.x and site.kind == "story"
		and site.get("prop") != "npc" and errand.get("status") == "offer" and not objective.is_empty()
	)
	var offer_scale := clampf(screen.size.y / 1160., 1., 1.55) if portrait_offer else 1.
	var direction := 0.
	if portrait_offer:
		var margin := 32. * offer_scale
		var inset := clampf(point.x, screen.position.x + margin, screen.end.x - margin)
		direction = signf(point.x - inset)
		point.x = inset
	if not screen.grow(-12).has_point(point):
		hide()
		return
	var px := world_height / screen.size.y
	var cursor := viewport.get_mouse_position()
	var over := not touch and (over_body or cursor.distance_to(camera.unproject_position(previous_target)) < 28)
	if not touch and not over:
		var body := camera.unproject_position(position - Vector3.UP * 1.2)
		over = cursor.distance_to(body) < 26
	var caption: String = objective if objective else site.name if over else ""
	if over and not objective and site.kind == "merchant":
		text = caption + "\nShop · Mailbox"
		modulate = Color("ffedc8")
		cast_caption(camera, self, areas, touch)
		if badge:
			badge.hide()
		return
	pixel_size = minf(.007, world_height * .025 / font_size)
	var mark := Rect2()
	if errand:
		if errand.get("review"):
			caption = errand.review
		elif site.kind == "story" and site.get("prop") != "npc":
			caption = ("Tap to inspect " if touch else "Inspect ") + errand.speaker
		else:
			caption = ("Tap to talk to " if touch else "Talk to ") + errand.speaker
		pixel_size = px * offer_scale * (22. if touch else 18.) / font_size
		if errand.get("local") or errand.status in ["offer", "active", "ready"]:
			if not quest_mark:
				quest_mark = QuestMark.new()
				add_child(quest_mark)
			var radius := 24. * offer_scale if touch else 21.
			var center := point
			if host_bounds.has_volume():
				for i in 8:
					var corner := host_bounds.get_endpoint(i)
					if not camera.is_position_behind(corner):
						center.y = minf(center.y, camera.unproject_position(corner).y - radius - 5.)
			mark = Rect2(center, Vector2.ZERO).grow(radius)
			for area in areas:
				if area.intersects(mark):
					mark.position.y = area.position.y - mark.size.y - 4.
			if screen.encloses(mark) and _clear(mark, areas):
				areas.append(mark)
				quest_mark.global_position = camera.project_position(mark.get_center(), depth)
				quest_mark.stamp(errand.status, px * offer_scale, touch, not objective.is_empty())
				if portrait_offer:
					caption = site.name
					if direction != 0.:
						caption = "‹  " + caption if direction < 0. else caption + "  ›"
				elif not over and (depth >= 15. or errand.get("quiet")):
					caption = ""
				elif errand.status == "active":
					caption = errand.speaker + "  ·  In progress"
			else:
				mark = Rect2()
		if not mark.has_area():
			var symbol: String = {"offer": "!  ", "active": "?  ", "ready": "?  "}.get(errand.status, "")
			caption = symbol + caption
	var glyph := pixel_size * font_size / px
	var half := Vector2((.34 * caption.length() + .27) * glyph, glyph * .8)
	var bounds := Rect2(point - half, half * 2.)
	offset = Vector2.ZERO
	if tracked_prop:
		offset = (point - anchor) * Vector2(1., -1.) * px / pixel_size
	if errand:
		if mark.has_area():
			bounds.position.y = minf(bounds.position.y, mark.position.y - bounds.size.y - 4.)
			if portrait_offer and bounds.size.x + 24. <= screen.size.x:
				bounds.position.x = clampf(bounds.position.x, screen.position.x + 12., screen.end.x - bounds.size.x - 12.)
		for area in areas:
			if area.intersects(bounds):
				if mark.has_area() and not point.is_equal_approx(anchor):
					var side := area.position.x - bounds.size.x - 5. if point.x < area.get_center().x else area.end.x + 5.
					var shifted := Rect2(Vector2(side, bounds.position.y), bounds.size)
					if absf(shifted.get_center().x - point.x) <= half.x * .72 and screen.encloses(shifted) and _clear(shifted, areas):
						bounds = shifted
						break
				bounds.position.y = area.position.y - bounds.size.y - 4.
		offset = (bounds.get_center() - anchor) * Vector2(1., -1.) * px / pixel_size
	if caption and screen.encloses(bounds) and _clear(bounds, areas):
		areas.append(bounds)
		text = caption
		modulate = Color("ffe189" if objective else "ffedc8")
		if errand:
			modulate = Color("ceddea" if errand.status == "active" else "ffd35a")
		if badge:
			badge.hide()
		return
	text = ""
	if mark.has_area():
		if badge:
			badge.hide()
		return
	_emblem(OBJECTIVE if objective else _icon(site))
	badge.pixel_size = minf(.0065, px * (30 if touch else 24) / badge.texture.get_width())
	var radius := badge.pixel_size * badge.texture.get_width() * .5 / px
	var box := Rect2(point, Vector2.ZERO).grow(radius)
	badge.position = Vector3.ZERO
	if tracked_prop:
		badge.global_position = camera.project_position(point, depth)
	if head.intersects(box):
		var gap := radius + 5.
		var above := Vector2(point.x, head.position.y - gap)
		var left := Vector2(head.position.x - gap, point.y)
		var right := Vector2(head.end.x + gap, point.y)
		var choices := [left, right] if point.x <= head.get_center().x else [right, left]
		if above.y < screen.size.y * .18:
			choices.append(above)
		else:
			choices.push_front(above)
		for candidate: Vector2 in choices:
			var shifted := Rect2(candidate, Vector2.ZERO).grow(radius)
			if screen.grow(-4.).encloses(shifted) and _clear(shifted, areas):
				badge.global_position = camera.project_position(candidate, depth)
				box = shifted
				break
		if head.intersects(box):
			badge.hide()
			return
	badge.no_depth_test = _clear(box, areas)
	areas.append(box)
	badge.show()

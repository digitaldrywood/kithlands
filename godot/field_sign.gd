extends Label3D
## Non-resource landmarks use the same emblems as the map. Only build badges
## for sites reached by the player, keeping unseen areas free of extra nodes.

const PERSON := preload("res://compass/folk.svg")
const TRAVEL := preload("res://compass/portal.svg")
const TRADER := preload("res://compass/chest.svg")
const OBJECTIVE := preload("res://compass/quest.svg")

var badge: Sprite3D


func prepare(site: Dictionary) -> void:
	position = Vector3(site.x, 1.5, site.z)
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


func present(camera: Camera3D, site: Dictionary, objective: String, touch: bool) -> void:
	var depth := -camera.to_local(position).z
	if depth <= camera.near:
		hide()
		return
	var world_height := 2.0 * depth * tan(deg_to_rad(camera.fov * .5))
	var viewport := camera.get_viewport()
	var screen := viewport.get_visible_rect()
	var point := camera.unproject_position(position)
	if not screen.grow(-12).has_point(point):
		hide()
		return
	var px := world_height / screen.size.y
	var cursor := viewport.get_mouse_position()
	var over := not touch and cursor.distance_to(point) < 28
	if not touch and not over:
		var body := camera.unproject_position(position - Vector3.UP * 1.2)
		over = cursor.distance_to(body) < 26
	var caption: String = objective if objective else site.name if over else ""
	pixel_size = minf(.007, world_height * .025 / font_size)
	var glyph := pixel_size * font_size / px
	var half := Vector2((.34 * caption.length() + .27) * glyph, glyph * .8)
	if caption and screen.encloses(Rect2(point - half, half * 2.)):
		text = caption
		modulate = Color("ffe189" if objective else "ffedc8")
		if badge:
			badge.hide()
		return
	text = ""
	if not badge:
		badge = Sprite3D.new()
		badge.billboard = BaseMaterial3D.BILLBOARD_ENABLED
		badge.no_depth_test = true
		badge.shaded = false
		add_child(badge)
	badge.texture = OBJECTIVE if objective else _icon(site)
	badge.pixel_size = minf(.0065, px * (30 if touch else 24) / badge.texture.get_width())
	badge.show()

extends Node2D
## Keep the selected enemy readable through party members. Draw below the HUD,
## using the interpolated actor rather than the last network position.

const INK := Color("230f0a")
const GOLD := Color("ffdc83")
const SCARLET := Color("ee4930")
@onready var hud := get_parent()
@onready var game := hud.get_parent()


func _process(_delta: float) -> void:
	visible = hud.sheet.visible and (not hud.foe.is_empty() or hud.info.get("combat", false))
	if visible:
		queue_redraw()


func _draw() -> void:
	if hud.danger != 2 and hud.info.get("combat"):
		_exposure()
	var enemy = game.actors.get(hud.foe.get("id", ""))
	if not enemy or not enemy.visible or enemy.down:
		return
	var camera: Camera3D = game.camera
	var chest: Vector3 = enemy.global_position + Vector3.UP * enemy.anchor_height * .51
	var size := get_viewport_rect().size
	var scale_ui: float = hud.sheet.scale.x
	var center := size * .5
	var local := camera.to_local(chest)
	var behind := local.z >= -camera.near
	var offset := Vector2(local.x, -local.y)
	if not behind:
		offset = camera.unproject_position(chest) - center
	var point := center + offset
	var radius := clampf(245. / maxf(.1, -local.z), 16., 38.) * scale_ui
	var margin := radius + 17 * scale_ui
	var bounds := Rect2(Vector2.ZERO, size).grow(-margin)
	var party_edge: float = (
		hud.journal_button.get_rect().end.y if scale_ui > 1 and hud.info.combat else 415.
	)
	if point.x < 300 * scale_ui + margin and point.y < party_edge * scale_ui + margin:
		bounds = bounds.grow_individual(-300 * scale_ui, 0, 0, 0)
	if point.x > size.x - 259 * scale_ui and point.y < 249 * scale_ui:
		bounds.size.x -= 245 * scale_ui
	bounds = bounds.grow_individual(
		0, -(218 if scale_ui > 1 else 95) * scale_ui, 0, -106 * scale_ui
	)
	if behind or not bounds.has_point(point):
		var edge := bounds.get_center()
		var ray := offset if behind else point - edge
		var direction := ray.normalized() if ray.length_squared() > .001 else Vector2.DOWN
		var extent := bounds.size * .5
		var factor := maxf(absf(direction.x) / extent.x, absf(direction.y) / extent.y)
		var tip := edge + direction / factor
		# Give the directional arrow a distance so it cannot be mistaken
		# for a nearby enemy standing under the pointer.
		var aim: Dictionary = hud.info.get("focus", {})
		if aim.has("distance"):
			var pos := tip - direction * (56 * scale_ui)
			draw_set_transform(pos, 0., Vector2.ONE * scale_ui)
			draw_rect(Rect2(-30, -12, 60, 24), INK)
			draw_rect(Rect2(-30, -12, 60, 24), GOLD, false, 1.)
			draw_string(hud.font, Vector2(-30, 5), "%.1f m" % aim.distance,
				HORIZONTAL_ALIGNMENT_CENTER, 60, 14, GOLD)
		draw_set_transform(tip, direction.angle(), Vector2.ONE * scale_ui)
		var arrow := PackedVector2Array(
			[Vector2(6, 0), Vector2(-15, -11), Vector2(-10, 0), Vector2(-15, 11), Vector2(6, 0)]
		)
		draw_colored_polygon(arrow, SCARLET)
		draw_polyline(arrow, INK, 5, true)
		draw_polyline(arrow, GOLD, 2, true)
		return
	# Point at the selected body even through shoulders, labels and cast rings.
	draw_set_transform(point - Vector2.UP * radius, 0., Vector2.ONE * scale_ui)
	var mark := PackedVector2Array([
		Vector2(-10, -9), Vector2(0, -5), Vector2(10, -9), Vector2(0, 4), Vector2(-10, -9)
	])
	draw_colored_polygon(mark, SCARLET)
	draw_polyline(mark, INK, 5., true)
	draw_polyline(mark, GOLD, 2., true)
	draw_set_transform(Vector2.ZERO)
	for side in [-1, 1]:
		var dir: Vector2 = Vector2.RIGHT * side
		var tip := point + dir * radius
		var ends := tip + dir * 8 * scale_ui
		var wing := Vector2.UP * 9 * scale_ui
		var bracket := PackedVector2Array([ends + wing, tip, ends - wing])
		draw_polyline(bracket, INK, 6 * scale_ui, true)
		draw_polyline(bracket, GOLD, 3 * scale_ui, true)
		draw_circle(ends + dir * 3 * scale_ui, 3.5 * scale_ui, INK)
		draw_circle(ends + dir * 3 * scale_ui, 2.5 * scale_ui, SCARLET)


# The server accounts for line of sight and overlapping casts. A displaced
# marker keeps a short pointer to the actual ground contact in a tight group.
func _exposure() -> void:
	var camera: Camera3D = game.camera
	var area := get_viewport_rect()
	var r := (18.0 if hud.danger == 1 else 14.0) * minf(1.5, hud.sheet.scale.x)
	var taken: Array[Vector2] = []
	for i in hud.info.party.size():
		var member: Dictionary = hud.info.party[i]
		var actor = game.actors.get(member.id)
		if not member.get("impact") or not actor or actor.down or not actor.visible:
			continue
		if camera.is_position_behind(actor.global_position):
			continue
		var foot := camera.unproject_position(actor.global_position)
		if not area.has_point(foot):
			continue
		var spot := _free_spot(foot, taken, area.grow(-r - 4.), r)
		if not spot.is_finite():
			continue
		taken.append(spot)
		var edge := Color("fff2a9") if hud.danger == 1 else GOLD
		draw_line(foot, spot, INK, 5., true)
		draw_line(foot, spot, edge, 2., true)
		draw_circle(foot, 3., edge, true, -1., true)
		draw_circle(spot, r + 4., INK, true, -1., true)
		draw_circle(spot, r + 2., SCARLET, true, -1., true)
		var face: Texture2D = hud.portrait(member.hero_id, hud.CRESTS[i])
		draw_texture_rect(face, Rect2(spot - Vector2.ONE * r, Vector2.ONE * r * 2.), false)
		draw_arc(spot, r, 0., TAU, 32, edge, 1.5, true)
		if hud.danger == 1:
			var flag := spot + Vector2.RIGHT * r
			draw_circle(flag, 10., INK)
			draw_circle(flag, 8., SCARLET)
			draw_line(flag - Vector2.UP * 1., flag + Vector2.UP * 5., Color.WHITE, 3., true)
			draw_circle(flag + Vector2.DOWN * 4., 1.7, Color.WHITE)


func _free_spot(foot: Vector2, taken: Array[Vector2], bounds: Rect2, radius: float) -> Vector2:
	for axis in [Vector2.DOWN, Vector2(1., .55), Vector2(-1., .55), Vector2.UP]:
		var point: Vector2 = foot + axis * radius * 2.
		if not bounds.has_point(point):
			continue
		if taken.all(func(p): return p.distance_to(point) > radius * 2.65):
			return point
	return Vector2.INF

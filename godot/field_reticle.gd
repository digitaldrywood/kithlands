extends Node2D
## Keep the selected enemy readable through party members. Draw below the HUD,
## using the interpolated actor rather than the last network position.

const INK := Color("230f0a")
const GOLD := Color("ffdc83")
const SCARLET := Color("ee4930")
@onready var hud := get_parent()
@onready var game := hud.get_parent()


func _process(_delta: float) -> void:
	visible = hud.sheet.visible and not hud.foe.is_empty()
	if visible:
		queue_redraw()


func _draw() -> void:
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
		draw_set_transform(tip, direction.angle(), Vector2.ONE * scale_ui)
		var arrow := PackedVector2Array(
			[Vector2(6, 0), Vector2(-15, -11), Vector2(-10, 0), Vector2(-15, 11), Vector2(6, 0)]
		)
		draw_colored_polygon(arrow, SCARLET)
		draw_polyline(arrow, INK, 5, true)
		draw_polyline(arrow, GOLD, 2, true)
		return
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

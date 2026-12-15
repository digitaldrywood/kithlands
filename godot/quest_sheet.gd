extends Control

signal submitted
signal dismissed

const HUD := preload("res://field_hud.gd")
const TITLE := preload("res://type/Cinzel.ttf")
const INK := Color("3d2416")
const RUST := Color("803318")
const GOLD := Color("f4cb7d")
const CREAM := Color("fff2ce")
const WIDTH := 460.
const MARGIN := 34.
const BODY := WIDTH - 2 * MARGIN
const FACE := Vector2(64, 56)
const STATES := {"offer": "Quest available", "active": "In progress", "ready": "Ready to turn in", "done": "Quest complete"}

var accept := Button.new()
var back := Button.new()
var close := Button.new()
var face := TextureRect.new()
var item := TextureRect.new()
var writing := Control.new()
var grain := NoiseTexture2D.new()
var rules: Array[float] = []
var checks: Array[Vector2] = []
var prize_y := 0.
var height := 0.


func _style(fill: Color, edge: Color, radius: int) -> StyleBoxFlat:
	var box := StyleBoxFlat.new()
	box.bg_color = fill
	box.border_color = edge
	box.set_border_width_all(2)
	box.set_corner_radius_all(radius)
	return box


func _button(b: Button, call: Callable, fill: Color) -> void:
	add_child(b)
	b.pressed.connect(call)
	b.focus_mode = Control.FOCUS_NONE
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.add_theme_stylebox_override("normal", _style(fill, Color("bc894b"), 8))
	b.add_theme_stylebox_override("hover", _style(fill.lightened(.12), GOLD, 8))
	b.add_theme_stylebox_override("pressed", _style(fill.darkened(.25), GOLD, 8))
	b.add_theme_stylebox_override("disabled", _style(INK, Color("8a6340"), 8))
	b.add_theme_color_override("font_color", CREAM)
	b.add_theme_color_override("font_hover_color", Color.WHITE)
	b.add_theme_font_size_override("font_size", 18)


func _ready() -> void:
	hide()
	var noise := FastNoiseLite.new()
	noise.frequency = .046
	noise.fractal_octaves = 5
	grain.width = 256
	grain.height = 384
	grain.noise = noise
	grain.changed.connect(queue_redraw)
	var mask := Panel.new()
	add_child(mask)
	mask.position = FACE - Vector2.ONE * 40
	mask.size = Vector2.ONE * 80
	mask.add_theme_stylebox_override("panel", _style(Color("425251"), INK, 40))
	mask.clip_children = CanvasItem.CLIP_CHILDREN_AND_DRAW
	mask.add_child(face)
	face.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	face.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
	face.size = mask.size
	add_child(item)
	item.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	item.size = Vector2.ONE * 52
	add_child(writing)
	writing.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_button(accept, submitted.emit, RUST)
	_button(back, dismissed.emit, Color("493025"))
	_button(close, dismissed.emit, RUST)
	close.text = "×"
	close.tooltip_text = "Leave conversation  [Esc]"
	close.add_theme_font_size_override("font_size", 25)
	close.position = Vector2(WIDTH - 63, 24)
	close.size = Vector2(42, 42)


func _write(message: String, y: float, pt: int, ink := INK, x := MARGIN, width := BODY, title := false) -> float:
	if message.is_empty():
		return y
	var label := Label.new()
	writing.add_child(label)
	label.mouse_filter = Control.MOUSE_FILTER_IGNORE
	label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	label.add_theme_color_override("font_color", ink)
	label.add_theme_font_size_override("font_size", pt)
	if title:
		label.add_theme_font_override("font", TITLE)
	label.text = message
	label.position = Vector2(x, y)
	label.size = Vector2(width, 0)
	return y + label.get_minimum_size().y


func _section(caption: String, y: float) -> float:
	rules.append(y)
	return _write(caption, y + 9, 20, RUST, MARGIN, BODY, true) + 6


func present(card: Dictionary, portrait: Texture2D, pending: bool) -> void:
	for child in writing.get_children():
		child.free()
	rules.clear()
	checks.clear()
	face.texture = portrait
	var data: Dictionary = card.errand
	var level := "Level %d" % int(data.get("level", 1))
	_write(card.name, 22, 23, CREAM, 124, 263, true)
	_write("%s   ·   %s" % [level, STATES.get(data.status, "")], 58, 16, GOLD, 124, 270)
	var y := _write(card.quest, 116, 26, INK, MARGIN, BODY, true) + 8
	y = _write(card.clue, y, 18) + 15
	y = _section("Objectives", y)
	_write("%d / %d" % [data.count, data.goal], y - 33, 18, RUST, WIDTH - 94, 64)
	if card.question:
		y = _write(card.question, y, 17) + 6
	for i in data.get("steps", []).size():
		var done: bool = (int(data.lit) & (1 << i)) != 0
		checks.append(Vector2(y + 12, float(done)))
		y = _write(data.steps[i], y, 17, Color("31553d") if done else INK, MARGIN + 30, BODY - 30) + 4
	for detail in ["work", "cargo"]:
		if data.get(detail):
			y = _write(data[detail], y + 4, 17, RUST) + 4
	y = _section("Rewards collected" if data.status == "done" else "Rewards", y + 8)
	prize_y = y
	item.position = Vector2(MARGIN + 2, y + 2)
	item.texture = HUD.ART.get(data.icon, HUD.ICONS.get(data.icon, HUD.COMPASS_ICON))
	item.tooltip_text = data.description
	y = _write("%s  × %d" % [data.item, data.quantity], y, 18, INK, MARGIN + 70, BODY - 70)
	var prize := "%d gold" % data.gold
	if data.get("xp", 0):
		prize += "     ·     %d XP" % data.xp
	y = _write(prize, y + 3, 17, RUST, MARGIN + 70, BODY - 70)
	y = maxf(y, prize_y + 56) + 26
	accept.visible = not card.replies.is_empty()
	accept.disabled = pending
	if accept.visible:
		accept.text = card.replies[0].label
		accept.position = Vector2(22, y)
		accept.size = Vector2(246, 50)
	back.text = "Not now" if data.status == "offer" else "Farewell"
	back.position = Vector2(280 if accept.visible else 146, y)
	back.size = Vector2(158 if accept.visible else 168, 50)
	height = y + 72
	size = Vector2(WIDTH, height)
	show()
	queue_redraw()


func layout(view: Vector2, touch: bool) -> void:
	var inset := minf(22, view.x * .025)
	var limit := 1.4 if touch or view.y > view.x else 1.
	scale = Vector2.ONE * minf(limit, minf((view.x - 2 * inset) / WIDTH, (view.y - 24) / height))
	position = Vector2(inset, (view.y - height * scale.y) * .5).round()


func _draw() -> void:
	if height <= 0:
		return
	var edge := _style(Color("391f15"), Color("281711"), 15)
	edge.shadow_size = 12
	edge.shadow_color = Color("1a0c07a0")
	draw_style_box(edge, Rect2(Vector2.ZERO, size))
	draw_style_box(_style(Color("512f1c"), GOLD, 12), Rect2(Vector2.ONE * 4, size - Vector2.ONE * 8))
	draw_style_box(_style(Color("33221b"), Color("9c6636"), 8), Rect2(Vector2.ONE * 9, size - Vector2.ONE * 18))
	var paper := Rect2(14, 98, WIDTH - 28, height - 186)
	draw_rect(paper, Color("f7e3b4"))
	draw_texture_rect(grain, paper, false, Color("89552f38"))
	for i in 14:
		draw_rect(paper.grow(-i), Color("713515", .16 * (1. - i / 14.)), false, 1.)
	for y in rules:
		draw_line(Vector2(MARGIN, y), Vector2(WIDTH - MARGIN, y), Color("926237"), 1)
		var c := Vector2(WIDTH * .5, y)
		draw_colored_polygon([c + Vector2(-11, 0), c + Vector2(0, -4), c + Vector2(11, 0), c + Vector2(0, 4)], RUST)
	for point in checks:
		var p := Vector2(MARGIN + 10, point.x)
		draw_rect(Rect2(p - Vector2.ONE * 8, Vector2.ONE * 16), Color("80552e"), false, 1.5)
		if point.y:
			draw_polyline([p + Vector2(-6, -1), p + Vector2(-1, 5), p + Vector2(10, -8)], Color("275537"), 3, true)
	draw_style_box(_style(INK, Color("ac7231"), 7), Rect2(MARGIN - 2, prize_y - 2, 60, 60))
	draw_circle(FACE, 48, INK, true, -1, true)
	draw_circle(FACE, 45, GOLD, false, 3, true)
	draw_circle(FACE, 41, Color("bc894b"), false, 2, true)
	for x in [12., WIDTH - 12.]:
		for y in [12., 97., height - 88., height - 12.]:
			var pin := Vector2(x, y)
			draw_circle(pin, 6, INK, true, -1, true)
			draw_circle(pin, 4, GOLD, true, -1, true)
			draw_circle(pin + Vector2.ONE, 2.5, Color("aa6933"), true, -1, true)

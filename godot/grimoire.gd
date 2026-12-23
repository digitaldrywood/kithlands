extends Control

signal choose(key: String)
signal open_page(page: String)
signal dismiss

const FOLIO := preload("res://folio.gd")
const HUD := preload("res://field_hud.gd")
const GOLD := Color("f2ce88")
const BRASS := Color("967041")
const INK := Color("100e0e")
var content := Control.new()
var faces: Array[Button] = []
var nameplate := Label.new()
var career := Label.new()
var books := Button.new()
var gifts := Button.new()
var party := Button.new()
var close := Button.new()
var backdrop: Texture2D
var current := ""
var compact := false
var roster := []
var keys := []
var current_page := ""


static func plate(fill: Color, edge: Color, radius := 3) -> StyleBoxFlat:
	var box := StyleBoxFlat.new()
	box.bg_color = fill
	box.border_color = edge
	box.set_border_width_all(1)
	box.set_corner_radius_all(radius)
	return box


static func button(b: Button, text: String) -> void:
	b.text = text
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.add_theme_font_size_override("font_size", 16)
	b.add_theme_color_override("font_color", Color("efdcb6"))
	b.add_theme_color_override("font_hover_color", Color("fff6d4"))
	b.add_theme_stylebox_override("normal", plate(Color("231b17"), BRASS))
	b.add_theme_stylebox_override("hover", plate(Color("54301b"), GOLD))
	b.add_theme_stylebox_override("pressed", plate(Color("481511"), GOLD))
	b.add_theme_stylebox_override("focus", plate(Color.TRANSPARENT, Color("fff4c6")))


static func line(c: Control, a: Vector2, b: Vector2) -> void:
	c.draw_line(a, b, Color("a37a42"), 1., true)
	var mid := (a + b) * .5
	for dx in [-12., 0., 12.]:
		var p: Vector2 = mid + Vector2.RIGHT * dx
		var x := Vector2.RIGHT * (5 if dx == 0. else 2)
		var y := Vector2.DOWN * x.x
		c.draw_colored_polygon(PackedVector2Array([p - x, p - y, p + x, p + y]), GOLD)


func _ready() -> void:
	oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	mouse_force_pass_scroll_events = false
	for i in 3:
		var face := Button.new()
		add_child(face)
		faces.append(face)
		face.flat = true
		face.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
		face.pressed.connect(func(): choose.emit(keys[i]))
		face.draw.connect(_face.bind(face, i))
		face.mouse_entered.connect(face.queue_redraw)
		face.mouse_exited.connect(face.queue_redraw)
	for label in [nameplate, career]:
		add_child(label)
		label.mouse_filter = Control.MOUSE_FILTER_IGNORE
		label.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
		label.add_theme_color_override("font_color", GOLD if label == nameplate else Color("ddc9a6"))
		label.add_theme_font_size_override("font_size", 23 if label == nameplate else 15)
	FOLIO.heading(nameplate)
	for b in [books, gifts, party, close]:
		add_child(b)
	button(books, "Spellbook   P")
	button(gifts, "Talents   N")
	button(party, "Party   C")
	button(close, "×")
	close.accessibility_name = "Close"
	close.add_theme_font_size_override("font_size", 26)
	close.add_theme_stylebox_override("normal", plate(Color("601c17"), BRASS, 18))
	close.pressed.connect(dismiss.emit)
	for b in [books, gifts, party]:
		b.pressed.connect(open_page.emit.bind(_page(b)))
	add_child(content)


func _face(face: Button, i: int) -> void:
	if i >= roster.size():
		return
	var center := face.size * .5
	var radius := center.x - 4.
	var chosen: bool = current == roster[i].hero_id
	face.draw_circle(center, radius + 3, INK, true, -1, true)
	face.draw_circle(center, radius + 1, GOLD if chosen or face.is_hovered() else BRASS, true, -1, true)
	face.draw_circle(center, radius, Color("13212c"), true, -1, true)
	var art := HUD.portrait(roster[i].hero_id, HUD.CRESTS[i])
	face.draw_texture_rect(art, Rect2(Vector2.ONE * 5., face.size - Vector2.ONE * 10.), false, Color.WHITE if chosen else Color("b7b6b3"))
	if chosen:
		face.draw_arc(center, radius + 2, 0., TAU, 60, GOLD, 2., true)
		face.draw_colored_polygon(PackedVector2Array([center + Vector2(-5, radius), center + Vector2(5, radius), center + Vector2(0, radius + 6)]), GOLD)


func _place(c: Control, x: float, y: float, w: float, h: float) -> void:
	c.position = Vector2(x, y)
	c.size = Vector2(w, h)


func fit(view: Vector2) -> void:
	compact = view.y > view.x * 1.07
	size = Vector2(590, 918) if compact else Vector2(992, 646)
	var limit := 1.68 if compact else 1.25
	if compact and view.y > view.x * 1.5:
		size.y = 1040.
		limit = 2.14
	elif not compact:
		size.y += clampf((view.y - 20.) / 1.25 - size.y, 0., 106.)
	scale = Vector2.ONE * minf(limit, minf((view.x - 20.) / size.x, (view.y - 20.) / size.y))
	position = ((view - size * scale) * .5).round()
	for child in [nameplate, career, books, gifts, party, close]:
		child.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_DISABLED
		child.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	var w := size.x
	for tab in [books, gifts, party]:
		tab.add_theme_font_size_override("font_size", 19 if compact else 16)
	career.add_theme_font_size_override("font_size", 18 if compact and roster.size() < 3 else 16 if compact else 15)
	for i in 3:
		_place(faces[i], 20. + 57. * i, 20., 55., 55.)
	var start := 29. + maxf(1., roster.size()) * 57.
	var span := (w - 77. if compact else 490.) - start
	_place(nameplate, start, 15., span, 32.)
	_place(career, start, 48., span, 23.)
	var x := 20. if compact else 514.
	var y := 86. if compact else 25.
	var unit := (w - 56.) / 3. if compact else 134.
	_place(books, x, y, unit, 44.)
	_place(gifts, x + unit + 8., y, unit, 44.)
	_place(party, x + (unit + 8.) * 2., y, unit if compact else 92., 44.)
	_place(close, w - 60., 23., 39., 39.)
	var top := 149. if compact else 96.
	_place(content, 22., top, w - 44., size.y - top - 24.)
	queue_redraw()


func _page(b: Button) -> String:
	return "party" if b == party else "spellbook" if b == books else "talents"


func refresh(items: Dictionary, selection: String, page: String) -> void:
	if not items.has(selection):
		return
	var selected: Dictionary = items[selection]
	var id: String = selected.hero_id
	var changed := keys != items.keys()
	keys = items.keys()
	roster = items.values()
	if changed:
		fit(get_viewport().get_visible_rect().size)
	if id != current:
		current = id
		var path := "res://gallery/%s.webp" % id
		backdrop = load(path) if ResourceLoader.exists(path) else null
		queue_redraw()
	nameplate.text = selected.name
	career.text = "Level %d   ·   %s   ·   %s" % [selected.get("level", 1), selected.get("class_name", ""), selected.role]
	for i in faces.size():
		var face := faces[i]
		face.visible = i < roster.size()
		if face.visible:
			face.accessibility_name = roster[i].name
			face.tooltip_text = roster[i].name + "   ·   " + roster[i].get("class_name", "")
			face.queue_redraw()
	if current_page != page or changed:
		current_page = page
		for b in [books, gifts, party]:
			var active := _page(b) == page
			b.add_theme_stylebox_override("normal", plate(Color("76231b"), GOLD) if active else plate(Color("241c19"), BRASS))
			b.add_theme_color_override("font_color", GOLD if active else Color("d5c4a6"))


func _draw() -> void:
	var r := Rect2(Vector2.ZERO, size)
	draw_style_box(plate(Color("171716"), BRASS, 9), r)
	var inner := r.grow(-10.)
	if backdrop:
		var dims := backdrop.get_size()
		var factor := maxf(inner.size.x / dims.x, inner.size.y / dims.y)
		var crop := inner.size / factor
		draw_texture_rect_region(backdrop, inner, Rect2((dims - crop) * .5, crop))
	draw_rect(inner, Color("070b14c7"))
	draw_rect(Rect2(10, 10, size.x - 20, content.position.y - 20.), Color("1b110eee"))
	draw_rect(r.grow(-4.), BRASS, false, 2.)
	draw_rect(r.grow(-9.), Color("d09b53"), false, 1.)
	line(self, Vector2(13, content.position.y - 10), Vector2(size.x - 13., content.position.y - 10))
	for x in [10., size.x - 10.]:
		for y in [10., size.y - 10.]:
			var p := Vector2(x, y)
			draw_circle(p, 6., INK, true, -1, true)
			draw_circle(p, 4., GOLD, true, -1, true)
			draw_circle(p, 2., Color("823a1f"), true, -1, true)

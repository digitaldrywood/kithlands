extends CanvasLayer
## First-run choices are staged locally. Only the final selection is sent.
signal ordered(id: String)
const HUD := preload("res://field_hud.gd")
const ACTOR := preload("res://field_actor.gd")
const GOLD := Color("f8cf88")
const EDGE := Color("886e49")
const MILK := Color("fff5da")
const DIM := Color("afc7d0")
const INK := Color("080f19")
const ROLE := {"Tank": "86cdff", "Healer": "8fe5bd", "DPS": "ffab78"}
var panel := Control.new()
var backdrop := ColorRect.new()
var figures := SubViewport.new()
var starting_level: int
var preview := TextureRect.new()
var camera := Camera3D.new()
var actor: Node3D
var portrait := false
var roster: Array = []
var index := -1
var path := 0
var homes := {}
var heroes: Array[Button] = []
var classes: Array[Button] = []
var headwear: Array = [{"id": "", "name": "None"}]
var accessory := 0
var style_buttons: Array[Button] = []
var begin: Button
var shade := GradientTexture2D.new()
var card := Rect2()
var panorama: Texture2D
var turn := 0.22
var drag := false
var bold := FontVariation.new()
var regular: Font
var tint := Color("80e2e8")
var nickname := LineEdit.new()
var _format := RegEx.new()
var _valid := true
var _name_hint := ""

var _ready_after := 0


func _ready() -> void:
	layer = 68
	shade.gradient = Gradient.new()
	shade.gradient.colors = PackedColorArray([Color(INK, 0.19), Color(INK, 0.25), Color(INK, 0.99)])
	shade.gradient.offsets = PackedFloat32Array([0, 0.56, 1.0])
	shade.fill_to = Vector2.DOWN
	regular = ThemeDB.fallback_font
	bold.base_font = regular
	bold.variation_embolden = 0.75
	add_child(backdrop)
	backdrop.color = INK
	backdrop.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	add_child(panel)
	panel.draw.connect(_draw_screen)
	panel.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	for i in 9:
		heroes.append(_button(_choose.bind(i)))
	for i in 3:
		classes.append(_button(_specialize.bind(i)))
	_build_stage()
	panel.add_child(preview)
	preview.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	preview.texture = figures.get_texture()
	preview.mouse_default_cursor_shape = Control.CURSOR_DRAG
	preview.gui_input.connect(_rotate)
	preview.tooltip_text = "Drag to turn"
	_build_name()
	style_buttons.append(_button(_cycle.bind(-1)))
	style_buttons.append(_button(_cycle.bind(1)))
	begin = _button(_enter)
	get_viewport().size_changed.connect(_layout)
	_layout()
	hide()


func _button(action: Callable) -> Button:
	var b := Button.new()
	panel.add_child(b)
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.pressed.connect(action)
	b.mouse_entered.connect(panel.queue_redraw)
	b.mouse_exited.connect(panel.queue_redraw)
	b.focus_entered.connect(panel.queue_redraw)
	b.focus_exited.connect(panel.queue_redraw)
	for state in ["normal", "pressed", "hover", "focus", "disabled", "hover_pressed"]:
		b.add_theme_stylebox_override(state, StyleBoxEmpty.new())
	return b


func _build_stage() -> void:
	figures.transparent_bg = true
	figures.own_world_3d = true
	figures.size = Vector2i(640, 640)
	figures.msaa_3d = Viewport.MSAA_2X
	figures.render_target_update_mode = SubViewport.UPDATE_DISABLED
	add_child(figures)
	figures.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.current = true
	var light_env := Environment.new()
	light_env.background_mode = Environment.BG_COLOR
	light_env.background_color = Color.TRANSPARENT
	light_env.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	light_env.ambient_light_color = Color("e1ebff")
	light_env.ambient_light_energy = 0.55
	camera.environment = light_env
	for i in 3:
		var light := DirectionalLight3D.new()
		light.light_color = [Color("ffe6c5"), Color("90dfff"), Color("ffa460")][i]
		light.light_energy = [1.78, 1.33, 0.48][i]
		light.rotation_degrees = [Vector3(-37, -31, 0), Vector3(-22, 142, 0), Vector3(-18, 61, 0)][i]
		figures.add_child(light)
	for i in 4:
		var disk := MeshInstance3D.new()
		var stone := CylinderMesh.new()
		stone.radial_segments = 24
		stone.top_radius = 1.14 - i * 0.042
		stone.bottom_radius = stone.top_radius + 0.015
		stone.height = 0.07 if i % 2 == 1 else 0.02
		var dye := StandardMaterial3D.new()
		dye.albedo_color = Color("243647") if i % 2 == 1 else Color("e6aa56")
		dye.metallic = 0.47
		stone.material = dye
		disk.mesh = stone
		disk.position.y = [-0.173, -0.128, -0.083, -0.038][i]
		figures.add_child(disk)
	for size in [0.79, 0.951]:
		var ring := MeshInstance3D.new()
		var hoop := TorusMesh.new()
		hoop.inner_radius = size - 0.009
		hoop.outer_radius = size + 0.009
		var gold := StandardMaterial3D.new()
		gold.albedo_color = GOLD
		gold.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
		hoop.material = gold
		ring.mesh = hoop
		figures.add_child(ring)


func _rotate(event: InputEvent) -> void:
	if event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_LEFT:
		drag = event.pressed
	if event is InputEventMouseMotion and drag:
		turn += event.relative.x * 0.014
	if event is InputEventScreenDrag:
		turn += event.relative.x * 0.014


func _process(dt: float) -> void:
	if actor and visible:
		actor.rotation.y = lerp_angle(actor.rotation.y, turn, 1 - exp(-16 * dt))
		if begin.disabled and Time.get_ticks_msec() >= _ready_after:
			begin.disabled = false
			panel.queue_redraw()


func refresh(data: Dictionary) -> void:
	visible = data.get("creating", false) and not data.get("roster", []).is_empty()
	if not visible:
		figures.render_target_update_mode = SubViewport.UPDATE_DISABLED
		return
	figures.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	if index < 0:
		starting_level = data.level
		headwear.append_array(data.get("headwear", []))
		roster = data.roster
		_choose(0)


func _choose(i: int) -> void:
	if i >= roster.size() or i == index:
		return
	index = i
	var h: Dictionary = roster[index]
	if actor:
		actor.queue_free()
	actor = ACTOR.new()
	figures.add_child(actor)
	actor.spawn({"id": h.id, "hero_id": h.id, "x": 0, "z": 0}, false)
	actor.set_headwear(headwear[accessory].id)
	actor.ring.hide()
	actor.badge.hide()
	turn = 0.55 if h.id == "fenn" else 0.19
	actor.rotation.y = -0.22
	var height: float = {"sol": 3.72, "brin": 2.81, "oren": 3.57, "fenn": 2.93}.get(h.id, 3.19)
	camera.size = height
	camera.position = Vector3(0, 0.295 * height + 1.22, 7)
	camera.look_at(Vector3(0, 0.295 * height, 0))
	nickname.placeholder_text = h.name
	panorama = load("res://icons/%s_land.svg" % h.id)
	for j in heroes.size():
		heroes[j].visible = j < roster.size()
		if heroes[j].visible:
			heroes[j].tooltip_text = roster[j].ancestry
	for j in classes.size():
		classes[j].visible = j < h.classes.size()
	_specialize(homes.get(h.id, 0))


func _specialize(i: int) -> void:
	var h: Dictionary = roster[index]
	if i >= h.classes.size():
		return
	path = i
	homes[h.id] = path
	var c: Dictionary = h.classes[i]
	actor.attire.refresh([], c.role, c.title, c)
	tint = Color(ROLE[c.role])
	panel.queue_redraw()


func _cycle(step: int) -> void:
	accessory = posmod(accessory + step, headwear.size())
	actor.set_headwear(headwear[accessory].id)
	panel.queue_redraw()


func _enter() -> void:
	_check_name(nickname.text)
	if index < 0 or begin.disabled or not _valid:
		return
	var h: Dictionary = roster[index]
	begin.disabled = true
	_ready_after = Time.get_ticks_msec() + 1600
	panel.queue_redraw()
	var word := nickname.text.strip_edges()
	ordered.emit("create:%s:%s:%s:%s" % [h.id, h.classes[path].id, word, headwear[accessory].id])


func _build_name() -> void:
	_format.compile("^[A-Za-z]+(-[A-Za-z]+)*$")
	panel.add_child(nickname)
	nickname.alignment = HORIZONTAL_ALIGNMENT_CENTER
	nickname.max_length = 14
	nickname.add_theme_font_size_override("font_size", 26)
	nickname.add_theme_font_override("font", bold)
	nickname.add_theme_color_override("font_color", MILK)
	nickname.add_theme_color_override("font_placeholder_color", MILK)
	nickname.add_theme_color_override("caret_color", GOLD)
	nickname.add_theme_stylebox_override("normal", _style(Color("15202d"), EDGE, 5))
	nickname.add_theme_stylebox_override("focus", _style(Color("212c38"), GOLD, 5))
	nickname.text_changed.connect(_check_name)
	nickname.text_submitted.connect(func(_name): nickname.release_focus())
	nickname.tooltip_text = "Optional name. Use 2–14 letters, with hyphens between words."


func _check_name(value: String) -> void:
	var word := value.strip_edges()
	_valid = word.is_empty() or (word.length() >= 2 and _format.search(word) != null)
	_name_hint = "" if _valid else "Use 2–14 letters, with hyphens inside."
	panel.queue_redraw()


func _layout() -> void:
	var screen := get_viewport().get_visible_rect().size
	portrait = screen.x / screen.y < 1.21
	var canvas := Vector2(840, 1020) if portrait else Vector2(1280, 720)
	panel.scale = Vector2.ONE * minf(screen.x / canvas.x, screen.y / canvas.y)
	panel.size = canvas
	panel.position = (screen - canvas * panel.scale) / 2
	card = Rect2(386 if portrait else 424, 99, 432, 432)
	preview.position = card.position
	preview.size = card.size
	nickname.position = Vector2(card.get_center().x - 166, 571)
	nickname.size = Vector2(332, 50)
	for i in 2:
		style_buttons[i].position = Vector2(nickname.position.x + i * 284, 634)
		style_buttons[i].size = Vector2(48, 44)
	for i in heroes.size():
		var b := heroes[i]
		b.position = Vector2((20 if portrait else 47) + 112 * (i % 3), 143 + 111 * floori(i / 3.0))
		b.size = Vector2(108, 107)
	for i in classes.size():
		var b := classes[i]
		b.position = Vector2(20 + 270 * i, 747) if portrait else Vector2(896, 151 + 95 * i)
		b.size = Vector2(260, 83) if portrait else Vector2(338, 83)
	begin.position = Vector2(472, 875) if portrait else Vector2(896, 583)
	begin.size = Vector2(338, 66)
	panel.queue_redraw()


func _style(fill: Color, edge: Color, r: int) -> StyleBoxFlat:
	var s := StyleBoxFlat.new()
	s.bg_color = fill
	s.border_color = edge
	s.set_border_width_all(1)
	s.set_corner_radius_all(r)
	return s


func _text(
	caption: String,
	x: float,
	y: float,
	w: float,
	pt: int,
	col: Color,
	heavy := false,
	align := HORIZONTAL_ALIGNMENT_CENTER
) -> void:
	var face: Font = bold if heavy else regular
	panel.draw_string(face, Vector2(x, y), caption, align, w, pt, col)


func _rule(x: float, y: float, w: float) -> void:
	panel.draw_line(Vector2(x, y), Vector2(x + w, y), EDGE, 1)
	for u in [x, x + w]:
		_diamond(Vector2(u, y), 3, GOLD)


func _diamond(center: Vector2, s: float, c: Color) -> void:
	panel.draw_colored_polygon(
		PackedVector2Array(
			[
				center + Vector2(-s, 0),
				center + Vector2(0, -s),
				center + Vector2(s, 0),
				center + Vector2(0, s)
			]
		),
		c
	)


func _plate(b: Button, chosen: bool) -> Rect2:
	var active := b.is_hovered() or b.has_focus()
	var border := GOLD if chosen else Color("b69461") if active else Color("384654")
	var fill := Color("302a26") if chosen else Color("223444") if active else Color("101b28")
	var rect := b.get_rect()
	panel.draw_style_box(_style(fill, border, 7), rect)
	if chosen:
		panel.draw_style_box(_style(Color.TRANSPARENT, EDGE, 5), rect.grow(-4))
	return rect


func _draw_screen() -> void:
	if index < 0:
		return
	var h: Dictionary = roster[index]
	var c: Dictionary = h.classes[path]
	var w := panel.size.x
	panel.draw_rect(Rect2(Vector2.ZERO, panel.size), INK)
	_rule(24, 29, w * 0.5 - 140)
	_rule(w * 0.5 + 116, 29, w * 0.5 - 140)
	_text("K I T H L A N D S", 0, 36, w, 18, GOLD, true)
	_text("Choose your hero", 0, 76, w, 33, MILK, true)
	_draw_gallery(h)
	_draw_world(h)
	_draw_classes(h, c)
	_rule(24, panel.size.y - 22, w - 48)


func _draw_gallery(h: Dictionary) -> void:
	var x := heroes[0].position.x
	_text("A N C E S T R Y", x, 123, 332, 16, GOLD, true)
	for i in roster.size():
		var b := heroes[i]
		var info: Dictionary = roster[i]
		var box := _plate(b, index == i)
		var face: Vector2 = box.position + Vector2(54, 42)
		panel.draw_circle(face, 35.5, GOLD if index == i else EDGE)
		panel.draw_texture_rect(
			HUD.PORTRAITS[info.id], Rect2(face - Vector2.ONE * 34, Vector2.ONE * 68), false
		)
		_text(
			info.name,
			box.position.x,
			box.end.y - 10,
			box.size.x,
			17,
			GOLD if i == index else MILK,
			true
		)
	_rule(x + 4, 495, 324)
	_text(h.ancestry, x, 532, 332, 24, MILK, true)
	_text("Passive    ·    " + h.passive.name, x, 567, 332, 18, GOLD, true)
	_text(h.passive.description, x, 595, 332, 18, DIM)
	_text("%s unlocks at level %d" % [h.lineage_skill, h.lineage_level], x, 642, 332, 16, DIM, true)


func _draw_world(h: Dictionary) -> void:
	var top := card.position
	var center := card.get_center()
	panel.draw_style_box(_style(Color("1a2737"), EDGE, 6), card.grow(5))
	var src := panorama.get_size()
	panel.draw_texture_rect_region(panorama, card, Rect2(src.x * 0.551, 0, src.x * 0.449, src.y))
	panel.draw_texture_rect(shade, card, false)
	for i in [181, 188]:
		panel.draw_arc(center, i, 0, TAU, 112, Color(GOLD, 0.49), 1.1, true)
	for i in 32:
		var d := Vector2.from_angle(TAU * i / 32)
		_diamond(center + d * 184.5, 6 if i % 4 == 0 else 2.1, Color(GOLD, 0.74))
	panel.draw_rect(card, Color("d9b981"), false, 1.25)
	for x in [top.x, card.end.x]:
		for y in [top.y, card.end.y]:
			_diamond(Vector2(x, y), 7, GOLD)
			_diamond(Vector2(x, y), 3, INK)
	var c: Dictionary = h.classes[path]
	panel.draw_rect(Rect2(top.x + 1, card.end.y - 36, 430, 35), Color("0a121ef5"))
	_text(
		"Level %d   ·   %s   ·   %s" % [starting_level, c.starter_prop, c.starter_armor],
		top.x,
		card.end.y - 12,
		432,
		18,
		GOLD,
		true
	)
	_text(
		h.homeland if _valid else _name_hint,
		top.x,
		top.y + 22,
		432,
		16,
		DIM if _valid else Color("ffad92"),
		true
	)
	_text("H E R O   N A M E", top.x, 561, 432, 15, GOLD, true)
	for i in 2:
		var box := _plate(style_buttons[i], false)
		_text("‹" if i == 0 else "›", box.position.x, box.position.y + 30, 48, 29, GOLD, true)
	_text("Headwear   ·   " + headwear[accessory].name, top.x, 662, 432, 16, MILK, true)


func _draw_classes(h: Dictionary, c: Dictionary) -> void:
	var x := classes[0].position.x
	_text("C L A S S", x, 728 if portrait else 123, 800 if portrait else 338, 16, GOLD, true)
	for i in h.classes.size():
		var option: Dictionary = h.classes[i]
		var box := _plate(classes[i], i == path)
		var p := box.position
		var icon: String = {"cleave": "slash", "spring": "mend", "flame": "spark"}.get(
			option.id, option.id
		)
		var glyph: Texture2D = HUD.ICONS.get(icon, HUD.COMPASS_ICON)
		panel.draw_texture_rect(glyph, Rect2(p + Vector2(14, 16), Vector2(51, 51)), false)
		_text(
			option.title,
			p.x + 77,
			p.y + 35,
			box.size.x - 84,
			19 if portrait else 21,
			GOLD if i == path else MILK,
			true,
			HORIZONTAL_ALIGNMENT_LEFT
		)
		_text(
			"%s    ·    %s" % [option.role, option.starter_armor],
			p.x + 77,
			p.y + 62,
			box.size.x - 84,
			17,
			Color(ROLE[option.role]),
			false,
			HORIZONTAL_ALIGNMENT_LEFT
		)
		if not portrait and i == path:
			_diamond(box.end - Vector2(24, 41), 7, GOLD)
	var y := 873 if portrait else 469
	var w := 411 if portrait else 338
	_text("Class specialty    ·    " + c.signature, x, y, w, 18, GOLD, true)
	panel.draw_multiline_string(
		regular, Vector2(x, y + 33), c.description, HORIZONTAL_ALIGNMENT_CENTER, w - 1, 18, 3, DIM
	)
	var box := begin.get_rect()
	var hot := begin.is_hovered() or begin.has_focus()
	var ready := _valid and not begin.disabled
	var fill := Color("f9d388") if hot else Color("e2ae60")
	panel.draw_style_box(_style(fill if ready else Color("665c50"), MILK if hot else GOLD, 8), box)
	panel.draw_style_box(_style(Color.TRANSPARENT, Color("775328"), 5), box.grow(-5))
	_text(
		"Begin adventure" if not begin.disabled else "Entering…",
		box.position.x,
		box.position.y + 41,
		box.size.x,
		22,
		INK,
		true
	)

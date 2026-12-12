extends CanvasLayer
## A resident can offer a question whenever the party revisits their home.
## The server owns attempts, the remaining replies and any reward.
signal ordered(id: String)

const HUD := preload("res://field_hud.gd")
const SATCHEL := preload("res://satchel.gd")
const PAPER := Color("f7ecd2")
const GOLD := Color("f7d294")
const BRASS := Color("ac7845")
const MIST := Color("bfced3")
const INK := Color("0b121c")
var shade := ColorRect.new()
var panel := Panel.new()
var sky := TextureRect.new()
var portrait := TextureRect.new()
var speaker := Label.new()
var location := Label.new()
var clue := Label.new()
var question := Label.new()
var response := Label.new()
var listening := Label.new()
var gift := Label.new()
var close_button := Button.new()
var farewell := Button.new()
var replies: Array[Button] = []
var card: Dictionary = {}
var hero: Dictionary = {}
var pending := 0.0
var touch := DisplayServer.is_touchscreen_available() or OS.has_feature("mobile")


func _style(fill: Color, border: Color) -> StyleBoxFlat:
	var style := StyleBoxFlat.new()
	style.bg_color = fill
	style.set_corner_radius_all(6)
	style.set_border_width_all(1)
	style.border_color = border
	return style


func _label(l: Label, pt: int, tint: Color, lines: int = 1) -> void:
	panel.add_child(l)
	l.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	l.add_theme_font_size_override("font_size", pt)
	l.add_theme_color_override("font_color", tint)
	l.add_theme_color_override("font_outline_color", INK)
	l.add_theme_constant_override("outline_size", 4 if l in [speaker, location] else 0)
	l.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	l.max_lines_visible = lines
	l.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	l.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	l.mouse_filter = Control.MOUSE_FILTER_IGNORE


func _button(button: Button, caption: String, call: Callable) -> void:
	panel.add_child(button)
	button.text = caption
	button.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	button.focus_mode = Control.FOCUS_NONE
	button.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	button.add_theme_color_override("font_color", PAPER)
	button.add_theme_color_override("font_hover_color", GOLD)
	button.add_theme_font_size_override("font_size", 19)
	button.add_theme_stylebox_override("normal", _style(Color("172636"), Color("506575")))
	button.add_theme_stylebox_override("hover", _style(Color("234848"), GOLD))
	button.add_theme_stylebox_override("pressed", _style(Color("163e41"), GOLD))
	button.add_theme_stylebox_override("disabled", _style(INK, Color("3c4851")))
	button.pressed.connect(call)


func _ready() -> void:
	layer = 26
	hide()
	set_process(false)
	add_child(shade)
	shade.color = Color("02050a9c")
	shade.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	shade.mouse_force_pass_scroll_events = false
	shade.add_child(panel)
	panel.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	var frame := _style(INK, BRASS)
	frame.shadow_color = Color("040609a8")
	frame.shadow_size = 15
	frame.set_border_width_all(2)
	panel.add_theme_stylebox_override("panel", frame)
	for rect in [sky, portrait]:
		panel.add_child(rect)
		rect.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
		rect.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_label(location, 18, GOLD)
	_label(speaker, 32, PAPER)
	_label(clue, 19, MIST, 3)
	_label(question, 21, GOLD, 3)
	_label(response, 18, PAPER, 3)
	_label(listening, 17, GOLD)
	_label(gift, 16, MIST)
	gift.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
	_button(close_button, "×", handle_escape)
	close_button.tooltip_text = "Leave conversation  [Esc]"
	close_button.add_theme_font_size_override("font_size", 26)
	_button(farewell, "Farewell", handle_escape)
	farewell.add_theme_stylebox_override("normal", _style(Color("214345"), GOLD))
	get_viewport().size_changed.connect(_layout)


func refresh(data: Dictionary) -> void:
	if data.get("combat", false) or not data.get("council"):
		card = {}
		handle_escape()
		return
	var update: Dictionary = data.council
	if card == update:
		return
	if card.get("hero_id", "") != update.hero_id:
		handle_escape()
	card = update
	hero = {}
	for h in data.get("roster", []) if data.get("roster") else []:
		if h.id == card.hero_id:
			hero = h
			break
	if visible:
		_present()


func show_dialogue() -> void:
	if card.is_empty() or visible:
		return
	show()
	_present()


func _present() -> void:
	sky.texture = SATCHEL.LAND.get(card.get("backdrop", card.hero_id))
	portrait.texture = HUD.PORTRAITS.get(card.hero_id)
	location.text = str(card.get("place", hero.get("homeland", ""))).to_upper()
	speaker.text = card.name
	clue.text = card.clue
	question.text = card.question
	response.text = card.response
	response.add_theme_color_override("font_color", Color("99e7bd") if card.solved else PAPER)
	listening.text = ("Answered as " if card.solved else "Reply as ") + str(hero.get("name", ""))
	gift.text = ("Received   " if card.solved else "Reward   ") + card.reward
	if card.get("approach"):
		gift.text = card.reward
		listening.text = "Plan for " + str(hero.get("name", ""))
	if card.solved and card.replies:
		listening.text = "Training " + str(hero.get("name", ""))
	while replies.size() < card.replies.size():
		var b := Button.new()
		_button(b, "", _choose.bind(replies.size()))
		b.alignment = HORIZONTAL_ALIGNMENT_LEFT
		replies.append(b)
	for i in replies.size():
		var b := replies[i]
		b.visible = i < card.replies.size()
		if b.visible:
			b.disabled = pending > 0
			b.text = ("    ›    " if touch else "    %d      " % (i + 1)) + card.replies[i].label
	farewell.visible = card.solved and not card.replies
	_layout()


func _place(c: Control, x: float, y: float, w: float, h: float) -> void:
	c.position = Vector2(x, y)
	c.size = Vector2(w, h)


func _layout() -> void:
	if not visible or card.is_empty():
		return
	var view := get_viewport().get_visible_rect().size
	var tall := view.y > view.x * 1.22
	panel.scale = Vector2.ONE * (1.82 if tall else 1.0)
	var w := minf(790, view.x / panel.scale.x - 38)
	var text_width := w - 70
	var height: float = 550.0 if farewell.visible else (635.0 - 63 * (3 - card.replies.size()))
	if tall:
		height += 70
	panel.size = Vector2(w, height)
	panel.position = ((view - panel.size * panel.scale) * 0.5).round()
	_place(sky, 3, 3, w - 6, 145)
	_place(location, 35, 26, w - 110, 38)
	_place(speaker, 34, 54, w - 110, 57)
	_place(close_button, w - 61, 16, 44, 44)
	_place(clue, 35, 156, text_width, 77)
	_place(question, 35, 229, text_width, 84)
	_place(response, 35, 312, text_width, 70 if farewell.visible else 36)
	var y := height - 75
	_place(portrait, 32, y, 54, 54)
	_place(listening, 96, y, w * 0.52 - 96, 54)
	_place(gift, w * 0.52, y, w * 0.48 - 35, 54)
	_place(farewell, 35, y - 66, text_width, 52)
	for i in replies.size():
		_place(replies[i], 35, 355 + i * (73 if tall else 63), text_width, 60 if tall else 55)


func _choose(i: int) -> void:
	if not visible or pending > 0 or card.is_empty() or i >= card.replies.size():
		return
	pending = 0.48
	set_process(true)
	for button in replies:
		button.disabled = true
	var id: String = card.replies[i].id
	ordered.emit(id if id.begins_with("lesson:") else "reply:" + id)


func _process(delta: float) -> void:
	pending -= delta
	if pending <= 0:
		set_process(false)
		for b in replies:
			b.disabled = false


func _input(event: InputEvent) -> void:
	if not visible or not event is InputEventKey or not event.pressed:
		return
	get_viewport().set_input_as_handled()
	if event.echo:
		return
	if event.keycode == KEY_ESCAPE or (event.keycode == KEY_ENTER and card.solved):
		handle_escape()
	elif event.keycode >= KEY_1 and event.keycode <= KEY_9:
		_choose(event.keycode - KEY_1)


func handle_escape() -> void:
	if visible:
		hide()
		set_process(false)
		pending = 0

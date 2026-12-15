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
var sheet := preload("res://quest_sheet.gd").new()
var sky := TextureRect.new()
var shadow := TextureRect.new()
var portrait := TextureRect.new()
var host := preload("res://speaker_portrait.gd").new()
var speaker := Label.new()
var location := Label.new()
var clue := Label.new()
var question := Label.new()
var response := Label.new()
var listening := Label.new()
var gift := Label.new()
var close_button := Button.new()
var farewell := Button.new()
var confirm := Button.new()
var selected := ""
var cursor := -1
var normal := _style(Color("172636"), Color("506575"))
var hover := _style(Color("25394d"), MIST)
var chosen := _style(Color("164445"), GOLD)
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
	button.add_theme_stylebox_override("hover", hover)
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
	shade.add_child(sheet)
	sheet.dismissed.connect(handle_escape)
	sheet.submitted.connect(_choose.bind(0))
	sheet.topic_selected.connect(_select_topic)
	panel.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	var frame := _style(INK, BRASS)
	frame.shadow_color = Color("040609a8")
	frame.shadow_size = 15
	frame.set_border_width_all(2)
	panel.add_theme_stylebox_override("panel", frame)
	var fade := GradientTexture1D.new()
	fade.gradient = Gradient.new()
	fade.gradient.offsets = PackedFloat32Array([0., .18, .7, 1.])
	fade.gradient.colors = PackedColorArray([Color(INK, 0.), Color(INK, .35), Color(INK, .72), Color(INK, 0.)])
	shadow.texture = fade
	for rect in [sky, shadow, portrait]:
		panel.add_child(rect)
		rect.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
		rect.mouse_filter = Control.MOUSE_FILTER_IGNORE
	panel.add_child(host)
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
	_button(confirm, "Confirm path", _commit)
	confirm.add_theme_stylebox_override("normal", chosen)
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
	selected = ""
	cursor = -1
	card = update
	hero = {}
	for h in data.get("roster", []) if data.get("roster") else []:
		if h.id == card.hero_id:
			hero = h
			break
	if visible:
		_present()


func show_dialogue(target := "", residents: Array = [], still := false) -> void:
	if card.is_empty() or visible:
		return
	if card.get("quest") and target:
		for resident in residents:
			if resident.get("talk_site") == target:
				host.present(resident, still)
				break
	show()
	_present()


func _present() -> void:
	panel.visible = not card.has("errand")
	shade.color = Color("02050a9c") if panel.visible else Color.TRANSPARENT
	if not panel.visible:
		sheet.present(card, host.texture if host.visible else HUD.PORTRAITS.get(card.hero_id), pending > 0)
		_layout()
		return
	sheet.hide()
	sky.texture = SATCHEL.LAND.get(card.get("backdrop", card.hero_id))
	portrait.texture = HUD.PORTRAITS.get(card.hero_id)
	location.text = str(card.get("place", hero.get("homeland", ""))).to_upper()
	speaker.text = card.name
	var quest: String = card.get("quest", "")
	if quest:
		location.text = card.name.to_upper()
		speaker.text = quest
	clue.text = card.clue
	question.text = card.question
	response.text = card.response
	response.add_theme_color_override("font_color", Color("99e7bd") if card.solved else PAPER)
	listening.text = ("Answered as " if card.solved else "Reply as ") + str(hero.get("name", ""))
	gift.text = ("Received   " if card.solved else "Reward   ") + card.reward
	if quest:
		listening.text = hero.get("name", "")
	if card.get("approach"):
		gift.text = card.reward
		listening.text = "Plan for " + str(hero.get("name", ""))
	if card.solved and card.replies:
		listening.text = "Training " + str(hero.get("name", ""))
	confirm.visible = not card.replies.is_empty() and _path(card.replies[0].id)
	if confirm.visible:
		response.text = "Select a path to review. Confirming makes it permanent."
		response.add_theme_color_override("font_color", MIST)
	while replies.size() < card.replies.size():
		var b := Button.new()
		_button(b, "", _choose.bind(replies.size()))
		for color in [GOLD, PAPER, Color("9de5c2"), MIST]:
			var line := Label.new()
			_label(line, 16 if color == MIST else 19, color, -1)
			line.reparent(b)
		replies.append(b)
	for i in replies.size():
		var b := replies[i]
		b.visible = i < card.replies.size()
		if b.visible:
			b.disabled = pending > 0
			var choice: String = card.replies[i].label
			var preview: String = card.replies[i].get("preview", "")
			b.get_child(3).text = preview
			b.accessibility_name = choice + (". " + preview if preview else "")
			b.get_child(0).text = str(i + 1)
			# Permanent routes pair the answer and its named reward in the server label.
			var cut := choice.rfind("·") if confirm.visible else -1
			b.get_child(1).text = choice.left(cut).strip_edges() if cut >= 0 else choice
			b.get_child(2).text = choice.substr(cut + 1).strip_edges() if cut >= 0 else ""
	_mark_choice()
	farewell.visible = not quest.is_empty() or (card.solved and not card.replies)
	var offered: bool = quest and card.replies and card.replies[0].id.ends_with(":accept")
	farewell.text = "Not now" if offered else "Farewell"
	farewell.add_theme_stylebox_override("normal", normal if quest and not card.solved else chosen)
	_layout()


func _place(c: Control, x: float, y: float, w: float, h: float) -> void:
	c.position = Vector2(x, y)
	c.size = Vector2(w, h)


# Fit the authored copy before scaling the panel. Longer clues, answers and
# corrections can use extra lines without covering the next interaction.
func _fit(label: Label, x: float, y: float, width: float) -> float:
	label.max_lines_visible = -1
	label.clip_text = true
	var font := label.get_theme_font("font")
	var pt := label.get_theme_font_size("font_size")
	var height := font.get_multiline_string_size(
		label.text, HORIZONTAL_ALIGNMENT_LEFT, width - 2, pt
	).y
	var lines := ceili(height / font.get_height(pt))
	height += 4 + maxi(0, lines - 1) * label.get_theme_constant("line_spacing")
	_place(label, x, y, width, height)
	return height


func _layout() -> void:
	if not visible or card.is_empty():
		return
	var view := get_viewport().get_visible_rect().size
	if sheet.visible:
		sheet.layout(view, touch)
		return
	var tall := view.y > view.x
	var w := 680.0 if tall else 790.0
	var text_width := w - 70
	var inset := 166. if host.visible else 35.
	var banner := 150. if host.visible else 127.
	_place(sky, 3, 3, w - 6, banner)
	shadow.visible = host.visible
	_place(shadow, 3, 3, w - 6, banner)
	_place(host, 3, 3, 175, 150)
	_place(location, inset, banner * .5 - 43, w - inset - 75, 38)
	_place(speaker, inset, banner * .5 - 16, w - inset - 75, 57)
	_place(close_button, w - 61, 16, 44, 44)
	var y := banner + 20.
	y += _fit(clue, 35, y, text_width) + 16
	y += _fit(question, 35, y, text_width) + 16
	if response.text:
		y += _fit(response, 35, y, text_width) + 14
	for b in replies:
		if not b.visible:
			continue
		var bonus: Label = b.get_child(2)
		var side := 178.0 if bonus.text else 0.0
		var detail: Label = b.get_child(3)
		var title_h := _fit(b.get_child(1), 52, 0, text_width - 70 - side)
		var row_h := maxf(54, title_h + 18)
		if side:
			row_h = maxf(row_h, _fit(bonus, text_width - side - 16, 0, side) + 18)
		var header_h := row_h
		detail.visible = not detail.text.is_empty()
		if detail.visible:
			# Keep the route caption below both columns even when a reward wraps.
			row_h += _fit(detail, 52, header_h - 7, text_width - 70) + 5
		_place(b, 35, y, text_width, row_h)
		_place(b.get_child(0), 18, 0, 31, header_h)
		_place(b.get_child(1), 52, 0, text_width - 70 - side, header_h)
		bonus.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
		_place(bonus, text_width - side - 16, 0, side, header_h)
		y += row_h + 9
	if farewell.visible or confirm.visible:
		_place(farewell if farewell.visible else confirm, 35, y, text_width, 52)
		y += 61
	y += 9
	var foot_h := maxf(54, _fit(gift, w * 0.49, y, w * 0.51 - 35))
	_place(portrait, 32, y + (foot_h - 54) / 2, 54, 54)
	_place(listening, 96, y, w * 0.49 - 96, foot_h)
	_place(gift, w * 0.49, y, w * 0.51 - 35, foot_h)
	panel.size = Vector2(w, y + foot_h + 18)
	var scale_limit := 1.82 if tall else (1.35 if touch else 1.0)
	panel.scale = Vector2.ONE * minf(scale_limit, minf((view.x - 48) / w, (view.y - 36) / panel.size.y))
	panel.position = ((view - panel.size * panel.scale) * 0.5).round()


static func _path(id: String) -> bool:
	return id.begins_with("pledge:") or id.begins_with("aid:")


func _mark_choice() -> void:
	confirm.disabled = selected.is_empty() or pending > 0
	confirm.text = "Select a path above"
	for i in card.replies.size():
		var picked: bool = i == cursor
		var button := replies[i]
		button.get_child(0).text = "›" if picked else str(i + 1)
		button.add_theme_stylebox_override("normal", chosen if picked or card.get("quest") else normal)
		button.add_theme_stylebox_override("hover", chosen if picked else hover)
		if picked:
			confirm.text = "Confirm path %d" % (i + 1)
			var prize: String = button.get_child(2).text
			if prize:
				confirm.text += "    ·    " + prize
			if not touch:
				confirm.text += "    [Enter]"


func _commit() -> void:
	if not visible or not confirm.visible or pending > 0 or selected.is_empty():
		return
	for reply in card.replies:
		if reply.id == selected:
			_submit(selected)
			return


func _choose(i: int) -> void:
	if not visible or pending > 0 or card.is_empty() or i >= card.replies.size():
		return
	var id: String = card.replies[i].id
	if _path(id):
		cursor = i
		selected = id
		_mark_choice()
		return
	_submit(id)


func _select_topic(id: String) -> void:
	if not visible or not sheet.visible or pending > 0 or id == card.get("selected", ""):
		return
	for topic in card.get("topics", []):
		if topic.id == id and topic.status != "done":
			_submit("topic:" + id)
			return


func _submit(id: String) -> void:
	pending = 0.48
	sheet.set_pending(true)
	confirm.disabled = true
	set_process(true)
	for button in replies:
		button.disabled = true
	ordered.emit(id if id.begins_with("lesson:") else "reply:" + id)


func _process(delta: float) -> void:
	pending -= delta
	if pending <= 0:
		set_process(false)
		if sheet.visible:
			sheet.set_pending(false)
			return
		for b in replies:
			b.disabled = false
		_mark_choice()


func _input(event: InputEvent) -> void:
	if not visible or not event is InputEventKey or not event.pressed:
		return
	get_viewport().set_input_as_handled()
	if event.echo:
		return
	if event.keycode == KEY_ESCAPE:
		handle_escape()
		return
	if pending > 0:
		return
	if sheet.visible:
		if event.keycode in [KEY_PAGEUP, KEY_PAGEDOWN]:
			sheet._turn(-1 if event.keycode == KEY_PAGEUP else 1)
		elif event.keycode in [KEY_ENTER, KEY_KP_ENTER, KEY_1]:
			if sheet.accept.visible:
				_choose(0)
			elif event.keycode != KEY_1:
				handle_escape()
		return
	var count: int = card.replies.size()
	if count and event.keycode in [KEY_UP, KEY_DOWN]:
		var step := 1 if event.keycode == KEY_DOWN else -1
		cursor = posmod(cursor + step, count) if cursor >= 0 else (0 if step > 0 else count - 1)
		if confirm.visible:
			selected = card.replies[cursor].id
		_mark_choice()
	elif event.keycode in [KEY_ENTER, KEY_KP_ENTER]:
		if confirm.visible:
			_commit()
		elif cursor >= 0:
			_choose(cursor)
		elif farewell.visible:
			handle_escape()
	elif event.keycode >= KEY_1 and event.keycode <= KEY_9:
		_choose(event.keycode - KEY_1)


func handle_escape() -> void:
	selected = ""
	cursor = -1
	if visible:
		host.clear()
		hide()
		set_process(false)
		pending = 0

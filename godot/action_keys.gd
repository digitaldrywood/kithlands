extends Control
## The numeric slot is stable across heroes even as its name and icon change.
const KEYS := "1234567890QGXYUOPN"
const HUD := preload("res://field_hud.gd")
var options: Array[Button] = []
var keys: Array[Button] = []
var chosen := 0
var settings: Control
var prompt := Label.new()
var undo := Button.new()
var prior := {}
var prior_slot := 0
var wide := true


func setup(prefs: Control) -> void:
	settings = prefs
	for i in 9:
		var b := _tile()
		b.pressed.connect(select.bind(i))
		options.append(b)
	for i in KEYS.length():
		var b := _tile()
		b.pressed.connect(assign.bind(i))
		keys.append(b)
	add_child(prompt)
	prompt.add_theme_color_override("font_color", Color("f3ce87"))
	prompt.add_theme_font_size_override("font_size", 17)
	prompt.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	prompt.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	prefs.shelf._button(undo, "Undo", self)
	undo.pressed.connect(_undo)
	clear_undo()
	hide()


func _tile() -> Button:
	var b := Button.new()
	settings.shelf._button(b, "", self)
	b.toggle_mode = true
	for mode in ["normal", "hover", "pressed", "disabled"]:
		var style := b.get_theme_stylebox(mode)
		style.content_margin_left = 4
		style.content_margin_right = 4
	var active := b.get_theme_stylebox("pressed") as StyleBoxFlat
	active.bg_color = Color("245156")
	active.border_color = Color("ffc65e")
	active.set_border_width_all(2)
	for mode in ["hover_pressed", "disabled"]:
		b.add_theme_stylebox_override(mode, active)
	return b


func layout(landscape: bool) -> void:
	wide = landscape
	var pitch := Vector2(260, 64) if wide else Vector2(136, 109)
	for i in 9:
		var b := options[i]
		# Invalidate the prior orientation’s wrapped lines before measuring.
		b.text = ""
		b.position = Vector2(24 if wide else 20, 82) + pitch * Vector2(i % 3, i / 3)
		b.size.x = pitch.x - 8
		b.icon_alignment = HORIZONTAL_ALIGNMENT_LEFT if wide else HORIZONTAL_ALIGNMENT_CENTER
		b.vertical_icon_alignment = VERTICAL_ALIGNMENT_CENTER if wide else VERTICAL_ALIGNMENT_TOP
		b.add_theme_constant_override("icon_max_width", 46 if wide else 34)
		b.add_theme_constant_override("h_separation", 8)
		b.add_theme_constant_override("v_separation", 0)
		b.add_theme_font_size_override("font_size", 17 if wide else 15)
		b.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		b.size.y = pitch.y - (6 if wide else 8)
	var y := 274 if wide else 418
	undo.position = Vector2(690 if wide else 314, y)
	undo.size = Vector2(104, 44 if wide else 56)
	prompt.position = Vector2(26, y)
	prompt.size = Vector2(undo.position.x - 34, undo.size.y)
	var step := Vector2(130, 77) if wide else Vector2(136, 91)
	var cols := 6 if wide else 3
	for i in keys.size():
		var b := keys[i]
		b.text = ""
		b.position = Vector2(24 if wide else 20, 324 if wide else 488) + step * Vector2(i % cols, i / cols)
		b.size.x = step.x - 8
		b.add_theme_font_size_override("font_size", 15 if wide else 16)
		b.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		b.size.y = step.y - (4 if wide else 6)
	if visible:
		select(chosen)


func _name_for(slot: int) -> String:
	var data: Array = settings.game.hud.skills
	return data[slot].name if slot < data.size() else "Slot %d" % (slot + 1)


func select(i: int) -> void:
	chosen = i
	var data: Array = settings.game.hud.skills
	var owners := {}
	var actions := ""
	for j in 9:
		var caption := _name_for(j)
		var index := int(settings.values["action_%d" % j])
		owners[index] = j
		actions += KEYS[index]
		var b := options[j]
		b.set_pressed_no_signal(i == j)
		b.icon = HUD.ICONS.get(data[j].get("icon", "")) if j < data.size() else null
		b.text = KEYS[index] + "\n" + caption
		b.accessibility_name = "Action %d, %s, key %s" % [j + 1, caption, KEYS[index]]
	var loot := preload("res://field_journal.gd").loot_key(actions)
	prompt.text = "Choose a key for " + _name_for(i)
	for k in keys.size():
		var b := keys[k]
		var owner: int = owners.get(k, -1)
		var current := owner == i
		b.disabled = current
		b.set_pressed_no_signal(current)
		var caption := _name_for(owner) if owner >= 0 else "Free"
		if KEYS[k] == "Q" and owner < 0 and int(settings.values.get("movement", 0)) in [0, 3]:
			caption = "Strafe left"
		if KEYS[k] == loot:
			caption = "Loot"
		b.text = KEYS[k] + "\n" + caption
		b.add_theme_color_override("font_color", Color("a6dfd1" if owner < 0 else "f9f1dc"))
		b.add_theme_color_override("font_disabled_color", Color("ffc65e"))
		b.accessibility_name = "Key %s, %s" % [KEYS[k], caption]
		if owner >= 0 and not current:
			b.accessibility_name += ", swap with " + _name_for(i)


func clear_undo() -> void:
	prior.clear()
	undo.hide()


func _undo() -> void:
	if settings.busy or prior.is_empty():
		return
	settings.values.merge(prior, true)
	chosen = prior_slot
	clear_undo()
	settings._apply()


func assign(k: int) -> void:
	if settings.busy:
		return
	var name_id := "action_%d" % chosen
	var old: int = settings.values[name_id]
	if old == k:
		return
	prior_slot = chosen
	prior.clear()
	prior[name_id] = old
	for i in 9:
		var other := "action_%d" % i
		if settings.values[other] == k:
			prior[other] = k
			settings.values[other] = old
			break
	settings.values[name_id] = k
	undo.show()
	settings._apply()


func _input(event: InputEvent) -> void:
	if not is_visible_in_tree() or not event is InputEventKey:
		return
	if (
		not event.pressed
		or event.echo
		or event.ctrl_pressed
		or event.meta_pressed
		or event.alt_pressed
	):
		return
	var step: int = {KEY_UP:-3, KEY_DOWN:3, KEY_LEFT:-1, KEY_RIGHT:1}.get(event.keycode, 0)
	if step:
		select(posmod(chosen + step, 9))
		get_viewport().set_input_as_handled()
		return
	var key := KEYS.find(OS.get_keycode_string(event.keycode))
	if key >= 0 and event.keycode >= KEY_0 and event.keycode <= KEY_Z:
		assign(key)
		get_viewport().set_input_as_handled()

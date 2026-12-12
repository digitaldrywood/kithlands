extends Control
## Slot order is independent of the company. The default number row remains
## reachable, including in the founder screen before any powers are learned.
const KEYS := "1234567890QGXYUOPN"
var options: Array[Button] = []
var keys: Array[Button] = []
var chosen := 0
var settings: Control


func setup(prefs: Control) -> void:
	settings = prefs
	for i in 9:
		var b := Button.new()
		prefs.shelf._button(b, "", self)
		b.pressed.connect(select.bind(i))
		options.append(b)
	for i in KEYS.length():
		var b := Button.new()
		prefs.shelf._button(b, KEYS[i], self)
		b.pressed.connect(assign.bind(i))
		keys.append(b)
	hide()


func layout(wide: bool) -> void:
	var pitch := Vector2(260, 74) if wide else Vector2(136, 116)
	for i in 9:
		var b := options[i]
		b.position = Vector2(22, 96) + pitch * Vector2(i % 3, i / 3)
		b.size = pitch - Vector2(8, 10)
		b.add_theme_font_size_override("font_size", 17 if wide else 14)
	var step := Vector2(86, 65) if wide else Vector2(65, 92)
	var cols := 9 if wide else 6
	for i in keys.size():
		keys[i].position = Vector2(27, 340 if wide else 493) + step * Vector2(i % cols, i / cols)
		keys[i].size = step - Vector2(7, 8)


func select(i: int) -> void:
	chosen = i
	var data: Array = settings.game.hud.skills
	for j in 9:
		var caption: String = data[j].name if j < data.size() else "Slot %d" % (j + 1)
		var letter := KEYS[int(settings.values["action_%d" % j])]
		options[j].text = ("› " if i == j else "") + letter + "\n" + caption
		options[j].add_theme_color_override("font_color", Color("ffc65e" if i == j else "ece5d1"))
	for k in keys.size():
		keys[k].disabled = k == settings.values["action_%d" % i]


func assign(k: int) -> void:
	if settings.busy:
		return
	var name_id := "action_%d" % chosen
	var old: int = settings.values[name_id]
	for i in 9:
		var other := "action_%d" % i
		if settings.values[other] == k:
			settings.values[other] = old
			break
	settings.values[name_id] = k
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
	var key := KEYS.find(OS.get_keycode_string(event.keycode))
	if key >= 0 and event.keycode >= KEY_0 and event.keycode <= KEY_Z:
		assign(key)
		get_viewport().set_input_as_handled()

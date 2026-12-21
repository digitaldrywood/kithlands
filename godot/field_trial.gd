extends CanvasLayer
## Render the current legal position. The numbered actions work with touch,
## keyboard and the same instructor used for one-step help in each homeland.
signal ordered(command: String)
const LAND := preload("res://satchel.gd").LAND
const INK := Color("0c1622")
const BRASS := Color("d4ac6c")
const PAPER := Color("fff3d9")
const MIST := Color("bad5dc")
const VIEW := Vector2(782, 560)
const ARROWS := [KEY_UP, KEY_RIGHT, KEY_DOWN, KEY_LEFT]
const KEYS := {
	"trail": ["North", "East", "South", "West"],
	"push": ["North", "East", "South", "West"],
	"pour": ["A to B", "A to C", "B to A", "B to C", "C to A", "C to B"],
	"gears": ["I + II", "II + III", "III + IV", "IV alone"],
	"lamps": ["1", "2", "3", "4", "5", "6", "7", "8", "9"],
	"signal": ["Catch", "Pause", "Step"]
}
const RULES := {
	"push":
	"Tap beside the white piece or use arrows. Push from behind. You cannot pull.",
	"trail":
	"Tap beside the white piece or use arrows. Visit every open square without crossing your path.",
	"pour": "Tap two vessels to pour until empty or full. Match all three dashed marks.",
	"gears":
	"Turn the wheels shown together by a quarter turn clockwise. A green ring marks each aligned wheel.",
	"lamps": "Tap a lamp to switch it and every neighbour sharing an edge.",
	"signal": "Catch at the star. Pause and Step remove the timer and keep your full bonus."
}
var panel := Panel.new()
var land := TextureRect.new()
var header := Label.new()
var status := Label.new()
var title := Label.new()
var board := Control.new()
var task := Label.new()
var help := Label.new()
var message := Label.new()
var reward := Label.new()
var buttons: Array[Button] = []
var data: Dictionary = {}
var accent := BRASS
var ack_deadline := 0
var closing := false
var reopen_site := ""
var buffered: Array[String] = []
var opening := ""
var opening_until := 0
var early_keys: Array[String] = []
var source := -1
var last_tap := -200
var guide_button: Button
var confirming_guide := false


func _style(fill: Color, trim: Color) -> StyleBoxFlat:
	var style := StyleBoxFlat.new()
	style.bg_color = fill
	style.set_border_width_all(1)
	style.border_color = trim
	style.set_corner_radius_all(6)
	return style


func _place(node: Control, x: float, y: float, w: float, h: float) -> void:
	node.position = Vector2(x, y)
	node.size = Vector2(w, h)


func _label(node: Label, rect: Rect2, pt: int, color: Color) -> void:
	panel.add_child(node)
	node.position = rect.position
	node.size = rect.size
	node.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	node.add_theme_color_override("font_color", color)
	node.add_theme_font_size_override("font_size", pt)
	node.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	node.mouse_filter = Control.MOUSE_FILTER_IGNORE
	if node in [title, header, status]:
		node.add_theme_constant_override("outline_size", 5)
		node.add_theme_color_override("font_outline_color", INK)


func _button(key: String, caption: String, x: int, y: int, w: int) -> Button:
	var b := Button.new()
	panel.add_child(b)
	_place(b, x, y, w, 47)
	b.text = caption
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.add_theme_font_size_override("font_size", 18)
	b.add_theme_color_override("font_color", PAPER)
	b.add_theme_stylebox_override("normal", _style(Color("1c3042"), Color("536e7d")))
	b.add_theme_stylebox_override("hover", _style(Color("29475a"), BRASS))
	b.add_theme_stylebox_override("pressed", _style(INK, BRASS))
	b.add_theme_stylebox_override("disabled", _style(INK, Color("304150")))
	b.add_theme_color_override("font_disabled_color", Color("8fa4ad"))
	b.pressed.connect(_choose.bind(key))
	return b


func _ready() -> void:
	layer = 35
	hide()
	var shade := ColorRect.new()
	add_child(shade)
	shade.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	shade.color = Color("04090fb4")
	shade.mouse_force_pass_scroll_events = false
	shade.add_child(panel)
	panel.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	panel.size = VIEW
	panel.add_theme_stylebox_override("panel", _style(INK, BRASS))
	panel.add_child(land)
	land.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	land.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
	land.modulate = Color(.78, .8, .88)
	_place(land, 2, 2, 778, 98)
	_label(header, Rect2(24, 5, 630, 25), 16, BRASS)
	_label(title, Rect2(24, 28, 630, 44), 31, PAPER)
	_label(status, Rect2(24, 72, 630, 25), 17, PAPER)
	_button("close", "Esc   ×", 671, 27, 86)
	panel.add_child(board)
	_place(board, 22, 118, 358, 312)
	board.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	board.gui_input.connect(_board_input)
	board.draw.connect(_draw)
	_label(task, Rect2(403, 112, 358, 79), 20, PAPER)
	_label(help, Rect2(403, 191, 356, 82), 17, MIST)
	for i in 9:
		buttons.append(_button(str(i + 1), "", 0, 0, 48))
	_label(message, Rect2(24, 433, 735, 50), 17, MIST)
	_label(reward, Rect2(485, 481, 274, 66), 16, BRASS)
	_button("undo", "Z   Undo", 24, 490, 113)
	_button("reset", "R   Reset", 146, 490, 117)
	guide_button = _button("guide", "G   Guide one step", 272, 490, 195)
	get_viewport().size_changed.connect(_fit)
	_fit()


func _fit() -> void:
	var area := get_viewport().get_visible_rect().size
	panel.scale = Vector2.ONE * minf(1.25, minf((area.x - 15) / VIEW.x, (area.y - 15) / VIEW.y))
	panel.position = ((area - VIEW * panel.scale) * .5).round()


func _guide_prompt(confirm: bool) -> void:
	confirming_guide = confirm
	guide_button.text = "G   Confirm guide" if confirm else "G   Guide one step"
	message.add_theme_color_override("font_color", BRASS if confirm else MIST)
	if confirm:
		message.text = "Give up %d mastery for this trial? Confirm to use the guide. Esc cancels." % data.award
	else:
		message.text = data.note if data.note else "Leave at any time. Interact with the site to continue."


func _choose(key: String) -> void:
	if not visible or data.is_empty():
		return
	var now := Time.get_ticks_msec()
	if confirming_guide:
		_guide_prompt(false)
		if key == "close":
			return
	elif key == "guide" and data.award > 0:
		if ack_deadline <= now:
			_guide_prompt(true)
		return
	if ack_deadline > now:
		if key == "close":
			buffered.assign([key])
		elif buffered.size() < 8 and not buffered.has("close"):
			buffered.append(key)
		return
	buffered.clear()
	_send(key)


func _send(key: String) -> void:
	closing = key == "close"
	ack_deadline = Time.get_ticks_msec() + 1400
	ordered.emit(data.serial + key)


func _acknowledged(serial: String) -> bool:
	if ack_deadline <= Time.get_ticks_msec() or data.is_empty():
		return false
	var parts := str(data.serial).trim_suffix(":").rsplit(":", true, 1)
	return parts.size() == 2 and serial == "%s:%d:" % [parts[0], int(parts[1]) + 1]


func _board_input(event: InputEvent) -> void:
	if not visible or Time.get_ticks_msec() - last_tap < 75:
		return
	if event is InputEventMouseButton:
		if not event.pressed or event.button_index != MOUSE_BUTTON_LEFT:
			return
	elif not (event is InputEventScreenTouch and event.pressed):
		return
	board.accept_event()
	last_tap = Time.get_ticks_msec()
	var p: Vector2 = event.position
	match data.kind:
		"lamps", "gears":
			var lamps: bool = data.kind == "lamps"
			for i in 9 if lamps else 4:
				var center := _bulb(i) if lamps else _cog(i)
				if p.distance_to(center) < (45 if lamps else 70):
					_choose(str(i + 1))
					break
		"signal":
			_choose("1")
		"push", "trail":
			var at: int = data.board.find("@")
			var diff := p - _cell(at)
			var directions := [Vector2.UP, Vector2.RIGHT, Vector2.DOWN, Vector2.LEFT]
			for i in directions.size():
				if (diff - directions[i] * 56).length() < 35:
					_choose(str(i + 1))
					break
		"pour":
			var index := roundi((p.x - 71) / 108)
			if index < 0 or index > 2:
				return
			if source < 0:
				source = index
				board.queue_redraw()
				return
			var key: int = KEYS.pour.find("ABC"[source] + " to " + "ABC"[index])
			source = -1
			board.queue_redraw()
			if key >= 0:
				_choose(str(key + 1))


func _cell(i: int) -> Vector2:
	return Vector2(67 + (i % 5) * 56, 44 + floori(i / 5.) * 56)


func _bulb(i: int) -> Vector2:
	return Vector2(84 + (i % 3) * 95, 60 + floori(i / 3.) * 95)


func _cog(i: int) -> Vector2:
	return Vector2(103 + (i % 2) * 150, 79 + floori(i / 2.) * 151)


func expect(site: String) -> void:
	opening = site
	opening_until = Time.get_ticks_msec() + 1400 if site else 0
	early_keys.clear()


func _input(event: InputEvent) -> void:
	if not event is InputEventKey or not event.pressed:
		return
	if not visible:
		if opening.is_empty() or Time.get_ticks_msec() >= opening_until:
			return
		if event.keycode == KEY_ESCAPE:
			early_keys.assign(["close"])
		elif event.keycode >= KEY_0 and event.keycode <= KEY_9:
			if not event.echo and early_keys.size() < 8 and not early_keys.has("close"):
				early_keys.append(str(event.keycode - KEY_0))
		else:
			return
		get_viewport().set_input_as_handled()
		return
	var code: int = event.keycode
	if code == KEY_F and not event.echo and not event.shift_pressed and ack_deadline > Time.get_ticks_msec() and (closing or buffered.has("close")):
		reopen_site = str(data.serial).get_slice(":", 1)
	var k: String = {KEY_ESCAPE: "close", KEY_Z: "undo", KEY_R: "reset", KEY_G: "guide"}.get(
		code, ""
	)
	if code >= KEY_1 and code < KEY_1 + KEYS[data.kind].size():
		k = str(code - KEY_0)
	elif code in ARROWS and data.kind in ["push", "trail"]:
		k = str(ARROWS.find(code) + 1)
	if not k.is_empty() and not event.echo:
		_choose(k)
	if code not in [KEY_TAB, KEY_ENTER, KEY_SPACE]:
		get_viewport().set_input_as_handled()


func refresh(frame: Dictionary, queued: Array = []) -> void:
	if opening and (frame.has("world") or frame.get("combat") or (not frame.has("trial") and not queued.has("use:" + opening))):
		expect("")
	if frame.has("world") or frame.get("combat") or Time.get_ticks_msec() >= ack_deadline:
		reopen_site = ""
	if frame.has("world") or not frame.has("trial"):
		closing = false
		confirming_guide = false
		buffered.clear()
		ack_deadline = 0
	if not frame.has("trial"):
		data = {}
		hide()
		var resume := reopen_site
		reopen_site = ""
		if resume and frame.get("nearby") and frame.nearby.any(func(option): return option.id == resume and option.get("trial")):
			ordered.emit("use:" + resume)
		return
	var next: Dictionary = frame.trial
	if data == next:
		return
	if data.get("serial", "") != next.serial:
		confirming_guide = false
		if not _acknowledged(next.serial) or closing:
			reopen_site = ""
			buffered.clear()
		closing = false
		ack_deadline = 0
		source = -1
	data = next
	if opening:
		if Time.get_ticks_msec() < opening_until and str(data.serial).begins_with("trial:" + opening + ":"):
			for key in early_keys:
				if key == "close" or (int(key) >= 1 and int(key) <= KEYS[data.kind].size()):
					buffered.append(key)
		expect("")
	if not buffered.is_empty() and ack_deadline == 0:
		_send(buffered.pop_front())
	show()
	accent = Color(data.tint)
	land.texture = LAND.get(frame.story.id)
	title.text = data.title
	header.text = str(frame.story.name).to_upper()
	status.text = "Move %d" % (int(data.count) + 1)
	if data.get("status"):
		status.text += "    ·    " + str(data.status)
	task.text = data.task
	help.text = RULES[data.kind]
	_guide_prompt(confirming_guide)
	if data.get("xp", 0) > 0:
		reward.text = "+%d XP for the rescue" % data.xp
		if data.guided:
			reward.text += "\nGuided play   ·   No mastery"
		elif data.award:
			reward.text += "\n+%d mastery without a guide" % data.award
	elif data.guided:
		reward.text = "Guided play   ·   Story credit"
	elif data.award:
		reward.text = "+%d mastery on your own. A guide gives story credit only." % data.award
	else:
		reward.text = "Practice   ·   Story credit"
	var names: Array = KEYS[data.kind]
	for i in buttons.size():
		var b := buttons[i]
		b.visible = i < names.size()
		if not b.visible:
			continue
		b.disabled = (int(data.get("blocked", 0)) & (1 << i)) != 0
		b.mouse_default_cursor_shape = Control.CURSOR_ARROW if b.disabled else Control.CURSOR_POINTING_HAND
		var lamps: bool = data.kind == "lamps"
		var columns := 3 if lamps else 2
		var row := floori(float(i) / columns)
		var w := 112 if lamps else 172
		_place(b, 403 + (i % columns) * (w + 8), 281 + row * 52, w, 46)
		var caption: String = names[i]
		if lamps:
			var lit: bool = data.board[i] == "1"
			b.text = caption + ("    Lit" if lit else "    Out")
			b.add_theme_color_override("font_color", accent if lit else MIST)
		else:
			if data.kind == "signal" and i == 1 and data.manual:
				caption = "Resume"
			b.text = "%d    %s" % [i + 1, caption]
			b.add_theme_color_override("font_color", PAPER)
	board.queue_redraw()


func _text(p: Vector2, s: String, px: int, c := PAPER) -> void:
	board.draw_string(
		ThemeDB.fallback_font, p - Vector2(55, 0), s, HORIZONTAL_ALIGNMENT_CENTER, 110, px, c
	)


func _draw() -> void:
	if data.is_empty():
		return
	board.draw_style_box(_style(Color("08111a"), Color("354959")), Rect2(Vector2.ZERO, board.size))
	match data.kind:
		"gears":
			_wheels()
		"lamps":
			_lamps()
		"pour":
			_vessels()
		"trail", "push":
			_map()
		"signal":
			_signal()


func _wheels() -> void:
	for i in 4:
		var p := _cog(i)
		for n in 20:
			var vector := Vector2.RIGHT.rotated(n * PI * .1)
			board.draw_line(p + vector * 54, p + vector * 62, BRASS, 9, true)
		board.draw_circle(p, 55, Color("442d1e"), true, -1, true)
		board.draw_circle(p, 49, BRASS, false, 3, true)
		for n in 4:
			var vector := Vector2.UP.rotated(n * PI * .5)
			board.draw_circle(p + vector * 40, 5, accent if n == 0 else Color("8b7659"))
		board.draw_circle(p, 27, INK, true, -1, true)
		var index := int(data.board[i])
		if index == 0:
			board.draw_circle(p, 52, Color("8addad"), false, 5, true)
		board.draw_line(
			p + Vector2.UP.rotated(index * PI * .5) * 21,
			p + Vector2.UP.rotated(index * PI * .5) * 46,
			PAPER,
			6,
			true
		)
		_text(p + Vector2(0, 6), ["I", "II", "III", "IV"][i], 19, accent if index == 0 else PAPER)


func _map() -> void:
	for i in 25:
		var cell := _cell(i)
		var mark: String = data.board[i]
		var tile := Rect2(cell - Vector2.ONE * 26, Vector2.ONE * 52)
		board.draw_rect(tile, Color("223443") if mark != "#" else Color("141e27"))
		if mark == "#":
			for j in [-10., 0., 10.]:
				board.draw_line(
					cell + Vector2(-10, j + 6), cell + Vector2(10, j - 6), Color("34424d"), 3, true
				)
		if str(i) == data.goal:
			_destination(cell, data.get("cargo", ""))
		if mark == "*":
			_cargo(cell, data.get("cargo", ""))
		if mark == "+":
			board.draw_circle(cell, 13, accent, true, -1, true)
			board.draw_line(cell - Vector2(5, 0), cell + Vector2(1, 5), INK, 3, true)
			board.draw_line(cell + Vector2(1, 5), cell + Vector2(6, -6), INK, 3, true)
		if mark == "@":
			board.draw_circle(cell, 16, PAPER, true, -1, true)
			board.draw_circle(cell, 9, INK, true, -1, true)


func _destination(cell: Vector2, cargo: String) -> void:
	var glow := accent if cargo == "ice_chest" else BRASS
	board.draw_rect(Rect2(cell - Vector2.ONE * 25, Vector2.ONE * 50), glow, false, 2)
	if cargo == "sandstone":
		for step in 3:
			var width := 34 - step * 8
			board.draw_rect(Rect2(cell + Vector2(-width * .5, 10 - step * 9), Vector2(width, 7)), BRASS)
	elif cargo == "ice_chest":
		board.draw_circle(cell, 16, PAPER, true, -1, true)
		board.draw_circle(cell + Vector2(6, -5), 14, Color("223443"), true, -1, true)
		board.draw_line(cell + Vector2(7, -12), cell + Vector2(7, 0), accent, 3)
		board.draw_line(cell + Vector2(2, -6), cell + Vector2(12, -6), PAPER, 2)
	else:
		board.draw_circle(cell, 17, BRASS, false, 5, true)
		board.draw_arc(cell, 17, PI, TAU * .8, 15, PAPER, 2, true)


func _cargo(cell: Vector2, cargo: String) -> void:
	var body := Rect2(cell - Vector2(19, 15), Vector2(38, 30))
	match cargo:
		"trolley":
			for x in [-11, 11]:
				var hub := cell + Vector2(x, 15)
				board.draw_circle(hub, 7, INK, true, -1, true)
				board.draw_circle(hub, 6, MIST, false, 2, true)
				board.draw_circle(hub, 2, BRASS)
			for link in [Vector2(-11, -9), Vector2(0, -14), Vector2(11, -9)]:
				board.draw_circle(cell + link, 7, PAPER if link.x == 0 else MIST, false, 4, true)
			board.draw_rect(Rect2(cell + Vector2(-17, -5), Vector2(34, 16)), Color("945029"))
			board.draw_line(cell + Vector2(-21, -5), cell + Vector2(21, -5), BRASS, 5)
			for x in [-13, 13]:
				board.draw_line(cell + Vector2(x, -3), cell + Vector2(x, 11), BRASS, 3)
		"ice_chest":
			board.draw_style_box(_style(Color("4a5388"), accent), body)
			for x in [-12, 12]:
				board.draw_line(cell + Vector2(x, -14), cell + Vector2(x, 14), MIST, 3)
			board.draw_line(cell + Vector2(-19, -3), cell + Vector2(19, -3), PAPER, 3)
			board.draw_circle(cell, 7, INK, true, -1, true)
			board.draw_circle(cell, 5, BRASS, true, -1, true)
			board.draw_line(cell + Vector2(0, -2), cell + Vector2(0, 3), INK, 3)
		"sandstone":
			board.draw_rect(body, Color("b87a48"))
			board.draw_rect(body, BRASS, false, 3)
			board.draw_rect(Rect2(body.position, Vector2(38, 8)), accent)
			board.draw_line(cell + Vector2(-10, 3), cell + Vector2(4, 3), BRASS, 3)
		_:
			board.draw_rect(body, Color("916439"))
			board.draw_rect(body, BRASS, false, 3)
			board.draw_line(body.position, body.end, BRASS, 4, true)


func _lamps() -> void:
	for i in 9:
		var p := _bulb(i)
		var lit: bool = data.board[i] == "1"
		if i % 3 != 2:
			board.draw_line(p, p + Vector2(95, 0), BRASS, 3)
		if i < 6:
			board.draw_line(p, p + Vector2(0, 95), BRASS, 3)
		for r in 6:
			board.draw_circle(p, 44 - r * 3, Color(accent, .06) if lit else INK, true, -1, true)
		board.draw_circle(p, 32, accent if lit else INK, true, -1, true)
		board.draw_circle(p, 34, BRASS, false, 2, true)
		_text(p + Vector2(0, 8), str(i + 1), 23, INK if lit else PAPER)


func _vessels() -> void:
	for i in 3:
		var x := 71 + i * 108
		var cap := int(data.vessels[i])
		var filled := int(data.board[i])
		var goal := int(data.goal[i])
		var step := 20.
		var well := Rect2(x - 34, 224 - step * cap, 68, step * cap)
		board.draw_rect(well, Color("223745"))
		board.draw_rect(Rect2(x - 32, 224 - step * filled, 64, step * filled), accent.darkened(.22))
		board.draw_rect(well, BRASS, false, 2)
		if source == i:
			board.draw_rect(well.grow(5), PAPER, false, 3)
		for j in range(1, cap):
			board.draw_line(
				Vector2(x - 32, 224 - j * step), Vector2(x - 22, 224 - j * step), PAPER, 2
			)
		board.draw_dashed_line(
			Vector2(x - 37, 224 - goal * step), Vector2(x + 37, 224 - goal * step), PAPER, 3, 6
		)
		_text(Vector2(x, 206 - step * cap), ["A", "B", "C"][i], 22, BRASS)
		_text(Vector2(x, 256), "%d / %d" % [filled, cap], 22)
		_text(Vector2(x, 287), "Goal %d" % goal, 18, MIST)


func _signal() -> void:
	var n: int = data.board.length()
	var goal := int(data.goal[n])
	board.draw_line(Vector2(34, 142), Vector2(324, 142), BRASS, 3)
	for i in 7:
		var p := Vector2(35 + i * 48, 142)
		board.draw_circle(p, 18, accent if i == goal else INK, true, -1, true)
		board.draw_circle(p, 18, BRASS, false, 2, true)
		if i == goal:
			var star := PackedVector2Array()
			for j in 10:
				star.append(p + Vector2.UP.rotated(j * PI * .2) * (12. if j % 2 == 0 else 5.5))
			board.draw_colored_polygon(star, INK)
		if i == data.needle:
			board.draw_line(p - Vector2(0, 60), p - Vector2(0, 29), PAPER, 4)
			board.draw_line(p - Vector2(0, 25), p - Vector2(10, 38), PAPER, 4)
			board.draw_line(p - Vector2(0, 25), p + Vector2(10, -38), PAPER, 4)
	_text(Vector2(179, 54), "%d / %d" % [n, data.goal.length()], 24)
	_text(Vector2(179, 228), "Manual" if data.manual else "Moving", 19, MIST)
	_text(Vector2(179, 264), "Catch!" if data.needle == goal else "Wait", 22, accent)

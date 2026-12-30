extends Control

const CHOICES := {
	"resolution": ["3D detail", "Full", "85%", "70%"],
	"shadows": ["Sun shadows", "On", "Off"],
	"motion": ["Motion", "Standard", "Reduced"],
	"numbers": ["Combat text", "Standard", "Large"],
	"movement": ["Movement", "A/D turn", "Arrows", "Pointer only", "A/D strafe"],
	"wheel": ["Scroll zoom", "Standard", "Reversed"],
	"danger": ["Area warnings", "Party", "Prominent", "Off"],
	"contrast": ["HUD contrast", "Standard", "High"],
	"map_size": ["Minimap size", "Standard", "Large", "Compact"],
	"map_opacity": ["Map ground", "Clear", "25%", "50%", "75%", "Solid"],
}
const Graphics := preload("res://graphics_profile.gd")
const Fader := preload("res://volume_fader.gd")
const MIX := ["Master", "Music", "Ambience", "Effects"]
var profiles := Control.new()
var quality := Label.new()
var presets: Array[Button] = []
var fades := {}
var shelf: Node
var game: Node
var values := {}
var buttons := {}
var network := HTTPRequest.new()
var info := Label.new()
var busy := false
var saved := false
var loaded := false
var pending_compass := {}
var compass_only := false
var finish := Button.new()
var reset := Button.new()
var cancel := Button.new()
var opened_values := {}
var choices := {}
var previous: Array[Button] = []
var heading := Label.new()
var credits := preload("res://expedition_credits.gd").new()
var about := Button.new()
var change_page := Button.new()
var bindings := preload("res://action_keys.gd").new()


func setup(owner_shelf: Node) -> void:
	shelf = owner_shelf
	game = shelf.game
	hide()
	add_child(network)
	network.use_threads = OS.has_feature("android")
	network.timeout = 6
	network.request_completed.connect(_received)
	add_child(heading)
	heading.text = "Settings"
	heading.add_theme_font_size_override("font_size", 35)
	heading.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	add_child(info)
	info.add_theme_color_override("font_color", Color("eac17b"))
	info.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	add_child(profiles)
	profiles.add_child(quality)
	quality.text = "Graphics"
	quality.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	quality.add_theme_color_override("font_color", Color("eac17b"))
	for i in Graphics.LABELS.size():
		var b := Button.new()
		shelf._button(b, Graphics.LABELS[i], profiles)
		for mode in ["normal", "hover", "pressed", "disabled"]:
			var frame := b.get_theme_stylebox(mode)
			frame.content_margin_left = 4
			frame.content_margin_right = 4
		var selected := b.get_theme_stylebox("normal").duplicate() as StyleBoxFlat
		selected.bg_color = Color("245156")
		selected.border_color = Color("f4c073")
		selected.set_border_width_all(2)
		b.add_theme_stylebox_override("pressed", selected)
		b.add_theme_stylebox_override("hover_pressed", selected)
		b.toggle_mode = true
		b.pressed.connect(_profile.bind(i))
		presets.append(b)
	for key in CHOICES.keys() + MIX:
		var b := Fader.new() if key in MIX else Button.new()
		shelf._button(b, "", self)
		b.add_theme_font_size_override("font_size", 18)
		if b is Fader:
			b.build(key)
			b.adjusted.connect(_level.bind(key))
		else:
			_choice(b, key)
		buttons[key] = b
	shelf._button(finish, "Save & return", self)
	finish.pressed.connect(save)
	var primary := finish.get_theme_stylebox("normal") as StyleBoxFlat
	primary.bg_color = Color("245156")
	primary.border_color = Color("f4c073")
	shelf._button(cancel, "Cancel", self)
	cancel.pressed.connect(shelf._back)
	shelf._button(reset, "Reset settings", self)
	reset.pressed.connect(_defaults)
	shelf._button(change_page, "Action keys", self)
	change_page.pressed.connect(_change)
	shelf._button(about, "Credits", self)
	about.pressed.connect(_credits)
	add_child(credits)
	add_child(bindings)
	bindings.setup(self)
	visibility_changed.connect(_opened)
	_defaults()
	game.atlas.options.changed.connect(_compass_changed)
	_request({})


func _choice(row: Button, key: String) -> void:
	row.text = CHOICES[key][0]
	row.alignment = HORIZONTAL_ALIGNMENT_LEFT
	row.add_theme_font_size_override("font_size", 17)
	row.pressed.connect(_cycle.bind(key, 1))
	var value := Label.new()
	value.size = Vector2(138, 50)
	value.position.x = 196
	value.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	value.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	value.mouse_filter = Control.MOUSE_FILTER_IGNORE
	value.add_theme_font_size_override("font_size", 17)
	value.add_theme_color_override("font_color", Color("efc573"))
	row.add_child(value)
	choices[key] = value
	for direction in [-1, 1]:
		var arrow := Button.new()
		arrow.flat = true
		arrow.focus_mode = Control.FOCUS_NONE
		arrow.text = "‹" if direction < 0 else "›"
		arrow.add_theme_font_size_override("font_size", 26)
		arrow.add_theme_color_override("font_color", Color("efc573"))
		arrow.size = Vector2(46, 50)
		arrow.position.x = 150 if direction < 0 else 334
		row.add_child(arrow)
		if direction < 0:
			arrow.pressed.connect(_cycle.bind(key, -1))
			previous.append(arrow)
		else:
			arrow.mouse_filter = Control.MOUSE_FILTER_IGNORE


func _opened() -> void:
	if visible:
		opened_values = values.duplicate()
		bindings.clear_undo()
		bindings.show()
		_change()
	elif opened_values:
		# Cancel and keyboard exits restore the entire preview, across tabs.
		if values != opened_values:
			values.merge(opened_values, true)
			_apply()
		opened_values.clear()


func _status() -> void:
	if busy or not visible:
		return
	if not loaded:
		info.text = "Couldn’t load settings. Retry to edit."
		cancel.text = "Back"
		return
	var changed := values != opened_values
	cancel.text = "Cancel" if changed else "Back"
	if bindings.visible:
		info.text = (
			"Select an action with arrows or a tap. Choosing a used key swaps both actions."
			if size.x > 600 else "Tap an action, then a key. Used keys swap."
		)
	elif credits.visible:
		info.text = "Engine and third-party notices"
	elif shelf.drill:
		info.text = "Unsaved changes  ·  This drill only" if changed else "Settings last until you close this drill"
	else:
		info.text = "Unsaved changes  ·  Applies to all adventures" if changed else "Save to apply across all adventures"


func _credits() -> void:
	if credits.visible:
		bindings.show()
		_change()
		return
	for b in buttons.values():
		b.hide()
	bindings.hide()
	profiles.hide()
	reset.hide()
	heading.text = "Credits"
	about.text = "Settings"
	change_page.text = "Action keys"
	info.text = "Engine and third-party notices"
	credits.open()


func _change() -> void:
	credits.hide()
	about.text = "Credits"
	reset.show()
	bindings.visible = not bindings.visible
	profiles.visible = not bindings.visible
	for b in buttons.values():
		b.visible = not bindings.visible
	change_page.text = "Settings" if bindings.visible else "Action keys"
	heading.text = ("Action keys" if size.x > 600 else "Keys") if bindings.visible else "Settings"
	if bindings.visible:
		bindings.select(bindings.chosen)
	reset.text = "Reset keys" if bindings.visible else "Reset settings"
	_status()


func _defaults() -> void:
	# The initial call seeds both pages. Later resets affect only the open one.
	if bindings.visible or values.is_empty():
		bindings.clear_undo()
		for i in 10:
			values["action_%d" % i] = i
	if bindings.visible:
		_apply()
		return
	for key in buttons:
		values[key] = 100 if key in MIX else 0
	values.graphics = Graphics.recommended()
	if OS.has_feature("android") or OS.has_feature("macos") or OS.has_feature("web"):
		# Render 28% fewer 3D pixels at first launch. Saved preferences win.
		values.resolution = 1
	values.map_opacity = 3
	values.merge({"map_zoom": 1, "map_party": 1, "map_objective": 1, "map_tracks": 0})
	_apply()


func layout() -> void:
	var screen := get_viewport_rect().size
	var wide := screen.x > screen.y
	size = Vector2(820, 670) if wide else Vector2(440, 1174)
	scale = Vector2.ONE * minf(screen.x / size.x, screen.y / size.y)
	position = (screen - size * scale) * .5
	bindings.layout(wide)
	change_page.size = Vector2(150 if wide else 132, 48)
	change_page.position = Vector2(size.x - change_page.size.x - 20, 16)
	if bindings.visible:
		heading.text = "Action keys" if wide else "Keys"
		_status()
	about.size = Vector2(122, 48)
	about.position = Vector2(20, 16)
	heading.position.x = 0 if wide else 142
	heading.size = Vector2(size.x if wide else 146, 78)
	heading.mouse_filter = Control.MOUSE_FILTER_IGNORE
	heading.add_theme_font_size_override("font_size", 35 if wide else 19)
	credits.position = Vector2(28, 86)
	credits.size = size - Vector2(56, 212)
	heading.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	info.position = Vector2(0, size.y - 112)
	info.size.x = size.x
	profiles.position = Vector2(20 if wide else 30, 86)
	profiles.size = Vector2(780 if wide else 380, 50)
	quality.visible = wide
	quality.size = Vector2(130, 50)
	for index in presets.size():
		var button := presets[index]
		button.position = Vector2(144 + 214 * index if wide else 130 * index, 0)
		button.size = Vector2(208 if wide else 120, 50)
		button.add_theme_font_size_override("font_size", 18 if wide else 13)
	var i := 0
	for b in buttons.values():
		var col := i / 7 if wide else 0
		b.position = Vector2(
			20 + col * 400 if wide else 30,
			(144 if wide else 150) + (i % 7 if wide else i) * (57 if wide else 64)
		)
		b.size = Vector2(380, 50)
		i += 1
	info.add_theme_font_size_override("font_size", 16 if wide else 15)
	reset.size = Vector2(174 if wide else 138, 50)
	cancel.size = Vector2(125 if wide else 94, 50)
	finish.size = Vector2(174 if wide else 142, 50)
	reset.position = Vector2(20 if wide else 24, size.y - 72)
	finish.position = Vector2(size.x - reset.position.x - finish.size.x, size.y - 72)
	cancel.position = finish.position - Vector2(cancel.size.x + (12 if wide else 9), 0)
	for button in [reset, cancel, finish]:
		button.add_theme_font_size_override("font_size", 16 if wide else 14)


func _profile(index: int) -> void:
	values.graphics = index
	_status()
	_graphics()


func _graphics() -> void:
	for i in presets.size():
		presets[i].set_pressed_no_signal(i == int(values.graphics))
	Graphics.apply(game, values)


func _cycle(key: String, step: int) -> void:
	values[key] = posmod(int(values[key]) + step, CHOICES[key].size() - 1)
	_apply()


func _level(n: int, key: String) -> void:
	if not busy:
		values[key] = n
		_status()
		_gain(key, n)


func _gain(key: String, n: int) -> void:
	buttons[key].display(n)
	var bus := AudioServer.get_bus_index(key)
	if bus < 0:
		return
	if fades.has(key):
		fades[key].kill()
	var level := n * .01
	if not is_visible_in_tree():
		AudioServer.set_bus_volume_linear(bus, level)
		return
	var start := AudioServer.get_bus_volume_linear(bus)
	var tween := create_tween()
	fades[key] = tween
	tween.tween_method(func(v: float): AudioServer.set_bus_volume_linear(bus, v), start, level, .09)


func zoom_in_button() -> MouseButton:
	return MOUSE_BUTTON_WHEEL_UP if values.wheel else MOUSE_BUTTON_WHEEL_DOWN


func _apply() -> void:
	game.bag.equipment.zoom_in_button = zoom_in_button()
	if game.founding:
		game.founding.zoom_in_button = zoom_in_button()
	var letters := ""
	for i in 10:
		letters += bindings.KEYS[int(values["action_%d" % i])]
	game.hud.action_keys = letters
	game.bag.action_keys = letters
	game.bag.movement_mode = int(values.movement)
	game.hud.steps.movement_mode = int(values.movement)
	game.spoils.set_shortcut_key(preload("res://field_journal.gd").loot_key(letters))
	game.hud.danger = int(values.danger)
	game.hud.high_contrast = values.contrast == 1
	if bindings.visible:
		bindings.select(bindings.chosen)
	for key in buttons:
		var n := int(values[key])
		if key in MIX:
			_gain(key, n)
		else:
			choices[key].text = CHOICES[key][n + 1]
	_graphics()
	game.atlas.options.magnification = int(values.map_zoom)
	game.atlas.options.opacity = values.map_opacity * .25
	game.atlas.options.party = values.map_party == 1
	game.atlas.options.objective = values.map_objective == 1
	game.atlas.options.enemies = values.map_tracks == 1
	game.atlas.options.queue_redraw()
	game.atlas.mini_scale = [1.0, 1.20, .85][int(values.map_size)]
	game.atlas.layout()
	_status()


# Send only map choices. Coalesce taps while the previous request is in flight.
func _compass_changed() -> void:
	var compass = game.atlas.options
	var patch := {
		"map_zoom": compass.magnification,
		"map_opacity": roundi(compass.opacity * 4),
		"map_party": int(compass.party),
		"map_objective": int(compass.objective),
		"map_tracks": int(compass.enemies)
	}
	# Only write the fields actually touched. Before the first read, every
	# other displayed value could still be a temporary device default.
	for key in patch:
		if patch[key] != values[key]:
			pending_compass[key] = patch[key]
			values[key] = patch[key]
	if loaded and not busy:
		_flush_compass()


func _flush_compass() -> void:
	if pending_compass.is_empty():
		return
	var patch := pending_compass
	pending_compass = {}
	compass_only = true
	_request(patch)


func save() -> void:
	if busy:
		return
	if not loaded:
		_request({})
	else:
		values.map_opacity = roundi(game.atlas.options.opacity * 4)
		saved = true
		_request(values)


func _controls() -> void:
	var locked := busy or not loaded
	for b in buttons.values() + previous + presets + [reset, change_page, about]:
		b.disabled = locked
		if b is Fader:
			b.track.editable = not locked
	cancel.disabled = busy
	finish.disabled = busy
	finish.text = "Save & return" if loaded else "Retry load"


func _request(body: Dictionary) -> void:
	busy = true
	info.text = "Saving settings…" if saved or compass_only else "Loading settings…"
	_controls()
	var url: String = game.link.endpoint.get_slice("/step", 0) + "/preferences"
	if network.request(url, game.link.headers, HTTPClient.METHOD_POST, JSON.stringify(body)) != OK:
		_received(-1, 0, [], PackedByteArray())


func _received(result: int, code: int, _headers: PackedStringArray, body: PackedByteArray) -> void:
	busy = false
	var skip_layout := compass_only
	compass_only = false
	var data = JSON.parse_string(body.get_string_from_utf8()) if code == 200 else null
	if result != HTTPRequest.RESULT_SUCCESS or not data is Dictionary:
		saved = false
		_controls()
		_status()
		if loaded:
			info.text = "Couldn’t save settings. Retry or cancel."
			_flush_compass()
		return
	loaded = true
	_controls()
	# Rebuilding the atlas here would close the panel after the first tap.
	if skip_layout:
		_status()
	else:
		for key in data:
			values[key] = int(data[key])
		values.merge(pending_compass, true)
		if visible:
			opened_values = values.duplicate()
		_apply()
		if saved:
			saved = false
			shelf._back()
	_flush_compass()

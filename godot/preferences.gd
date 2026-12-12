extends Control

const CHOICES := {
	"resolution": ["3D detail", "Full", "85%", "70%"],
	"shadows": ["Sun shadows", "On", "Off"],
	"motion": ["Motion", "Standard", "Reduced"],
	"numbers": ["Combat text", "Standard", "Large"],
	"movement": ["Movement", "WASD + arrows", "Arrows", "Pointer only"],
	"wheel": ["Scroll zoom", "Standard", "Reversed"],
	"danger": ["Area warnings", "Party", "Prominent", "Off"],
	"contrast": ["HUD contrast", "Standard", "High"],
	"map_size": ["Minimap size", "Standard", "Large", "Compact"],
	"map_opacity": ["Map ground", "Clear", "25%", "50%", "75%", "Solid"],
}
const MIX := ["Master", "Music", "Ambience", "Effects"]
var shelf: Node
var game: Node
var values := {}
var buttons := {}
var network := HTTPRequest.new()
var info := Label.new()
var busy := false
var saved := false
var finish := Button.new()
var reset := Button.new()
var heading := Label.new()
var change_page := Button.new()
var bindings := preload("res://action_keys.gd").new()


func setup(owner_shelf: Node) -> void:
	shelf = owner_shelf
	game = shelf.game
	hide()
	add_child(network)
	network.timeout = 6
	network.request_completed.connect(_received)
	add_child(heading)
	heading.text = "Settings"
	heading.add_theme_font_size_override("font_size", 35)
	heading.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	add_child(info)
	info.add_theme_color_override("font_color", Color("eac17b"))
	info.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	for key in CHOICES.keys() + MIX:
		var b := Button.new()
		shelf._button(b, "", self)
		b.add_theme_font_size_override("font_size", 18)
		b.pressed.connect(_cycle.bind(key))
		buttons[key] = b
	shelf._button(finish, "Save & return", self)
	finish.pressed.connect(save)
	shelf._button(reset, "Restore defaults", self)
	reset.pressed.connect(_defaults)
	shelf._button(change_page, "Action keys", self)
	change_page.pressed.connect(_change)
	add_child(bindings)
	bindings.setup(self)
	visibility_changed.connect(_opened)
	_defaults()
	_request({})


func _opened() -> void:
	if visible:
		bindings.show()
		_change()


func _change() -> void:
	bindings.visible = not bindings.visible
	for b in buttons.values():
		b.visible = not bindings.visible
	change_page.text = "Settings" if bindings.visible else "Action keys"
	heading.text = "Action keys" if bindings.visible else "Settings"
	if bindings.visible:
		bindings.select(bindings.chosen)
	info.text = (
		"Choose a slot, then a key. Used keys swap."
		if bindings.visible
		else "Select to cycle   ·   Applies to all adventures"
	)


func _defaults() -> void:
	for i in 9:
		values["action_%d" % i] = i
	if bindings.visible:
		_apply()
		return
	for key in buttons:
		values[key] = 100 if key in MIX else 0
	values.map_opacity = 3
	_apply()


func layout() -> void:
	var screen := get_viewport_rect().size
	var wide := screen.x > screen.y
	size = Vector2(820, 612) if wide else Vector2(440, 1110)
	scale = Vector2.ONE * minf(screen.x / size.x, screen.y / size.y)
	position = (screen - size * scale) * .5
	bindings.layout(wide)
	change_page.size = Vector2(150, 48)
	change_page.position = Vector2(size.x - 170, 16)
	heading.size = Vector2(size.x if wide else 264, 78)
	heading.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	info.position = Vector2(0, size.y - 112)
	info.size.x = size.x
	var i := 0
	for b in buttons.values():
		var col := i / 7 if wide else 0
		b.position = Vector2(
			20 + col * 400 if wide else 30, 86 + (i % 7 if wide else i) * (57 if wide else 64)
		)
		b.size = Vector2(380, 50)
		i += 1
	reset.size = Vector2(180, 50)
	finish.size = reset.size
	reset.position = Vector2(size.x / 2 - 190, size.y - 72)
	finish.position = reset.position + Vector2(200, 0)


func _cycle(key: String) -> void:
	if key in MIX:
		values[key] = (int(values[key]) + 100) % 125
	else:
		values[key] = (int(values[key]) + 1) % (CHOICES[key].size() - 1)
	_apply()


func _apply() -> void:
	var letters := ""
	for i in 9:
		letters += bindings.KEYS[int(values["action_%d" % i])]
	game.hud.action_keys = letters
	game.hud.danger = int(values.danger)
	game.hud.high_contrast = values.contrast == 1
	if bindings.visible:
		bindings.select(bindings.chosen)
	for key in buttons:
		var n := int(values[key])
		if key in MIX:
			buttons[key].text = "%s     ·     %d%%" % [key, n]
			var bus := AudioServer.get_bus_index(key)
			if bus >= 0:
				AudioServer.set_bus_volume_db(bus, linear_to_db(n * 0.01) if n else -80.0)
		else:
			buttons[key].text = "%s     ·     %s" % [CHOICES[key][0], CHOICES[key][n + 1]]
	get_viewport().scaling_3d_scale = [1.0, .85, .7][int(values.resolution)]
	game.weather.sun.shadow_enabled = values.shadows == 0
	game.weather.motes.emitting = values.motion == 0
	game.atlas.options.opacity = values.map_opacity * .25
	game.atlas.mini_scale = [1.0, 1.20, .85][int(values.map_size)]
	game.atlas.layout()


func save() -> void:
	if not busy:
		values.map_opacity = roundi(game.atlas.options.opacity * 4)
		saved = true
		_request(values)


func _request(body: Dictionary) -> void:
	busy = true
	info.text = "Saving settings…" if saved else "Loading settings…"
	for b in buttons.values() + [reset, finish, change_page]:
		b.disabled = true
	var url: String = game.link.endpoint.get_slice("/step", 0) + "/preferences"
	if network.request(url, game.link.headers, HTTPClient.METHOD_POST, JSON.stringify(body)) != OK:
		_received(-1, 0, [], PackedByteArray())


func _received(result: int, code: int, _headers: PackedStringArray, body: PackedByteArray) -> void:
	busy = false
	for b in buttons.values() + [reset, finish, change_page]:
		b.disabled = false
	var data = JSON.parse_string(body.get_string_from_utf8()) if code == 200 else null
	if result != HTTPRequest.RESULT_SUCCESS or not data is Dictionary:
		info.text = "Settings unavailable. Esc to leave."
		saved = false
		return
	for key in data:
		values[key] = int(data[key])
	_apply()
	info.text = "Select to cycle   ·   Applies to all adventures"
	if saved:
		saved = false
		shelf._back()

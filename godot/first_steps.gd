extends Panel
## The orientation replaces ordinary hints. Movement advances it without
## pausing play, and opening the journal dismisses it for the company.
signal manual
signal dismiss
var title := Label.new()
var text := Label.new()
var help := Button.new()
var skip := Button.new()
var origin := Vector2.INF
var advanced := false
var recruiting := false


func _ready() -> void:
	hide()
	size = Vector2(280, 136)
	var plate := StyleBoxFlat.new()
	plate.bg_color = Color("0c1523ed")
	plate.border_color = Color("ac8549")
	plate.set_corner_radius_all(7)
	plate.set_border_width_all(1)
	add_theme_stylebox_override("panel", plate)
	mouse_filter = Control.MOUSE_FILTER_IGNORE
	for node in [title, text, help, skip]:
		add_child(node)
		node.add_theme_font_size_override("font_size", 16)
		node.add_theme_color_override(
			"font_color", Color("f5d69b") if node != text else Color("f1f1e1")
		)
	for key in [help, skip]:
		key.focus_mode = Control.FOCUS_NONE
		key.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
		var bg := plate.duplicate() as StyleBoxFlat
		bg.bg_color = Color("183d40" if key == help else "111c26")
		key.add_theme_stylebox_override("normal", bg)
	title.position = Vector2(13, 9)
	text.position = Vector2(13, 34)
	text.size = Vector2(256, 45)
	text.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	help.position = Vector2(11, 84)
	help.size = Vector2(164, 41)
	skip.text = "Skip"
	skip.position = Vector2(184, 84)
	skip.size = Vector2(85, 41)
	help.pressed.connect(manual.emit)
	skip.pressed.connect(dismiss.emit)


func refresh(hud, at: Vector2) -> void:
	recruiting = hud.info.get("recruit_guide", false)
	visible = (
		(recruiting or hud.info.get("first_steps", false))
		and not hud.collapsed
		and not hud.info.combat
	)
	if not visible:
		return
	position = at
	if recruiting:
		title.text = "Grow your company"
		text.text = "Play a second hero’s story to add them to your party."
		help.text = "Choose a hero"
		return
	var leader: Dictionary = hud.info.party[int(hud.info.leader)]
	var here := Vector2(leader.x, leader.z)
	if origin == Vector2.INF:
		origin = here
	advanced = advanced or here.distance_to(origin) >= .85
	title.text = "2 / 2    Find a quest giver" if advanced else "1 / 2    Take a few steps"
	if advanced:
		text.text = (
			"Tap the person under the gold ! to hear their offer."
			if hud.touch
			else "Click the person under the gold ! or press F nearby."
		)
		if hud.tracked and hud.tracked == hud.info.get("story") and not hud.tracked.get("offer"):
			title.text = "2 / 2    Inspect the marker"
			text.text = (
				"Walk to the marked object and tap it to inspect."
				if hud.touch
				else "Click the marked object or press F nearby to inspect."
			)
		help.text = "Open journal" if hud.touch else "Open journal   J"
	else:
		text.text = (
			"Tap the ground or drag the stick to move."
			if hud.touch
			else "Click the ground to walk or steer with WASD."
		)
		help.text = "Field guide" if hud.touch else "Field guide   /"

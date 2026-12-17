extends Control
## Temporary encounters share the adventure shortcut, but never expose a
## persistent save or a copy destination. Report the last server snapshot.
const Folio := preload("res://folio.gd")
var heading := Label.new()
var timing := Label.new()
var previous := Label.new()
var last_input := ""
var distance := Label.new()
var reach := Label.new()
var names: Array[Label] = []
var bars: Array[ProgressBar] = []
var health: Array[Label] = []
var resume := Button.new()
var retry := Button.new()
var options := Button.new()


func _label(label: Label, y: float, pt: int, text: String, color: String) -> void:
	add_child(label)
	label.position.y = y
	label.size.x = size.x
	label.text = text
	label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	label.add_theme_font_size_override("font_size", pt)
	label.add_theme_color_override("font_color", Color(color))


func setup(shelf: Node) -> void:
	size = Vector2(468, 398)
	Folio.decorate(self)
	_label(Label.new(), 24, 15, "C O M B A T   P R A C T I C E", "efd095")
	_label(heading, 48, 32, "", "fff1d6")
	Folio.heading(heading)
	for i in 3:
		var y := 92 + 30 * i
		var hero := Label.new()
		_label(hero, y, 17, "", "fff1d6")
		hero.position.x = 32
		hero.size.x = 130
		hero.clip_text = true
		hero.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
		hero.horizontal_alignment = HORIZONTAL_ALIGNMENT_LEFT
		names.append(hero)
		var bar := ProgressBar.new()
		bar.show_percentage = false
		bar.position = Vector2(171, y + 7)
		for style in ["background", "fill"]:
			var box := StyleBoxFlat.new()
			box.bg_color = Color("253849") if style == "background" else Color("63c5ac")
			box.set_corner_radius_all(4)
			bar.add_theme_stylebox_override(style, box)
		add_child(bar)
		bar.size = Vector2(158, 11)
		bars.append(bar)
		var value := Label.new()
		_label(value, y, 16, "", "b5eadc")
		value.position.x = 332
		value.size.x = 104
		value.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
		health.append(value)
	_label(distance, 122, 18, "", "b5eadc")
	_label(reach, 152, 16, "", "fff1d6")
	_label(timing, 183, 16, "Use a highlighted counter during a warning.", "e2d4b9")
	_label(previous, 230, 16, "Retry restores the party and encounter.", "c1d0da")
	if get_tree().has_meta("previous_drill_input"):
		var prior: String = get_tree().get_meta("previous_drill_input")
		get_tree().remove_meta("previous_drill_input")
		previous.text = "Previous   ·   " + prior if prior else "No counter input last attempt"
	for row in [timing, previous]:
		row.clip_text = true
		row.position.x = 20
		row.size.x -= 40
		row.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	_label(Label.new(), 278, 15, "Practice leaves saved adventures untouched.", "e2d4b9")
	var controls := [resume, options, retry]
	for i in 3:
		var button: Button = controls[i]
		shelf._button(button, ["Resume", "Settings", "Retry fight"][i], self)
		button.position = Vector2(24 + 144 * i, 312)
		button.size = Vector2(132, 56)
		button.focus_mode = Control.FOCUS_ALL
	resume.pressed.connect(shelf._close)
	options.pressed.connect(shelf._settings)
	retry.pressed.connect(_restart)
	get_viewport().size_changed.connect(_layout)
	_layout()


func _layout() -> void:
	var screen := get_viewport_rect().size
	scale = Vector2.ONE * minf(2.35 if screen.y > screen.x else 1., minf(screen.x / 494., screen.y / 414.))
	position = (screen - size * scale) * .5


func record_input(id: String, hud: Node) -> void:
	var remaining := float(hud.foe.get("remaining", 0.)) - float(hud.age)
	if remaining <= 0.:
		return
	for skill in hud.skills:
		if skill.id == id and skill.get("counter", false):
			var clock := preload("res://field_action_bar.gd").countdown(remaining)
			var duration := float(hud.foe.get("duration", 0.))
			var warning := str(hud.foe.get("cast", ""))
			last_input = "%s   ·   %s s left" % [skill.name, clock]
			if duration > 0. and not warning.is_empty():
				var elapsed := floorf(maxf(0., duration - remaining) * 10. + .00001) / 10.
				last_input = "%s\n%s   ·   %.1f s in   ·   %s s left" % [
					warning, skill.name, elapsed, clock
				]
			timing.text = "Latest   ·   " + last_input
			timing.add_theme_color_override("font_color", Color("89ead5"))
			return


func refresh(frame: Dictionary) -> void:
	heading.text = "Attempt %d" % frame.drill_attempt
	var focus: Dictionary = frame.get("focus", {})
	var solo: bool = frame.party.size() == 1 and not focus.is_empty()
	distance.visible = solo
	reach.visible = solo
	if solo:
		var sight := "Clear sight" if focus.clear else "View blocked"
		distance.text = "%.1f m apart  ·  %s" % [focus.distance, sight]
		var shot := float(focus.get("shot_reach", 0))
		var enemy := "%.1f m" % shot if shot > 0 else "Melee"
		reach.text = "Your reach  %.1f m     ·     Enemy reach  %s" % [focus.reach, enemy]
	for i in 3:
		var present: bool = i < frame.party.size()
		for part in [names[i], bars[i], health[i]]:
			part.visible = present
		if present:
			var hero: Dictionary = frame.party[i]
			names[i].text = hero.name
			bars[i].max_value = hero.max_hp
			bars[i].value = hero.hp
			health[i].text = "%d / %d" % [hero.hp, hero.max_hp]


func _restart() -> void:
	retry.disabled = true
	get_tree().set_meta("previous_drill_input", last_input)
	get_tree().set_meta("retry_drill", true)
	get_tree().reload_current_scene()

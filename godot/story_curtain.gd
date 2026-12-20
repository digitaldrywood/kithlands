extends CanvasLayer

## An interlude is presentation only. Combat, movement and time continue on the server.
const HUD := preload("res://field_hud.gd")
const SATCHEL := preload("res://satchel.gd")
const GOLD := Color("f9d99a")
const IVORY := Color("fff7df")
const EMBER := Color("c4914e")
const NIGHT := Color("0b111b")
const LENGTH := 4.6

var stage := Control.new()
var card := Control.new()
var sky := Control.new()
var panorama := TextureRect.new()
var ornament := Control.new()
var headline := Label.new()
var byline := Label.new()
var chapter := Label.new()
var prose := Label.new()
var objective := Label.new()
var skip := Button.new()
var last_key := ""
var first := true
var elapsed := 0.0
var hero_id := ""
var face := Vector2.ZERO
var horizon := 210.0
var radius := 65.0


func _ready() -> void:
	layer = 32
	hide()
	set_process(false)
	add_child(stage)
	stage.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	stage.add_child(card)
	card.clip_contents = true
	card.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	card.add_child(sky)
	sky.clip_contents = true
	sky.add_child(panorama)
	panorama.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	card.add_child(ornament)
	ornament.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	stage.draw.connect(_drape)
	ornament.draw.connect(_paint)
	for label in [headline, byline, chapter, prose, objective]:
		card.add_child(label)
		label.mouse_filter = Control.MOUSE_FILTER_IGNORE
		label.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		label.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
		label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		label.add_theme_color_override("font_color", IVORY if label in [headline, prose] else GOLD)
		if label in [headline, byline, chapter]:
			label.add_theme_constant_override("outline_size", 6)
			label.add_theme_color_override("font_outline_color", Color("080d17b9"))
	card.add_child(skip)
	skip.text = "Continue    ›"
	skip.focus_mode = Control.FOCUS_NONE
	skip.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	skip.add_theme_color_override("font_color", GOLD)
	skip.add_theme_font_size_override("font_size", 20)
	for state in ["normal", "hover", "pressed"]:
		var style := StyleBoxFlat.new()
		style.bg_color = Color("1a2731" if state == "normal" else "284646")
		style.set_border_width_all(1)
		style.border_color = EMBER if state == "normal" else GOLD
		style.set_corner_radius_all(5)
		skip.add_theme_stylebox_override(state, style)
	skip.pressed.connect(_dismiss)
	get_viewport().size_changed.connect(_layout)


func _input(event: InputEvent) -> void:
	if not visible:
		return
	if event is InputEventKey and event.pressed and not event.echo:
		_dismiss()
		if not event.get_modifiers_mask() and (
			SATCHEL.MENU_KEYS.has(event.keycode) or event.keycode in [KEY_M, KEY_T, KEY_SLASH]
		):
			return
	elif (event is InputEventMouseButton or event is InputEventScreenTouch) and event.pressed:
		if event.canceled or (event is InputEventMouseButton and event.button_index not in [MOUSE_BUTTON_LEFT, MOUSE_BUTTON_RIGHT]):
			return
		_dismiss()
	else:
		return
	get_viewport().set_input_as_handled()


func _dismiss() -> void:
	hide()
	set_process(false)


func refresh(data: Dictionary) -> void:
	var story: Dictionary = data.get("story", {}) if data.get("story") else {}
	var id: String = story.get("id", "")
	var contract: bool = data.get("contract_id", "") != ""
	var key := ("contract/" if contract else "story/") + id if id else ""
	var tracking_guide: bool = id != "" and data.get("visiting") == id and str(data.get("guidance", "")).begins_with("aid_")
	if not first and key != last_key and SATCHEL.LAND.has(id) and not tracking_guide:
		for hero in data.get("roster", []) if data.get("roster") else []:
			if hero.id == id:
				var detour: Dictionary = data.get("detour", {})
				if contract and data.get("contract_arrival"):
					story = story.duplicate()
					story.description = data.contract_arrival
				elif detour.get("reminder"):
					for quest in data.get("quests", []):
						if quest.id == data.get("pinned"):
							story = story.duplicate()
							story.description = "%s   ·   %s\n%s" % [quest.name, quest.progress, detour.reminder]
							story.objective = quest.label if quest.ready else quest.objective
							break
				_present(story, hero, contract)
				break
	first = false
	last_key = key
	if visible and (key.is_empty() or data.get("combat", false)):
		_dismiss()


func _present(story: Dictionary, hero: Dictionary, contract: bool) -> void:
	panorama.texture = SATCHEL.LAND[hero.id]
	hero_id = hero.id
	headline.text = story.name
	byline.text = ("%s   ·   %s" % [hero.name, hero.get("ancestry", "")]).to_upper()
	chapter.text = hero.get("homeland", hero.title)
	if chapter.text == headline.text:
		chapter.text = hero.title
	if contract:
		chapter.text = "Company contract    ·    " + chapter.text
	prose.text = story.description
	objective.text = story.objective
	elapsed = 0.0
	stage.modulate.a = 0.0
	show()
	_layout()
	set_process(true)


func _label(label: Label, pt: int, rect: Rect2, max_lines: int) -> void:
	label.max_lines_visible = max_lines
	label.add_theme_font_size_override("font_size", pt)
	label.position = rect.position
	label.size = rect.size


func _layout() -> void:
	if not visible:
		return
	var view := get_viewport().get_visible_rect().size
	var tall := view.y > view.x * 1.22
	card.scale = Vector2.ONE * (1.82 if tall else 1.0)
	var w := minf(960, view.x / card.scale.x - 36)
	var h := 536.0 if tall else 428.0
	card.size = Vector2(w, h)
	card.position = ((view - card.size * card.scale) * 0.5).round()
	horizon = 208
	sky.size = Vector2(w, horizon)
	panorama.size = Vector2(w + 50, horizon)
	radius = 58 if tall else 72
	face = Vector2(radius + 31, horizon / 2)
	var x := face.x + radius + 22
	_label(byline, 18, Rect2(x, 24, w - x - 20, 32), 1)
	_label(headline, 32 if tall else 38, Rect2(x, 51, w - x - 26, 99), 2)
	_label(chapter, 19, Rect2(x, 143, w - x - 20, 56), 2)
	_label(prose, 22, Rect2(38, horizon + 14, w - 76, h - horizon - 119), 5 if tall else 3)
	_label(objective, 20, Rect2(58, h - 89, w - 290, 66), 2)
	skip.position = Vector2(w - 207, h - 83)
	skip.size = Vector2(170, 54)
	ornament.queue_redraw()


func _process(delta: float) -> void:
	elapsed += delta
	if elapsed >= LENGTH:
		_dismiss()
		return
	stage.modulate.a = clampf(minf(elapsed / 0.23, (LENGTH - elapsed) / 0.35), 0, 1)
	panorama.position.x = -4 - 40 * elapsed / LENGTH
	ornament.queue_redraw()


func _drape() -> void:
	stage.draw_rect(Rect2(Vector2.ZERO, stage.size), Color("02060ca7"))


func _paint() -> void:
	var w := card.size.x
	var h := card.size.y
	ornament.draw_rect(Rect2(0, horizon, w, h - horizon), NIGHT)
	ornament.draw_line(Vector2(0, horizon), Vector2(w, horizon), EMBER, 2)
	ornament.draw_line(Vector2(35, h - 103), Vector2(w - 35, h - 103), Color("544634"), 1)
	ornament.draw_rect(Rect2(2, 2, w - 4, h - 4), EMBER, false, 2)
	ornament.draw_rect(Rect2(6, 6, w - 12, h - 12), Color("edca783e"), false, 1)
	# Motes drift at a different rate from the distant skyline.
	for i in 21:
		var p := Vector2(fposmod(i * 167 + elapsed * 5, w), fposmod(i * 29 - elapsed * 7, horizon))
		var tint := GOLD
		tint.a = 0.4 + 0.3 * sin(elapsed * 2 + i)
		ornament.draw_circle(p, 1.0 + i % 3 * 0.45, tint)
	ornament.draw_circle(face, radius + 5, NIGHT)
	ornament.draw_texture_rect(
		HUD.portrait(hero_id), Rect2(face - Vector2.ONE * radius, Vector2.ONE * radius * 2), false
	)
	for r in [radius + 1, radius + 5]:
		ornament.draw_arc(face, r, 0, TAU, 72, GOLD, 1.8, true)
	var y := h - 56
	ornament.draw_colored_polygon(
		PackedVector2Array(
			[Vector2(29, y), Vector2(37, y - 11), Vector2(45, y), Vector2(37, y + 11)]
		),
		GOLD
	)
	ornament.draw_line(
		Vector2(8, h - 6), Vector2(8 + (w - 16) * (1.0 - elapsed / LENGTH), h - 6), GOLD, 3
	)

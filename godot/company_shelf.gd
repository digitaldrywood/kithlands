extends CanvasLayer
## The server stores each company. The tree remembers only the open slot
## across a scene change, never an expedition snapshot.
const Card := preload("res://adventure_card.gd")
const Folio := preload("res://folio.gd")
const HUD := preload("res://field_hud.gd")
const GOLD := Color("efd095")
const IVORY := Color("f9f1dc")
var direct_settings := false
var settings := preload("res://preferences.gd").new()
var tune := Button.new()
var duplicate_save := Button.new()
var fresh := Button.new()
var empty_slot := 0
var confirming := false
var cards: Array = []
var selecting_copy := false
var destination := 0
var game: Node
var trigger := Button.new()
var veil := ColorRect.new()
var page := Control.new()
var network := HTTPRequest.new()
var note := Label.new()
var saved := Label.new()
var rows: Array[Card] = []
var active := 1
var loading := false


func _ready() -> void:
	game = get_parent()
	active = get_tree().get_meta("company_slot", 1)
	layer = 82
	add_child(network)
	network.timeout = 12
	network.request_completed.connect(_received)
	_button(trigger, "Adventures  ·  F8", self)
	trigger.tooltip_text = "Save and switch adventures  [F8]"
	trigger.pressed.connect(_open)
	veil.color = Color("050a12ef")
	veil.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	add_child(veil)
	veil.hide()
	veil.add_child(page)
	veil.add_child(settings)
	settings.setup(self)
	Folio.decorate(page)
	Folio.decorate(settings)
	Folio.heading(settings.heading)
	_button(tune, "Settings   ·   F9", page)
	tune.pressed.connect(_settings)
	_button(duplicate_save, "Copy current", page)
	duplicate_save.pressed.connect(_toggle_copy)
	_button(fresh, "Start fresh", page)
	fresh.pressed.connect(_fresh)
	_label("K I T H L A N D S     /     M A I N   M E N U", 15, 12, GOLD)
	_label("Your adventures", 32, 43, IVORY)
	page.add_child(saved)
	saved.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	saved.position.y = 94
	saved.add_theme_font_size_override("font_size", 16)
	saved.add_theme_color_override("font_color", Color("9ce8d5"))
	for i in 9:
		var row := Card.new()
		_button(row, "", page)
		row.pressed.connect(_choose.bind(i + 1))
		row.alignment = HORIZONTAL_ALIGNMENT_LEFT
		row.mouse_entered.connect(_inspect.bind(i))
		row.mouse_exited.connect(_clear_inspection)
		rows.append(row)
	page.add_child(note)
	note.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	note.add_theme_color_override("font_color", GOLD)
	var back := Button.new()
	_button(back, "Return", page)
	back.name = "Return"
	back.pressed.connect(_close)
	get_viewport().size_changed.connect(_layout)
	_layout()


func _button(b: Button, title: String, parent: Node) -> void:
	parent.add_child(b)
	b.text = title
	b.focus_mode = Control.FOCUS_ALL if parent == page else Control.FOCUS_NONE
	if parent == page:
		var outline := StyleBoxFlat.new()
		outline.draw_center = false
		outline.border_color = GOLD
		outline.set_corner_radius_all(8)
		outline.set_border_width_all(3)
		b.add_theme_stylebox_override("focus", outline)
	b.add_theme_color_override("font_color", IVORY)
	b.add_theme_color_override("font_hover_color", GOLD)
	b.add_theme_font_size_override("font_size", 16)
	b.add_theme_constant_override("h_separation", 14)
	b.add_theme_constant_override("icon_max_width", 56)
	for mode in ["normal", "hover", "pressed", "disabled"]:
		var box := StyleBoxFlat.new()
		box.bg_color = Color("101f30") if mode == "normal" else Color("253849")
		box.border_color = Color("8c7650") if mode == "normal" else GOLD
		box.set_border_width_all(1)
		box.set_corner_radius_all(7)
		box.content_margin_left = 14
		box.content_margin_right = 14
		b.add_theme_stylebox_override(mode, box)


func _label(title: String, pt: int, y: int, color: Color) -> void:
	var label := Label.new()
	label.text = title
	if pt >= 30:
		Folio.heading(label)
	label.position.y = y
	label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	label.add_theme_font_size_override("font_size", pt)
	label.add_theme_color_override("font_color", color)
	page.add_child(label)


func _layout() -> void:
	var screen := get_viewport().get_visible_rect().size
	var columns := 3 if screen.x >= screen.y else 1
	page.size = Vector2(970, 645) if columns == 3 else Vector2(530, 1146)
	page.scale = Vector2.ONE * minf(screen.x / page.size.x, screen.y / page.size.y)
	page.position = (screen - page.size * page.scale) * .5
	for label in page.get_children():
		if label is Label:
			label.size.x = page.size.x
	var pitch := Vector2((page.size.x - 40) / columns, 130 if columns == 3 else 90)
	for i in rows.size():
		rows[i].add_theme_font_size_override("font_size", 16 if columns == 3 else 15)
		rows[i].size = pitch - Vector2(12, 10)
		rows[i].position = (
			Vector2(26, 126) + Vector2(i % columns, floori(float(i) / columns)) * pitch
		)
	var count := 4 if columns == 3 else 2
	var y := page.size.y - (74 if columns == 3 else 130)
	note.position.y = y - 36
	note.add_theme_font_size_override("font_size", 14 if columns == 1 else 16)
	saved.add_theme_font_size_override("font_size", 14 if columns == 1 else 16)
	var back := page.get_node("Return") as Button
	var w := minf(190, (page.size.x - 40) / count - 10)
	var x := (page.size.x - count * (w + 10) + 10) * .5
	var controls := [back, fresh, duplicate_save, tune]
	for i in controls.size():
		controls[i].position = Vector2(x + (i % count) * (w + 10), y + floori(float(i) / count) * 56)
		controls[i].size = Vector2(w, 46)

	if cards and not loading:
		_draw_cards()
	settings.layout()


func _process(_dt: float) -> void:
	trigger.visible = (
		not veil.visible
		and (
			game.founding != null
			or (
				game.booted
				and game.hud.visible
				and not game.bag.visible
				and not game.curtain.visible
				and not game.atlas.expanded
				and not game.council.visible
				and not game.almanac.visible
				and not game.trial.visible
			)
		)
	)
	if game.founding:
		trigger.scale = Vector2.ONE
		trigger.position = Vector2(14, 12)
		trigger.size = Vector2(158, 38)
	else:
		place_shortcut(trigger, false)


func place_shortcut(button: Button, orders: bool) -> void:
	var screen := get_viewport().get_visible_rect().size
	var tall := screen.y > screen.x * 1.25
	if not orders:
		var at_rest: bool = not game.state.get("rest_area", "").is_empty()
		if game.hud.touch:
			button.text = "Rest & save" if at_rest else "Saves  ·  %d" % active
		else:
			button.text = "Rest & save  ·  F8" if at_rest else "Adventures  ·  F8"
	elif game.hud.touch:
		button.text = "Orders"
	button.scale = Vector2.ONE * (1.68 if tall else 1.0)
	button.size = Vector2(158, 38)
	if tall:
		button.position = Vector2(294 if orders else 16, screen.y - 258)
	elif game.hud.touch:
		button.size = Vector2(136, 43)
		button.position = Vector2(157 if orders else 12, screen.y - 51)
	else:
		button.position = Vector2(14, screen.y - (96 if orders else 51))


func _input(event: InputEvent) -> void:
	if event is InputEventKey and event.pressed and not event.echo:
		if settings.visible and event.keycode in [KEY_ESCAPE, KEY_F8, KEY_F9]:
			_back()
		elif event.keycode == KEY_F9 and (trigger.visible or page.is_visible_in_tree()):
			direct_settings = not veil.visible
			if direct_settings:
				game.link.set_process(false)
				veil.show()
			_settings()
		elif veil.visible and event.keycode in [KEY_ESCAPE, KEY_F8]:
			_close()
		elif trigger.visible and event.keycode == KEY_F8:
			_open()
		elif page.is_visible_in_tree() and event.keycode in [
			KEY_UP, KEY_DOWN, KEY_LEFT, KEY_RIGHT, KEY_TAB, KEY_ENTER, KEY_KP_ENTER, KEY_SPACE
		]:
			var focus := get_viewport().gui_get_focus_owner()
			if focus and page.is_ancestor_of(focus):
				return
			var first := rows[active - 1]
			if first.disabled:
				page.get_node("Return").grab_focus()
			else:
				first.grab_focus()
		elif not veil.visible:
			return
		get_viewport().set_input_as_handled()


func _open() -> void:
	if veil.visible or loading:
		return
	veil.show()
	loading = true
	_invalidate_cards()
	note.text = "Checking saved adventures…"
	game.link.set_process(false)
	while game.link.in_flight:
		await get_tree().process_frame
	if (
		network.request(
			game.link.endpoint + "&list=1", game.link.headers, HTTPClient.METHOD_POST, "{}"
		)
		!= OK
	):
		_failed()


# A resize, hover or return from Settings must never restore slots from
# a previous request after a failed save or copy.
func _invalidate_cards() -> void:
	cards = []
	empty_slot = 0
	selecting_copy = false
	destination = 0
	confirming = false
	fresh.disabled = true
	fresh.text = "Start fresh"
	duplicate_save.disabled = true
	duplicate_save.text = "Copy current"
	for button in rows:
		button.disabled = true
		button.clear_card()
	saved.text = ""


func _failed() -> void:
	loading = false
	var copying := destination != 0
	_invalidate_cards()
	note.text = "Cannot confirm save. Return and try again."
	if copying:
		note.text = "Could not copy. Reopen Adventures to check the slots."


func _received(result: int, code: int, _headers: PackedStringArray, body: PackedByteArray) -> void:
	loading = false
	if result != HTTPRequest.RESULT_SUCCESS or code != 200:
		_failed()
		return
	var data = JSON.parse_string(body.get_string_from_utf8())
	if not data is Array or data.size() not in [1, rows.size()] or active > data.size():
		_failed()
		return
	for i in data.size():
		if not data[i] is Dictionary or data[i].get("slot", 0) != i + 1:
			_failed()
			return
	cards = data
	if active <= cards.size() and cards[active - 1].has("hero"):
		saved.text = "Slot %02d saved   ·   Select a hero to resume or close the game" % active
		var area: String = game.state.get("rest_area", "")
		if area:
			saved.text = "Slot %02d saved   ·   Resting at %s" % [active, area]
	else:
		saved.text = "Select a saved adventure or create a hero in an empty slot"
	selecting_copy = false
	_draw_cards()
	if destination:
		note.text = "Copied to %02d. Select that slot to play the copy." % destination
	destination = 0


func _fresh() -> void:
	if loading or not empty_slot or selecting_copy:
		return
	if confirming:
		_choose(empty_slot)
		return
	confirming = true
	_draw_cards()


func _toggle_copy() -> void:
	selecting_copy = not selecting_copy
	_draw_cards()


func _draw_cards() -> void:
	empty_slot = 0
	var can_copy := false
	for card in cards:
		var slot := int(card.slot)
		var row := rows[slot - 1]
		var occupied: bool = card.has("hero")
		row.disabled = card.get("unavailable", false) or confirming or (selecting_copy and occupied)
		if slot == active:
			can_copy = occupied
		elif not empty_slot and not occupied and not card.get("unavailable", false):
			empty_slot = slot
		row.present(card, slot == active, selecting_copy)
		if occupied and not card.get("unavailable", false):
			row.icon = HUD.PORTRAITS.get(card.hero)
			game.hud.cameos.remember(card, row)
	duplicate_save.text = "Cancel copy" if selecting_copy else "Copy current"
	duplicate_save.disabled = confirming or not can_copy or not empty_slot
	fresh.disabled = selecting_copy or not empty_slot or not can_copy
	fresh.text = "Confirm slot %02d" % empty_slot if confirming else "Start fresh"
	if confirming:
		note.text = "Start at level 1 in %02d? Slot %02d stays saved." % [empty_slot, active]
	elif selecting_copy:
		note.text = "Choose an empty slot for a copy of %02d." % active
	else:
		_clear_inspection()


func _rest_note() -> String:
	var state: Dictionary = game.state
	if not state.get("party"):
		return "Each adventure has its own party, quests and inventory."
	var hero: Dictionary = state.party[int(state.leader)]
	var bank := int(hero.get("rested_xp", 0))
	var limit := int(hero.get("rested_cap", 0))
	if limit <= 0:
		return "Each adventure has its own party, quests and inventory."
	var hint := "Log out at an inn or camp to earn more"
	if state.get("rest_area", ""):
		hint = "Time away builds bonus XP for kills"
	if bank >= limit:
		hint = "Full reserve · Earn double XP on kills"
	return "%s   ·   %d/%d rested XP   ·   %s" % [hero.name, bank, limit, hint]


func _inspect(index: int) -> void:
	if loading or selecting_copy or confirming or index >= cards.size():
		return
	if cards[index].get("objective", ""):
		note.text = cards[index].objective


func _clear_inspection() -> void:
	if loading or selecting_copy or confirming or cards.is_empty():
		return
	if not empty_slot and cards[active - 1].has("hero"):
		note.text = "All slots in use. Fresh starts need an empty slot."
	else:
		note.text = _rest_note()


func _close() -> void:
	if loading:
		return
	if confirming or selecting_copy:
		confirming = false
		selecting_copy = false
		_draw_cards()
		return
	veil.hide()
	game.link.set_process(true)


func _choose(slot: int) -> void:
	if loading or slot < 1 or slot > cards.size() or cards[slot - 1].get("unavailable", false):
		return
	if selecting_copy and cards[slot - 1].has("hero"):
		return
	if selecting_copy:
		destination = slot
		loading = true
		for row in rows:
			row.disabled = true
		duplicate_save.disabled = true
		note.text = "Copying adventure…"
		var url: String = game.link.endpoint + "&list=1&copy=%d" % slot
		if network.request(url, game.link.headers, HTTPClient.METHOD_POST, "{}") != OK:
			_failed()
		return
	if slot == active:
		_close()
		return
	get_tree().set_meta("company_slot", slot)
	get_tree().reload_current_scene()


func _settings() -> void:
	page.hide()
	settings.values.map_opacity = roundi(game.atlas.options.opacity * 4)
	settings._apply()
	settings.show()


func _back() -> void:
	if settings.busy:
		return
	settings.hide()
	page.show()
	if direct_settings:
		direct_settings = false
		_close()

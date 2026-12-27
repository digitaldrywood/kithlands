extends CanvasLayer
## The server stores each company. The tree remembers only the open slot
## across a scene change, never an expedition snapshot.
const Card := preload("res://adventure_card.gd")
const Folio := preload("res://folio.gd")
const HUD := preload("res://field_hud.gd")
const GOLD := Color("efd095")
const IVORY := Color("f9f1dc")
const FULL_RECAP_HEIGHT := 155.
const PAGE_SIZE := 9
const MAX_SLOTS := 99
const DrillMenu := preload("res://drill_menu.gd")
const Preferences := preload("res://preferences.gd")
var drill: DrillMenu
var direct_settings := false
var settings: Preferences
var tune := Button.new()
var duplicate_save := Button.new()
var fresh := Button.new()
var empty_slot := 0
var confirming := false
var cards: Array = []
var first := 0
var return_first := 0
var previous_page := Button.new()
var next_page := Button.new()
var page_label: Label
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
var landscape := TextureRect.new()
var back := Button.new()
var status := Label.new()
var retry := Button.new()
var preview := Control.new()
var vista := TextureRect.new()
var tint := TextureRect.new()
var place := Label.new()
var chapter := Label.new()
var recap := Label.new()
var next_step := Label.new()


var delete_current := Button.new()
var removing := false
var removal := Control.new()
var remove_title := Label.new()
var remove_detail := Label.new()
var remove_prompt := Label.new()
var typed_name := LineEdit.new()
var cancel_removal := Button.new()
var confirm_removal := Button.new()
var remove_slot := 0


func _ask_removal() -> void:
	if loading or delete_current.disabled or cards.is_empty():
		return
	var card: Dictionary = cards[active - 1]
	remove_slot = active
	page.hide()
	removal.show()
	typed_name.clear()
	var allowed := card.has("delete_revision")
	confirm_removal.visible = allowed
	typed_name.visible = allowed
	confirm_removal.disabled = true
	if not allowed:
		remove_title.text = "Company protected"
		cancel_removal.position.x = 152
		remove_detail.text = "Slot %02d contains multiple heroes. They share bags, mail, gold and a vault. Deleting this save would erase the whole company." % active
		remove_prompt.text = "No characters or items will be removed."
		cancel_removal.grab_focus()
		return
	cancel_removal.position.x = 44
	remove_title.text = "Delete %s?" % card.name
	remove_title.add_theme_font_size_override("font_size", 21 if card.name.length() > 10 else 26)
	remove_detail.text = "Slot %02d   ·   Level %d   ·   %s\n\nThis permanently deletes this adventure, including all progress, gear, gold, mail and vault items. Other saves are unaffected." % [active, card.level, card.career]
	remove_prompt.text = "This is irreversible.\nType %s exactly to confirm." % card.name
	typed_name.grab_focus()


func _delete_confirmed() -> void:
	_check_name(typed_name.text)
	if confirm_removal.disabled or remove_slot != active or not removal.visible:
		return
	var card: Dictionary = cards[active - 1]
	var data := {"delete_save": {"name": typed_name.text, "revision": card.delete_revision}}
	loading = true
	removing = true
	confirm_removal.disabled = true
	cancel_removal.disabled = true
	typed_name.editable = false
	remove_prompt.text = "Deleting slot %02d…" % active
	if network.request(game.link.endpoint + "&list=1", game.link.headers, HTTPClient.METHOD_POST, JSON.stringify(data)) != OK:
		_finish_removal(false)


func _finish_removal(success: bool) -> void:
	removing = false
	loading = false
	if success:
		get_tree().set_meta("company_slot", active if active <= PAGE_SIZE else 1)
		get_tree().reload_current_scene()
		return
	_cancel_removal()
	cancel_removal.disabled = false
	typed_name.editable = true
	_failed()
	status.text = "Deletion unconfirmed"
	note.text = "Check your saves before trying again."


func _build_removal() -> void:
	_button(delete_current, "Delete", page)
	delete_current.add_theme_color_override("font_color", Color("ffb4a2"))
	delete_current.pressed.connect(_ask_removal)
	veil.add_child(removal)
	removal.hide()
	removal.size = Vector2(500, 454)
	removal.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	Folio.decorate(removal)
	for label in [remove_title, remove_detail, remove_prompt]:
		removal.add_child(label)
		label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		label.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		label.add_theme_color_override("font_color", IVORY)
		label.add_theme_font_size_override("font_size", 19)
		label.position.x = 30
		label.size.x = 440
	Folio.heading(remove_title)
	remove_title.add_theme_font_size_override("font_size", 26)
	remove_title.add_theme_color_override("font_color", Color("ffb4a2"))
	remove_title.position.y = 26
	remove_title.size.y = 46
	remove_detail.position.y = 76
	remove_detail.size.y = 148
	remove_prompt.position.y = 225
	remove_prompt.size.y = 60
	remove_prompt.add_theme_color_override("font_color", GOLD)
	removal.add_child(typed_name)
	typed_name.position = Vector2(44, 290)
	typed_name.size = Vector2(412, 50)
	typed_name.alignment = HORIZONTAL_ALIGNMENT_CENTER
	typed_name.placeholder_text = "Character name"
	typed_name.accessibility_name = "Type the character name exactly"
	typed_name.add_theme_font_size_override("font_size", 22)
	typed_name.text_changed.connect(_check_name)
	_button(cancel_removal, "Cancel", removal)
	_button(confirm_removal, "Delete", removal)
	for button in [cancel_removal, confirm_removal]:
		button.focus_mode = Control.FOCUS_ALL
		button.size = Vector2(196, 54)
		button.position = Vector2(44 if button == cancel_removal else 260, 366)
		button.add_theme_font_size_override("font_size", 19)
	cancel_removal.pressed.connect(_cancel_removal)
	confirm_removal.pressed.connect(_delete_confirmed)


func _check_name(value: String) -> void:
	confirm_removal.disabled = loading or not remove_slot or value.is_empty() or value != cards[remove_slot - 1].name


func _cancel_removal() -> void:
	if loading:
		return
	remove_slot = 0
	typed_name.clear()
	removal.hide()
	page.show()
	back.grab_focus()


func _init(options: Preferences = Preferences.new()) -> void:
	settings = options


func _ready() -> void:
	game = get_parent()
	active = get_tree().get_meta("company_slot", 1)
	layer = 82
	for control in [page, trigger, settings]:
		control.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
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
	_landscape()
	_build_preview()
	_build_removal()
	Folio.decorate(settings)
	Folio.heading(settings.heading)
	_button(tune, "Settings   ·   F9", page)
	tune.pressed.connect(_settings)
	_button(duplicate_save, "Copy current", page)
	duplicate_save.pressed.connect(_start_copy)
	_button(fresh, "Start fresh", page)
	fresh.pressed.connect(_fresh)
	page_label = _label("K I T H L A N D S", 15, 16, GOLD)
	_label("Your adventures", 32, 43, IVORY)
	page.add_child(saved)
	saved.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	saved.position.y = 94
	saved.add_theme_font_size_override("font_size", 16)
	saved.add_theme_color_override("font_color", Color("9ce8d5"))
	for button in [previous_page, next_page]:
		var direction := -1 if button == previous_page else 1
		_button(button, "", page)
		button.accessibility_name = "Previous page" if direction < 0 else "Next page"
		button.tooltip_text = "Previous page  [Page Up]" if direction < 0 else "Next page  [Page Down]"
		button.pressed.connect(_turn_page.bind(direction))
		button.hide()
	for i in PAGE_SIZE:
		var row := Card.new()
		_button(row, "", page)
		row.pressed.connect(_choose_row.bind(i))
		row.alignment = HORIZONTAL_ALIGNMENT_LEFT
		row.mouse_entered.connect(_inspect.bind(i))
		row.mouse_exited.connect(_leave_card)
		row.focus_entered.connect(_inspect.bind(i))
		row.focus_exited.connect(_clear_inspection)
		rows.append(row)
	page.add_child(note)
	note.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	note.add_theme_color_override("font_color", GOLD)
	_button(back, "Return", page)
	back.name = "Return"
	back.pressed.connect(_close)
	page.add_child(status)
	status.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	status.add_theme_color_override("font_color", IVORY)
	status.add_theme_font_size_override("font_size", 20)
	_button(retry, "Check saves again", page)
	retry.pressed.connect(_list)
	retry.hide()
	get_viewport().size_changed.connect(_layout)
	_layout()


# Frame the roster with the founder's homeland. These images already
# ship with creation. No extra viewport, world pack or character model.
func _landscape() -> void:
	page.add_child(landscape)
	landscape.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	landscape.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
	landscape.mouse_filter = Control.MOUSE_FILTER_IGNORE
	landscape.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	landscape.offset_left = 12
	landscape.offset_right = -12
	landscape.offset_top = 12
	landscape.offset_bottom = -12
	var shade := GradientTexture2D.new()
	shade.fill_to = Vector2.DOWN
	shade.gradient = Gradient.new()
	shade.gradient.colors = PackedColorArray([
		Color("081320df"), Color("081320e8"), Color("08132080"),
		Color("08132096"), Color("081320ed"), Color("081320ff")
	])
	shade.gradient.offsets = PackedFloat32Array([0., .17, .39, .68, .84, 1.])
	var layer_shade := TextureRect.new()
	landscape.add_child(layer_shade)
	layer_shade.mouse_filter = Control.MOUSE_FILTER_IGNORE
	layer_shade.texture = shade
	layer_shade.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)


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
		if b == confirm_removal and mode != "disabled":
			box.bg_color = Color("872f2c") if mode == "normal" else Color("aa3e33")
			box.border_color = Color("ffa28b")
		if b == back and mode != "disabled":
			box.bg_color = Color("22514b") if mode == "normal" else Color("32675b")
			box.border_color = Color("92d6bd")
		box.set_border_width_all(1)
		box.set_corner_radius_all(7)
		box.content_margin_left = 14
		box.content_margin_right = 14
		b.add_theme_stylebox_override(mode, box)


func _label(title: String, pt: int, y: int, color: Color) -> Label:
	var label := Label.new()
	label.text = title
	if pt >= 30:
		Folio.heading(label)
	label.position.y = y
	label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	label.add_theme_font_size_override("font_size", pt)
	label.add_theme_color_override("font_color", color)
	page.add_child(label)
	return label


func _build_preview() -> void:
	page.add_child(preview)
	preview.hide()
	preview.clip_contents = true
	preview.mouse_filter = Control.MOUSE_FILTER_IGNORE
	preview.add_child(vista)
	vista.mouse_filter = Control.MOUSE_FILTER_IGNORE
	vista.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	vista.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
	var wash := GradientTexture2D.new()
	wash.gradient = Gradient.new()
	wash.gradient.colors = PackedColorArray([Color("08121fff"), Color("091524ed"), Color("09152412")])
	wash.gradient.offsets = PackedFloat32Array([0., .56, .93])
	tint.texture = wash
	tint.mouse_filter = Control.MOUSE_FILTER_IGNORE
	preview.add_child(tint)
	tint.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	for label in [place, chapter, recap, next_step]:
		preview.add_child(label)
		label.mouse_filter = Control.MOUSE_FILTER_IGNORE
		label.clip_text = true
		label.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	place.add_theme_color_override("font_color", GOLD)
	chapter.add_theme_color_override("font_color", IVORY)
	Folio.heading(chapter)
	recap.add_theme_color_override("font_color", Color("d0e0e5"))
	recap.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	next_step.add_theme_color_override("font_color", Color("93efd4"))
	preview.draw.connect(func():
		preview.draw_rect(Rect2(Vector2.ZERO, preview.size), Color("0a1725"))
	)


func _arrange_slots() -> void:
	var wide := page.size.x > 600.
	var columns := 3 if wide else 1
	var last := active - first if active > first and active <= first + PAGE_SIZE else 0
	var visible_cards := cards.slice(first, first + PAGE_SIZE)
	for card in visible_cards:
		if card.has("hero") or card.get("unavailable"):
			last = maxi(last, int(card.slot) - first)
	var full := PAGE_SIZE if selecting_copy or confirming or last > 6 or not visible_cards.any(func(c): return c.has("hero")) else (6 if last > 3 else 3)
	var pitch := Vector2((page.size.x - 40) / columns, 130 if wide else 90)
	for i in rows.size():
		var row := rows[i]
		if i < full:
			row.size = pitch - Vector2(12, 10)
			row.position = Vector2(26, 126) + Vector2(i % columns, floori(float(i) / columns)) * pitch
		else:
			var spacing := (page.size.x - 42.) / (9 - full)
			row.position = Vector2(26. + (i - full) * spacing, 468. if wide else 886.)
			row.size = Vector2(spacing - 10., 46.)
	var top := 126. + pitch.y * floorf(float(full) / columns)
	preview.position = Vector2(26., top)
	preview.size = Vector2(page.size.x - 52., (458. if wide else 876.) - top if full < 9 else 0.)


func _preview_card(index: int) -> void:
	preview.hide()
	if index < first or index >= mini(first + PAGE_SIZE, cards.size()) or selecting_copy or confirming:
		return
	var card: Dictionary = cards[index]
	if not card.has("hero") or card.get("unavailable"):
		return
	var location: String = card.get("location", "")
	var memory: String = card.get("recap", "")
	var objective: String = card.get("objective", "")
	if preview.size.y < 65.:
		return
	var tall := preview.size.y > 250.
	var height := preview.size.y
	var width := preview.size.x
	var inset := 20.
	var text_width := width - (40. if tall else 316.)
	var start := height - 234. if tall else (2. if height < 100. else 14.)
	if not memory and height > 155.:
		start += 24.
	if width < 600. and not tall:
		text_width = width - 40.
	vista.visible = HUD.PORTRAITS.has(card.hero)
	if vista.visible:
		vista.texture = load("res://gallery/%s.webp" % card.hero)
	vista.position = Vector2(0. if tall else width * .44, 0.)
	vista.size = Vector2(width - vista.position.x, height)
	var wash: GradientTexture2D = tint.texture
	wash.fill_from = Vector2(0., 1.) if tall else Vector2.ZERO
	wash.fill_to = Vector2.ZERO if tall else Vector2.RIGHT * (1.6 if width < 600. else 1.)
	var compact := height < FULL_RECAP_HEIGHT
	chapter.text = card.get("chapter", "")
	place.text = card.name
	if location and (compact or location != chapter.text):
		place.text += "   ·   " + location
	recap.text = memory
	next_step.text = "Next   ·   " + objective if objective else ""
	next_step.visible = not objective.is_empty()
	var pt := 14 if compact else (19 if tall else 17)
	for label in [place, chapter, recap, next_step]:
		label.add_theme_font_size_override("font_size", pt)
		label.size = Vector2(text_width, 0.)
	place.position = Vector2(inset, start)
	chapter.visible = not compact
	chapter.add_theme_font_size_override("font_size", 23)
	chapter.position = Vector2(inset, start + 27.)
	recap.position = Vector2(inset, start + (21. if compact else 66.))
	recap.max_lines_visible = 4 if tall else (1 if compact and next_step.visible else (2 if compact else 3))
	next_step.position = Vector2(inset, height - (25. if compact else 37.))
	recap.size.y = (next_step.position.y if next_step.visible else height) - recap.position.y - 2.
	preview.show()


static func place_note(label: Label, controls_y: float, portrait: bool) -> void:
	label.position.y = controls_y - (56 if portrait else 36)
	label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART if portrait else TextServer.AUTOWRAP_OFF
	label.size.y = 54 if portrait else 26
	label.add_theme_font_size_override("font_size", 16)


func _layout() -> void:
	var screen := get_viewport().get_visible_rect().size
	var columns := 3 if screen.x >= screen.y else 1
	var dialog_width := screen.x * .88 if columns == 1 else 625.
	removal.scale = Vector2.ONE * minf(dialog_width / removal.size.x, screen.y / removal.size.y)
	removal.position = (screen - removal.size * removal.scale) * .5
	page.size = Vector2(970, 645) if columns == 3 else Vector2(530, 1146)
	page.scale = Vector2.ONE * minf(screen.x / page.size.x, screen.y / page.size.y)
	page.position = (screen - page.size * page.scale) * .5
	for button in [previous_page, next_page]:
		var left: bool = button == previous_page
		button.text = ("Previous" if left else "Next") if columns == 3 else ("‹" if left else "›")
		button.add_theme_font_size_override("font_size", 16 if columns == 3 else 29)
		button.size = Vector2(128, 48) if columns == 3 else Vector2(70, 70)
		button.position = Vector2(26 if left else page.size.x - 26 - button.size.x, 54 - button.size.y / 2)
	for label in page.get_children():
		if label is Label:
			label.size.x = page.size.x
	_arrange_slots()
	for label in [note, saved]:
		label.clip_text = true
		label.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
		label.position.x = 20
		label.size.x = page.size.x - 40
	var count := 5 if columns == 3 else 3
	var y := page.size.y - (74 if columns == 3 else 154)
	place_note(note, y, columns == 1)
	saved.add_theme_font_size_override("font_size", 17 if columns == 1 else 16)
	var w := minf(160, (page.size.x - 40) / count - 10)
	var x := (page.size.x - count * (w + 10) + 10) * .5
	var controls := [back, fresh, tune, duplicate_save, delete_current]
	for i in controls.size():
		controls[i].position = Vector2(x + (i % count) * (w + 10), y + floori(float(i) / count) * 70)
		if columns == 1 and i >= 3:
			controls[i].position.x += (w + 10) * .5
		controls[i].size = Vector2(w, 60 if columns == 1 else 46)
		controls[i].add_theme_font_size_override("font_size", 19 if columns == 1 else 16)

	if cards and not loading:
		_draw_cards()
	status.position = Vector2(0, page.size.y / 2 - 60)
	status.size.x = page.size.x
	retry.size = Vector2(222, 48)
	retry.position = Vector2((page.size.x - retry.size.x) * .5, page.size.y / 2 + 16)
	settings.layout()
	for text in page.get_children() + preview.get_children():
		if text is Label or text is Button:
			if text is Card:
				continue
			if text is Label and text.get_theme_font("font") is FontVariation:
				Folio.heading(text, columns == 1)
				continue
			if columns == 1:
				text.add_theme_font_override("font", Folio.small_print())
			else:
				text.remove_theme_font_override("font")


func _process(_dt: float) -> void:
	trigger.visible = (
		not veil.visible and not game.stable.curtain.visible
		and (
			game.founding != null
			or (
				game.booted
				and (game.hud.visible or game.spirits.departed())
				and not game.bag.visible
				and not game.curtain.visible
				and not game.atlas.expanded
				and not game.council.visible
				and not game.almanac.visible
				and not game.trial.visible
			)
		)
	)
	if not drill and game.state.get("drill_attempt", 0) > 0:
		drill = DrillMenu.new()
		veil.add_child(drill)
		drill.setup(self)
		trigger.tooltip_text = "Review or retry this practice fight  [F8]"
		page.hide()
	if drill and drill.is_visible_in_tree():
		drill.refresh(game.state)
	if game.founding:
		place_creator_shortcut(trigger, get_viewport().get_visible_rect().size, game.hud.touch_width if game.hud.touch else 0., active)
	else:
		place_shortcut(trigger, false)


static func place_creator_shortcut(button: Button, screen: Vector2, touch_width: float, slot: int) -> void:
	button.text = "Saves  ·  %d" % slot if touch_width > 0. else "Adventures  ·  F8"
	if touch_width > 0. and screen.y >= screen.x * 1.55:
		var unit := screen.x / touch_width
		var width := minf(88., touch_width * .225)
		button.scale = Vector2.ONE * unit * width / 104.
		button.position = Vector2(4., 3.) * unit
		button.size = Vector2(104., ceilf(44. * unit / button.scale.y))
	else:
		button.scale = Vector2.ONE
		button.position = Vector2(14, 12)
		button.size = Vector2(158, 38)


func place_shortcut(button: Button, orders: bool) -> void:
	var screen := get_viewport().get_visible_rect().size
	var tall := screen.y > screen.x * 1.25
	if not orders and drill:
		button.text = "Drill" if game.hud.touch else "Drill  ·  F8"
	elif not orders:
		var at_rest: bool = not game.state.get("rest_area", "").is_empty()
		if game.hud.touch:
			button.text = "Rest & save" if at_rest else "Saves  ·  %d" % active
		else:
			button.text = "Rest & save  ·  F8" if at_rest else "Adventures  ·  F8"
	elif game.hud.touch:
		button.text = "Orders"
	var hud = game.hud
	if hud.touch and screen.y >= screen.x * 1.65 and hud.touch_width > 0. and hud.touch_width <= 540.:
		var area := HUD.phone_shortcut(hud.sheet.size, hud.touch_width, hud.bar_offset, orders)
		button.scale = hud.sheet.scale * 1.18
		button.size = area.size / 1.18
		button.position = area.position * hud.sheet.scale
		return
	button.scale = Vector2.ONE * (1.68 if tall else 1.0)
	button.size = Vector2(158, 38) if tall or not hud.touch else Vector2(128, 43)
	if tall:
		button.position = Vector2(294 if orders else 16, screen.y - 316 - game.hud.bar_offset * game.hud.sheet.scale.y)
	elif game.hud.touch:
		button.position = Vector2(148 if orders else 12, screen.y - 51)
	else:
		button.position = Vector2(14, screen.y - (96 if orders else 51))


func _input(event: InputEvent) -> void:
	if event is InputEventKey and event.pressed and not event.echo:
		if removal.visible:
			if event.keycode in [KEY_ESCAPE, KEY_F8]:
				_cancel_removal()
				get_viewport().set_input_as_handled()
			return
		if settings.visible and event.keycode in [KEY_ESCAPE, KEY_F8, KEY_F9]:
			_back()
		elif event.keycode == KEY_F9 and (
			trigger.visible or page.is_visible_in_tree() or (drill and drill.is_visible_in_tree())
		):
			direct_settings = not veil.visible
			if direct_settings:
				game.link.menu_open = true
				veil.show()
			_settings()
		elif veil.visible and event.keycode in [KEY_ESCAPE, KEY_F8]:
			_close()
		elif trigger.visible and event.keycode == KEY_F8:
			_open()
		elif page.is_visible_in_tree() and event.keycode in [KEY_PAGEUP, KEY_PAGEDOWN]:
			_turn_page(-1 if event.keycode == KEY_PAGEUP else 1)
		elif page.is_visible_in_tree() and event.keycode >= KEY_1 and event.keycode <= KEY_9:
			var index: int = event.keycode - KEY_1
			if first + index < cards.size() and not rows[index].disabled:
				rows[index].grab_focus()
		elif page.is_visible_in_tree() and event.keycode in [
			KEY_UP, KEY_DOWN, KEY_LEFT, KEY_RIGHT, KEY_TAB, KEY_ENTER, KEY_KP_ENTER, KEY_SPACE
		]:
			var focus := get_viewport().gui_get_focus_owner()
			if focus and page.is_ancestor_of(focus):
				return
			var initial := rows[active - first - 1] if active > first and active <= first + PAGE_SIZE else rows[0]
			if initial.disabled:
				page.get_node("Return").grab_focus()
			else:
				initial.grab_focus()
		elif drill and drill.is_visible_in_tree():
			return
		elif not veil.visible:
			return
		get_viewport().set_input_as_handled()


func _open() -> void:
	if veil.visible or loading:
		return
	veil.show()
	if drill:
		game.link.menu_open = true
		drill.resume.grab_focus()
		return
	_list()


# A retry only refreshes the list. A lost copy acknowledgement may still
# mean a new slot exists, so never repeat the previous copy request.
func _list() -> void:
	if loading:
		return
	loading = true
	_invalidate_cards()
	status.text = "Checking saved adventures…"
	note.text = ""
	if not await game.link.prepare_save():
		_failed()
		retry.hide()
		status.text = "Could not confirm the last action"
		note.text = "Return and check your party before saving again."
		return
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
	preview.hide()
	landscape.texture = null
	retry.hide()
	back.disabled = loading
	back.text = "Return"
	back.tooltip_text = ""
	cards = []
	first = 0
	previous_page.hide()
	next_page.hide()
	page_label.text = "K I T H L A N D S"
	empty_slot = 0
	selecting_copy = false
	destination = 0
	confirming = false
	delete_current.disabled = true
	fresh.disabled = true
	fresh.text = "Start fresh"
	duplicate_save.disabled = true
	duplicate_save.text = "Copy current"
	for button in rows:
		button.disabled = true
		button.clear_card()
		button.hide()
	saved.text = ""


func _failed() -> void:
	loading = false
	var copying := destination != 0
	_invalidate_cards()
	status.text = "Save unconfirmed"
	note.text = "Check your saves before closing the game."
	if copying:
		status.text = "Copy unconfirmed"
		note.text = "Check your saves to see if the copy arrived."
	retry.show()
	retry.grab_focus()


func _received(result: int, code: int, _headers: PackedStringArray, body: PackedByteArray) -> void:
	loading = false
	if removing:
		_finish_removal(result == HTTPRequest.RESULT_SUCCESS and code == 204)
		return
	if result != HTTPRequest.RESULT_SUCCESS or code != 200:
		_failed()
		return
	var data = JSON.parse_string(body.get_string_from_utf8())
	if not data is Array or active < 1 or active > data.size() or data.size() > MAX_SLOTS or (data.size() != 1 and data.size() % PAGE_SIZE != 0):
		_failed()
		return
	for i in data.size():
		if not data[i] is Dictionary or data[i].get("slot", 0) != i + 1:
			_failed()
			return
	if destination and (destination > data.size() or not data[destination - 1].has("hero") or data[destination - 1].get("unavailable", false)):
		_failed()
		return
	cards = data
	for button in rows:
		button.hide()
		button.disabled = true
	first = _page_start(destination if destination else active)
	confirming = false
	status.text = ""
	back.disabled = false
	var homeland: String = cards[active - 1].get("hero", "")
	if not homeland:
		for card in cards:
			if card.has("hero"):
				homeland = card.hero
				break
	if HUD.PORTRAITS.has(homeland):
		landscape.texture = load("res://gallery/%s.webp" % homeland)
	if active <= cards.size() and cards[active - 1].has("hero"):
		saved.text = "Slot %02d saved" % active
		if game.state.get("party"):
			saved.text += "   ·   Leading with %s" % game.state.party[int(game.state.leader)].name
		var area: String = game.state.get("rest_area", "")
		if area:
			saved.text += "   ·   Resting at %s" % area
	else:
		saved.text = "Select a saved adventure or create a hero in an empty slot"
	selecting_copy = false
	_draw_cards()
	if destination:
		note.text = "Copied to %02d. Select that slot to play the copy." % destination
	destination = 0


static func _page_start(slot: int) -> int:
	return slot - 1 - (slot - 1) % PAGE_SIZE


func _turn_page(direction: int) -> void:
	var target := first + direction * PAGE_SIZE
	if loading or confirming or target < 0 or target >= cards.size():
		return
	first = target
	_draw_cards()


func _fresh() -> void:
	if loading or fresh.disabled or not empty_slot or selecting_copy:
		return
	if confirming:
		_choose(empty_slot)
		return
	return_first = first
	first = _page_start(empty_slot)
	confirming = true
	_draw_cards()


func _start_copy() -> void:
	if loading or duplicate_save.disabled or not empty_slot:
		return
	return_first = first
	first = _page_start(empty_slot)
	selecting_copy = true
	_draw_cards()


func _available_slot() -> int:
	var fallback := 0
	for card in cards:
		var slot := int(card.slot)
		if slot == active or card.has("hero") or card.get("unavailable", false):
			continue
		if _page_start(slot) == first:
			return slot
		if not fallback:
			fallback = slot
	return fallback


func _draw_cards() -> void:
	preview.hide()
	_arrange_slots()
	var multiple := cards.size() > PAGE_SIZE
	previous_page.visible = multiple
	next_page.visible = multiple
	previous_page.disabled = confirming or first == 0
	next_page.disabled = confirming or first + PAGE_SIZE >= cards.size()
	page_label.text = "Page %d of %d" % [1 + first / PAGE_SIZE, cards.size() / PAGE_SIZE] if multiple else "K I T H L A N D S"
	empty_slot = _available_slot()
	var can_copy: bool = cards[active - 1].has("hero") and not cards[active - 1].get("unavailable", false)
	for card in cards.slice(first, first + PAGE_SIZE):
		var slot := int(card.slot)
		var row := rows[slot - first - 1]
		row.show()
		var occupied: bool = card.has("hero")
		row.disabled = card.get("unavailable", false) or confirming or (selecting_copy and occupied)
		row.present(card, slot == active, selecting_copy, slot == empty_slot, preview.size.y >= FULL_RECAP_HEIGHT)
		if occupied and not card.get("unavailable", false):
			row.icon = HUD.PORTRAITS.get(card.hero)
			game.hud.cameos.remember(card, row)
	back.text = "Continue" if can_copy else "Return"
	back.tooltip_text = ""
	if confirming or selecting_copy:
		back.text = "Cancel"
	elif can_copy:
		back.tooltip_text = "Resume slot %02d   ·   F8" % active
	duplicate_save.text = "Copy current"
	delete_current.disabled = confirming or selecting_copy or not can_copy or cards.size() == 1 or first != _page_start(active)
	delete_current.text = "Delete %02d" % active
	delete_current.tooltip_text = "Delete the character in the current slot"
	duplicate_save.disabled = confirming or selecting_copy or not can_copy or not empty_slot
	fresh.disabled = selecting_copy or not empty_slot or not can_copy
	fresh.text = "Confirm slot %02d" % empty_slot if confirming else "Start fresh"
	if confirming:
		note.text = "Start at level 1 in %02d? Slot %02d stays saved." % [empty_slot, active]
	elif selecting_copy:
		note.text = "Choose an empty slot for a copy of %02d." % active
	else:
		_clear_inspection()


func _rest_note() -> String:
	if game.spirits.departed():
		return "Your recovery is saved. Resume here to return to your body or revive at the graveyard."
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
	var progress := "%s   ·   %d/%d rested XP" % [hero.name, bank, limit]
	return progress + ("\n" if page.size.x < 600. else "   ·   ") + hint


func _inspect(index: int) -> void:
	index += first
	if loading or selecting_copy or confirming or index >= cards.size():
		return
	if cards[index].has("hero"):
		_preview_card(index)
	else:
		_preview_card(active - 1)
	if cards[index].get("objective", ""):
		if preview.visible:
			note.text = _rest_note() if index == active - 1 else "Resume %s   ·   Slot %02d" % [cards[index].name, index + 1]
		else:
			var location: String = cards[index].get("location", "")
			note.text = (location + "   ·   " if location else "") + cards[index].objective
	elif not cards[index].has("hero") and not cards[index].get("unavailable", false):
		note.text = "Return to character creation"
		if index + 1 != active:
			note.text = "Select slot %02d to create a new hero" % (index + 1)


func _leave_card() -> void:
	var focus := get_viewport().gui_get_focus_owner()
	if focus in rows:
		_inspect(rows.find(focus))
	else:
		_clear_inspection()


func _clear_inspection() -> void:
	if loading or selecting_copy or confirming or cards.is_empty():
		return
	_preview_card(active - 1)
	if not empty_slot and cards[active - 1].has("hero"):
		note.text = "All slots in use. Fresh starts need an empty slot." if cards.size() > 1 else _rest_note()
	else:
		note.text = _rest_note()


func _close() -> void:
	if loading:
		return
	if confirming or selecting_copy:
		first = return_first
		confirming = false
		selecting_copy = false
		_draw_cards()
		return
	veil.hide()
	if drill:
		game.link.intent.resume_drill = true
	else:
		game.link.intent.resume_menu = true
	game.link.menu_open = false


func _choose_row(index: int) -> void:
	if not confirming:
		_choose(first + index + 1)


func _choose(slot: int) -> void:
	if loading or slot <= first or slot > mini(first + PAGE_SIZE, cards.size()) or cards[slot - 1].get("unavailable", false):
		return
	if confirming and slot != empty_slot:
		return
	if (confirming or selecting_copy) and (slot == active or cards[slot - 1].has("hero")):
		return
	if selecting_copy:
		destination = slot
		loading = true
		previous_page.disabled = true
		next_page.disabled = true
		back.disabled = true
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
	if drill:
		drill.hide()
	page.hide()
	settings.values.map_opacity = roundi(game.atlas.options.opacity * 4)
	settings._apply()
	settings.show()


func _back() -> void:
	if settings.busy:
		return
	settings.hide()
	if drill:
		drill.show()
		drill.resume.grab_focus()
	else:
		page.show()
	if direct_settings:
		direct_settings = false
		_close()

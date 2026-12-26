extends "res://satchel_theme.gd"
## A nearby pile is a server-owned inventory. Keep controls in place between
## snapshots so holding a row or scrolling cannot change the selected item.
signal inspect(id: String, quick: bool)
signal ordered(id: String)

const Folio := preload("res://folio.gd")
const Finds := preload("res://field_finds.gd")
const Equipment := preload("res://equipment.gd")
var _take := Button.new()
var _single := Button.new()
var _back := Button.new()
var _study := ScrollContainer.new()
var _facts := VBoxContainer.new()
var _reading := ""
var _inventory: Array = []
var _recipes: Array = []
var _supply_count := -1
var _stack_rows := {}
var prompt := Button.new()
var _page := Control.new()
var _title := Label.new()
var _auto := CheckBox.new()
var _next := Button.new()
var _scroll := ScrollContainer.new()
var _rows := GridContainer.new()
var _preview := VBoxContainer.new()
var _piles: Array = []
var _selected := ""
var _shown: Dictionary = {}
var _automatic := false
var shortcut_key := "Y"


func _ready() -> void:
	layer = 19
	hide()
	resting = _plate(Color("17232e"), Color("36434b"))
	add_child(prompt)
	prompt.hide()
	_button(prompt, "Loot", _inspect)
	prompt.button_down.connect(func(): prompt.set_meta("pressed_pile", prompt.get_meta("pile", "")))
	prompt.hidden.connect(_cancel_prompt_press)
	prompt.add_theme_stylebox_override("normal", _plate(DEEP, GOLD))
	prompt.icon = ART.coffer
	prompt.expand_icon = true
	prompt.clip_text = true
	prompt.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	prompt.custom_minimum_size = Vector2(268, 58)
	prompt.size = prompt.custom_minimum_size
	prompt.position = -prompt.size
	add_child(_page)
	_page.size = Vector2(410, 416)
	_page.mouse_force_pass_scroll_events = false
	_page.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	get_viewport().size_changed.connect(_layout)
	Folio.decorate(_page)
	_page.add_child(_title)
	Folio.heading(_title)
	_label(_title, 20, GOLD)
	_title.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	_title.mouse_filter = Control.MOUSE_FILTER_PASS
	_place(_title, 22, 17, 275, 46)
	var close := Button.new()
	_page.add_child(close)
	_button(close, "Close", dismiss)
	_place(close, 305, 18, 86, 44)

	_page.add_child(_scroll)
	_place(_scroll, 19, 72, 372, 270)
	_scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	_rows.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_rows.add_theme_constant_override("v_separation", 6)
	var contents := VBoxContainer.new()
	contents.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	contents.add_theme_constant_override("separation", 8)
	_scroll.add_child(contents)
	contents.add_child(_rows)
	contents.add_child(_preview)
	_preview.add_theme_constant_override("separation", 1)
	_preview.mouse_filter = Control.MOUSE_FILTER_IGNORE

	_page.add_child(_auto)
	_auto.text = "Auto-loot"
	_auto.tooltip_text = "Take everything from the next body or pouch you select."
	_auto.add_theme_font_size_override("font_size", 17)
	_auto.add_theme_color_override("font_color", PAPER)
	_auto.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	_auto.focus_mode = Control.FOCUS_NONE
	_auto.draw.connect(_draw_check)
	_auto.toggled.connect(_toggle)
	_place(_auto, 19, 350, 116, 44)
	_page.add_child(_next)
	_button(_next, "Next", _cycle)
	_place(_next, 140, 350, 79, 44)
	_page.add_child(_study)
	_place(_study, 19, 72, 372, 270)
	_study.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	_facts.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_facts.add_theme_constant_override("separation", 3)
	_study.add_child(_facts)
	_page.add_child(_back)
	_button(_back, "Back to loot", back)
	_place(_back, 19, 350, 176, 44)
	_page.add_child(_take)
	_page.add_child(_single)
	_button(_take, "Loot all", _request.bind("all"))
	set_shortcut_key(shortcut_key)
	_button(_single, "Take item", _take_selection)
	for button in [_take, _single]:
		button.add_theme_stylebox_override("normal", _plate(Color("214345"), GOLD))
		_place(button, 229, 350, 162, 44)


func set_shortcut_key(key: String) -> void:
	shortcut_key = key
	_next.tooltip_text = "Inspect the next nearby enemy (%s)" % key
	_take.tooltip_text = "Take everything from this enemy (Shift+%s)" % key


func _layout() -> void:
	if not visible:
		return
	var screen := get_viewport().get_visible_rect().size
	var limit := 2.62 if screen.y > screen.x else 1.0
	_page.scale = Vector2.ONE * minf(limit, minf(screen.x / 434, screen.y / (_page.size.y + 24.)))
	_page.position = ((screen - _page.size * _page.scale) * .5).round()
	# Godot caches the header and footer glyphs at the hidden layer's old scale.
	for control in _page.get_children():
		control.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_DISABLED
		control.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED


func refresh(data: Dictionary) -> void:
	_piles = data.loot if data.get("loot") is Array else []
	_automatic = data.get("auto_loot", false)
	_auto.set_pressed_no_signal(_automatic)
	_inventory = data.inventory if data.get("inventory") is Array else []
	var recipes: Array = data.recipes if data.get("recipes") is Array else []
	var changed := not is_same(_recipes, recipes)
	_recipes = recipes
	if visible:
		_sync()
		for row in _stack_rows:
			_stack_preview(row, _stack_rows[row], changed)
		if _reading and _supply_count >= 0 and (changed or _held(_reading) != _supply_count):
			_read(_reading)


func _cancel_prompt_press() -> void:
	if prompt.has_meta("pressed_pile"):
		prompt.set_meta("pressed_pile", "")


func _inspect() -> void:
	var id: String = prompt.get_meta("pile", "")
	var pressed: String = prompt.get_meta("pressed_pile", id)
	prompt.remove_meta("pressed_pile")
	if prompt.visible and id and pressed == id:
		inspect.emit(id, Input.is_key_pressed(KEY_SHIFT))


# One contextual action above the hotbar, even when several drops overlap.
func offer(origin: Vector2, touch: bool) -> void:
	if visible or _piles.is_empty():
		prompt.hide()
		return
	var pile := choose(origin)
	if not pile.near and origin.distance_squared_to(Vector2(pile.x, pile.z)) > 144.:
		prompt.hide()
		return
	if prompt.get_meta("pile", "") != pile.id:
		_cancel_prompt_press()
	prompt.set_meta("pile", pile.id)
	# Keep the epithet in the tooltip and full inventory heading.
	var action := "Collect" if _automatic else "Loot"
	if not pile.near:
		action = "Walk %d m to" % ceili(origin.distance_to(Vector2(pile.x, pile.z)))
	var heading := ("" if touch else shortcut_key + "   ") + action + "  " + str(pile.name).get_slice(",", 0)
	# Keep room for the icon and the keyboard hint on longer titles.
	var contents := _contents(pile)
	var title_width := maxf(_text_width(heading), _text_width(contents)) + prompt.size.y + 20
	prompt.size.x = clampf(ceilf(title_width), prompt.custom_minimum_size.x, 360.)
	prompt.text = heading + "\n" + contents
	prompt.accessibility_name = action + " " + pile.name + ", " + contents
	prompt.tooltip_text = ("Collect everything from " if _automatic else "Inspect ") + pile.name
	if not pile.near:
		prompt.tooltip_text = "Walk to " + pile.name + (" and collect everything." if _automatic else " and inspect loot.") + "\nEsc stops the walk."
	if pile.near and not touch and not _automatic:
		prompt.tooltip_text += "\nShift-click or Shift+%s to take this pile." % shortcut_key
	prompt.show()


func _text_width(text: String) -> float:
	var font := prompt.get_theme_font("font")
	return font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1, prompt.get_theme_font_size("font_size")).x


# Count units in material stacks. Equipment may omit quantity.
func _contents(pile: Dictionary) -> String:
	if pile.has("quest_items"):
		for item in pile.items:
			if pile.quest_items.has(item.id):
				var label := "Quest · " + str(item.name).get_slice(" · ", 0)
				return label if _text_width(label) <= 275 else "Quest item"
	var parts := PackedStringArray()
	if pile.get("gold", 0) > 0:
		parts.append("%d gold" % pile.gold)
	var count := 0
	if pile.get("items") is Array:
		for item in pile.items:
			count += maxi(1, int(item.get("quantity", 1)))
	if count > 0:
		var summary := "1 item" if count == 1 else "%d items" % count
		if pile.items.size() == 1 and pile.items[0].get("name"):
			var named := str(pile.items[0].name)
			if count > 1:
				named += " ×%d" % count
			var preview := " · ".join(parts + PackedStringArray([named]))
			# Reserve a square for the chest icon plus padding on both sides.
			if _text_width(preview) <= prompt.size.x - prompt.size.y - 20:
				return preview
		parts.append(summary)
	return "   ·   ".join(parts)


func selection() -> String:
	return _selected


# Keep the server's stable drop order while cycling. Resorting by distance
# every frame would skip bodies when the party shifts during a fight.
func _following() -> Dictionary:
	var first := {}
	var found := false
	for pile in _piles:
		if not pile.near:
			continue
		if pile.id == _selected:
			found = true
		elif found:
			return pile
		elif first.is_empty():
			first = pile
	return first if found else {}


func _cycle() -> void:
	var following := _following()
	if not following.is_empty():
		open(following.id)


func choose(origin: Vector2, id := "") -> Dictionary:
	if id == "" and visible:
		var following := _following()
		if not following.is_empty():
			return following
	var nearest := {}
	var priority := -1
	var best := INF
	for pile in _piles:
		if id != "":
			if pile.id == id:
				return pile
			continue
		var distance := origin.distance_squared_to(Vector2(pile.x, pile.z))
		var rank := 0
		if pile.near:
			rank = 2 if pile.get("quest_items") else 1
		if rank > priority or (rank == priority and distance < best):
			priority = rank
			best = distance
			nearest = pile
	return nearest


func open(id: String) -> void:
	prompt.hide()
	back()
	_selected = id
	_scroll.scroll_vertical = 0
	_sync()


func dismiss() -> void:
	hide()
	_reading = ""
	_selected = ""
	_shown = {}
	_stack_rows.clear()


func _sync() -> void:
	for pile in _piles:
		if pile.id == _selected and pile.near:
			_next.visible = _reading.is_empty() and not _following().is_empty()
			if pile != _shown:
				_shown = pile.duplicate(true)
				_present(pile)
			if not visible:
				show()
				_layout()
			return
	dismiss()


func _draw_check() -> void:
	# Keep a visible brass edge on the dark, unchecked Godot glyph.
	_auto.draw_rect(Rect2(2, 13, 18, 18), GOLD, false, 1.0)


func _toggle(enabled: bool) -> void:
	_auto.set_pressed_no_signal(_automatic)
	if visible:
		ordered.emit("loot-auto:" + ("on" if enabled else "off"))


func _request(key: String) -> void:
	if visible:
		ordered.emit("loot:%s:%s" % [_selected, key])


func _take_selection() -> void:
	if _reading:
		_request(_reading)


func back() -> bool:
	if _reading.is_empty():
		return false
	_reading = ""
	_view()
	return true


func _view() -> void:
	var reading := not _reading.is_empty()
	_study.visible = reading
	_back.visible = reading
	_scroll.visible = not reading
	_auto.visible = not reading
	_next.visible = not reading and not _following().is_empty()
	_take.visible = not reading
	_single.visible = reading


func _fact(text: String, color: Color, size := 16, panel := _facts) -> void:
	if text.is_empty():
		return
	var line := Label.new()
	_label(line, size, color)
	line.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	line.text_overrun_behavior = TextServer.OVERRUN_NO_TRIMMING
	line.text = text
	panel.add_child(line)


func _read(key: String) -> void:
	if _shown.is_empty():
		return
	for item in _shown.get("items", []):
		if item.id != key:
			continue
		var offset := _study.scroll_vertical if _reading == key else 0
		_reading = key
		_supply_count = -1
		for child in _facts.get_children():
			_facts.remove_child(child)
			child.queue_free()
		var supply: bool = not item.slot and not item.get("delivery")
		_facts.add_theme_constant_override("separation", 1 if supply else 3)
		_fact(item.name, _color(item), 20)
		var kind := _kind(item)
		if supply:
			_supply_count = _held(item.id)
			kind += "     In bags   %d   →   %d" % [_supply_count, _supply_count + item.quantity]
		_fact(kind, MUTED)
		for line in _details(item):
			_fact(line, _detail_color(line, item))
		_fact(item.get("description", ""), MUTED)
		_view()
		if supply:
			_supply_uses(item)
		_study.scroll_vertical = offset
		return
	back()


func _detail_color(line: String, item: Dictionary) -> Color:
	if line.begins_with("Gain"):
		return Color("8de0b2")
	if line.begins_with("Lose") or line == item.get("requirement", ""):
		return Color("ffac99")
	if line.begins_with("Compared") or line.begins_with("Needed for ") or line == item.get("combat_effect", ""):
		return GOLD
	return PAPER


func _held(key: String) -> int:
	for item in _inventory:
		if item.id == key:
			return int(item.quantity)
	return 0


func _supply_uses(item: Dictionary) -> void:
	var groups := {}
	for recipe in _recipes:
		if not recipe.get("needs") or not recipe.needs.has(item.id):
			continue
		var required := int(recipe.needs[item.id])
		var group := "%s   ·   %d per recipe" % [recipe.profession, required]
		if not groups.has(group):
			groups[group] = {"titles": [], "required": required}
		var title: String = recipe.name
		if recipe.get("pattern") and not recipe.get("learned"):
			title += "   ·   Pattern needed"
		groups[group].titles.append(title)
	for group in groups:
		_fact(group, GOLD)
		var missing := int(groups[group].required) - _supply_count - int(item.quantity)
		if missing > 0:
			_fact("Still need %d more %s" % [missing, item.name], Color("ffac99"), 15)
		elif _supply_count < groups[group].required:
			_fact("Enough %s after pickup" % item.name, Color("8de0b2"), 15)
		else:
			_fact("Enough %s in bags" % item.name, MUTED, 15)
		for title in groups[group].titles:
			_fact(title, PAPER, 15)


func _kind(item: Dictionary) -> String:
	if not item.slot:
		var kind := "Quest delivery" if item.get("delivery") else str(item.rarity).capitalize()
		return "%s   ·   ×%d" % [kind if kind else "Supplies", item.quantity]
	var kind := PackedStringArray([str(item.rarity).capitalize(), "Lv %d" % item.level, str(item.slot).capitalize()])
	for key in ["role", "armor_type"]:
		if item.get(key):
			kind.append(item[key])
	return "  ·  ".join(kind)


func _details(item: Dictionary) -> PackedStringArray:
	var lines := PackedStringArray()
	var quest: String = _shown.get("quest_items", {}).get(item.id, "")
	if quest:
		lines.append(("Optional · " if item.get("source") == "evidence" else "Needed for ") + quest)
	if not item.slot:
		return lines
	var stats := Equipment.base_stats(item)
	if stats:
		lines.append("   ·   ".join(stats))
	if item.get("requirement"):
		lines.append(item.requirement)
	elif item.has("change") and item.get("loot_wearer"):
		var worn: String = item.get("loot_replaces", "")
		lines.append("Compared with %s’s %s" % [item.loot_wearer, worn if worn else "empty slot"])
		lines.append_array(Equipment.change_summary(item, false).split("\n"))
	for key in ["combat_effect", "attributes", "attribute_hint"]:
		if item.get(key):
			lines.append(item[key])
	if item.get("set_name"):
		var summary: String = item.get("set_summary", "")
		lines.append(item.set_name + ("   ·   " + summary if summary else ""))
	if item.get("modifiers"):
		lines.append(item.modifiers)
	return lines


func _supply_label(item: Dictionary) -> String:
	var trades := PackedStringArray()
	for recipe in _recipes:
		if recipe.get("needs") and recipe.needs.has(item.id) and recipe.get("profession") and recipe.profession not in trades:
			trades.append(recipe.profession)
	var use := "Supply"
	if trades.size() == 1:
		use = trades[0] + " material"
	elif trades.size() > 1:
		use = "Material for %d trades" % trades.size()
	var grade := str(item.rarity).capitalize()
	return grade + " · " + use if grade else use


func _stack_preview(row: Button, item: Dictionary, changed := false) -> void:
	var held := _held(item.id)
	if not changed and row.get_meta("held", -1) == held:
		return
	row.set_meta("held", held)
	var detail := _supply_label(item) + "\n×%d   ·   In bags %d → %d" % [item.quantity, held, held + item.quantity]
	var stats := row.get_child(2) as Label
	stats.text = detail
	_fit(row, row.get_child(1), stats)
	row.accessibility_name = "Loot %s, %s" % [item.name, detail]
	_item_hint(row, item, detail)


func _present(pile: Dictionary) -> void:
	_view()
	_stack_rows.clear()
	# Keep the enemy and epithet together without crowding Close.
	var parts := str(pile.name).split(", ", false, 1)
	var two_lines := parts.size() == 2
	_title.text = "\n".join(parts)
	_title.add_theme_constant_override("line_spacing", 0)
	_title.add_theme_font_size_override("font_size", 16 if two_lines else 20)
	_title.tooltip_text = pile.name
	for child in _preview.get_children():
		_preview.remove_child(child)
		child.queue_free()
	_preview.hide()
	for child in _rows.get_children():
		_rows.remove_child(child)
		child.queue_free()
	if pile.gold > 0:
		_line("gold", ART.coffer, "%d gold" % pile.gold, "Currency", GOLD)
	if not pile.get("items") is Array:
		back()
		return
	for item in pile.items:
		var detail := str(item.rarity).capitalize()
		var needed: String = pile.get("quest_items", {}).get(item.id, "")
		if needed:
			detail = ("Optional · " if item.get("source") == "evidence" else "Quest · ") + needed
			if item.quantity > 1:
				detail = "×%d · " % item.quantity + detail
		elif item.get("delivery"):
			detail = item.description
		elif item.slot:
			detail += " · Lv %d · %s" % [item.level, str(item.slot).capitalize()]
		var art: Texture2D = HUD.RELICS.gear_icon(item, ART.get(item.icon, ART.bag))
		var row := _line(item.id, art, item.name, detail, GOLD if needed else _color(item))
		if item.slot and not needed:
			_comparison(row, item)
			if pile.items.size() == 1:
				_preview_changes(item, pile.gold > 0)
		_inspector(row, item)
		if not needed and not item.slot and not item.get("delivery"):
			var stats := row.get_child(2) as Label
			stats.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
			stats.text_overrun_behavior = TextServer.OVERRUN_NO_TRIMMING
			stats.minimum_size_changed.connect(_fit.bind(row, row.get_child(1), stats))
			_stack_rows[row] = item
			_stack_preview(row, item)
	if _reading:
		_read(_reading)


func _preview_changes(item: Dictionary, has_gold: bool) -> void:
	if item.get("requirement"):
		_fact(item.requirement, Color("ffac99"), 15, _preview)
	elif item.has("change") and item.get("loot_wearer"):
		if not has_gold:
			var worn: String = item.get("loot_replaces", "")
			_fact("Replaces " + worn if worn else "Empty slot", MUTED, 15, _preview)
		for line in Equipment.change_summary(item, false).split("\n"):
			if has_gold and line == item.change.get("protection"):
				continue
			_fact(line, _detail_color(line, item), 15, _preview)
	_preview.visible = _preview.get_child_count() > 0


func _comparison(row: Button, item: Dictionary) -> void:
	var text := ""
	var color := MUTED
	if item.get("requirement"):
		text = "Cannot equip"
		color = Color("ffac99")
	elif item.has("change") and item.get("loot_wearer"):
		var wearer: String = item.loot_wearer
		match Finds.compare_ratings(item):
			Finds.Comparison.GAIN:
				text = "Upgrade for " + wearer
				color = Color("8de0b2")
			Finds.Comparison.TRADEOFF:
				text = "Trade-off for " + wearer
				color = GOLD
			Finds.Comparison.LOSS:
				text = "Downgrade for " + wearer
				color = Color("ffac99")
			_:
				text = "No stat change for " + wearer
	if text.is_empty():
		return
	var verdict := Label.new()
	verdict.name = "Comparison"
	row.add_child(verdict)
	_label(verdict, 15, color)
	verdict.anchor_right = 1.
	verdict.offset_left = 66
	verdict.offset_right = -58
	verdict.text_overrun_behavior = TextServer.OVERRUN_NO_TRIMMING
	verdict.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	verdict.text = text
	var title := row.get_child(1) as Label
	var stats := row.get_child(2) as Label
	verdict.minimum_size_changed.connect(_fit.bind(row, title, stats))
	_fit(row, title, stats)


func _inspector(row: Button, item: Dictionary) -> void:
	var info := Button.new()
	row.add_child(info)
	_button(info, "i", _read.bind(item.id))
	info.focus_mode = Control.FOCUS_ALL
	info.accessibility_name = "Inspect " + item.name
	info.tooltip_text = "Inspect without taking"
	info.add_theme_color_override("font_color", GOLD)
	info.add_theme_font_size_override("font_size", 22)
	info.add_theme_stylebox_override("normal", _plate(DEEP, BRASS, 6))
	info.set_anchors_preset(Control.PRESET_RIGHT_WIDE)
	info.offset_left = -54
	info.offset_right = 0
	info.offset_top = 0
	info.offset_bottom = 0
	row.get_child(1).offset_right = -58
	row.get_child(2).offset_right = -58
	row.get_child(2).add_theme_font_size_override("font_size", 14)
	_item_hint(row, item, _kind(item))


func _item_hint(row: Button, item: Dictionary, detail: String) -> void:
	var lines := PackedStringArray([item.name, detail])
	if row.has_node("Comparison"):
		lines.append(row.get_node("Comparison").text)
	lines.append_array(_details(item))
	if not item.slot and item.get("description"):
		lines.append(item.description)
	row.tooltip_text = "\n".join(lines)
	row.accessibility_description = row.tooltip_text


func _line(key: String, art: Texture2D, caption: String, detail: String, tint: Color) -> Button:
	var row := _row(_rows, _request.bind(key), false)
	row.custom_minimum_size.y = 58
	row.accessibility_name = "Loot %s, %s" % [caption, detail]
	row.tooltip_text = row.accessibility_name
	var icon := row.get_child(0) as TextureRect
	icon.texture = art
	_place(icon, 8, 5, 48, 48)
	var title := row.get_child(1) as Label
	var stats := row.get_child(2) as Label
	title.offset_left = 66
	title.offset_top = 3
	title.text_overrun_behavior = TextServer.OVERRUN_NO_TRIMMING
	title.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	title.add_theme_color_override("font_color", tint)
	title.text = caption
	stats.offset_left = 66
	stats.text = detail
	# Reflow when the scrollbar appears or disappears after partial pickup.
	title.minimum_size_changed.connect(_fit.bind(row, title, stats))
	_fit(row, title, stats)
	return row


func _fit(row: Button, title: Label, stats: Label) -> void:
	var top := maxf(29., 3. + title.get_minimum_size().y)
	title.offset_bottom = top
	stats.offset_top = top
	stats.offset_bottom = top + maxf(22., stats.get_minimum_size().y)
	var verdict := row.get_node_or_null("Comparison") as Label
	if verdict:
		verdict.offset_top = top + 22
		verdict.offset_bottom = verdict.offset_top + verdict.get_minimum_size().y
		row.custom_minimum_size.y = verdict.offset_bottom + 7
	else:
		row.custom_minimum_size.y = stats.offset_bottom + 7

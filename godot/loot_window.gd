extends "res://satchel_theme.gd"
## A nearby pile is a server-owned inventory. Keep controls in place between
## snapshots so holding a row or scrolling cannot change the selected item.
signal inspect(id: String)
signal ordered(id: String)

const Folio := preload("res://folio.gd")
var prompt := Button.new()
var _page := Control.new()
var _title := Label.new()
var _auto := CheckBox.new()
var _next := Button.new()
var _scroll := ScrollContainer.new()
var _rows := GridContainer.new()
var _piles: Array = []
var _selected := ""
var _shown: Dictionary = {}
var _automatic := false


func _ready() -> void:
	layer = 19
	hide()
	resting = _plate(Color("17232e"), Color("36434b"))
	add_child(prompt)
	prompt.hide()
	_button(prompt, "Loot", _inspect)
	prompt.add_theme_stylebox_override("normal", _plate(DEEP, GOLD))
	prompt.icon = ART.coffer
	prompt.expand_icon = true
	prompt.clip_text = true
	prompt.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	prompt.custom_minimum_size = Vector2(268, 58)
	prompt.size = prompt.custom_minimum_size
	add_child(_page)
	_page.size = Vector2(410, 396)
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
	_place(_scroll, 19, 72, 372, 250)
	_scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	_rows.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_rows.add_theme_constant_override("v_separation", 6)
	_scroll.add_child(_rows)

	_page.add_child(_auto)
	_auto.text = "Auto-loot"
	_auto.tooltip_text = "Take all nearby loot now and collect future drops as you approach."
	_auto.add_theme_font_size_override("font_size", 17)
	_auto.add_theme_color_override("font_color", PAPER)
	_auto.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	_auto.focus_mode = Control.FOCUS_NONE
	_auto.draw.connect(_draw_check)
	_auto.toggled.connect(_toggle)
	_place(_auto, 19, 330, 116, 44)
	_page.add_child(_next)
	_button(_next, "Next", _cycle)
	_next.tooltip_text = "Inspect the next nearby enemy (Y)"
	_place(_next, 140, 330, 79, 44)
	var take := Button.new()
	_page.add_child(take)
	_button(take, "Loot all", _request.bind("all"))
	take.add_theme_stylebox_override("normal", _plate(Color("214345"), GOLD))
	_place(take, 229, 330, 162, 44)


func _layout() -> void:
	if not visible:
		return
	var screen := get_viewport().get_visible_rect().size
	var limit := 2.62 if screen.y > screen.x else 1.0
	_page.scale = Vector2.ONE * minf(limit, minf(screen.x / 434, screen.y / 420))
	_page.position = ((screen - _page.size * _page.scale) * .5).round()
	# Godot caches the header and footer glyphs at the hidden layer's old scale.
	for control in _page.get_children():
		control.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_DISABLED
		control.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED


func refresh(data: Dictionary) -> void:
	_piles = data.loot if data.get("loot") is Array else []
	_automatic = data.get("auto_loot", false)
	_auto.set_pressed_no_signal(_automatic)
	if visible:
		_sync()


func _inspect() -> void:
	if prompt.visible:
		inspect.emit(prompt.get_meta("pile"))


# One contextual action above the hotbar, even when several drops overlap.
func offer(origin: Vector2, touch: bool) -> void:
	if visible or _piles.is_empty():
		prompt.hide()
		return
	var pile := choose(origin)
	if not pile.near and origin.distance_squared_to(Vector2(pile.x, pile.z)) > 144.:
		prompt.hide()
		return
	var screen := get_viewport().get_visible_rect().size
	var scale_factor := clampf(screen.x / 520., 1., 1.7) if screen.y > screen.x else 1.
	prompt.scale = Vector2.ONE * scale_factor
	var bottom := 178. if screen.x > screen.y else 312.
	prompt.position = Vector2((screen.x - prompt.size.x * scale_factor) / 2., screen.y - bottom * scale_factor).round()
	prompt.set_meta("pile", pile.id)
	# Keep the epithet in the tooltip and full inventory heading.
	var action := "Collect" if _automatic else "Loot"
	var heading := ("" if touch else "Y   ") + action + "  " + str(pile.name).get_slice(",", 0)
	var contents := _contents(pile)
	prompt.text = heading + "\n" + contents
	prompt.accessibility_name = action + " " + pile.name + ", " + contents
	prompt.tooltip_text = ("Walk over to collect " if _automatic else "Inspect ") + pile.name
	prompt.show()


# Count units in material stacks. Equipment may omit quantity.
func _contents(pile: Dictionary) -> String:
	var parts := PackedStringArray()
	if pile.get("gold", 0) > 0:
		parts.append("%d gold" % pile.gold)
	var count := 0
	if pile.get("items") is Array:
		for item in pile.items:
			count += maxi(1, int(item.get("quantity", 1)))
	if count > 0:
		parts.append("1 item" if count == 1 else "%d items" % count)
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
	var best := INF
	for pile in _piles:
		if id != "":
			if pile.id == id:
				return pile
			continue
		var distance := origin.distance_squared_to(Vector2(pile.x, pile.z))
		if nearest.is_empty() or (pile.near and not nearest.near) or (
			pile.near == nearest.near and distance < best
		):
			best = distance
			nearest = pile
	return nearest


func open(id: String) -> void:
	prompt.hide()
	_selected = id
	_scroll.scroll_vertical = 0
	_sync()


func dismiss() -> void:
	hide()
	_selected = ""
	_shown = {}


func _sync() -> void:
	for pile in _piles:
		if pile.id == _selected and pile.near:
			_next.visible = not _following().is_empty()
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


func _present(pile: Dictionary) -> void:
	# Keep the enemy and epithet together without crowding Close.
	var parts := str(pile.name).split(", ", false, 1)
	var two_lines := parts.size() == 2
	_title.text = "\n".join(parts)
	_title.add_theme_constant_override("line_spacing", 0)
	_title.add_theme_font_size_override("font_size", 16 if two_lines else 20)
	_title.tooltip_text = pile.name
	for child in _rows.get_children():
		_rows.remove_child(child)
		child.queue_free()
	if pile.gold > 0:
		_line("gold", ART.coffer, "%d gold" % pile.gold, "Currency", GOLD)
	if not pile.get("items") is Array:
		return
	for item in pile.items:
		var detail := str(item.rarity).capitalize()
		if item.slot:
			detail += "   ·   Level %d   ·   %s" % [item.level, str(item.slot).capitalize()]
		elif item.quantity > 1:
			detail += "   ·   ×%d" % item.quantity
		var art: Texture2D = HUD.RELICS.gear_icon(item, ART.get(item.icon, ART.bag))
		_line(item.id, art, item.name, detail, _color(item))


func _line(key: String, art: Texture2D, caption: String, detail: String, tint: Color) -> void:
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


func _fit(row: Button, title: Label, stats: Label) -> void:
	var top := maxf(29., 3. + title.get_minimum_size().y)
	title.offset_bottom = top
	stats.offset_top = top
	stats.offset_bottom = top + 25
	row.custom_minimum_size.y = top + 29

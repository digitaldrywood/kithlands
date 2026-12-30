extends "res://satchel_theme.gd"

## The server supplies inventory IDs, costs, quest options and craft eligibility.
## Reuse row controls across simulation ticks so scrolling and presses survive refresh.
signal ordered(id: String)
signal review_loot
signal closed
signal formation_requested(shape: String)
signal stable_requested
signal gestures_requested
signal trade_lead(hero_id: String)
signal show_map
signal locate_service(site_id: String)
signal locate_clue(site: Dictionary)

const MENU_KEYS := {
	KEY_B: "bag", KEY_C: "equipment", KEY_I: "equipment", KEY_K: "craft",
	KEY_O: "party", KEY_P: "spellbook", KEY_N: "talents", KEY_R: "roster", KEY_J: "quests"
}
const Folio := preload("res://folio.gd")
const FELLOW := preload("res://field_fellow.gd")
const Roster := preload("res://homeland_guide.gd")
const HOUSE := preload("res://heritage_house.gd")
const Exchange := preload("res://exchange_guide.gd")
const Difficulty := preload("res://difficulty.gd")
const Journal := preload("res://field_journal.gd")

var garden := preload("res://garden_guide.gd").new()
var grimoire := preload("res://grimoire.gd").new()
var book := preload("res://spellbook.gd").new()
var company := preload("res://party_sheet.gd").new()
var party_key := ""
var reading_book := false
var training := preload("res://talents.gd").new()
const Equipment := preload("res://equipment.gd")
var equipment := Equipment.new()
var tracking := Button.new()
var finds := preload("res://field_finds.gd").new()
var bag_category := OptionButton.new()
var organize := Button.new()
var organizing := false
var cell_empty := _plate(Color("100c0ae0"), Color("4a3829"), 5)
var sort_mode := Button.new()
var auto_pack := Button.new()
var loot_route := Button.new()
var auto_loot := Button.new()
const SORT_KEYS := ["newest", "name", "rarity", "value", "stacks", "auto"]
const SORT_LABELS := ["Newest first", "Sort by name", "Sort by rarity", "Sort by value", "Largest stacks", "Auto · by use"]
var sort_order := SORT_KEYS.find("auto")
var material_uses := {}
var shelf := OptionButton.new()
var shelf_item := ""
var shelf_options: Array[String] = []
var picker := preload("res://class_picker.gd").new()
var state: Dictionary = {}
var action_keys := ""
var movement_mode := 0
var notebook := Exchange.new()
var trails := preload("res://field_waysides.gd").new()
var site_names: Dictionary = {}
var journal_sites := {}
var search_areas := {}
var route_id := ""
var page := "bag"
var category := 0
var selection := ""
var reading_story := ""
var bench_target := ""
var planned_recipe := ""
var review_ids := ""
var review_gold := 0
var reclaim := ""
var salvage_review := false
var shade := ColorRect.new()
var frame := Panel.new()
var tabs := GridContainer.new()
var compact_bag: bool:
	get:
		return page == "bag"
var more := Button.new()
var expanded_navigation := false
var shortcut := Button.new()
var mailbox := Button.new()
var craft_search := LineEdit.new()
var crafted_button := Button.new()
var crafted_id := ""
var search_terms := PackedStringArray()
var search_ingredient := ""
var filters := HBoxContainer.new()
var ornament := TextureRect.new()
var title := Label.new()
var coins := Label.new()
var bag_help := Button.new()
var bag_guide := Panel.new()
var pack_summary := Label.new()
var capacity := Button.new()
var fill_count := Label.new()
var feedback := Label.new()
var report := Panel.new()
var report_title := Label.new()
var report_body := RichTextLabel.new()
var last_loot := Button.new()
var notice := Label.new()
var close_button := Button.new()
var scroll := ScrollContainer.new()
var list := GridContainer.new()
var details := Panel.new()
var panorama := TextureRect.new()
var illustration := TextureRect.new()
var heading := Label.new()
var subtitle := Label.new()
var lore := RichTextLabel.new()
var journal_stage := []
var comparing_reward := false
var action := Button.new()
var action_id := ""
var secondary := Button.new()
var secondary_id := ""
var chapter := Button.new()
var chapter_id := ""
var contract_review := ""
var contract_swap_until := 0
var compare := Button.new()
var pair := {}
var bag_selection := ""
var bag_filter := 0
var departure_review := false
var departure_item := ""
var rows: Dictionary = {}
var items: Dictionary = {}


func _ready() -> void:
	layer = 20
	hide()
	resting = _plate(Color("231b17"), Color("694d32"))
	highlight = _plate(Color("75231a"), GOLD)
	add_child(shade)
	shade.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	shade.color = Color("03070ca3")
	shade.mouse_force_pass_scroll_events = false
	shade.add_child(frame)
	var panel := _plate(DEEP, BRASS, 12)
	panel.set_border_width_all(2)
	panel.shadow_color = Color("04070ac0")
	panel.shadow_size = 18
	frame.add_theme_stylebox_override("panel", panel)
	frame.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	ornament.texture = CREST
	ornament.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	ornament.mouse_filter = Control.MOUSE_FILTER_IGNORE
	for control in [ornament, title, coins, close_button, tabs, filters, scroll, details, notice]:
		frame.add_child(control)
	frame.add_child(craft_search)
	craft_search.accessibility_name = "Search crafting by name, ingredient, trade or station"
	craft_search.tooltip_text = "Enter selects a result. Use ↑ and ↓ to browse, then Tab for actions."
	craft_search.clear_button_enabled = true
	craft_search.keep_editing_on_text_submit = true
	craft_search.max_length = 64
	craft_search.add_theme_font_size_override("font_size", 17)
	craft_search.add_theme_color_override("font_color", PAPER)
	craft_search.add_theme_color_override("caret_color", GOLD)
	var search_box := _plate(Color("130f0c"), BRASS)
	search_box.content_margin_left = 10
	search_box.content_margin_right = 10
	craft_search.add_theme_stylebox_override("normal", search_box)
	craft_search.text_changed.connect(_search_craft)
	craft_search.text_submitted.connect(func(_text):
		if rows.has(selection):
			rows[selection].grab_focus()
			_show_row(rows[selection])
		else:
			craft_search.select_all()
	)
	frame.add_child(equipment)
	equipment.hide()
	equipment.ordered.connect(ordered.emit)
	equipment.browse.connect(show_page)
	frame.add_child(tracking)
	_button(
		tracking,
		"",
		func(): ordered.emit("tracking:on" if state.get("hide_objective") else "tracking:off")
	)
	_setup_bag_help()
	_setup_capacity()
	list.draw.connect(_draw_cells)
	frame.add_child(bag_category)
	_button(bag_category, "", func(): pass)
	bag_category.focus_mode = Control.FOCUS_ALL
	for label in FILTERS.bag:
		bag_category.add_item("All items" if label == "All" else label)
	bag_category.item_selected.connect(_filter)
	bag_category.get_popup().add_theme_constant_override("v_separation", 18)
	bag_category.get_popup().add_theme_stylebox_override("panel", _plate(DEEP, BRASS))
	bag_category.get_popup().add_theme_color_override("font_color", PAPER)
	bag_category.tooltip_text = "Filter items   ·   Left or right to switch"
	frame.add_child(organize)
	_button(organize, "Organize", _organize)
	organize.focus_mode = Control.FOCUS_ALL
	frame.add_child(sort_mode)
	_button(sort_mode, "Auto · by use", _sort)
	sort_mode.tooltip_text = "Change how the list is sorted. Items stay in their bags."
	frame.add_child(auto_pack)
	_button(auto_pack, "Auto-pack", func(): ordered.emit("bag:sort"))
	auto_pack.tooltip_text = "Move loose spares to matching packs. Set filters in Equipment → Bags & vault."
	frame.add_child(auto_loot)
	_button(auto_loot, "", _toggle_loot)
	auto_loot.focus_mode = Control.FOCUS_ALL
	auto_loot.tooltip_text = "Click a fallen enemy or pouch to take everything. Turn off to inspect each item."
	frame.add_child(loot_route)
	_button(loot_route, "Bag first", _toggle_route)
	loot_route.tooltip_text = "Switch where new gear goes first. Only active heroes receive drops."
	Folio.decorate(frame, 0., true)
	Folio.heading(title)
	_label(title, 25, GOLD)
	_label(coins, 19, GOLD)
	coins.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
	frame.add_child(last_loot)
	_button(last_loot, "Last loot", _review_loot)
	last_loot.hide()
	_label(notice, 17, PAPER)
	notice.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	frame.add_child(crafted_button)
	_button(crafted_button, "View in Bags", _view_crafted)
	crafted_button.add_theme_stylebox_override("normal", highlight)
	crafted_button.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	crafted_button.focus_mode = Control.FOCUS_ALL
	crafted_button.hide()
	_button(close_button, "×", handle_escape)
	close_button.add_theme_font_size_override("font_size", 27)
	close_button.tooltip_text = "Close  [Esc]"
	close_button.add_theme_stylebox_override("normal", _plate(Color("601c17"), BRASS, 18))
	for id in PAGES:
		var b := Button.new()
		_button(b, PAGES[id], show_page.bind(id))
		b.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		b.size_flags_vertical = Control.SIZE_EXPAND_FILL
		_tab_mark(b, tabs.get_child_count())
		tabs.add_child(b)
	tabs.add_theme_constant_override("h_separation", 6)
	tabs.add_theme_constant_override("v_separation", 6)
	frame.add_child(more)
	_button(more, "More", _toggle_navigation)
	more.focus_mode = Control.FOCUS_ALL
	frame.add_child(mailbox)
	_button(mailbox, "Mailbox", show_storage.bind(2))
	mailbox.focus_mode = Control.FOCUS_ALL
	mailbox.tooltip_text = "Send spare gear to another hero’s pack"
	frame.add_child(shortcut)
	_button(shortcut, "", _open_shortcut)
	shortcut.focus_mode = Control.FOCUS_ALL
	scroll.add_child(list)
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	list.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	list.add_theme_constant_override("h_separation", 6)
	list.add_theme_constant_override("v_separation", 5)
	details.add_theme_stylebox_override("panel", _plate(Color("100e0e"), BRASS))
	panorama.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	panorama.mouse_filter = Control.MOUSE_FILTER_IGNORE
	panorama.draw.connect(_draw_landscape)
	panorama.hide()
	for l in [heading, subtitle]:
		l.add_theme_constant_override("outline_size", 4)
		l.add_theme_color_override("font_outline_color", Color("0c1018"))
	for control in [panorama, illustration, heading, subtitle, lore, action, secondary, chapter, compare]:
		details.add_child(control)
	shade.add_child(grimoire)
	grimoire.hide()
	grimoire.choose.connect(_choose_member)
	grimoire.open_page.connect(_open_grimoire)
	grimoire.dismiss.connect(close_all)
	grimoire.content.add_child(book)
	book.inspect_technique.connect(_inspect_technique)
	book.inspect_talents.connect(_open_grimoire.bind("talents"))
	grimoire.content.add_child(company)
	company.setup(self)
	grimoire.content.add_child(training)
	training.ordered.connect(ordered.emit)
	details.add_child(garden)
	garden.setup(self)
	details.add_child(picker)
	picker.ordered.connect(ordered.emit)
	illustration.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	illustration.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	_label(heading, 20, PAPER)
	heading.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	heading.max_lines_visible = 2
	heading.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	_label(subtitle, 17, MUTED)
	lore.bbcode_enabled = true
	lore.texture_filter = CanvasItem.TEXTURE_FILTER_LINEAR_WITH_MIPMAPS
	lore.meta_clicked.connect(notebook.follow.bind(self))
	lore.meta_clicked.connect(HOUSE.follow_link.bind(self))
	lore.meta_clicked.connect(Roster.follow_project.bind(self))
	lore.meta_clicked.connect(FELLOW.follow_link.bind(self))
	lore.meta_clicked.connect(Journal.direct_crew.bind(self))
	lore.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	lore.add_theme_font_size_override("normal_font_size", 18)
	lore.add_theme_color_override("default_color", PAPER)
	lore.add_theme_constant_override("line_separation", 2)
	details.add_child(shelf)
	shelf.hide()
	shelf.add_theme_font_size_override("font_size", 17)
	shelf.add_theme_color_override("font_color", PAPER)
	var shelf_plate := _plate(Color("75231a"), GOLD)
	shelf_plate.content_margin_left = 14
	shelf.add_theme_stylebox_override("normal", shelf_plate)
	shelf.add_theme_stylebox_override("hover", shelf_plate)
	shelf.add_theme_constant_override("arrow_margin", 12)
	shelf.get_popup().add_theme_constant_override("v_separation", 20)
	shelf.get_popup().add_theme_stylebox_override("panel", _plate(DEEP, BRASS))
	shelf.get_popup().add_theme_color_override("font_color", PAPER)
	shelf.item_selected.connect(_set_shelf)
	_button(compare, "", _compare)
	compare.hide()
	_button(chapter, "", func():
		if chapter_id.begins_with("consume:"):
			ordered.emit(chapter_id)
			close_all()
		elif chapter_id.begins_with("review_contract:"):
			_review_contract(chapter_id)
		elif page == "quests" and chapter_id.begins_with("pin:"):
			ordered.emit(chapter_id)
		elif page == "roster" and chapter_id.begins_with("review_join:"):
			picker.review_join(chapter_id.trim_prefix("review_join:"))
		else:
			Journal.open_chapter(self, chapter_id)
	)
	chapter.hide()
	_button(secondary, "", _perform.bind(true))
	_button(action, "", _perform.bind(false))
	action.add_theme_stylebox_override("normal", highlight)
	for control in [tracking, last_loot, sort_mode, auto_pack, loot_route, action, secondary, chapter, compare, close_button]:
		control.focus_mode = Control.FOCUS_ALL
	get_viewport().size_changed.connect(_layout)
	_layout()


func _perform(alternate: bool) -> void:
	var id := secondary_id if alternate else action_id
	if id.begins_with("gather_here:"):
		notebook.gather(self, id.trim_prefix("gather_here:"))
		return
	if notebook.gather_focus and id.begins_with("trade:learn:"):
		notebook.gather_after = Time.get_ticks_msec() + 450
	if page == "bag" and id.begins_with("outfit:"):
		equipment.request_fitting(id)
		return
	if id.begins_with("review_contract:"):
		_review_contract(id)
		return
	if id.begins_with("contract:") and Time.get_ticks_msec() < contract_swap_until:
		return
	if id.begins_with("contract:bring:"):
		if id != contract_review:
			return
		contract_swap_until = Time.get_ticks_msec() + 450
		contract_review = ""
	if page == "bag" and id == "recipes" and items.has(selection):
		var material: Dictionary = items[selection]
		show_page("craft")
		if category != 0:
			_filter(0)
		craft_search.text = material.name
		_search_craft(material.name, material.id)
		return
	if id.begins_with("shop/"):
		_filter(0, id)
		call_deferred("_reveal_selection")
		return
	if page == "craft" and items.has(selection) and (id.begins_with("locate:") or id.begins_with("use:")):
		bench_target = id.get_slice(":", 1)
		planned_recipe = selection
	if page == "quests" and id.begins_with("use:"):
		var quest: Dictionary = items.get(selection, {})
		if quest.get("action") == id and quest.get("recipe"):
			bench_target = id.trim_prefix("use:")
			planned_recipe = "craft/" + str(quest.recipe)
	if id.begins_with("locate:"):
		locate_service.emit(id.trim_prefix("locate:"))
		return
	if id == "show_map":
		show_map.emit()
		return
	if page == "craft" and id.begins_with("notebook/"):
		notebook.follow(id.trim_prefix("notebook/"), self)
		return
	if Exchange.handle_review(self, id):
		return
	if Journal.open_chapter(self, id):
		return
	if id == "inspect" and items.has(selection):
		var record: Dictionary = items[selection]
		var previous := selection if departure_review else ""
		show_page("equipment")
		departure_item = previous
		equipment.open_item(record)
		return
	if id == "review" or id == "review_scrap":
		salvage_review = id == "review_scrap"
		reclaim = state.get("reclaim", "")
		review_ids = ",".join(_array("surplus"))
		review_gold = _sale_total()
		lore.scroll_to_line(0)
		_update()
		return
	if id == "cancel_review":
		review_ids = ""
		_update()
		return
	if id.begins_with("surplus:") or id.begins_with("reclaim:"):
		if (
			review_ids.is_empty()
			or review_ids != ",".join(_array("surplus"))
			or review_gold != _sale_total()
			or reclaim != state.get("reclaim", "")
			or salvage_review != id.begins_with("reclaim:")
		):
			return
		review_ids = ""
		_update()
	if id:
		if id.begins_with("frontier:accept:") or id.begins_with("frontier:cancel:"):
			_filter(Journal.Tab.RESCUE)
		if page == "shop" and category == 1 and id.begins_with("sell:") and _quest_sale(Journal.tracked(state)) == id.trim_prefix("sell:"):
			selection = ""
			_update()
		ordered.emit(id)
		if (
			id.begins_with("use:")
			or id.begins_with("consume:")
			or (not alternate and id.begins_with("swap:"))
			or id.begins_with("water:")
			or id.begins_with("harvest:")
			or id.begins_with("talk:")
			or id.begins_with("story:")
			or id.begins_with("contract:depart:")
			or id == "contract:leave"
			or id in ["frontier:go", "frontier:reckoning", "frontier:leave"]
			or id.begins_with("frontier:crew:")
		):
			close_all()


func _place_actions() -> void:
	if chapter.visible and chapter_id.begins_with("review_contract:"):
		_layout_actions(details.size, lore, action, secondary)
		_place(chapter, 21, action.position.y - 54., details.size.x - 42., 47.)
		lore.size.y -= 54.
		return
	if chapter.visible:
		var gap := clampf((details.size.y - 206.) / 3., 36., 49.)
		for i in 3:
			_place([action, secondary, chapter][i], 21, details.size.y - 14 - gap * (3 - i), details.size.x - 42, gap - 6)
		lore.size.y = details.size.y - 141 - 3 * gap
		return
	if secondary.visible and secondary_id.begins_with("release:"):
		_place(action, 21, details.size.y - 68, details.size.x - 42, 47)
		_place(secondary, 21, details.size.y - 122, details.size.x - 42, 47)
		lore.size.y = details.size.y - 255
		return
	_layout_actions(details.size, lore, action, secondary)
	if action_id == "review_release" and secondary.visible and action.position.y < secondary.position.y:
		var top := action.position
		action.position = secondary.position
		secondary.position = top
	if shelf.visible:
		_place(action, 21, details.size.y - 68, 173, 47)
		_place(shelf, 204, details.size.y - 68, details.size.x - 225, 47)
		lore.size.y = details.size.y - 201
	if compact_bag:
		lore.size.y += 40
	if items.get(selection, {}).get("slot"):
		if compare.visible:
			var width := floorf((details.size.x - 62) / 3.)
			action.size.x = width
			compare.size = action.size
			compare.position = action.position + Vector2(width + 10, 0)
			secondary.size = action.size
			secondary.position = compare.position + Vector2(width + 10, 0)
		# At 16 pt the gear view advances 25 logical pixels per line.
		# Snap after reserving space for the current action buttons.
		lore.size.y = floorf(lore.size.y / 25.0) * 25.0


func show_storage(index: int) -> void:
	if index == 2 and not state.get("storage", {}).get("mailbox"):
		return
	show_page("equipment")
	equipment._packs()
	equipment.personal._tab(index)


func _open_shortcut() -> void:
	if departure_review:
		show_page("quests")
		_filter(Journal.Tab.RESCUE, "quests/confluence")
	elif page in ["shop", "party"]:
		stable_requested.emit()
	elif page == "bag":
		show_page("equipment")
		equipment._packs()
	elif page == "craft":
		_focus_trade(_gather_trade())


func _gather_trade() -> String:
	for option in _array("nearby"):
		if option.get("missing_trade"):
			return option.missing_trade
	var party := _array("party")
	var leader := int(state.get("leader", 0))
	var chosen: Array = party[leader].get("primaries", []) if leader >= 0 and leader < party.size() else []
	var preferred := ""
	for trade in _array("professions"):
		if trade.name in chosen:
			return trade.name
		if trade.get("supports"):
			if trade.get("learned"):
				return trade.name
			if preferred.is_empty():
				preferred = trade.name
	return preferred


func show_recipe(id: String) -> void:
	show_page("craft")
	_filter(0, "craft/" + id)
	lore.scroll_to_line(0)
	call_deferred("_reveal_selection")


func show_trade(trade: String, focus = null) -> void:
	show_page("craft")
	notebook.gather_focus = focus
	_focus_trade(trade)


func _focus_trade(trade: String) -> void:
	_filter(2, "craft/" + trade)
	lore.scroll_to_line(0)
	call_deferred("_reveal_selection")


func _search_craft(query: String, ingredient := "") -> void:
	search_ingredient = ingredient
	search_terms = query.to_lower().split(" ", false)
	scroll.scroll_vertical = 0
	selection = ""
	notebook.history.clear()
	notebook.expanded = ""
	review_ids = ""
	_update()


func _matches_craft(record: Dictionary) -> bool:
	if search_ingredient:
		return record.get("needs", {}).has(search_ingredient)
	if search_terms.is_empty():
		return true
	var words := PackedStringArray([record.name, record.get("profession", ""), record.get("station_name", "")])
	if record.get("skill_required"):
		words.append(record.get("difficulty", ""))
	if record.get("quarry"):
		words.append("rare hunt quarry")
		words.append(notebook.notes.get(record.get("trophy", ""), {}).get("name", ""))
	for id in record.get("needs", {}):
		words.append(notebook.notes.get(id, {}).get("name", id))
	var text := " ".join(words).to_lower()
	for term in search_terms:
		if term not in text:
			return false
	return true


func _input(event: InputEvent) -> void:
	if not visible or not event is InputEventKey or not event.pressed:
		return
	if compact_bag and not expanded_navigation and not report.visible and not bag_guide.visible:
		if bag_category.has_focus() and event.keycode in [KEY_LEFT, KEY_RIGHT]:
			_filter(posmod(category + (-1 if event.keycode == KEY_LEFT else 1), bag_category.item_count))
			get_viewport().set_input_as_handled()
			return
		var focus := get_viewport().gui_get_focus_owner()
		if focus and focus.get_parent() == list and event.keycode in [KEY_LEFT, KEY_RIGHT, KEY_UP, KEY_DOWN]:
			var offset: int = {KEY_LEFT: -1, KEY_RIGHT: 1, KEY_UP: -7, KEY_DOWN: 7}[event.keycode]
			var index := clampi(focus.get_index() + offset, 0, list.get_child_count() - 1)
			var target: Button = list.get_child(index)
			target.grab_focus()
			target.pressed.emit()
			_show_row(target)
			get_viewport().set_input_as_handled()
			return
	if report.visible and event.keycode in [KEY_ESCAPE, KEY_PAGEUP, KEY_PAGEDOWN]:
		if event.keycode != KEY_ESCAPE:
			var step := -1 if event.keycode == KEY_PAGEUP else 1
			report_body.get_v_scroll_bar().value += step * maxf(1, report_body.size.y - 32)
		elif not event.echo:
			_toggle_capacity()
		get_viewport().set_input_as_handled()
		return
	if page == "craft":
		if event.keycode == KEY_ESCAPE and craft_search.has_focus():
			craft_search.release_focus()
			get_viewport().set_input_as_handled()
		elif event.keycode == KEY_F and event.is_command_or_control_pressed():
			craft_search.grab_focus()
			craft_search.select_all()
			get_viewport().set_input_as_handled()
		elif event.keycode in [KEY_UP, KEY_DOWN] and rows.has(selection) and rows[selection].has_focus():
			var keys := items.keys()
			var index := keys.find(selection) + (-1 if event.keycode == KEY_UP else 1)
			if index >= 0 and index < keys.size():
				_select(keys[index])
				rows[selection].grab_focus()
				_show_row(rows[selection])
			get_viewport().set_input_as_handled()
		if event.keycode not in [KEY_TAB, KEY_PAGEUP, KEY_PAGEDOWN]:
			return
	if page in ["quests", "craft"] and event.keycode in [KEY_PAGEUP, KEY_PAGEDOWN]:
		var direction := -1 if event.keycode == KEY_PAGEUP else 1
		lore.get_v_scroll_bar().value += direction * maxf(1, lore.size.y - 32)
		get_viewport().set_input_as_handled()
		return
	var panel_open := page == "equipment" and equipment.panel_open()
	var panel_arrow: bool = panel_open and event.keycode in [KEY_LEFT, KEY_RIGHT, KEY_UP, KEY_DOWN]
	if not compact_bag and not panel_arrow and (page not in ["quests", "craft", "equipment", "shop"] or event.keycode != KEY_TAB):
		return
	if ((event.keycode == KEY_QUESTION or (event.keycode == KEY_SLASH and event.shift_pressed)) and not expanded_navigation) or (event.keycode == KEY_ESCAPE and bag_guide.visible):
		if not event.echo:
			_toggle_bag_help()
			bag_help.grab_focus()
		get_viewport().set_input_as_handled()
	elif event.keycode == KEY_ESCAPE and expanded_navigation:
		_toggle_navigation()
		more.grab_focus()
		get_viewport().set_input_as_handled()
	elif event.keycode == KEY_TAB or panel_arrow:
		var controls := []
		if page == "equipment":
			controls = equipment.navigation()
		elif page in ["quests", "craft", "shop"]:
			controls.append_array(filters.get_children())
			if page == "craft":
				controls.append(craft_search)
				if rows.has(selection):
					controls.append(rows[selection])
				controls.append(crafted_button)
			else:
				controls.append_array(list.get_children())
			controls.append_array([action, secondary, chapter, compare, tracking])
			controls.append_array(tabs.get_children())
		elif expanded_navigation:
			controls.append_array(tabs.get_children())
			controls.append_array([capacity, last_loot])
		else:
			controls.append_array([bag_category, sort_mode, organize])
			controls.append_array(list.get_children())
			controls.append_array([action, compare, secondary, chapter, shelf, report_body, capacity, last_loot, auto_loot, loot_route, auto_pack, bag_help])
		if page == "shop":
			controls.append(mailbox)
		if compact_bag or page in ["craft", "shop"]:
			controls.append(shortcut)
		if not panel_open:
			if page == "equipment":
				controls.append_array(tabs.get_children())
			controls.append_array([more, close_button])
		controls = controls.filter(func(c): return c.is_visible_in_tree() and (not c is BaseButton or not c.disabled))
		if controls.is_empty():
			get_viewport().set_input_as_handled()
			return
		var reverse: bool = event.keycode in [KEY_LEFT, KEY_UP] if panel_arrow else event.shift_pressed
		var index := controls.find(get_viewport().gui_get_focus_owner())
		if index < 0:
			index = 0 if reverse else -1
		var next: Control = controls[posmod(index + (-1 if reverse else 1), controls.size())]
		next.grab_focus()
		if next.get_parent() == list:
			_show_row(next)
		get_viewport().set_input_as_handled()


func _setup_capacity() -> void:
	frame.add_child(capacity)
	_button(capacity, "", _toggle_capacity)
	capacity.focus_mode = Control.FOCUS_ALL
	capacity.add_child(fill_count)
	_label(fill_count, 16, GOLD)
	fill_count.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	_place(fill_count, 6, 2, 76, 26)
	capacity.add_child(feedback)
	_label(feedback, 15, PAPER)
	feedback.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	feedback.max_lines_visible = 2
	feedback.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	capacity.draw.connect(_draw_capacity)
	frame.add_child(report)
	report.add_theme_stylebox_override("panel", _plate(Color("191411"), BRASS))
	report.hide()
	report.add_child(report_title)
	_label(report_title, 21, GOLD)
	report_title.text = "Bag space"
	_place(report_title, 18, 10, 472, 32)
	report.add_child(report_body)
	report_body.add_theme_font_size_override("normal_font_size", 17)
	report_body.add_theme_color_override("default_color", PAPER)
	report_body.focus_mode = Control.FOCUS_ALL
	report_body.selection_enabled = true
	report_body.scroll_active = true
	report_body.bbcode_enabled = false
	report.draw.connect(_draw_packs)


func _toggle_capacity() -> void:
	report.visible = not report.visible
	bag_guide.hide()
	_navigation(false)
	capacity.grab_focus()


func _draw_landscape() -> void:
	if page != "quests":
		return
	var area := panorama.size
	var top := Color("08131f22")
	var bottom := Color("08131fee")
	panorama.draw_polygon(
		PackedVector2Array([Vector2.ZERO, Vector2(area.x, 0), area, Vector2(0, area.y)]),
		PackedColorArray([top, top, bottom, bottom])
	)
	var story: Dictionary = items.get(selection, {})
	if not story.get("completion_reward") or story.get("offer"):
		return
	var steps := str(story.get("progress", "")).split("/", false)
	if steps.size() != 2:
		return
	var total := steps[1].to_int()
	var complete := steps[0].to_int()
	var width := area.x - 122.
	if total < 1 or total * 6 > width or complete < 0 or complete > total:
		return
	var pitch := width / total
	for i in total:
		var segment := Rect2(106 + i * pitch, area.y - 6, pitch - 3., 4)
		panorama.draw_rect(segment, GOLD if i < complete else Color("465463"))


func _draw_capacity() -> void:
	var pack: Dictionary = state.get("storage", {}).get("packs", {}).get("company", {})
	if pack:
		_meter(capacity, Rect2(12, 30, 64, 6), pack)
	var x := capacity.size.x - 17.
	var dy := 4. if report.visible else -4.
	capacity.draw_polyline(PackedVector2Array([Vector2(x - 5, 22 + dy), Vector2(x, 22 - dy), Vector2(x + 5, 22 + dy)]), GOLD, 2., true)


func _meter(target: Control, rect: Rect2, pack: Dictionary) -> void:
	target.draw_rect(rect, Color("394b59"))
	rect.size.x *= clampf(float(pack.used) / maxf(1., pack.capacity), 0., 1.)
	if rect.size.x > 0.:
		target.draw_rect(rect, Color("ee9769") if pack.used >= pack.capacity else Color("74cfba"))


func _draw_packs() -> void:
	var storage: Dictionary = state.get("storage", {})
	var packs: Dictionary = storage.get("packs", {})
	var font := report.get_theme_default_font()
	var y := 72.
	for hero in [{"hero_id": "company", "name": "Company bag"}] + _array("party"):
		var pack: Dictionary = packs.get(hero.hero_id, {})
		if not pack:
			continue
		var rule := "Shared"
		if hero.hero_id != "company":
			rule = str(pack.get("filter", "any")).capitalize()
			for choice in storage.get("filters", []):
				if choice.id == pack.get("filter"):
					rule = choice.name
					break
		report.draw_string(font, Vector2(20, y), hero.name, HORIZONTAL_ALIGNMENT_LEFT, 211, 18, PAPER)
		report.draw_string(font, Vector2(236, y), rule, HORIZONTAL_ALIGNMENT_LEFT, 140, 16, MUTED)
		var used := "%d / %d" % [pack.used, pack.capacity]
		report.draw_string(font, Vector2(380, y), used, HORIZONTAL_ALIGNMENT_RIGHT, 106, 17, GOLD)
		_meter(report, Rect2(20, y + 10, 466, 7), pack)
		y += 52.


func _refresh_capacity() -> void:
	capacity.visible = compact_bag
	if not compact_bag:
		return
	var pack: Dictionary = state.get("storage", {}).get("packs", {}).get("company", {})
	var width := frame.size.x - (150 if last_loot.visible else 28)
	_place(capacity, 14, frame.size.y - 58, width, 44)
	_place(feedback, 94, 1, width - 125, 42)
	fill_count.text = "%d/%d" % [pack.used, pack.capacity] if pack else "Bags"
	var message: String = state.get("message", "")
	feedback.text = "Back to items" if report.visible else message.replace("\n", " ") if message else "Bag space and pack filters"
	capacity.accessibility_name = "Back to items" if report.visible else "Bag space  " + fill_count.text + "  " + message
	capacity.tooltip_text = "Back to items" if report.visible else "Show bag space and full message"
	capacity.queue_redraw()
	if not report.visible:
		return
	var rows := 1 if pack else 0
	for hero in _array("party"):
		if state.get("storage", {}).get("packs", {}).has(hero.hero_id):
			rows += 1
	var top := 52 + 52 * rows
	_place(report_body, 20, top, 470, report.size.y - top - 16)
	var parts := PackedStringArray()
	if message:
		parts.append(message)
	if pack.get("next"):
		var offer: Dictionary = pack.next
		parts.append("%s   ·   %d slots   ·   %d gold\nCraft at %s with %s." % [offer.name, offer.capacity, offer.price, offer.station_name, offer.ingredients])
	parts.append("Materials stack separately. Open Bags & vault to change filters or expand a bag.")
	var text := "\n\n".join(parts)
	if report_body.text != text:
		report_body.text = text
		report_body.scroll_to_line(0)
	report.queue_redraw()


func _setup_bag_help() -> void:
	frame.add_child(bag_help)
	_button(bag_help, "?", _toggle_bag_help)
	bag_help.focus_mode = Control.FOCUS_ALL
	bag_help.tooltip_text = "How loot and packs work  [?]"
	bag_help.accessibility_name = "How loot and packs work"
	frame.add_child(bag_guide)
	bag_guide.add_theme_stylebox_override("panel", _plate(Color("191411"), BRASS))
	bag_guide.hide()
	bag_help.hide()
	var topics := [
		["Auto-loot", "Select a fallen enemy or pouch to loot it. Turn Auto-loot off to inspect the items before taking them."],
		["Bag first or Packs first", "Choose where new gear goes. Only active heroes receive drops. Matching packs keep one spare per slot."],
		["Auto-pack", "Move loose spares into matching packs. Locked gear stays put. At camp, reserves with filters can receive gear too."],
		["Sort order", "Change the order beside the item filter. Sorting keeps each item in its bag."],
		["Pack space", "Worn gear and materials use no slots. Open Bags & vault to change filters or buy and craft larger bags."]
	]
	for i in topics.size():
		for j in 2:
			var line := Label.new()
			bag_guide.add_child(line)
			_label(line, 18 if j == 0 else 16, GOLD if j == 0 else PAPER)
			line.text = topics[i][j]
			line.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
			_place(line, 16, 10 + 89 * i + 26 * j, 476, 26 if j == 0 else 62)
	bag_guide.add_child(pack_summary)
	_label(pack_summary, 16, GOLD)
	pack_summary.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	pack_summary.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_place(pack_summary, 12, 451, 484, 51)


func _toggle_bag_help() -> void:
	report.hide()
	bag_guide.visible = not bag_guide.visible
	_navigation(false)
	_pack_summary()


func _pack_summary() -> void:
	if not bag_guide.visible:
		return
	var packs: Dictionary = state.get("storage", {}).get("packs", {})
	var entries := PackedStringArray()
	for hero in state.get("party", []):
		var pack: Dictionary = packs.get(hero.hero_id, {})
		if pack:
			entries.append("%s  %d/%d" % [hero.name, pack.used, pack.capacity])
	pack_summary.text = "    ·    ".join(entries)


func _toggle_navigation() -> void:
	_navigation(not expanded_navigation)
	if compact_bag and expanded_navigation:
		tabs.get_child(0).grab_focus()


func _navigation(expanded: bool) -> void:
	expanded_navigation = expanded
	var section: Array = SECTIONS[0]
	for group in SECTIONS:
		if page in group:
			section = group
			break
	for i in PAGES.size():
		var tab := tabs.get_child(i) as Button
		var id: String = PAGES.keys()[i]
		tab.visible = compact_bag or (id in section) != expanded
		tab.text = "Back to recipe" if id == "craft" and page in ["garden", "shop"] and not notebook.source_trail.is_empty() else PAGES[id]
		if MENU_KEYS.values().has(id):
			var key := String.chr(MENU_KEYS.find_key(id))
			if not action_keys.contains(key):
				tab.tooltip_text = "%s  [%s]" % [tab.text, key]
				if not compact_bag and not expanded and not DisplayServer.is_touchscreen_available() and not OS.has_feature("mobile"):
					tab.text = tab.tooltip_text
			else:
				tab.tooltip_text = ""
		tab.add_theme_stylebox_override("normal", _tab_style(highlight if id == page else resting))
		tab.focus_mode = Control.FOCUS_ALL
	tabs.columns = 4 if compact_bag else PAGES.size() - section.size() if expanded else section.size()
	tabs.visible = not compact_bag or expanded
	bag_help.visible = compact_bag and not expanded
	if compact_bag:
		if expanded:
			bag_guide.hide()
			report.hide()
		bag_help.text = "‹" if bag_guide.visible else "?"
		bag_help.accessibility_name = "Back to items" if bag_guide.visible else "How loot and packs work"
		bag_help.tooltip_text = bag_help.accessibility_name + "  [?]"
		details.visible = not bag_guide.visible and not report.visible
		scroll.visible = details.visible
		filters.hide()
		organize.visible = not expanded
		organize.text = "Done" if organizing else "Organize"
		bag_category.visible = not expanded and not organizing
		sort_mode.visible = bag_category.visible
		for control in [auto_loot, loot_route, auto_pack]:
			control.visible = not expanded and organizing
	more.text = "Back" if expanded else "Menus" if compact_bag else "More"
	var stable_here: bool = page == "shop" and state.get("mount", {}).get("at_vendor", false)
	var mount_preview: bool = page == "party" and not state.get("mount", {}).is_empty()
	shortcut.visible = compact_bag or not expanded and (page in ["bag", "craft"] or stable_here or mount_preview)
	shortcut.disabled = mount_preview and state.get("combat", false)
	if departure_review:
		shortcut.text = "Back to Rescue"
	elif mount_preview:
		shortcut.text = "Leader’s mount"
	else:
		shortcut.text = "Stable" if stable_here else "Bags & vault" if page == "bag" else "Learn to gather"
	_place_navigation()
	_refresh_capacity()


func _place_navigation() -> void:
	var w := frame.size.x
	if compact_bag:
		_place(tabs, 14, 60, w - 28, 96)
		var top := 166. if expanded_navigation else 119.
		_place(scroll, 26, top, 494, details.position.y - top - 9.)
		_place(shortcut, 210, 10, 148, 42)
		_place(more, 364, 10, 98, 42)
		return
	var width := minf(204, w * .24) if shortcut.visible else 0.
	_place(tabs, 20, 65, w - 144 - width, 48)
	_place(shortcut, w - 118 - width, 65, maxf(0, width - 6), 48)
	_place(more, w - 118, 65, 98, 48)


func _review_loot() -> void:
	close_all()
	review_loot.emit()


func close_all() -> void:
	if not visible:
		return
	if page == "equipment":
		equipment.dismiss_panel()
	if picker.visible and picker.body.visible:
		picker._expand(false)
	report.hide()
	contract_review = ""
	hide()
	closed.emit()


func handle_escape() -> void:
	if compact_bag and organizing and not expanded_navigation and not report.visible and not bag_guide.visible:
		_organize()
		return
	if company.menu.is_visible_in_tree():
		company.menu.hide()
		company.options.grab_focus()
		return
	if page == "equipment" and equipment.dismiss_panel():
		return
	if page == "equipment" and departure_item:
		var previous := departure_item
		show_page("bag", "departure")
		if items.has(previous):
			_focus_gear(previous)
		return
	if report.visible:
		_toggle_capacity()
		return
	if contract_review:
		_review_contract("review_contract:")
		return
	if picker.visible and picker.body.visible:
		if not picker.cancel_review():
			picker._expand(false)
		return
	close_all()


func _organize() -> void:
	organizing = not organizing
	_navigation(false)


func _draw_cells() -> void:
	if not compact_bag:
		return
	var count := maxi(3, floori(scroll.size.y / 69.))
	for i in count * 7:
		var at := Vector2(i % 7 * 70, floori(i / 7.) * 69)
		list.draw_style_box(cell_empty, Rect2(at, Vector2(64, 64)))


func _cell_input(event: InputEvent, key: String) -> void:
	if not event is InputEventMouseButton or not event.pressed or not compact_bag or not items.get(key, {}).get("slot"):
		return
	var preview: bool = event.button_index == MOUSE_BUTTON_LEFT and event.is_command_or_control_pressed()
	if not preview and event.button_index != MOUSE_BUTTON_RIGHT:
		return
	get_viewport().set_input_as_handled()
	_select(key)
	if preview and secondary_id == "inspect":
		_perform(true)
	elif not preview and action_id.begins_with("outfit:") and not action.disabled:
		_perform(false)


func _make_cell(row: Button) -> void:
	row.custom_minimum_size = Vector2(64, 64)
	row.size_flags_horizontal = Control.SIZE_SHRINK_BEGIN
	var icon := row.get_child(0) as TextureRect
	icon.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	_place(icon, 5, 5, 54, 54)
	for i in [1, 2]:
		var label := row.get_child(i) as Label
		label.set_anchors_preset(Control.PRESET_TOP_LEFT)
		_place(label, 3, 1 if i == 1 else 35, 56, 27)
		label.add_theme_font_size_override("font_size", 19 if i == 1 else 17)
		label.add_theme_color_override("font_outline_color", Color("07121f"))
		label.add_theme_constant_override("outline_size", 6)
		label.horizontal_alignment = HORIZONTAL_ALIGNMENT_LEFT if i == 1 else HORIZONTAL_ALIGNMENT_RIGHT
	row.add_theme_stylebox_override("normal", _plate(Color("261c15"), BRASS, 5))
	row.get_child(1).draw.connect(_draw_cell_mark.bind(row.get_child(1)))


func _draw_cell_mark(row: Label) -> void:
	var mark: String = row.get_meta("mark", "")
	if not mark:
		return
	var points := PackedVector2Array([Vector2(2, 16), Vector2(10, 3), Vector2(18, 16)])
	if mark == "worn":
		points = PackedVector2Array([Vector2(2, 10), Vector2(8, 16), Vector2(20, 3)])
	row.draw_rect(Rect2(0, 0, 22, 20), Color("150e09ed"))
	if mark == "worn":
		row.draw_polyline(points, GOLD, 3, true)
	else:
		row.draw_colored_polygon(points, Color("94efab"))


func _paint_cell(row: Button, entry: Dictionary, selected: bool, color: Color) -> void:
	var plate := row.get_theme_stylebox("normal") as StyleBoxFlat
	plate.bg_color = Color("544328") if selected else Color("261c15")
	plate.border_color = GOLD if selected else color.darkened(.2) if entry.get("slot") else Color("77583a")
	plate.set_border_width_all(3 if selected else 2)
	var flag := row.get_child(1) as Label
	var amount := row.get_child(2) as Label
	var mark := "worn" if entry.get("equipped") else "upgrade" if equipment.is_upgrade(entry) else ""
	if flag.get_meta("mark", "") != mark:
		flag.set_meta("mark", mark)
		flag.queue_redraw()
	amount.add_theme_color_override("font_color", PAPER)
	amount.text = str(int(entry.quantity)) if entry.get("quantity", 0) > 1 else ""
	if entry.get("locked"):
		amount.text = "L"
		amount.add_theme_color_override("font_color", GOLD)


func _compact_layout(viewport: Vector2) -> void:
	var w := 536
	var portrait := viewport.y > viewport.x
	if portrait:
		frame.scale = Vector2.ONE * minf(viewport.x / (w + 24.), viewport.y / 720.)
	var h := clampi(floori(viewport.y / frame.scale.y) - 30, 690, 1050) if portrait else 690
	var extra_rows := mini(3, floori((h - 690) / 100.))
	var list_height := 217 + extra_rows * 74
	frame.size = Vector2(w, h)
	frame.position = ((viewport - frame.size * frame.scale) * .5).round()
	if not portrait:
		frame.position.x = viewport.x - w - 18
	title.show()
	coins.show()
	_place(title, 15, 9, 65, 43)
	_place(bag_help, 80, 10, 42, 42)
	_place(bag_guide, 14, 110, w - 28, h - 174)
	_place(report, 14, 110, w - 28, h - 174)
	_place(coins, 124, 9, 80, 43)
	_place(close_button, w - 66, 10, 50, 42)
	_place(bag_category, 14, 61, 171, 42)
	_place(sort_mode, 192, 61, 181, 42)
	_place(organize, 380, 61, 142, 42)
	var left := 14
	for button in [auto_loot, loot_route, auto_pack]:
		button.add_theme_font_size_override("font_size", 15)
		_place(button, left, 61, 116, 42)
		left += 122
	_place(details, 14, 128 + list_height, w - 28, h - list_height - 192)
	_place(illustration, 12, 10, 54, 54)
	_place(heading, 78, 1, w - 120, 46)
	_place(subtitle, 78, 45, w - 120, 24)
	_place(lore, 16, 72, w - 60, 93)
	_place(last_loot, w - 130, h - 58, 116, 44)
	_place_actions()
	_navigation(expanded_navigation)
	call_deferred("_reveal_selection")


func _layout() -> void:
	if not visible:
		return
	var viewport := get_viewport().get_visible_rect().size
	grimoire.fit(viewport)
	var tall := viewport.y > viewport.x * (1.10 if page in ["party", "equipment", "craft"] else 1.22)
	frame.scale = Vector2.ONE * (1.82 if tall else 1.0)
	if tall and page in ["party", "craft"]:
		# Near-square tablet screens need space for the selected spell and
		# its details even when the viewport is only slightly taller.
		frame.scale = Vector2.ONE * minf(1.82, viewport.y / 982.)
		call_deferred("_reveal_selection")
	var w := minf(992, viewport.x / frame.scale.x - 28)
	var h := minf(1120 if tall else 646, viewport.y / frame.scale.y - 30)
	var paper := page == "equipment"
	if paper:
		w = 720 if tall else 1172
		h = 1320 if tall else 684
		frame.scale = Vector2.ONE * minf((viewport.x - 28) / w, (viewport.y - 30) / h)
		_place(equipment, 20, 125, w - 40, h - 175)
		equipment.fit(tall)
	for tab in tabs.get_children():
		tab.add_theme_font_size_override("font_size", 14 if tall else 17)
	equipment.visible = paper
	filters.visible = not paper
	scroll.visible = not paper
	details.visible = not paper
	shade.color = Color("03070c36" if compact_bag else "03070ca3")
	heading.add_theme_font_size_override("font_size", 17 if compact_bag else 20)
	subtitle.add_theme_font_size_override("font_size", 15 if compact_bag else 17)
	tracking.visible = page == "quests"
	craft_search.visible = page == "craft"
	coins.visible = page != "craft" or w >= 670
	if craft_search.visible:
		var right := w - (226. if coins.visible else 82.)
		var width := minf(415., right - 224.)
		craft_search.placeholder_text = "Search recipes, trades or ingredients" if width >= 340. else "Search"
		_place(craft_search, right - width, 12, width, 42)
	ornament.visible = page != "bag"
	if compact_bag:
		_compact_layout(viewport)
		return
	for control in [auto_loot, loot_route, auto_pack, sort_mode, organize, bag_category]:
		control.hide()
	_place(tracking, w - 404, 13, 160, 40)
	frame.size = Vector2(w, h)
	frame.position = ((viewport - frame.size * frame.scale) * 0.5).round()
	_place(ornament, 20, 10, 46, 46)
	_place(mailbox, w - 362, 10, 136, 46)
	_place(title, 75, 12, w - (490 if tracking.visible or page == "shop" else 300), 43)
	_place(coins, w - 221, 12, 137, 43)
	_place(close_button, w - 67, 11, 49, 44)
	_navigation(expanded_navigation)
	_place(filters, 20, 125, w - 40 if tall or page == "craft" else 440, 42)
	var list_height := clampf(h - 748, 218, 380) if page in ["craft", "quests", "party"] else 380.0
	_place(scroll, 20, 180, w - 40 if tall else 440, list_height if tall else h - 238)
	if tall:
		_place(details, 20, 194 + list_height, w - 40, h - 252 - list_height)
	else:
		var top := 180 if page == "craft" else 125
		_place(details, 478, top, w - 498, h - top - 58)
	var dw := details.size.x
	var dh := details.size.y
	_place(panorama, 2, 2, dw - 4, 100)
	_place(illustration, 20, 19, 74, 74)
	_place(heading, 108, 9, dw - 122, 56)
	_place(subtitle, 108, 68, dw - 122, 26)
	_place(lore, 22, 112, dw - 40, dh - 201)
	_place_actions()
	notice.add_theme_font_size_override("font_size", 17)
	_place(notice, 20, h - 48, w - 40, 36)
	_place(crafted_button, 20, h - 51, w - 40, 40)
	if page == "party":
		company.fit(self)
	if page == "craft" and notebook.expanded:
		notebook.reveal.call_deferred(self)
	if page == "quests":
		_reveal_selection.call_deferred()


func show_contract(hero_id: String) -> void:
	show_page("roster")
	_filter(1, "roster/" + hero_id)
	call_deferred("_reveal_selection")


func _leader_id() -> String:
	var party := _array("party")
	var leader := int(state.get("leader", 0))
	return party[leader].get("hero_id", "") if leader >= 0 and leader < party.size() else ""


func _contract_focus() -> String:
	if state.get("contract_id"):
		return state.contract_id
	if state.get("camp_contract"):
		return state.camp_contract
	var lead := _leader_id()
	var available := ""
	for job in _array("contracts"):
		if job.get("booked"):
			return job.id
		if job.get("available") and (available.is_empty() or job.id == lead):
			available = job.id
	return available


func _roster_focus() -> String:
	var recruit: String = state.get("recruit_pick", "")
	var lead := _leader_id()
	var saved := ""
	for hero in _array("roster"):
		if not hero.get("checkpoint"):
			continue
		if hero.id == lead:
			return lead
		if hero.get("active") and saved.is_empty():
			saved = hero.id
	return recruit if recruit else saved


func show_recruits(hero_id := "") -> void:
	show_page("roster")
	var target: String = hero_id if hero_id else state.get("visiting", state.get("recruit_pick", picker.recommend(state)))
	_select("roster/" + target)
	if target:
		call_deferred("_reveal_selection")


func show_page(id: String, destination := "") -> void:
	notebook.gather_focus = null
	contract_review = ""
	comparing_reward = false
	var help := id == "guide"
	if help:
		id = "quests"
	if id == "quests" and state.get("first_steps"):
		ordered.emit("guide:seen")
	var powers := id == "powers"
	var spellbook := id == "spellbook"
	var talents := id == "talents"
	if not visible or page != "party":
		party_key = ""
	if powers or spellbook or talents:
		id = "party"
	picker.refresh({}, state)
	if not PAGES.has(id):
		return
	var returning := id == "craft" and destination.is_empty() and not notebook.source_trail.is_empty()
	var visiting_seller := id == "shop" and not destination.is_empty() and destination == notebook.seller
	if not visiting_seller and not returning and (id != "garden" or notebook.seller):
		notebook.source_trail.clear()
	if not visiting_seller:
		notebook.seller = ""
		notebook.supply = ""
	if compact_bag and not departure_review:
		bag_selection = selection
		bag_filter = category
	departure_item = ""
	departure_review = id == "bag" and destination == "departure"
	if not visible or id not in ["bag", "equipment"]:
		pair.clear()
	crafted_id = ""
	bag_guide.hide()
	report.hide()
	company.attach(self, id == "party")
	page = id
	organizing = false
	list.columns = 7 if compact_bag else 3 if page == "roster" else 1
	list.size_flags_horizontal = Control.SIZE_SHRINK_BEGIN if compact_bag else Control.SIZE_EXPAND_FILL
	list.custom_minimum_size = Vector2(484, 207) if compact_bag else Vector2.ZERO
	list.queue_redraw()
	expanded_navigation = false
	show()
	_layout()
	title.text = PAGES[page]
	for old in filters.get_children():
		filters.remove_child(old)
		old.queue_free()
	for name in FILTERS.get(page, []):
		var b := Button.new()
		_button(b, name, _filter.bind(filters.get_child_count()))
		if page in ["party", "bag", "craft", "quests", "shop"]:
			b.focus_mode = Control.FOCUS_ALL
		b.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		if page in ["bag", "craft", "garden", "quests"]:
			b.add_theme_font_size_override("font_size", 15)
		filters.add_child(b)
	var at_station: bool = page == "craft" and state.get("station", "") != ""
	var mission: bool = page == "roster" and state.get("contract_id", "") != ""
	var visit: bool = page == "roster" and state.get("visiting", "") != ""
	if spellbook or talents:
		_filter(2, party_key, spellbook)
	elif page == "party" and not powers:
		_filter(0, party_key)
	elif page == "garden" and destination and _array("angling").any(func(line): return line.id == destination):
		_filter(3, "garden/" + destination)
	elif departure_review:
		_filter(6)
	elif compact_bag and (bag_filter != 0 or not bag_selection.is_empty()):
		_filter(bag_filter, bag_selection)
		if items.has(bag_selection):
			_focus_gear(bag_selection)
	elif compact_bag and destination.is_empty():
		var recovery := Journal.supply_key(self, true)
		_filter(0, recovery)
		if recovery:
			call_deferred("_reveal_selection")
	else:
		_filter(3 if visit else Journal.Tab.GUIDE if help else 1 if at_station or mission or powers else 0)
	if page == "shop" and destination:
		var task := Journal.tracked(state)
		var supply := "shop/" + str(task.get("supply", ""))
		if visiting_seller and items.has("shop/" + notebook.supply):
			_select("shop/" + notebook.supply)
			call_deferred("_reveal_selection")
		elif task.get("action") == "use:" + destination and items.has(supply):
			_select(supply)
			call_deferred("_reveal_selection")
	if at_station and not returning:
		var recipe := planned_recipe if destination and destination == bench_target else ""
		var task := Journal.tracked(state)
		if destination and recipe.is_empty() and task.get("action") == "use:" + destination and task.get("recipe"):
			recipe = "craft/" + str(task.recipe)
		if recipe.is_empty() and state.get("recipe_pin"):
			recipe = "craft/" + state.recipe_pin
		if items.has(recipe):
			_select(recipe)
			call_deferred("_reveal_selection")
	planned_recipe = ""
	bench_target = ""
	if returning:
		notebook.history = notebook.source_trail
		notebook.source_trail = []
		notebook.follow("back", self)


func current_page() -> String:
	if page == "party" and category == 2:
		return "spellbook" if reading_book else "talents"
	return page


func roadmap_selection() -> String:
	if visible and current_page() == "spellbook":
		return items.get(selection, {}).get("hero_id", "")
	return ""


func _inspect_technique(index: int) -> void:
	_filter(2, selection)
	training.inspect_technique(index)


func _choose_member(key: String) -> void:
	if category in [0, 2]:
		_select(key)
	else:
		_filter(0, key)


func _open_grimoire(id: String) -> void:
	if id == "party":
		_filter(0, party_key)
	elif id != current_page():
		_filter(2, party_key, id == "spellbook")


func _filter(index: int, preferred := "", spellbook := false) -> void:
	reading_book = spellbook
	if spellbook:
		book._open(0)
	contract_review = ""
	craft_search.release_focus()
	craft_search.text = ""
	search_terms.clear()
	search_ingredient = ""
	category = index
	if compact_bag:
		bag_category.select(index)
	if page == "party":
		company.menu.hide()
		if index == 0 and preferred.is_empty():
			preferred = party_key
	notebook.history.clear()
	notebook.expanded = ""
	review_ids = ""
	selection = preferred
	if page == "roster" and index == 1 and preferred.is_empty():
		var focus := _contract_focus()
		if focus:
			selection = "roster/" + focus
			call_deferred("_reveal_selection")
	if page == "roster" and index == 0 and preferred.is_empty() and state.get("can_swap") and not _story():
		var focus := _roster_focus()
		if focus:
			selection = "roster/" + focus
			call_deferred("_reveal_selection")
	if page == "shop" and index == 1 and preferred.is_empty():
		var sale := _quest_sale(Journal.tracked(state))
		if sale:
			selection = "shop/" + sale
			call_deferred("_reveal_selection")
	scroll.scroll_vertical = 0
	for i in filters.get_child_count():
		filters.get_child(i).add_theme_stylebox_override(
			"normal", highlight if i == category else resting
		)
	_update()


func _view_crafted() -> void:
	if not crafted_id or state.get("combat", false):
		return
	var key := "bag/" + crafted_id
	show_page("bag")
	_focus_gear(key)


func refresh(data: Dictionary) -> void:
	if visible and page == "craft":
		if data.get("message") != state.get("message") or data.get("world"):
			crafted_id = ""
		for event in data.get("events", []):
			if event.get("kind") == "craft":
				crafted_id = event.get("gear_id", "")
	state = data
	if visible and page == "party":
		shortcut.disabled = data.get("combat", false)
	if data.get("storage"):
		var saved := SORT_KEYS.find(data.storage.get("bag_order", ""))
		sort_order = saved if saved >= 0 else SORT_KEYS.find("auto")
		sort_mode.text = SORT_LABELS[sort_order]
	if data.get("world") and data.world.get("sites"):
		trails.cards = data.world.get("trails", [])
		notebook.notes = data.world.get("material_notes", {})
		notebook.gear = data.world.get("recipe_gear", {})
		for site in data.world.sites:
			site_names[site.id] = site.name
			if site.get("resource", false):
				search_areas[site.id] = site.get("search_area", "")
			else:
				journal_sites[site.id] = Vector2(site.x, site.z)
	if visible:
		# An equip can remove the selected piece from Better, Packs or Worn.
		# Follow the server's confirmed change before the list picks another row.
		if page == "bag" and category and not (departure_review and category == 6) and items.get(selection, {}).get("slot"):
			var old: Dictionary = items[selection]
			for item in _array("inventory"):
				if item.id == old.id and item.equipped != old.equipped and not _include(item):
					_focus_gear(selection, true)
					return
		_update()


func _array(key: String) -> Array:
	var entries = state.get(key)
	return entries if entries is Array else []


func _story() -> Dictionary:
	var story = state.get("story")
	return story if story and story.get("id", "") else {}


func archive_selection() -> String:
	if visible and page == "quests" and category == Journal.Tab.DONE:
		return items.get(selection, {}).get("archive", "")
	return ""


func _journal() -> Array:
	var rows := _array("quests")
	if category in [Journal.Tab.ACTIVE, Journal.Tab.ALL]:
		rows = Journal.with_pending_errands(rows, _array("roster"))
	if category in [Journal.Tab.BONDS, Journal.Tab.DONE]:
		rows = rows + _array("away_bonds")
	var quests := Journal.ordered(rows, state.get("level", 1))
	if category == Journal.Tab.DONE:
		quests = Journal.finished_stories(_array("roster")) + quests
	if category == Journal.Tab.DONE and state.get("recent"):
		quests = [Journal.rewards(state.recent)] + quests
	if category == Journal.Tab.BONDS:
		return quests.filter(func(q): return q.has("companion"))
	var entry: Dictionary = {}
	if state.get("frontier") and state.frontier.get("name", ""):
		entry = state.frontier.duplicate()
		if entry.get("next_expedition"):
			entry.done = false
		entry.merge({"ready": false, "id": "confluence", "expedition": true})
	if category == Journal.Tab.RESCUE:
		return [entry] if entry else []
	if entry and entry.active:
		return [entry] + quests
	var story := _story()
	if story:
		var current := story.duplicate()
		current.merge({"ready": false, "done": false, "prologue": true})
		return [current] + quests
	if entry and (entry.available or entry.done):
		return [entry] + quests
	return quests


func show_find(id: String) -> void:
	if id not in finds.recent or state.get("combat", false):
		return
	show_page("bag")
	_focus_gear("bag/" + id)


func _focus_gear(key: String, reset_filter := false) -> void:
	if reset_filter or not items.has(key):
		_filter(0, key)
	if items.has(key):
		_select(key)
		call_deferred("_reveal_selection")


func _compare() -> void:
	if page == "bag" and compare.visible and pair.has(selection):
		_focus_gear(pair[selection])


func _gear_actions(item: Dictionary, lines: PackedStringArray) -> bool:
	var caption := "Equip"
	var wearer: String = item.get("owner_id", "")
	if item.equipped:
		caption = "Unequip"
		if item.get("owner_name"):
			subtitle.text = "%s   ·   %s   ·   On %s" % [
				str(item.rarity).capitalize(), str(item.slot).capitalize(), item.owner_name
			]
	elif not item.get("requirement"):
		for hero in _array("party"):
			if hero.role == item.role:
				caption = "Equip " + hero.name
				wearer = hero.hero_id
				break
	var command := Equipment.fitting_order(item, wearer)
	_action(command, caption, not command.is_empty() and (item.equipped or not item.get("requirement")))
	# Remember only the two IDs. Recheck the live slot and eligibility on
	# every refresh, including after a swap, sale or change of party.
	if item.get("change") and not item.equipped:
		var worn := _equipment(item.role, item.slot)
		if worn:
			var key: String = "bag/" + worn.id
			if pair.get(selection) != key:
				pair.clear()
				pair[selection] = key
				pair[key] = selection
			compare.text = "View worn"
			return true
	elif item.equipped and pair.has(selection):
		for peer in _array("inventory"):
			if (
				"bag/" + peer.id == pair[selection] and peer.get("change")
				and peer.slot == item.slot and peer.role == item.role and not peer.equipped
			):
				lines.append("If you switch to " + peer.name)
				lines.append(Equipment.change_summary(peer))
				compare.text = "View other"
				return true
	return false


func _toggle_loot() -> void:
	ordered.emit("loot-auto:off" if state.get("auto_loot", false) else "loot-auto:on")


func _toggle_route() -> void:
	var active: bool = state.storage.get("route_loot", false)
	ordered.emit("bag:route:off" if active else "bag:route:on")


func _sort() -> void:
	selection = ""
	sort_order = (sort_order + 1) % SORT_KEYS.size()
	sort_mode.text = SORT_LABELS[sort_order]
	ordered.emit("bag-order:" + SORT_KEYS[sort_order])
	scroll.scroll_vertical = 0
	_update()


# A stack stays available to every recipe. Its shelf follows the active
# hero's chosen crafts, then whichever trade uses it in the most patterns.
func _group_supplies() -> void:
	material_uses.clear()
	var demand := {}
	var party := _array("party")
	var chosen: Array = party[int(state.leader)].get("primaries", []) if party else []
	for recipe in _array("recipes"):
		if not recipe.get("needs"):
			continue
		var trade: String = recipe.profession
		for id in recipe.needs:
			if not demand.has(id):
				demand[id] = {}
			var counts: Dictionary = demand[id]
			counts[trade] = counts.get(trade, 0) + 1
			var current: String = material_uses.get(id, trade)
			if (trade in chosen) != (current in chosen):
				material_uses[id] = trade if trade in chosen else current
			elif counts[trade] > counts[current] or (counts[trade] == counts[current] and trade <= current):
				material_uses[id] = trade

	for id in state.get("storage", {}).get("shelves", {}):
		material_uses[id] = state.storage.shelves[id]


func _set_shelf(index: int) -> void:
	if visible and page == "bag" and selection == "bag/" + shelf_item:
		ordered.emit("bag-shelf:%s:%s" % [shelf_item, shelf_options[index]])


func _material_shelf(item: Dictionary, lines: PackedStringArray) -> void:
	# Leave the popup intact across simulation ticks while the player chooses.
	var choices: Array[String] = []
	for recipe in _array("recipes"):
		if recipe.get("needs") and recipe.needs.has(item.id) and recipe.profession not in choices:
			choices.append(recipe.profession)
	if not choices.is_empty():
		_action("recipes", "View recipes")
	if choices.size() < 2:
		return
	choices.sort()
	choices.push_front("auto")
	if choices != shelf_options or shelf_item != item.id:
		shelf.get_popup().hide()
		shelf_item = item.id
		shelf_options = choices
		shelf.clear()
		for trade in choices:
			shelf.add_item("Shelf · " + ("Automatic" if trade == "auto" else trade))
	var saved: String = state.get("storage", {}).get("shelves", {}).get(item.id, "auto")
	var index := maxi(0, choices.find(saved))
	if not shelf.get_popup().visible and index != shelf.selected:
		shelf.select(index)
		_reveal_selection.call_deferred()
	shelf.show()
	lines.append("All trades can use this stack.")


func _group(item: Dictionary) -> String:
	if item.slot:
		var owner: String = item.get("owner_name", item.role)
		var rank := "0" if item.equipped else ("1" if item.get("pack_id") else "2")
		return rank + owner + item.slot
	if item.get("serve"):
		return "3"
	return "4" + material_uses.get(item.id, "Supplies")


func _before(a: Dictionary, b: Dictionary) -> bool:
	var mode: String = SORT_KEYS[sort_order]
	if mode == "stacks":
		# Single-unit supplies stay with stacks, ahead of unique equipment.
		if (a.slot == "") != (b.slot == ""):
			return not a.slot
		if a.quantity != b.quantity:
			return a.quantity > b.quantity
	if mode == "auto":
		var group_a := _group(a)
		var group_b := _group(b)
		if group_a != group_b:
			return group_a < group_b
		if a.quantity != b.quantity:
			return a.quantity > b.quantity
	if mode == "rarity" and a.rarity != b.rarity:
		return RARITY.keys().find(a.rarity) > RARITY.keys().find(b.rarity)
	if mode == "value":
		var total_a: int = a.quantity * a.value
		var total_b: int = b.quantity * b.value
		if total_a != total_b:
			return total_a > total_b
	return a.name.naturalnocasecmp_to(b.name) < 0


func _pattern_before(a: Dictionary, b: Dictionary) -> bool:
	if a.get("learned", false) != b.get("learned", false):
		return a.get("learned", false)
	if a.level != b.level:
		return a.level < b.level
	return a.name.naturalnocasecmp_to(b.name) < 0


func _source() -> Array:
	if page == "party" and category in [1, 3, 4]:
		var entries := Difficulty.options(state) if category == 3 else _array("skills")
		if category == 4:
			return GUIDE.boons(_array("benefits"), _array("blessings"))
		return entries
	match page:
		"quests":
			return Journal.entries(self)
		"garden":
			return _array(["seeds", "crops", "fieldwork", "angling", "channels", "seams"][category])
		"craft":
			if category in [0, 1]:
				var recipes := _array("recipes")
				return finds.lessons_first(notebook.starters(recipes, state) if category == 0 else recipes, category == 1)
			if category == 7:
				var patterns := _array("recipes").filter(func(r): return r.get("pattern", false))
				patterns.sort_custom(_pattern_before)
				return patterns
			return _array({2: "professions", 6: "kits"}.get(category, "recipes"))
		"shop":
			return _array(["shop", "inventory", "inventory", "orders", "works", "tools"][category])
	var key := "contracts" if page == "roster" and category == 1 else page
	var records := _array("inventory" if key == "bag" else key)
	if page == "bag" and not sort_order:
		return finds.newest_first(records)
	if page == "bag" and sort_order:
		if SORT_KEYS[sort_order] in ["auto", "stacks"]:
			_group_supplies()
		records = records.duplicate()
		records.sort_custom(_before)
	return records


func _include(record: Dictionary) -> bool:
	match page:
		"bag":
			return equipment.bag_filter(record, category)
		"shop":
			if category in [1, 2]:
				return (
					not (record.get("serve") or record.get("owner_id"))
					and not record.get("pack_id")
					and not record.equipped
					and (category == 1 or record.id in _array("surplus"))
				)
		"quests":
			if category == Journal.Tab.DONE:
				return record.done
			if category == Journal.Tab.ACTIVE:
				return not record.done and not record.get("offer") and (not record.get("expedition") or record.get("accepted"))
			if category == Journal.Tab.OFFERS:
				return record.get("offer", false) and not record.done
		"craft":
			return (
				(category != 1 or Exchange.here(state, record))
				and _matches_craft(record)
				and (category != 3 or record.level >= 5)
				and (category != 4 or record.get("stocked", false))
				and (category != 5 or record.has("project"))
			)
	return true


func _select(key: String) -> void:
	contract_review = ""
	if items.has(key):
		reading_story = ""
		selection = key
		notebook.history.clear()
		notebook.expanded = ""
		review_ids = ""
		_update()
		lore.get_v_scroll_bar().set_deferred("value", 0.)


func _update() -> void:
	if state.is_empty():
		return
	grimoire.visible = page == "party"
	frame.visible = not grimoire.visible
	mailbox.visible = page == "shop" and state.get("storage", {}).get("mailbox", false)
	coins.text = ("%dg" if compact_bag and state.gold >= 1000 else "%d gold") % state.gold
	tracking.text = "Tracking off" if state.get("hide_objective") else "Tracking on"
	notice.text = state.message
	if crafted_id and (state.get("combat", false) or not _array("inventory").any(func(item): return item.id == crafted_id and item.get("slot", "") != "")):
		crafted_id = ""
	crafted_button.visible = page == "craft" and not crafted_id.is_empty()
	last_loot.visible = compact_bag and not finds.last_loot.is_empty()
	_refresh_capacity()
	notice.visible = not compact_bag and not crafted_button.visible
	if crafted_button.visible:
		crafted_button.text = "View in Bags   ·   " + state.message
		crafted_button.tooltip_text = state.message
	_pack_summary()
	var automatic: bool = state.get("auto_loot", false)
	auto_loot.text = "Auto-loot: On" if automatic else "Auto-loot: Off"
	auto_loot.add_theme_stylebox_override("normal", highlight if automatic else resting)
	loot_route.disabled = state.get("combat", false) or not state.get("storage")
	auto_pack.disabled = true
	if page == "bag" and state.get("storage"):
		loot_route.text = "Packs first" if state.storage.get("route_loot", false) else "Bag first"
		var pack: Dictionary = state.storage.packs.company
		auto_pack.disabled = loot_route.disabled or pack.used == 0
	notice.tooltip_text = notice.text
	if page == "equipment":
		equipment.refresh(state)
		return
	company.visible = page == "party" and category != 2
	book.visible = current_page() == "spellbook"
	training.visible = current_page() == "talents"
	garden.visible = page == "garden" and category >= 3
	lore.visible = not training.visible and not book.visible and not garden.visible
	items.clear()
	if page == "quests":
		route_id = Journal.route_id(state)
	for record in _source():
		if _include(record):
			var key := page + "/" + str(record.get("plot", record.get("id", record.name)))
			items[key] = record
	if not items.has(selection):
		selection = "" if items.is_empty() or (page == "shop" and category == 1) else items.keys()[0]
		if page == "party" and category == 3:
			for key in items:
				if items[key].active:
					selection = key
		elif page == "party" and category != 4:
			for key in items:
				var item: Dictionary = items[key]
				if item.get("owner", int(item.id)) == state.leader and item.get("learned", true):
					selection = key
					break
		if page == "party" and category == 1:
			call_deferred("_reveal_selection")
		if page == "roster" and _story() and items.has("roster/" + _story().id):
			selection = "roster/" + _story().id
		if page == "quests" and category not in [Journal.Tab.DONE, Journal.Tab.GUIDE, Journal.Tab.TRAILS]:
			selection = Journal.preferred(items, route_id, state.get("pinned", ""))
			call_deferred("_reveal_selection")
	if page == "party":
		var members := {}
		for member in _array("party"):
			members["party/" + str(member.id)] = member
		if category in [0, 2]:
			party_key = selection
		if not members.has(party_key):
			party_key = "party/" + str(state.leader)
		grimoire.refresh(members, party_key, current_page())
		company.refresh(self)
	for key in rows.keys():
		if not items.has(key):
			list.remove_child(rows[key])
			rows[key].queue_free()
			rows.erase(key)
	var index := 0
	var task := Journal.tracked(state) if page in ["shop", "craft"] else {}
	var stock := {}
	if page == "craft":
		for item in _array("inventory"):
			if not item.get("slot") and item.get("id"):
				stock[item.id] = item.get("quantity", 0)
	for key in items:
		var entry: Dictionary = items[key]
		if not rows.has(key):
			rows[key] = _row(list, _select.bind(key), page == "roster")
			if compact_bag:
				_make_cell(rows[key])
				rows[key].gui_input.connect(_cell_input.bind(key))
			if page in ["bag", "quests", "craft", "shop"]:
				rows[key].focus_mode = Control.FOCUS_ALL
		var row: Button = rows[key]
		if row.get_index() != index:
			list.move_child(row, index)
		if page == "party":
			company.decorate(row, key == selection)
		elif not compact_bag:
			row.add_theme_stylebox_override("normal", highlight if key == selection else resting)
		var art := _art(entry)
		var caption := _subtitle(entry, task)
		if page == "bag":
			if SORT_KEYS[sort_order] == "value":
				caption = "%d gold    ·    %s" % [entry.quantity * entry.value, caption]
			elif SORT_KEYS[sort_order] in ["auto", "stacks"] and not entry.slot and not entry.get("serve"):
				caption = "Stack ×%d    ·    %s" % [entry.quantity, material_uses.get(entry.id, "Supplies")]
		if page == "party" and category == 1:
			caption = GUIDE.binding(entry, state.skills, action_keys) + caption
		var color := _color(entry)
		if page == "craft" and entry.get("skill_required"):
			color = Color(Exchange.SKILL_COLORS.get(entry.get("difficulty"), "eee5d0"))
		row.get_child(0).texture = art
		var title: String = entry.name
		if page == "quests" and entry.get("level", 0) > 0:
			title = Journal.ranked_name(entry)
			color = Journal.level_color(entry.level, state.level)
		if compact_bag:
			_paint_cell(row, entry, key == selection, color)
		else:
			row.get_child(1).text = title
			row.get_child(1).add_theme_color_override("font_color", color)
			row.get_child(2).text = caption
		if page == "craft" and category in [0, 1, 4] and not entry.get("reserved") and notebook.gear.has(entry.get("output")):
			var piece: Dictionary = notebook.gear[entry.output]
			var wearer: String = state.get("craft_wearers", {}).get(piece.fit, "")
			if wearer:
				row.get_child(2).text = "%s  ·  Lv %d  ·  Fits %s" % [entry.profession, entry.level, wearer]
		if page == "quests":
			Journal.decorate(self, row, entry)
		if page == "roster":
			Roster.roster_row(self, row, entry, category)
		if page == "party" and category == 4:
			GUIDE.read_boon(row, entry)
		# The selected piece already has a full comparison. Keep its details unobstructed.
		var hint := notebook.supply_hint(row, entry, stock) if page == "craft" else ""
		var recipe_bill := not hint.is_empty()
		if not recipe_bill:
			hint = _hint(entry)
		if compact_bag and entry.get("slot"):
			hint += "\nRight-click to equip or remove   ·   Ctrl/Cmd-click to inspect"
		row.accessibility_name = title
		row.accessibility_description = hint
		var showing_detail: bool = key == selection and (page == "quests" or (page == "bag" and entry.get("slot")))
		if recipe_bill or row.recipe_hint:
			row.set_recipe_hint(frame, title + "\n" + hint if recipe_bill else "")
		row.tooltip_text = "" if showing_detail or recipe_bill else title + "\n" + hint
		row.refresh_hint()
		if key == selection:
			heading.text = title
			heading.tooltip_text = heading.text
			heading.add_theme_color_override("font_color", color)
			illustration.texture = art
			subtitle.text = Journal.heading(self, entry, caption) if page == "quests" else caption
			if page == "quests" and entry.get("offer") and entry.get("local") and entry.id != route_id:
				var tracked := Journal.tracked(state)
				if tracked.get("name"):
					notice.text = "Currently tracking   ·   " + tracked.name
			_detail(entry)
		index += 1
	if selection.is_empty():
		shelf.hide()
		compare.hide()
		picker.refresh({}, state)
		panorama.hide()
		heading.tooltip_text = ""
		heading.add_theme_color_override("font_color", PAPER)
		heading.text = "No entries"
		illustration.texture = ART.bag
		subtitle.text = ""
		var message := "Nothing here yet. Explore the Vale or change the filter."
		if page == "garden":
			message = "Choose a seed near an open plot to start a crop."
		if page == "quests" and category == Journal.Tab.ACTIVE:
			heading.text = "No active quests"
			message = "Open Offers to find a quest, then speak to its giver in person."
		if page == "quests" and category == Journal.Tab.OFFERS:
			heading.text = "No open offers"
			message = "Finish an active quest or visit another region to find more work."
		if page == "quests" and category == Journal.Tab.BONDS:
			heading.text = "Homeland bonds"
			message = (
				"Finish a homeland story and bring its hero to the Vale. Their council choice "
				+ "opens a personal quest. Keep them in the party to advance it."
			)
		if page == "bag" and category == 5:
			message = "Inspect a piece of gear and choose Lock to protect it from sale and salvage."
		if page == "bag" and category == 6:
			message = "No clear upgrades. This filter shows net gains without any stat losses."
		if page == "shop" and category == 2:
			message = "No surplus gear. " + KEPT
			review_ids = ""
		if page == "craft" and category == 4:
			message = "Gather the ingredients for a recipe to see it here."
		if page == "craft" and category == 1 and not state.get("station", ""):
			message = "Visit a crafting station or browse all recipes."
		if page == "craft" and not search_terms.is_empty():
			heading.text = "No matches"
			message = "Try a shorter name or switch tabs to clear the search."
		_action("", "")
		secondary_id = ""
		secondary.hide()
		chapter.hide()
		if page == "shop":
			message = Exchange.empty_shop(self, message)
		_place_actions()
		_set_text(message)


func _reveal_selection() -> void:
	await get_tree().process_frame  # Wait for the filtered rows to move before scrolling.
	if rows.has(selection):
		_show_row(rows[selection])


func _show_row(row: Control) -> void:
	var top := floori(row.position.y)
	var bottom := ceili(row.position.y + row.size.y - scroll.size.y)
	scroll.scroll_vertical = clampi(scroll.scroll_vertical, mini(top, bottom), top)


func _quest_prize(piece: Dictionary) -> String:
	var icon := HUD.RELICS.gear_icon(piece, ART.get(piece.icon, ART.bag))
	var color: String = RARITY.get(piece.rarity, "eee5d0")
	var material := "  ·  " + str(piece.armor_type) if piece.get("armor_type") else ""
	var affix := "Choose " + " or ".join(piece.affixes) if piece.get("affixes") else "Random affix"
	if piece.get("comparisons") and piece.get("affixes"):
		affix = "Choose one\nCompared with current gear"
		for option in piece.affixes:
			var change := str(piece.comparisons.get(option, "")).replace("[", "[lb]")
			affix += "\n[color=#f3ce87]%s[/color]   %s" % [option, change]
	return (
		"[img=30x30]%s[/img]  [color=#%s]%s[/color]%s\n"
		+ "[color=#a8cbe1]%s   ·   Requires level %d   ·   %s[/color]"
	) % [icon.resource_path, color, piece.name, material, str(piece.wearer).replace("[", "[lb]"), piece.minimum, affix]


func _quest_icon(e: Dictionary) -> Texture2D:
	if e.get("paused_story"):
		return HUD.portrait(e.paused_story, ART.charm)
	if e.get("archive"):
		return HUD.portrait(e.archive, ART.charm)
	if e.has("trail"):
		return HUD.portrait(e.trail.id, ART.charm)
	if e.get("help"):
		return ART.get(e.icon, HUD.ICONS.get(e.icon, HUD.COMPASS_ICON))
	if e.has("companion"):
		return HUD.portrait(e.companion, ART.charm)
	return ART.get(e.get("icon", ""), HUD.ICONS.get(e.get("icon", ""), HUD.COMPASS_ICON))


func _quest_caption(e: Dictionary) -> String:
	if e.get("completion_reward"):
		return "Story   ·   " + Journal.story_progress(e)
	if e.get("prologue") and state.get("fellow", {}).get("active"):
		return "Guide quest   ·   " + str(e.progress)
	if e.get("prologue") and state.get("visiting"):
		return "Homeland visit"
	if e.get("help"):
		return e.caption
	return (
		"Expedition   ·   " + str(e.progress)
		if e.get("expedition", false)
		else (
			("Contract" if state.get("contract_id", "") else "Hero story")
			if e.get("prologue", false)
			else Journal.caption(e)
		)
	)


func _party_art(e: Dictionary) -> Texture2D:
	if category == 3:
		return ART.charm if e.id == "tempest" else HUD.COMPASS_ICON
	if category in [1, 4]:
		return ART.get(e.icon, HUD.ICONS.get(e.icon, ART.bag))
	return HUD.portrait(e.get("hero_id", ""), HUD.CRESTS[int(e.id) % 3])


func _art(e: Dictionary) -> Texture2D:
	if page == "party":
		return _party_art(e)
	if page == "roster" or e.get("prologue", false):
		return HUD.portrait(e.id, ART.charm)
	if page == "quests":
		return _quest_icon(e)
	if page == "craft" or (page in ["shop", "garden"] and category >= 3):
		var fallback := ART.get(e.get("icon", ""), ART.gem) as Texture2D
		if page == "craft" and not e.get("reserved") and notebook.gear.has(e.get("output")):
			var piece: Dictionary = notebook.gear[e.output]
			if piece.slot in ["main_hand", "off_hand"]:
				for member in _array("party"):
					if member.role == piece.role:
						var signature: String = HUD.RELICS.SIGNATURES.get(member.get("class_name", ""), "")
						return HUD.RELICS.fitted_icon(piece.slot, member.get("starter_prop", ""), signature, fallback)
				return fallback
			if piece.slot in ["body", "charm"]:
				return HUD.RELICS.gear_icon(piece, fallback)
			return equipment.emblem(piece.slot)
		if e.get("patron_slot"):
			return equipment.emblem(e.patron_slot)
		return HUD.RELICS.supply_icon(e.get("output", e.get("id", "")), fallback)
	if e.get("slot", "") == "off_hand":
		return HUD.RELICS.gear_icon(e, equipment.emblem(e.slot))
	if e.get("slot", "") and e.slot not in ["body", "main_hand", "charm"]:
		return equipment.emblem(e.slot)
	return HUD.RELICS.gear_icon(e, ART.get(e.get("icon", ""), ART.bag))


func _quest_sale(task: Dictionary) -> String:
	var destination := str(task.get("action", "")).trim_prefix("use:")
	if task.get("sale") and state.get("vendor") and Journal.nearby(state, destination):
		return task.get("sale", "")
	return ""


func _subtitle(e: Dictionary, task: Dictionary = {}) -> String:
	match page:
		"party":
			return GUIDE.subtitle(e, state.level, category)
		"quests":
			return _quest_caption(e)
		"craft":
			if e.has("station") and task.get("recipe") == e.id:
				if e.get("skill_required"):
					return "Tracked   ·   " + Exchange.caption(e, category)
				return "Tracked quest   ·   %s Lv %d" % [e.profession, e.level]
			return Exchange.caption(e, category)
		"shop":
			if category == 1 and _quest_sale(task) == e.id:
				return "%d gold   ·   Sell for quest" % e.value
			if category == 0 and task.get("supply") == e.id:
				return "%d gold   ·   Tracked quest" % e.value
			return (
				e.progress
				if category >= 3
				else (
					"Protected · Locked"
					if e.get("locked")
					else "%d gold    ·    %s" % [e.value, ["Buy", "Sell one", "Surplus"][category]]
				)
			)
	return _goods_subtitle(e)


func _goods_subtitle(e: Dictionary) -> String:
	if page == "roster":
		if category == 1:
			if e.get("booked", false):
				return "Accepted   ·   Tier %d" % e.tier
			return "Tier %d   ·   %d cleared" % [e.tier, e.clears]
		return (
			e.homeland
			if category == 3
			else "Lv %d   ·   %s   ·   %s" % [e.story_level, e.title, e.role]
		)
	if page == "garden":
		if category >= 2:
			return e.status
		if category == 0:
			return (
				"Farming Lv %d    ·    %s"
				% [e.level, "Unlimited" if e.quantity < 0 else "%d in bag" % e.quantity]
			)
		return (
			str(site_names.get(e.plot, str(e.plot).capitalize()))
			+ "   ·   "
			+ ("Ready to harvest" if e.ripe else "%d s remaining" % ceili(e.remaining))
		)
	var status := ""
	if e.get("locked"):
		status = "Locked · "
	elif equipment.is_upgrade(e):
		status = "Upgrade · "
	elif equipment.is_tradeoff(e):
		status = "Trade-off · "
	return status + _carry_status(e)


func _hint(e: Dictionary) -> String:
	if e.get("slot", ""):
		var tip := PackedStringArray()
		tip.append(
			(
				"Lv %d  ·  %s  ·  %s  ·  %s"
				% [e.level, str(e.rarity).capitalize(), e.role, str(e.slot).capitalize()]
			)
		)
		var stats := Equipment.base_stats(e)
		if stats:
			tip.append("   ·   ".join(stats))
		if e.get("combat_effect"):
			tip.append(e.combat_effect)
		if e.get("attributes"):
			tip.append(e.attributes)
		if e.get("requirement"):
			tip.append(e.requirement)
		elif e.get("change") and not e.equipped:
			tip.append(Equipment.change_summary(e, false))
		if e.get("attribute_hint"):
			tip.append(e.attribute_hint)
		if e.get("modifiers"):
			tip.append(e.modifiers)
		if e.get("locked"):
			tip.append("Locked against sale and salvage")
		return "\n".join(tip)
	return e.get("description", e.get("ingredients", _subtitle(e)))


func _action(id: String, caption: String, enabled := true) -> void:
	action_id = id
	action.text = caption
	action.disabled = not enabled
	action.visible = not caption.is_empty()


func _set_text(content: String) -> void:
	if lore.text != content:
		var old := lore.get_v_scroll_bar().value
		lore.text = content
		lore.get_v_scroll_bar().value = old


func _equipment(role: String, slot: String) -> Dictionary:
	for item in _array("inventory"):
		if item.equipped and item.role == role and item.slot == slot:
			return item
	return {}


func _chapter(id: String, caption: String) -> void:
	chapter_id = id
	chapter.disabled = false
	chapter.text = caption
	chapter.show()


func _alternate(id: String, caption: String) -> void:
	secondary_id = id
	secondary.text = caption
	secondary.show()


func _hero(id: String) -> Dictionary:
	for hero in _array("roster"):
		if hero.id == id:
			return hero
	return {}


func _leave_mission() -> void:
	if state.get("visiting", ""):
		_alternate("story:leave", "Back to camp")
	elif state.get("frontier") and state.frontier.active:
		_alternate("frontier:leave", "Back to camp")
	elif state.get("contract_id", ""):
		var owner := str(state.contract_id)
		if page == "roster" and items.get(selection, {}).get("id") != owner:
			_action("bond_hero:" + owner, "View active contract")
		else:
			_alternate("contract:leave", "Abandon contract")
	else:
		var fighting: bool = state.get("combat", false)
		_alternate("story:leave", "Escape combat first" if fighting else "Leave story")
		secondary.disabled = fighting


func _swap_details(e: Dictionary, lines: PackedStringArray) -> void:
	if e.get("reserve_status"):
		lines.append("[color=#f3ce87]Returns with %s   ·   Rest to recover[/color]" % e.reserve_status)
	if e.get("swap") and state.get("can_swap"):
		var plan: Dictionary = e.swap
		if plan.get("blocked"):
			lines.append("[color=#f3ce87]%s[/color]" % plan.blocked)
		var current: Dictionary = state.party[int(plan.slot)]
		var outgoing := Journal.current_bond(_array("quests"), current.hero_id)
		if outgoing and not outgoing.get("offer") and not plan.get("blocked"):
			lines.append("[color=#f3ce87]Replacing %s pauses %s. Progress is saved.[/color]" % [current.name, outgoing.name])
		var lead := "   ·   Takes command" if int(plan.slot) == int(state.leader) else ""
		lines.append("[color=#f3ce87]As %s   ·   Replaces %s%s[/color]" % [e.title, current.name, lead])
		lines.append("HP %d → %d   ·   Power %d → %d   ·   Armor %d → %d" % [current.max_hp, plan.max_hp, current.power, plan.power, current.armor, plan.armor])
		var gear := "Starter gear" if not plan.worn else "%d equipped" % plan.worn
		lines.append("%s   ·   Orders   %s" % [gear, str(plan.orders).capitalize()])


func _review_contract(id: String) -> void:
	contract_review = id.trim_prefix("review_contract:")
	lore.scroll_to_line(0)
	_update()
	secondary.grab_focus()


func _contract_details(e: Dictionary, lines: PackedStringArray) -> void:
	if e.active and _story():
		_story_choices(_story(), lines)
		return
	var hero := _hero(e.id)
	lines.append(
		"[color=#f3ce87]%s   ·   %s[/color]" % [hero.get("homeland", ""), hero.get("name", "")]
	)
	var bring := ""
	if e.get("bring") and hero.get("swap") and state.get("can_swap") and not _story():
		var outgoing: Dictionary = state.party[int(hero.swap.slot)]
		if outgoing.hero_id == e.bring and not hero.swap.get("blocked"):
			bring = "contract:bring:%s:%s" % [e.id, e.bring]
	if contract_review and contract_review == bring:
		lines.append("[color=#8de0b2]%s[/color]" % e.bonus)
		_swap_details(hero, lines)
		lines.append("Your party stays at camp until you depart.")
		_action(bring, "Bring " + hero.name)
		_alternate("review_contract:", "Back")
		return
	contract_review = ""
	lines.append("[color=#f3ce87]Goal[/color]   " + e.objective)
	lines.append("[color=#8de0b2]Reward[/color]   " + e.reward)
	if e.bonus:
		lines.append("[color=#f3ce87]Bonus[/color]   " + e.bonus)
	lines.append(e.description)
	if _story():
		_leave_mission()
		return
	if e.get("booked", false):
		_action("contract:depart:" + e.id, "Depart", e.available)
		_alternate("contract:cancel:" + e.id, "Cancel contract")
		if bring:
			_chapter("review_contract:" + bring, "Review " + hero.name)
	else:
		_action("contract:" + e.id, "Accept contract", e.available)
		if bring:
			_alternate("review_contract:" + bring, "Review " + hero.name)


func _heritage(hero: Dictionary, lines: PackedStringArray) -> void:
	if hero.get("homeland", ""):
		lines.append("[color=#f3ce87]%s[/color]    ·    %s" % [hero.homeland, hero.ancestry])
		lines.append("[color=#d4dedc]" + hero.culture + "[/color]")
	GUIDE.heritage(hero, lines)


func _homeland_details(story: Dictionary, lines: PackedStringArray) -> void:
	FELLOW.describe(state, lines)
	HOUSE.describe(state, lines)
	for hero in _array("roster"):
		if hero.id == story.id:
			_heritage(hero, lines)
			break


func _story_choices(story: Dictionary, lines: PackedStringArray) -> void:
	var main_story: bool = page == "quests" and story.has("completion_reward")
	if main_story and reading_story == "home:" + story.id:
		lines.append("[url=story_homeland][color=#91dbef]‹  Back to objective[/color][/url]")
		Roster.project(state, lines)
		_homeland_details(story, lines)
		Journal.objective_action(self, story)
		_leave_mission()
		return
	if page == "quests" and not state.get("fellow", {}).get("active") and story.get("notes"):
		var expanded: bool = reading_story == story.id
		Journal.story_notes(story.notes, lines, expanded)
		if expanded:
			Journal.objective_action(self, story)
			_leave_mission()
			return
	var guide: Dictionary = state.get("fellow", {})
	var guide_quest: bool = page == "quests" and guide.get("active", false)
	if not main_story and not guide_quest:
		Roster.project(state, lines)
	if main_story:
		notice.text = Journal.story_notice(story, state.message)
	Journal.story_choice(state, story, lines)
	lines.append(story.description)
	Journal.story_task(story, lines)
	if guide_quest:
		for source in guide.get("sources", []):
			if "use:" + source.id != story.action:
				lines.append("[url=guide:track:%s][color=#91dbef]Track %s instead[/color][/url]" % [source.id, source.name])
		if guide.get("reward"):
			lines.append("[color=#8de0b2]Reward[/color]   " + guide.reward)
		if guide.get("mode") == "rush":
			lines.append("Pausing ends this attempt. You can restart at the last stop.")
		if state.get("town_work"):
			lines.append("")
			Roster.project(state, lines)
		Journal.objective_action(self, story)
		var fighting: bool = state.get("combat", false)
		_alternate("story:pause", "Escape combat first" if fighting else "Pause quest")
		secondary.disabled = fighting
		return
	if state.get("contract_id", "") == story.id:
		for contract in _array("contracts"):
			if contract.active:
				lines.append("[color=#8de0b2]Reward[/color]   " + contract.reward)
				if contract.bonus:
					lines.append(contract.bonus)
				break
		lines.append("Abandoning the contract forfeits its reward.")
		Journal.objective_action(self, story)
		_leave_mission()
		return
	if main_story and story.get("reminder_site") and site_names.has(story.reminder_site):
		lines.append("[url=reminder:%s][color=#91dbef]Story help  ·  Show %s on map[/color][/url]" % [story.reminder_site, site_names[story.reminder_site]])
	if story.get("contract_bonus"):
		lines.append("[color=#8de0b2]Contract bonus[/color]   " + story.contract_bonus)
	if story.get("promise"):
		if story.name != story.promise:
			lines.append("[color=#91dbef]Upcoming path[/color]   " + story.promise)
		lines.append("[color=#8de0b2]Path reward[/color]   " + story.path_reward)
	if story.get("practice_trade"):
		Journal.practice_link(self, story.practice_trade, story.id, lines)
	lines.append("You keep your progress if you leave.")
	if main_story:
		lines.append("[url=story_homeland][color=#91dbef]Homeland & side quests  ›[/color][/url]")
	else:
		_homeland_details(story, lines)
	if story.action and not story.action.ends_with(":leave"):
		Journal.objective_action(self, story)
	_leave_mission()


func _hero_details(e: Dictionary, lines: PackedStringArray) -> void:
	var story := _story()
	if story and story.id == e.id:
		_story_choices(story, lines)
		return
	var suggestion := picker.suggested_class(e, state)
	if suggestion:
		lines.append("[color=#91dbef]Open %s slot   ·   Classes  ›  %s[/color]" % [suggestion.role, suggestion.title])
		if e.get("join_preview"):
			_chapter("review_join:" + e.id, "Review joining as " + suggestion.title)
	var paused := Journal.current_bond(_array("away_bonds"), e.id)
	if paused and not story:
		lines.append("[color=#f3ce87]Paused   ·   %s   ·   %s[/color]" % [paused.name, paused.progress])
		if not e.get("join_preview"):
			_chapter("view_bond:" + paused.id, "View paused quest")
	if e.get("bond_offer") and not paused and not story:
		var offer: Dictionary = e.bond_offer
		lines.append("[color=#f3ce87]Bond   ·   %s[/color]" % Journal.ranked_name(offer))
		lines.append("Bring %s to speak to %s." % [e.name, offer.speaker])
	_swap_details(e, lines)
	var checkpoint: Dictionary = e.get("checkpoint", {})
	var guide: Dictionary = e.get("pending_guide", {})
	var solo_guide := str(guide.get("action", "")).begins_with("story:guide:")
	if not story and solo_guide:
		lines.append("[color=#f3ce87]Optional   ·   %s   ·   %s[/color]" % [guide.name, guide.progress])
		lines.append(guide.objective)
	if not story and checkpoint:
		lines.append("[color=#f3ce87]Story saved   ·   " + checkpoint.progress + "[/color]")
		if checkpoint.get("objective", ""):
			lines.append("[color=#91dbef]Next   ·   " + checkpoint.objective + "[/color]")
		lines.append(checkpoint.recap)
	if not story and not e.available:
		var outcome := picker.recruitment(e.role, state.party)
		lines.append("[color=#f3ce87]After the story   ·   " + outcome + "[/color]")
	var bond := Journal.current_bond(_array("quests"), e.id) if e.active and e.get("visit_open") and not story else {}
	if bond:
		lines.append("[color=#f3ce87]Bond   ·   " + Journal.ranked_name(bond) + "[/color]")
		lines.append(bond.objective)
		lines.append(e.description)
	_heritage(e, lines)
	lines.append("[color=#f3ce87]Signature    " + e.signature + "[/color]")
	if not bond:
		lines.append(e.description)
	if story:
		if state.get("contract_id"):
			lines.append("Active contract   ·   " + story.name)
		else:
			lines.append("Leave the current mission to play a story.")
		_leave_mission()
		return
	if e.active:
		lines.append("In your party.")
	elif not e.available:
		if not checkpoint:
			lines.append("Choose a class before starting. Each party can take one Tank, one DPS and one Healer.")
	if not state.get("can_swap", false):
		lines.append("Visit camp or an inn to begin a story or change the party.")
	var label := "Play story" if e.available else "Start recruitment story"
	if e.get("visit_open"):
		lines.append("Open Homelands to visit with your party without replaying the story.")
		label = "Replay story"
	if checkpoint:
		label = "Resume story"
	var story_action := ("story:chapter:" if checkpoint.get("story") or solo_guide else "story:") + str(e.id)
	if bond:
		var caption := "View quest offer" if bond.get("offer") else ("View turn-in" if bond.ready else "Continue quest")
		if checkpoint and state.can_swap and bond.get("offer"):
			_action(story_action, label)
			_alternate("view_bond:" + bond.id, caption)
		else:
			_action("view_bond:" + bond.id, caption)
			_alternate(story_action, label)
			secondary.disabled = not state.can_swap
		return
	if not e.active and e.available and state.can_swap and not e.get("swap", {}).get("blocked"):
		_action("swap:" + e.id, picker.swap_label(e, state.party))
		_alternate(story_action, label)
		return
	_action(story_action, label, state.can_swap)
	if solo_guide:
		_alternate(guide.action, "Resume " + guide.name)
		secondary.disabled = not state.can_swap


func _mastery_details(e: Dictionary, lines: PackedStringArray) -> void:
	var rank: int = e.get("mastery_rank", 0)
	GUIDE.mastery(e, rank, lines)
	if not e.available:
		lines.append("Complete this hero’s story to unlock them.")
	elif rank < 1:
		lines.append("Earn rank 1 to choose a path.")
	elif not state.get("can_swap", false):
		lines.append("Visit camp to choose a path.")
	else:
		lines.append("Switch paths freely at camp.")
		var base: String = "mastery:" + e.id + ":"
		_action(
			base + "valor",
			"Valor chosen" if e.mastery == "valor" else "Choose Valor",
			e.mastery != "valor"
		)
		if e.mastery != "guild":
			_alternate(base + "guild", "Choose Guild")


func _sale_total() -> int:
	var gold := 0
	for e in items.values():
		gold += int(e.value)
	return gold


func _surplus(lines: PackedStringArray) -> void:
	# The server supplies the exact ordered offer and validates it on sale.
	var ids := _array("surplus")
	var offer := ",".join(ids)
	var gold := _sale_total()
	if ids.is_empty() or items.size() != ids.size() or not state.get("vendor", false):
		review_ids = ""
		_action("", "")
		return
	var scrap: String = state.get("reclaim", "")
	if review_ids != offer or review_gold != gold or reclaim != scrap:
		review_ids = ""
		lines.append("Surplus  ·  %d items\n%s" % [ids.size(), KEPT])
		_action("review", "Review sale · %dg" % gold)
		if scrap:
			_alternate("review_scrap", "Review salvage")
		return
	heading.text = "Review salvage" if salvage_review else "Review sale"
	heading.tooltip_text = heading.text
	heading.add_theme_color_override("font_color", GOLD)
	illustration.texture = ART.bag
	subtitle.text = (
		"%d items    ·    %s" % [ids.size(), scrap if salvage_review else "%d gold" % gold]
	)
	lines.clear()
	lines.append("Destroy these items? You receive " + scrap + "." if salvage_review else KEPT)
	var names := PackedStringArray()
	for id in ids:
		var item: Dictionary = items["shop/" + id]
		var name_label := "[color=#%s]%s[/color]" % [RARITY.get(item.rarity, "eee5d0"), item.name]
		names.append(name_label if salvage_review else name_label + "    %d gold" % item.value)
	lines.append("\n".join(names))
	if salvage_review:
		_action("reclaim:" + offer, "Salvage %d items" % ids.size())
	else:
		_action("surplus:" + offer, "Sell for %d gold" % gold)
	_alternate("cancel_review", "Cancel")


func _share_supplies(item: Dictionary) -> void:
	var giver: Dictionary = state.party[int(state.leader)]
	var drink: bool = item.use == "Drink"
	if drink and giver.mana >= giver.max_mana:
		_action("consume:" + item.id, "Mana full", false)
	for option in item.share:
		for ally in state.party:
			if ally.hero_id != option.hero:
				continue
			var order := "consume:%s:%s:%s" % [item.id, giver.hero_id, ally.hero_id]
			var verb := "Bandage" if item.use == "Bandage" else "Give to"
			var current: int = ally.mana if drink else ally.hp
			var limit: int = ally.max_mana if drink else ally.max_hp
			var reason: String = option.get("block", "")
			var label := "%s %s  ·  %d/%d" % [verb, ally.name, current, limit]
			if reason:
				label = "%s  ·  %s" % [ally.name, reason]
			if secondary_id.is_empty():
				_alternate(order, label)
				secondary.disabled = not reason.is_empty()
			else:
				_chapter(order, label)
				chapter.disabled = not reason.is_empty()


func _detail(e: Dictionary) -> void:
	if page != "bag" or e.id != shelf_item:
		shelf.hide()
	var paired := false
	picker.refresh(e if page == "roster" and category == 0 else {}, state)
	var previous_secondary := secondary_id
	var previous_chapter := chapter_id
	action_id = ""
	secondary_id = ""
	chapter_id = ""
	secondary.disabled = false
	var lines := PackedStringArray()
	var hero_page: bool = page == "roster" or e.get("prologue", false) or e.get("expedition", false)
	var landscape = LAND.get(e.get("id", ""))
	panorama.visible = hero_page and landscape != null
	if panorama.visible:
		panorama.texture = landscape
		panorama.queue_redraw()
	var power := page == "party" and category == 1
	lore.add_theme_font_size_override(
		"normal_font_size", 16 if hero_page or e.get("slot") or power else 18
	)
	match page:
		"roster":
			if category == 3:
				Roster.describe(self, e, lines)
			elif category == 2:
				_mastery_details(e, lines)
			elif category == 1:
				_contract_details(e, lines)
			else:
				_hero_details(e, lines)
		"quests":
			var stage := [e.id, e.get("offer", false), e.get("ready", false), e.get("done", false)]
			if stage != journal_stage:
				journal_stage = stage
				comparing_reward = false
				lore.get_v_scroll_bar().value = 0
			if comparing_reward:
				lore.add_theme_font_size_override("normal_font_size", 16)
			Journal.describe(self, e, lines)
		"party":
			if category == 3:
				Difficulty.describe(self, e, lines)
			elif category == 2:
				if reading_book:
					book.refresh(_hero(e.hero_id), state.skills, action_keys)
				else:
					training.refresh(_hero(e.hero_id))
			elif category in [1, 4]:
				GUIDE.detail(e, state, lines)
				if category == 4 and e.get("command"):
					if e.get("reason"):
						lines.append("[color=#e8b978]" + str(e.reason) + "[/color]")
					var verb := "Refresh" if e.seconds > 0 else "Cast"
					_action(e.command, verb + " · " + str(e.source), not e.get("reason"))
			else:
				GUIDE.sheet(e, _hero(e.get("hero_id", "")), _equipment, lines)
		"craft":
			notebook.workshop(self, e, lines)
		"garden":
			garden.describe(self, e, lines)
		_:
			if e.get("slot"):
				equipment.bag_summary(self, e, lines)
			if e.description:
				lines.append(e.description)
			if e.get("serve"):
				var caption := "In combat" if state.combat else "Serve to party"
				_action(e.serve, caption, not state.combat)
			elif page == "shop":
				Exchange.trade(self, e, lines)
			elif e.get("use") and page == "bag":
				var unavailable: String = e.get("use_block", "")
				if state.combat and e.use not in ["Bandage", "Cure poison"] and not e.get("restore_mana", 0) and not e.get("dispel"):
					unavailable = "In combat"
				_action("consume:" + e.id, e.use if unavailable.is_empty() else unavailable, unavailable.is_empty())
				if e.get("share"):
					_share_supplies(e)
			elif e.slot:
				_alternate("inspect", "Inspect gear")
				if e.get("owner_id") and not e.equipped:
					lines.append(
						"Reserved for " + e.get("owner_name", "a hero") + ". Inspect to release."
					)
					_action("", "")
				else:
					paired = _gear_actions(e, lines)
			elif page == "bag":
				subtitle.text = "Stack ×%d    ·    Trade value   %d gold" % [e.quantity, e.value * e.quantity]
				_material_shelf(e, lines)
			else:
				lines.append(
					"Carry   %d\nTrade value   %d gold" % [e.quantity, e.value * e.quantity]
				)
	compare.visible = paired
	if action_id.is_empty():
		action.hide()
	if secondary_id.is_empty():
		secondary.hide()
	elif secondary.has_focus() and previous_secondary != secondary_id and previous_secondary.begins_with("consume:"):
		secondary.release_focus()
	if chapter_id.is_empty():
		chapter.hide()
	elif chapter.has_focus() and previous_chapter != chapter_id:
		chapter.release_focus()
	_place_actions()
	_set_text(
		(
			(
				"\n"
				if compact_bag or chapter.visible or hero_page or e.get("paused_story") or e.get("slot") or e.get("local") or page == "party" and category in [0, 1] or page == "craft" or page == "quests" and comparing_reward
				else "\n\n"
			)
			. join(lines)
		)
	)

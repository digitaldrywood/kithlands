extends Control

const FRAME := preload("res://grimoire.gd")
const GOLD := FRAME.GOLD
const INK := Color("15100ee0")
const CREAM := Color("f6eacf")
const ACTIVE := Color("76231b")
const GUIDE := preload("res://power_guide.gd")
var sections := {}
var overview := Control.new()
var hero := {}
var portrait: Texture2D
var left := Rect2()
var right := Rect2()
var learn := Button.new()
var kit := RichTextLabel.new()
var benefits := RichTextLabel.new()
var options := Button.new()
var routes := GridContainer.new()
var menu := Panel.new()
var inactive := FRAME.plate(Color("1b1715e4"), FRAME.BRASS)
var active := FRAME.plate(ACTIVE, GOLD)
var panel := FRAME.plate(INK, FRAME.BRASS)
var previous_style: StyleBox
var stats := {}
var previous_member := ""
var font: Font


func setup(bag) -> void:
	set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	font = bag.grimoire.nameplate.get_theme_font("font")
	for index in [0, 1, 3, 4]:
		var b := Button.new()
		add_child(b)
		FRAME.button(b, bag.FILTERS.party[index])
		b.pressed.connect(bag._filter.bind(index))
		sections[index] = b
	add_child(overview)
	overview.draw.connect(_draw_hero)
	kit.meta_clicked.connect(_inspect.bind(bag))
	overview.add_child(learn)
	FRAME.button(learn, "View talents")
	learn.add_theme_stylebox_override("normal", active)
	learn.pressed.connect(bag._open_grimoire.bind("talents"))
	for field in [kit, benefits]:
		overview.add_child(field)
		field.bbcode_enabled = true
		field.add_theme_font_size_override("normal_font_size", 17)
		field.add_theme_color_override("default_color", CREAM)
		field.add_theme_constant_override("line_separation", 4)
	add_child(options)
	FRAME.button(options, "Menus")
	options.pressed.connect(func(): menu.visible = not menu.visible)
	add_child(menu)
	menu.add_theme_stylebox_override("panel", FRAME.plate(Color("100e0e"), GOLD))
	menu.add_child(routes)
	menu.hide()
	visibility_changed.connect(menu.hide)
	routes.columns = 2
	routes.add_theme_constant_override("h_separation", 6)
	routes.add_theme_constant_override("v_separation", 6)
	for key in bag.PAGES:
		if key == "party":
			continue
		var b := Button.new()
		routes.add_child(b)
		FRAME.button(b, bag.PAGES[key])
		b.custom_minimum_size.y = 49.
		b.size_flags_horizontal = SIZE_EXPAND_FILL
		b.pressed.connect(bag.show_page.bind(key))
	previous_style = bag.details.get_theme_stylebox("panel")


func attach(bag, enabled: bool) -> void:
	var container: Control = self if enabled else bag.frame
	if bag.shortcut.get_parent() == container:
		return
	for item in [bag.shortcut, bag.details, bag.scroll]:
		item.reparent(container, false)
	bag.details.add_theme_stylebox_override("panel", panel if enabled else previous_style)
	if enabled:
		move_child(menu, -1)
		FRAME.button(bag.shortcut, "Leader’s mount")
	else:
		for key in ["normal", "hover", "pressed", "focus"]:
			bag.shortcut.add_theme_stylebox_override(key, bag.more.get_theme_stylebox(key))
		bag.shortcut.add_theme_font_size_override("font_size", 17)
		bag.shortcut.add_theme_color_override("font_color", bag.PAPER)
		bag.shortcut.remove_theme_color_override("font_hover_color")
	menu.hide()


func _inspect(index: Variant, bag) -> void:
	bag._open_grimoire("talents")
	if int(index) < bag.training.data.get("choices", []).size():
		bag.training.advanced = false
		bag.training.scroll_vertical = 0
		bag.training._select(int(index))


func fit(bag) -> void:
	var narrow: bool = bag.grimoire.compact
	var w := size.x
	var h := size.y
	var top := 108. if narrow else 54.
	var width := (w - (24. if narrow else 320.)) / 4.
	for i in 4:
		bag._place(sections[sections.keys()[i]], i * (width + 8.), 0., width, 44.)
	bag._place(options, w - 110., top - 54., 110., 44.)
	bag._place(bag.shortcut, w - 288., top - 54., 170., 44.)
	bag._place(menu, w - 350., top - 6., 350., 238.)
	bag._place(routes, 12., 12., 326., 214.)
	bag._place(overview, 0., top, w, h - top)
	if narrow:
		left = Rect2(0., 0., w, 287.)
		right = Rect2(0., 297., w, h - top - 297.)
		bag._place(bag.scroll, 0., top, w, 224.)
		bag._place(bag.details, 0., top + 234., w, h - top - 234.)
	else:
		left = Rect2(0., 0., 438., h - top)
		right = Rect2(450., 0., w - 450., h - top)
		bag._place(bag.scroll, 0., top, left.size.x, h - top)
		bag._place(bag.details, right.position.x, top, right.size.x, h - top)
	var dw: float = bag.details.size.x
	bag._place(bag.heading, 108., 9., dw - 122., 56.)
	bag._place(bag.subtitle, 108., 68., dw - 122., 26.)
	bag._place(bag.lore, 22., 112., dw - 40., bag.details.size.y - 140.)
	bag._place_actions()
	bag._place(kit, right.position.x + 24., right.position.y + 62., right.size.x - 48., right.size.y - 136.)
	bag._place(benefits, 18., 185., left.size.x - 36., left.size.y - 201.)
	bag._place(learn, right.position.x + 24., right.end.y - 62., right.size.x - 48., 46.)
	overview.queue_redraw()


func decorate(row: Button, selected: bool) -> void:
	row.focus_mode = FOCUS_ALL
	row.add_theme_stylebox_override("normal", active if selected else inactive)


func refresh(bag) -> void:
	var main: bool = bag.category == 0
	if overview.visible != main:
		menu.hide()
	overview.visible = main
	bag.details.visible = not main
	bag.scroll.visible = not main
	for index in sections:
		sections[index].add_theme_stylebox_override("normal", active if index == bag.category else inactive)
	if not main or not bag.items.has(bag.selection):
		return
	if previous_member != bag.party_key:
		kit.scroll_to_line(0)
		benefits.scroll_to_line(0)
		previous_member = bag.party_key
	hero = bag.items[bag.selection]
	var origin: Dictionary = bag._hero(hero.hero_id)
	stats = origin.get("talents", {})
	portrait = bag._art(hero)
	var lines := PackedStringArray()
	GUIDE.heritage(origin, lines)
	if hero.get("reinforcement", ""):
		lines.append("[color=#8de0b2]Includes " + str(hero.reinforcement) + "[/color]")
	if hero.get("level", 0) >= 10:
		GUIDE._mentoring(origin, lines, false)
	var history := "\n".join(lines)
	if benefits.text != history:
		benefits.text = history
	lines.clear()
	var starter := {
		"main_hand": hero.get("starter_weapon", hero.get("starter_prop", "Starting kit")),
		"body": hero.get("starter_armor", "Starting kit"),
		"charm": "Empty",
	}
	for slot in starter:
		var item: Dictionary = bag._equipment(hero.role, slot)
		lines.append("[color=#f3ce87]%s[/color]    %s" % [slot.capitalize(), item.get("name", starter[slot])])
	var available := int(stats.get("available", 0))
	lines.append("\n[color=#f3ce87]Talent points spent   %d[/color]" % stats.get("spent", 0))
	if available > 0:
		lines.append("Spend points at camp. Learned talents work automatically.")
	elif stats.get("next", 0) > 0:
		lines.append("Earn %d more training XP with %s for a talent point." % [stats.next - stats.xp, hero.name])
	else:
		lines.append("Review your choices or refund points at camp.")
	var choices: Array = stats.get("choices", [])
	for i in choices.size():
		var node: Dictionary = choices[i]
		if node.get("learned"):
			var label := "[color=#97eac1][url=%d]%s   %d/%d[/url][/color]"
			lines.append(label % [i, node.name, node.get("rank", 1), node.get("max_rank", 1)] + "    " + node.detail)
	for technique in stats.get("techniques", []):
		if technique.get("learned"):
			lines.append("[color=#f3ce87]%s[/color]    %s" % [technique.name, technique.detail])
	var gear := "\n".join(lines)
	if kit.text != gear:
		kit.text = gear
	learn.text = "View talents   ·   %d unspent" % available if available else "View talent trees"
	overview.queue_redraw()


func _draw_hero() -> void:
	if hero.is_empty():
		return
	for bounds in [left, right]:
		overview.draw_style_box(panel, bounds)
	FRAME.line(overview, Vector2(18., 166.), Vector2(left.size.x - 18., 166.))
	FRAME.line(overview, right.position + Vector2(20., 50.), right.position + Vector2(right.size.x - 20., 50.))
	overview.draw_string(font, right.position + Vector2(24., 33.), "Equipment & Training", HORIZONTAL_ALIGNMENT_LEFT, -1, 22, GOLD)
	var standard := get_theme_default_font()
	var center := Vector2(76., 81.)
	overview.draw_circle(center, 61., FRAME.BRASS, true, -1., true)
	overview.draw_circle(center, 59., Color("16171c"), true, -1., true)
	overview.draw_texture_rect(portrait, Rect2(center - Vector2.ONE * 57., Vector2.ONE * 114.), false)
	var w := left.size.x - 172.
	for i in 2:
		var number: int = hero.hp if i == 0 else hero.mana
		var cap: int = hero.max_hp if i == 0 else hero.max_mana
		var bar := Rect2(151., 17. + i * 35., w, 28.)
		overview.draw_rect(bar.grow(1.), FRAME.BRASS)
		overview.draw_rect(bar, Color("170d0c"))
		overview.draw_rect(Rect2(bar.position, Vector2(w * clampf(float(number) / maxf(1., cap), 0., 1.), bar.size.y)), Color("286047" if i == 0 else "214477"))
		overview.draw_string(standard, bar.position + Vector2(8., 20.), "%s   %d / %d" % ["Health" if i == 0 else "Mana", number, cap], HORIZONTAL_ALIGNMENT_CENTER, w - 16., 16, CREAM)
	overview.draw_string(standard, Vector2(151., 109.), "Power   %d       Armor   %d" % [hero.get("power", 0), hero.get("armor", 0)], HORIZONTAL_ALIGNMENT_CENTER, w, 17, GOLD)
	var xp := "Training XP   %d" % stats.get("xp", 0)
	if hero.get("veteran_next"):
		xp = "Personal XP   %d / %d" % [hero.get("veteran_xp", 0), hero.veteran_next]
	elif hero.get("level", 0) >= 10:
		xp = "Maximum veteran level"
	overview.draw_string(standard, Vector2(151., 139.), xp, HORIZONTAL_ALIGNMENT_CENTER, w, 16, CREAM)

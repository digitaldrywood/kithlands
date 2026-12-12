extends Panel
## The equipment screen supplies a view for one hero. This browser only
## groups existing records and returns the selected instance to the doll.
signal inspect(item: Dictionary)
signal choose(hero: String)
const LABELS := ["Worn", "Pack", "Company"]
var host
var tabs: Array[Button] = []
var list := VBoxContainer.new()
var scroll := ScrollContainer.new()
var category := 1
var tip := Label.new()
var nameplate := Label.new()
var picker := OptionButton.new()
var roster: Array[String] = []
var seen := []


func setup(parent) -> void:
	host = parent
	host._put(host.right, self, 1, 1, 434, 500)
	add_theme_stylebox_override("panel", host._border(Color("101e2b"), host.OCHRE))
	host._label(self, nameplate, Rect2(15, 7, 318, 34), 19, host.OCHRE)
	host._button(self, Button.new(), Rect2(338, 10, 80, 44), "Back", hide)
	host._put(self, picker, 15, 43, 303, 42)
	picker.add_theme_font_size_override("font_size", 16)
	picker.add_theme_stylebox_override("normal", host._border(host.STUDY, host.EDGE))
	var popup := picker.get_popup()
	popup.add_theme_constant_override("v_separation", 14)
	popup.add_theme_color_override("font_color", host.BONE)
	popup.add_theme_stylebox_override("panel", host._border(host.INK, host.OCHRE))
	picker.item_selected.connect(func(i: int): choose.emit(roster[i]))
	for i in 3:
		var b := Button.new()
		host._button(self, b, Rect2(15 + i * 136, 95, 130, 42), "", _tab.bind(i), 15)
		tabs.append(b)
	host._put(self, scroll, 15, 149, 404, 282)
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	scroll.add_child(list)
	list.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	list.add_theme_constant_override("separation", 5)
	host._label(self, tip, Rect2(15, 438, 404, 55), 15, host.PALE)
	tip.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	hide()


func _tab(i: int) -> void:
	category = i
	seen = []
	scroll.scroll_vertical = 0
	refresh()


func open() -> void:
	show()
	_tab(category)


func refresh() -> void:
	if not visible or host.current.is_empty():
		return
	var snapshot := [host.who, host.reserve, host.members.keys(), host.inventory]
	if snapshot == seen:
		return
	if seen and seen[0] != host.who:
		scroll.scroll_vertical = 0
	seen = snapshot
	picker.clear()
	roster.clear()
	for id in host.members:
		var row: Dictionary = host.members[id]
		picker.add_item("%s  ·  %s" % [row.name, row.get("title", row.get("class_name", ""))])
		roster.append(id)
	picker.select(roster.find(host.who))
	nameplate.text = "Reserve gear" if host.reserve else "Party gear"
	var groups := [[], [], []]
	for item in host.inventory:
		if not item.slot:
			continue
		if item.get("owner_id", "") == host.who:
			groups[0].append(item)
		elif item.get("pack_id", "") == host.who:
			groups[1].append(item)
		elif (
			not item.has("owner_id") and not item.has("pack_id") and item.role == host.current.role
		):
			groups[2].append(item)
	for i in 3:
		tabs[i].text = "%s  %d" % [LABELS[i], groups[i].size()]
		var color: Color = host.OCHRE if category == i else host.EDGE
		tabs[i].add_theme_stylebox_override("normal", host._border(host.STUDY, color))
	for old in list.get_children():
		list.remove_child(old)
		old.queue_free()
	var rows: Array = groups[category]
	rows.sort_custom(host._choice_before)
	for item in rows:
		var b := Button.new()
		host._button(list, b, Rect2(0, 0, 378, 62), "", _inspect.bind(item))
		b.custom_minimum_size.y = 62
		b.alignment = HORIZONTAL_ALIGNMENT_LEFT
		b.clip_text = true
		b.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
		var slot: String = host.slot_names.get(item.slot, item.slot)
		var detail := (
			"%s  ·  Pwr %d  Arm %d  Mana %d" % [slot, item.power, item.armor, item.get("mana", 0)]
		)
		if item.get("requirement"):
			detail = item.requirement
		elif host.is_upgrade(item):
			detail = "+ " + detail
			b.add_theme_color_override("font_color", host.AQUA)
		b.text = "   " + item.name + "\n   " + detail
		b.tooltip_text = item.name + "\n" + detail
	if rows.is_empty():
		var empty := Label.new()
		list.add_child(empty)
		empty.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		empty.add_theme_color_override("font_color", host.PALE)
		empty.text = [
			"Only starter gear. Choose Company to fit a piece from the satchel.",
			"No spares yet. Select a worn or company item and store it here.",
			"No shared gear for this role. Return a piece from another hero’s pack or look for a recipe."
		][category]
	tip.text = (
		"Pack items stay with this hero and cannot be sold. Crafting supplies and coins stay shared."
		if host.state.get("can_swap")
		else "Visit camp to outfit reserves. Coins and crafting supplies stay shared."
	)


func _inspect(item: Dictionary) -> void:
	hide()
	inspect.emit(item)

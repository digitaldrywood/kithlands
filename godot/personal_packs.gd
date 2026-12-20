extends Panel
## Show the server’s pack limits and quotes. Only a confirmed response
## changes the contents, including a reserve hero’s fitted items.
signal inspect(item: Dictionary)
signal choose(hero: String)
const LABELS := ["Worn", "Pack", "Bag", "Vault"]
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
var expand := Button.new()
var route := Button.new()
var filter_button := Button.new()
var filtering := false
var sort_gear := Button.new()
var upgrades := false
var pending := ""
var mailing := ""


func setup(parent) -> void:
	host = parent
	host._put(host.right, self, 1, 1, 434, 500)
	add_theme_stylebox_override("panel", host._border(Color("101e2b"), host.OCHRE))
	host._label(self, nameplate, Rect2(15, 4, 300, 33), 19, host.OCHRE)
	host._button(self, Button.new(), Rect2(324, 2, 95, 40), "Back", hide)
	host._put(self, picker, 15, 46, 301, 42)
	picker.add_theme_font_size_override("font_size", 16)
	picker.add_theme_stylebox_override("normal", host._border(host.STUDY, host.EDGE))
	var popup := picker.get_popup()
	popup.add_theme_constant_override("v_separation", 14)
	popup.add_theme_color_override("font_color", host.BONE)
	popup.add_theme_stylebox_override("panel", host._border(host.INK, host.OCHRE))
	picker.item_selected.connect(func(i: int): choose.emit(roster[i]))
	host._button(self, expand, Rect2(324, 46, 95, 42), "Expand", _expand, 15)
	host._button(self, sort_gear, Rect2(15, 441, 110, 46), "Auto-pack", _sort_gear, 15)
	host._button(self, route, Rect2(167, 2, 149, 40), "", _route, 15)
	host._button(self, filter_button, Rect2(167, 2, 149, 40), "", _toggle_filters, 15)
	filter_button.tooltip_text = "Choose which spares go into this hero’s pack automatically."
	route.tooltip_text = "Choose where new gear goes first. Matching packs keep one spare per slot."
	for i in 4:
		var b := Button.new()
		host._button(self, b, Rect2(15 + i * 102, 96, 98, 44), "", _tab.bind(i), 15)
		tabs.append(b)
	host._put(self, scroll, 15, 149, 404, 282)
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	scroll.follow_focus = true
	scroll.add_child(list)
	list.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	list.add_theme_constant_override("separation", 5)
	host._label(self, tip, Rect2(15, 438, 404, 55), 15, host.PALE)
	tip.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	hide()


func _tab(i: int) -> void:
	category = i
	mailing = ""
	filtering = false
	upgrades = upgrades and i in [1, 2]
	pending = ""
	seen = []
	scroll.scroll_vertical = 0
	refresh()


func _expand() -> void:
	upgrades = not upgrades
	_tab(2 if category in [2, 3] else 1)


func _route() -> void:
	var active: bool = host.state.storage.get("route_loot", false)
	host.ordered.emit("bag:route:off" if active else "bag:route:on")


func _toggle_filters() -> void:
	filtering = not filtering
	scroll.scroll_vertical = 0
	seen = []
	refresh()


func _select_filter(hero: String, rule: String) -> void:
	if hero != host.who or not filtering:
		return
	host.ordered.emit("bag:filter:%s:%s" % [hero, rule])
	_toggle_filters()


func _filter_choices(options: Array, active: String) -> void:
	tip.text = "Applies to new gear and Auto-pack. Gear already in this pack stays here."
	for rule in options:
		var row := HBoxContainer.new()
		list.add_child(row)
		row.add_theme_constant_override("separation", 12)
		var selected: bool = rule.id == active
		var button := _action(row, rule.name, _select_filter.bind(host.who, rule.id), 126)
		button.custom_minimum_size.y = 50
		button.disabled = selected or host.state.get("combat", false)
		if selected:
			button.text = rule.name + "\nSelected"
			button.add_theme_color_override("font_disabled_color", host.AQUA)
			button.add_theme_stylebox_override("disabled", host._border(host.STUDY, host.AQUA))
		var detail := Label.new()
		host._label(row, detail, Rect2(0, 0, 250, 50), 15, host.BONE if selected else host.PALE)
		detail.custom_minimum_size = Vector2(246, 50)
		detail.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		detail.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		detail.text = rule.description


func _sort_gear() -> void:
	host.ordered.emit("bag:sort")


func open() -> void:
	show()
	upgrades = false
	var storage: Dictionary = host.state.get("storage", {})
	_tab(2 if storage.get("mailbox") else 3 if storage.get("accessible") else category)


func _capacity(bag: Dictionary) -> String:
	return "%d/%d" % [bag.used, bag.capacity] if bag else "…"


func _line(text: String, color: Color, height := 38) -> void:
	var label := Label.new()
	host._label(list, label, Rect2(0, 0, 380, height), 16, color)
	label.custom_minimum_size.y = height
	label.text_overrun_behavior = TextServer.OVERRUN_NO_TRIMMING
	label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	label.text = text


func _action(row: Control, text: String, callback: Callable, width := 94) -> Button:
	var b := Button.new()
	host._button(row, b, Rect2(0, 0, width, 46), text, callback, 15)
	b.custom_minimum_size = Vector2(width, 46)
	return b


func _submit(command: String) -> void:
	pending = ""
	host.ordered.emit(command)


func _confirm(command: String) -> void:
	if pending == command:
		_submit(command)
	else:
		pending = command
	seen = []
	refresh()


func _upgrade(bag: Dictionary, ready: bool) -> void:
	var dest: String = "company" if category == 2 else host.who
	var owner: String = "Company bag" if category == 2 else host.current.name + "’s pack"
	_line(owner + "   ·   " + _capacity(bag) + " slots used", host.OCHRE, 27)
	tip.text = "Switch between Pack and Bag to choose who gets the extra space."
	if not ready:
		pending = ""
		_line("Checking upgrades…", host.PALE)
		return
	if not bag.get("next"):
		pending = ""
		_line("Fully expanded.", host.AQUA)
		return
	var offer: Dictionary = bag.next
	_line("%s    %d → %d slots" % [offer.name, bag.capacity, offer.capacity], host.BONE, 27)
	_line("Buy for %d gold   ·   You have %d" % [offer.price, host.state.gold], host.PALE, 26)
	var craft := "%s Lv %d   ·   %s" % [offer.profession, offer.level, offer.station_name]
	_line(craft, host.PALE, 25)
	_line(offer.ingredients, host.BONE, 25)
	var review: String = offer.get("review", "")
	if review:
		_line(offer.warning, host.OCHRE, 46)
	var actions := HBoxContainer.new()
	list.add_child(actions)
	actions.add_theme_constant_override("separation", 8)
	for method: String in ["buy", "craft"]:
		var command := "bag:%s:%s:%s" % [method, dest, offer.id]
		if method == "craft":
			command += review
		var caption := "Buy · %d gold" % offer.price if method == "buy" else "Craft with supplies"
		var enabled: bool = offer.can_buy if method == "buy" else offer.can_make
		if pending.begins_with("bag:" + method + ":") and (pending != command or not enabled):
			pending = ""
		var button := _action(
			actions,
			"Confirm " + method if pending == command else caption,
			_confirm.bind(command),
			185
		)
		button.disabled = not enabled
		button.tooltip_text = offer[method + "_hint"]
	if review and pending.begins_with("bag:craft:"):
		tip.text = "Crafting uses quest supplies. Confirm to craft anyway or choose Back to cancel."
	elif pending:
		tip.text = "Confirm to expand " + owner + ". Choose Back to cancel."
	elif not offer.can_buy or not offer.can_make:
		tip.text = ("Buy   ·   " + offer.buy_hint if not offer.can_buy else "Ready to buy.")
		tip.text += (
			"\n" + ("Craft   ·   " + offer.craft_hint if not offer.can_make else "Ready to craft.")
		)


func refresh() -> void:
	if not visible or host.current.is_empty():
		return
	var storage: Dictionary = host.state.get("storage", {})
	var snapshot := [
		host.who,
		host.reserve,
		host.members.keys(),
		host.inventory,
		host.state.inventory,
		storage,
		host.state.get("gold"),
		host.state.get("combat")
	]
	if snapshot == seen:
		return
	if seen and seen[0] != host.who:
		filtering = false
		scroll.scroll_vertical = 0
		pending = ""
	seen = snapshot
	picker.clear()
	roster.clear()
	for id in host.members:
		var row: Dictionary = host.members[id]
		picker.add_item("%s  ·  %s" % [row.name, row.get("title", row.get("class_name", ""))])
		roster.append(id)
	picker.select(roster.find(host.who))
	var bags: Dictionary = storage.get("packs", {})
	var pack: Dictionary = bags.get(host.who, {})
	var company: Dictionary = bags.get("company", {})
	var ready: bool = storage.get("fitting", "") == host.who
	var access: bool = storage.get("accessible", false)
	var groups := [[], [], [], storage.get("vault", [])]
	for item in host.inventory:
		if item.slot and item.get("owner_id", "") == host.who:
			groups[0].append(item)
		elif item.slot and item.get("pack_id", "") == host.who:
			groups[1].append(item)
		elif (
			item.slot
			and not item.has("owner_id")
			and not item.has("pack_id")
			and item.role == host.current.role
		):
			groups[2].append(item)
	# Show all spare pieces so any hero can bank them, including gear
	# outside the currently inspected reserve hero’s equipment projection.
	for item in host.state.inventory:
		if (
			item.slot
			and item.role != host.current.role
			and not item.has("owner_id")
			and not item.has("pack_id")
		):
			groups[2].append(item)
	var counts := [
		str(groups[0].size()),
		_capacity(pack),
		_capacity(company),
		str(int(storage.get("count", 0)))
	]
	for i in 4:
		tabs[i].text = "%s %s" % [LABELS[i], counts[i]]
		var color: Color = host.OCHRE if category == i else host.EDGE
		tabs[i].add_theme_stylebox_override("normal", host._border(host.STUDY, color))
		tabs[i].add_theme_color_override("font_color", host.OCHRE if category == i else host.PALE)
	nameplate.text = (
		"Expand storage"
		if upgrades
		else ["Worn gear", "Personal pack", "Company bag", "Company vault"][category]
	)
	expand.text = "View gear" if upgrades else "Expand"
	expand.disabled = storage.is_empty()
	sort_gear.visible = category == 2 and not upgrades
	route.visible = sort_gear.visible
	var options: Array = storage.get("filters", []) if ready else []
	var active: String = pack.get("filter", "any")
	filter_button.visible = category == 1 and not upgrades and not options.is_empty()
	filter_button.disabled = host.state.get("combat", false) and not filtering
	filter_button.text = "View gear" if filtering else "Filter"
	if not filtering:
		for rule in options:
			if rule.id == active:
				filter_button.text = "Filter · " + rule.name
				break
	route.disabled = host.state.get("combat", false)
	route.text = "Packs first" if storage.get("route_loot", false) else "Bag first"
	sort_gear.disabled = groups[2].is_empty() or host.state.get("combat", false)
	tip.position.x = 136 if sort_gear.visible else 15
	tip.size.x = 283 if sort_gear.visible else 404
	for old in list.get_children():
		list.remove_child(old)
		old.queue_free()
	if filtering and filter_button.visible:
		nameplate.text = "Pack filter"
		_filter_choices(options, active)
		return
	if upgrades:
		_upgrade(pack if category == 1 else company, ready)
		return
	tip.text = [
		"Choose a piece to inspect or stow it. Worn gear uses no bag slots.",
		"Spare gear stays with this hero. Packed gear cannot be sold or salvaged.",
		("Auto-pack tries matching filters first, including reserves." if host.state.get("can_swap")
		else "Auto-pack uses active heroes only. Return to camp for reserves."),
		"Use Bag for the whole company or Pack for the selected hero."
	][category]
	if category == 3 and not access:
		_line("Visit a kingdom vault outside combat.", host.PALE, 55)
		for site in storage.get("vault_sites", []):
			_line(site.name, host.OCHRE)
		if host.state.get("story", {}).get("id") and not host.state.get("visiting"):
			_line("Finish your opening story to reach the Vale.", host.PALE, 55)
		tip.text = "Your company shares this vault. Each adventure save has its own."
		return
	if category == 3 and not ready:
		_line("Checking vault…", host.PALE)
		return
	var bag: Dictionary = company if category == 2 else pack
	if category in [1, 2] and bag and bag.used >= bag.capacity:
		tip.text = "Bag full. Extra loot is safe. Try a kingdom vault."
	if category == 2 and storage.get("mailbox"):
		nameplate.text = "Town mailbox"
		tip.text = "Mail delivers gear instantly to another hero’s pack."
		if not ready:
			_line("Checking delivery options…", host.PALE)
			return
		if groups[2].is_empty():
			mailing = ""
			_line("No spare gear to mail. Move unworn gear from a hero’s pack to the company bag first.", host.PALE, 92)
			return
		if not mailing.is_empty():
			for item in groups[2]:
				if item.id == mailing:
					_recipients(item, storage.get("mail", {}).get(item.id, []))
					return
	mailing = ""
	var rows: Array = groups[category].duplicate()
	rows.sort_custom(host._choice_before)
	for item in rows:
		_piece(item, access, pack, company)
	if rows.is_empty():
		_line(
			[
				"Only starter gear. Choose Bag to fit a piece from the company.",
				"Choose Worn or Bag, inspect a piece and store it here.",
				"Loose gear goes here. Materials stack separately.",
				"Use Store on a piece in Bag or Pack to keep it safe in the vault."
			][category],
			host.PALE,
			65
		)


func _address(id: String) -> void:
	mailing = id
	scroll.scroll_vertical = 0
	seen = []
	refresh()


func _send(command: String) -> void:
	_address("")
	_submit(command)


func _recipients(item: Dictionary, eligible: Array) -> void:
	nameplate.text = "Town mailbox"
	sort_gear.hide()
	route.hide()
	tip.position.x = 15
	tip.size.x = 404
	_line(item.name, host.OCHRE, 48)
	_action(list, "Cancel", _address.bind(""))
	if eligible.is_empty():
		_line("No other recruited hero can wear this piece and has room for it.", host.PALE, 70)
	for hero in host.state.get("roster", []):
		if hero.id in eligible:
			var command: String = "outfit:%s:mail:%s" % [hero.id, item.id]
			_action(list, "Send to %s   ·   %s" % [hero.name, hero.title], _send.bind(command))


func _piece(item: Dictionary, access: bool, pack: Dictionary, company: Dictionary) -> void:
	var row := HBoxContainer.new()
	list.add_child(row)
	var info := Button.new()
	host._button(row, info, Rect2(0, 0, 180, 62), "", _inspect.bind(item), 15)
	info.custom_minimum_size.y = 62
	info.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	info.alignment = HORIZONTAL_ALIGNMENT_LEFT
	info.clip_text = true
	info.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	var slot: String = host.slot_names.get(item.slot, item.slot)
	var detail := "%s · Pwr %d Arm %d Mana %d" % [slot, item.power, item.armor, item.get("mana", 0)]
	if item.get("requirement"):
		detail = item.requirement
	elif host.is_upgrade(item):
		detail = "+ " + detail
		info.add_theme_color_override("font_color", host.AQUA)
	info.text = "  " + item.name + "\n  " + detail
	info.tooltip_text = item.name + "\n" + detail
	if category == 3 or (category == 2 and item.role != host.current.role):
		info.add_theme_color_override("font_color", host.PALE)
	if category == 3:
		var take := "vault:withdraw:%s:" % item.id
		var to_pack := _action(row, "To pack", _submit.bind(take + host.who), 73)
		var to_bag := _action(row, "To bag", _submit.bind(take + "company"), 69)
		to_pack.disabled = (
			not pack or pack.used >= pack.capacity or not item.get("requirement", "").is_empty()
		)
		to_bag.disabled = not company or company.used >= company.capacity
		if to_pack.disabled:
			to_pack.text = "No fit" if item.get("requirement") else "Full"
		if to_bag.disabled:
			to_bag.text = "Full"
	elif category == 2 and host.state.get("storage", {}).get("mailbox"):
		_action(row, "Mail", _address.bind(item.id), 74)
	elif category in [1, 2] and access:
		var owner: String = host.who if category == 1 else "company"
		_action(row, "Store", _submit.bind("vault:deposit:%s:%s" % [item.id, owner]), 74)


func full(id: String) -> bool:
	var bag: Dictionary = host.state.get("storage", {}).get("packs", {}).get(id, {})
	return not bag.is_empty() and bag.used >= bag.capacity


func _inspect(item: Dictionary) -> void:
	if category == 3 or (category == 2 and item.role != host.current.role):
		tip.text = item.name + "\n" + item.get("requirement", item.slot.capitalize())
		return
	hide()
	inspect.emit(item)

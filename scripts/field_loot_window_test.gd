extends SceneTree
## Test the live panel at a width that also requires the vertical scroll bar.
const Loot := preload("res://loot_window.gd")
var errors := 0
var orders := PackedStringArray()


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		errors += 1


func _facts(window: Loot) -> String:
	var lines := PackedStringArray()
	for line in window._facts.get_children():
		lines.append(line.text)
	return "\n".join(lines)


func _run() -> void:
	var window := Loot.new()
	root.add_child(window)
	window.ordered.connect(func(id): orders.append(id))
	var items := []
	for caption in [
		"Pinewatch longbow of the Minnow",
		"Stonecut edge of the Kingfisher",
		"Linden",
		"Long ceremonial mantle of the Glasshouse Tidekeepers"
	]:
		items.append({
			"id": "gear-%d" % items.size(), "name": caption,
			"level": 12, "slot": "main_hand", "rarity": "uncommon", "icon": "bag"
		})
	items[-1].merge({
		"power": 9, "armor": 4, "role": "Tank", "loot_wearer": "Brin",
		"loot_replaces": "Weirguard blade", "set_name": "Crag", "set_summary": "1 worn", "combat_effect": "Restore 3 mana",
		"change": {"power": 2, "armor": -1, "gain": "Crag 2pc", "loss": "Weirguard 2pc"},
		"attributes": "Wear Lv 5 · Might +2", "attribute_hint": "Power includes Might."
	})
	var pile := {"id": "d", "name": "Vesper, Keeper of the Orchard", "gold": 6, "items": items, "near": true}
	window.refresh({"loot": [pile]})
	window.open("d")
	for i in 6:
		await process_frame
	_check(window._title.get_line_count() == 2, "missing epithet")
	_check(window._title.get_visible_line_count() == 2, "hidden epithet")
	_check(window._title.get_rect().end.y < window._scroll.position.y, "header overlaps gold")
	for line in window._title.text.split("\n"):
		var font := window._title.get_theme_font("font")
		var pt := window._title.get_theme_font_size("font_size")
		_check(font.get_string_size(line, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x <= window._title.size.x, "clipped title")
	_check(window._scroll.get_v_scroll_bar().visible, "missing scrollbar")
	_check(not window._preview.visible, "one verdict applied to multiple items")
	for row in window._rows.get_children():
		var name_label := row.get_child(1) as Label
		var detail := row.get_child(2) as Label
		_check(name_label.get_visible_line_count() == name_label.get_line_count(), "hidden lines")
		_check(name_label.get_rect().end.y <= detail.position.y, "overlapping detail")
		_check(detail.get_rect().end.y <= row.size.y, "detail outside button")
		_check(row.get_rect().end.x <= window._scroll.size.x, "button wider than panel")
		if name_label.text.begins_with("Pinewatch"):
			_check(name_label.get_line_count() > 1, "long name clipped")
		if name_label.text == "Linden":
			_check(row.size.y == 58, "short name inflated")
	var out := OS.get_environment("LOOT_OUT")
	if out:
		await RenderingServer.frame_post_draw
		root.get_texture().get_image().save_png(out + ".png")
	var last := window._rows.get_child(-1)
	window._scroll.ensure_control_visible(last)
	await process_frame
	if out:
		await RenderingServer.frame_post_draw
		root.get_texture().get_image().save_png(out + "-end.png")
	var inspect := last.get_child(-1) as Button
	_check(inspect.get_rect().has_point(Vector2(last.size.x - 8, 5)) and inspect.get_rect().has_point(Vector2(last.size.x - 8, last.size.y - 5)), "inspect edge took loot")
	_check(inspect.size.x >= 44 and inspect.size.y >= 44, "small inspect target")
	_check(last.get_child(1).get_rect().end.x <= inspect.position.x, "inspect overlaps name")
	_check("Brin" in last.tooltip_text and "Weirguard" in last.tooltip_text, "missing hover comparison")
	_check("Trade-off for Brin" in last.tooltip_text and "Weirguard blade" in last.tooltip_text, "missing comparison in tooltip")
	var verdict := last.get_node("Comparison") as Label
	_check(verdict.text == "Trade-off for Brin", "mixed gain presented as upgrade")
	_check(verdict.position.y >= last.get_child(2).get_rect().end.y and verdict.get_rect().end.y <= last.size.y, "comparison outside row")
	inspect.pressed.emit()
	for i in 4:
		await process_frame
	_check(window._study.visible and not window._scroll.visible and orders.is_empty(), "inspection took loot")
	for text in ["Weirguard blade", "Gain", "Lose", "1 worn", "Restore 3 mana"]:
		_check(text in _facts(window), "missing comparison detail " + text)
	_check(window._single.visible and not window._take.visible and not window._auto.visible, "wrong detail controls")
	if out:
		await RenderingServer.frame_post_draw
		root.get_texture().get_image().save_png(out + "-inspect.png")
	window._single.pressed.emit()
	_check(orders == PackedStringArray(["loot:d:gear-3"]), "detail took the wrong item")
	orders.clear()
	items[-1].requirement = "Brin is level 4. Requires level 5."
	items[-1].erase("change")
	window.refresh({"loot": [pile]})
	await process_frame
	_check("Weirguard blade" not in _facts(window), "blocked item shows stale comparison")
	_check(window._rows.get_child(-1).get_node("Comparison").text == "Cannot equip", "blocked item offered upgrade")
	_check(window._study.visible and "Requires" in window._facts.get_child(3).text, "stale comparison")
	if out:
		await RenderingServer.frame_post_draw
		root.get_texture().get_image().save_png(out + "-blocked.png")
	window._back.pressed.emit()
	_check(window._scroll.visible and not window._study.visible, "back did not return to list")
	last = window._rows.get_child(-1)
	last.pressed.emit()
	_check(orders == PackedStringArray(["loot:d:gear-3"]), "incorrect loot selection")
	pile.name = "Mill Bat"
	pile.items = [{
		"id": "crystal", "slot": "", "rarity": "", "icon": "bag", "name": "Crystal · Quest",
		"delivery": "chapter", "description": "Reserved for the village", "quantity": 1
	}]
	orders.clear()
	pile.quest_items = {"crystal": "Light the lantern"}
	window.refresh({"loot": [pile]})
	await process_frame
	_check(window._title.text == "Mill Bat" and window._title.get_theme_font_size("font_size") == 20, "short title not restored")
	var delivery := window._rows.get_child(-1)
	_check("Light the lantern" in delivery.get_child(2).text, "missing quest name")
	_check("Reserved for the village" in delivery.tooltip_text, "missing delivery instructions")
	delivery.get_child(-1).pressed.emit()
	var text := _facts(window)
	_check(orders.is_empty() and "Light the lantern" in text and "Reserved for the village" in text, "delivery inspection")
	_check("In bags" not in text and "Lv 0" not in text, "delivery treated as equipment or stock")
	window._back.pressed.emit()
	pile.erase("quest_items")
	window.refresh({"loot": [pile]})
	delivery = window._rows.get_child(-1)
	_check(delivery.get_child(2).text == pile.items[0].description, "quest destination missing")
	delivery.pressed.emit()
	_check(orders[-1] == "loot:d:crystal", "delivery did not request pickup")
	orders.clear()
	pile.items = [{"id": "flax", "name": "Flax", "icon": "crop", "quantity": 3, "rarity": "common", "slot": "", "description": "Strong cloth."}]
	var data := {
		"loot": [pile], "inventory": [{"id": "flax", "quantity": 2}],
		"recipes": [
			{"name": "Wrap", "profession": "Weaving", "needs": {"flax": 2}},
			{"name": "Mantle", "profession": "Weaving", "needs": {"flax": 2}, "pattern": true},
			{"name": "Tea", "profession": "Cooking", "needs": {"sage": 1}}
		]
	}
	window.refresh(data)
	var material := window._rows.get_child(-1)
	var summary := material.get_child(2) as Label
	await process_frame
	_check("Common · Weaving material" in summary.text and "In bags 2 → 5" in summary.text, "Missing material summary")
	_check("Weaving" in material.accessibility_name and "Weaving" in material.tooltip_text, "Missing accessible trade")
	if out:
		await RenderingServer.frame_post_draw
		root.get_texture().get_image().save_png(out + "-supply.png")
	_check(summary.get_rect().end.y <= material.size.y and summary.get_visible_line_count() == summary.get_line_count(), "Clipped material")
	data.recipes = data.recipes.duplicate(true)
	data.recipes[2].needs = {"flax": 1}
	window.refresh(data)
	_check("Material for 2 trades" in summary.text, "Missing second trade")
	data.recipes = data.recipes.duplicate(true)
	data.recipes[2].needs = {"sage": 1}
	window.refresh(data)
	_check("Weaving material" in summary.text and material == window._rows.get_child(-1), "Stale trade label")
	pile.items[0].rarity = ""
	window.refresh(data)
	var supply := window._rows.get_child(-1)
	_check("×3" in supply.get_child(2).text and "In bags 2 → 5" in supply.get_child(2).text, "Missing stack totals before pickup")
	supply.get_child(-1).pressed.emit()
	text = _facts(window)
	_check(orders.is_empty() and "×3" in text and "2   →   5" in text, "incorrect stack preview")
	_check("Strong cloth." in text and text.count("Weaving") == 1 and "2 per recipe" in text, "recipe grouping")
	_check("Wrap" in text and "Mantle" in text and "Pattern needed" in text and "Tea" not in text, "recipe matches")
	_check("Enough Flax in bags" in text, "existing material supply")
	data.recipes = data.recipes.duplicate(true)
	for index in [0, 1]:
		data.recipes[index].needs.flax = 7
	window.refresh(data)
	_check("Still need 2 more Flax" in _facts(window), "missing material after pickup")
	data.inventory[0].quantity = 5
	window.refresh(data)
	_check("Enough Flax after pickup" in _facts(window) and "Still need" not in _facts(window), "pickup covers only this material")
	_check("5   →   8" in _facts(window), "stale inventory")
	_check("In bags 5 → 8" in supply.get_child(2).text and "In bags 5 → 8" in supply.tooltip_text, "Stale stack totals on row")
	data.recipes = data.recipes.duplicate(true)
	data.recipes[1].learned = true
	window.refresh(data)
	_check("Pattern needed" not in _facts(window), "stale pattern")
	_check(supply == window._rows.get_child(-1), "replaced pressed item")
	pile.quest_items = {"flax": "Repair the sail"}
	window.refresh(data)
	text = _facts(window)
	_check("Needed for Repair the sail" in text and "In bags" in text and "Wrap" in text, "ordinary quest supply")
	pile.erase("quest_items")
	window.refresh(data)
	text = _facts(window)
	_check("Repair the sail" not in text and "5   →   8" in text and "Wrap" in text, "stale quest or lost uses")
	window._single.pressed.emit()
	_check(orders == PackedStringArray(["loot:d:flax"]), "supply inspection selection")
	pile.items.clear()
	window.refresh(data)
	_check(not window._study.visible and window._scroll.visible, "stale inspection after taking last item")
	var weapon: Dictionary = items[1].duplicate(true)
	weapon.loot_wearer = "Alden"
	weapon.change = {"power": 1}
	pile.items = [weapon, {"id": "flax", "name": "Flax", "slot": "", "icon": "crop", "rarity": "epic", "quantity": 1}]
	window.refresh(data)
	for tick in 5:
		await process_frame
	_check(not window._scroll.get_v_scroll_bar().visible, "Gold, weapon and material should fit together")
	if out:
		await RenderingServer.frame_post_draw
		root.get_texture().get_image().save_png(out + "-mixed.png")
	var spare: Dictionary = items[0].duplicate(true)
	spare.loot_wearer = "Brin"
	const HEAL := "Ally heal up to 6 HP on dodge"
	for option in [
		[{"armor": 1}, "Upgrade"],
		[{"loss": "Crag 2pc"}, "Downgrade"],
		[{"gain": HEAL}, "Upgrade"],
		[{"loss": HEAL, "power": 3}, "Trade-off"],
		[{}, "No stat change"]
	]:
		spare.change = option[0]
		pile.items = [spare]
		window.refresh(data)
		var row := window._rows.get_child(-1)
		_check(row.get_node("Comparison").text == option[1] + " for Brin", "wrong verdict " + str(option))
		_check("empty slot" in row.tooltip_text, "missing empty slot")
		if option[0].get("loss") == HEAL:
			for i in 4:
				await process_frame
			_check(window._preview.visible and window._preview.get_child_count() == 2, "missing inline comparison beside gold")
			_check("Lose   " + HEAL == window._preview.get_child(1).text, "hidden healing loss")
			_check(window._preview.position.y >= window._rows.get_rect().end.y, "comparison overlaps take button")
			_check("Lose   " + HEAL in row.tooltip_text, "missing lost heal on hover")
			window._read(spare.id)
			_check("Lose   " + HEAL in _facts(window), "missing lost heal on inspection")
			window.back()
	spare.loot_replaces = "Pinewatch longbow"
	spare.change = {"armor": 2, "protection": "Normal hit · 2 → 3 absorbed"}
	pile.gold = 0
	window.refresh(data)
	_check(window._preview.get_child(0).text == "Replaces Pinewatch longbow", "missing equipped weapon")
	_check(window._preview.get_child(-1).text == spare.change.protection, "missing protection after gold")
	spare.requirement = "Requires level 5"
	window.refresh(data)
	_check(window._preview.get_child_count() == 1 and window._preview.get_child(0).text == spare.requirement, "blocked item retained comparison")
	pile.items = []
	pile.gold = 8
	window.refresh(data)
	_check(not window._preview.visible and not window._preview.get_child_count(), "gold retained loot stats")
	print("Loot panel layout and final row selection, failures ", errors)
	quit(1 if errors else 0)

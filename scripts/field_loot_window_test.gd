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
	_check(inspect.size.x >= 44 and inspect.size.y >= 44, "small inspect target")
	_check(last.get_child(1).get_rect().end.x <= inspect.position.x, "inspect overlaps name")
	_check("Brin" in last.tooltip_text and "Weirguard" in last.tooltip_text, "missing hover comparison")
	inspect.pressed.emit()
	for i in 4:
		await process_frame
	_check(window._study.visible and not window._scroll.visible and orders.is_empty(), "inspection took loot")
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
	window.refresh({"loot": [pile]})
	await process_frame
	_check(window._title.text == "Mill Bat" and window._title.get_theme_font_size("font_size") == 20, "short title not restored")
	var delivery := window._rows.get_child(-1)
	_check(delivery.get_child(2).text == pile.items[0].description, "quest destination missing")
	delivery.pressed.emit()
	_check(orders[-1] == "loot:d:crystal", "delivery did not request pickup")
	print("Loot panel layout and final row selection, failures ", errors)
	quit(1 if errors else 0)

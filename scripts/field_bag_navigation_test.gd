extends SceneTree

var bag := preload("res://satchel.gd").new()
var failures := 0
var commands: Array[String] = []


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failures += 1


func key(code: Key, shift := false) -> void:
	for down in [true, false]:
		var input := InputEventKey.new()
		input.keycode = code
		input.pressed = down
		input.shift_pressed = shift
		root.push_input(input)
		await process_frame


func _run() -> void:
	root.add_child(bag)
	bag.ordered.connect(func(id: String): commands.append(id))
	var items := []
	for i in 8:
		items.append({
			"id": "ore%d" % i, "name": "Ore %d" % i, "icon": "gem", "quantity": 3,
			"slot": "", "description": "", "value": 1, "equipped": false
		})
	bag.refresh({
		"gold": 4, "message": "", "inventory": items, "combat": false, "level": 1,
		"leader": 0, "party": [{"name": "Alden", "role": "Tank", "hero_id": "alden"}]
	})
	bag.show_page("bag")
	await process_frame
	await key(KEY_TAB)
	check(root.gui_get_focus_owner() == bag.filters.get_child(0), "Tab enters Bags")
	await key(KEY_TAB, true)
	check(root.gui_get_focus_owner() == bag.close_button, "Reverse Tab stays inside Bags")
	await key(KEY_TAB, true)
	await key(KEY_ENTER)
	check(bag.expanded_navigation and bag.tabs.visible, "Keyboard opens menus")
	await key(KEY_TAB)
	check(root.gui_get_focus_owner() == bag.tabs.get_child(1), "Navigate expanded menus")
	await key(KEY_ESCAPE)
	check(not bag.expanded_navigation and bag.visible, "Escape returns to inventory")
	await key(KEY_TAB)
	await key(KEY_TAB)
	await key(KEY_TAB)
	await key(KEY_TAB)
	await key(KEY_ENTER)
	check(bag.category == 2, "Enter activates Goods filter")
	var last := bag.list.get_child(-1)
	for i in 12:
		await key(KEY_TAB)
		if root.gui_get_focus_owner() == last:
			break
	await key(KEY_ENTER)
	var selected: String = bag.selection
	check(bag.rows[selected] == last and bag.scroll.scroll_vertical > 0, "Select last item")
	bag.show_page("equipment")
	bag.show_page("bag")
	await process_frame
	await process_frame
	check(bag.category == 2 and bag.selection == selected, "Restore filter after switching")
	bag.handle_escape()
	bag.show_page("bag")
	check(bag.selection == selected, "Restore selection on reopen")
	items.erase(bag.items[selected])
	bag.refresh(bag.state)
	check(bag.selection != selected and not bag.rows.has(selected), "Discard missing selection")
	check(commands.is_empty(), "Browsing must not submit actions")
	bag.queue_free()
	await process_frame
	print("Bag navigation failures: ", failures)
	quit(int(failures > 0))

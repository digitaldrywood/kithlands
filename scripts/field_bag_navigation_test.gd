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
	var gate: Button = bag.garden.gates[0]
	bag.garden._cut(gate, {"grade": 2, "cost": 3})
	check(gate.tooltip_text == "Grade +2, strain 3", "Explain mining values")
	bag.garden._display(bag, {"board": true, "wet": 1, "detail": "Turn all nine tiles blue."})
	check(gate.text == "Wet" and not gate.tooltip_text, "Keep irrigation instructions clear")
	check(gate.accessibility_description.contains("adjacent"), "Describe gate action")
	bag.ordered.connect(func(id: String): commands.append(id))
	var items := []
	for i in 24:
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
	check(bag.bag_category.has_focus(), "Tab enters Bags")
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
	check(bag.bag_category.has_focus(), "Return to item filters")
	await key(KEY_RIGHT)
	await key(KEY_RIGHT)
	check(bag.category == 2 and bag.bag_category.selected == 2, "Arrow keys activate Goods filter")
	check(bag.list.columns == 7 and bag.list.get_child_count() == 24, "Seven-column inventory")
	await key(KEY_TAB)
	await key(KEY_TAB)
	await key(KEY_ENTER)
	check(bag.auto_pack.visible and not bag.sort_mode.visible, "Organize reveals bag tools")
	await key(KEY_ENTER)
	check(not bag.auto_pack.visible and bag.sort_mode.visible, "Done hides bag tools")
	var last := bag.list.get_child(-1)
	for i in 30:
		await key(KEY_TAB)
		if root.gui_get_focus_owner() == last:
			break
	await key(KEY_ENTER)
	var selected: String = bag.selection
	check(bag.rows[selected] == last and bag.scroll.scroll_vertical > 0, "Select last item")
	await key(KEY_SLASH)
	check(not bag.bag_guide.visible, "Plain slash is reserved for command entry")
	await key(KEY_QUESTION)
	check(bag.bag_guide.visible and not bag.scroll.visible and not bag.details.visible, "Help hides item actions")
	bag.state.storage = {"packs": {"company": {"used": 0, "capacity": 4}, "alden": {"used": 1, "capacity": 3}}}
	bag.refresh(bag.state)
	check(bag.pack_summary.text == "Alden  1/3", "Live pack capacity")
	await key(KEY_ESCAPE)
	check(bag.visible and bag.scroll.visible and bag.selection == selected, "Return from help")
	await key(KEY_SLASH, true)
	check(bag.bag_guide.visible, "Shift and slash open bag help")
	await key(KEY_ESCAPE)
	bag.state.message = "A [rare] find. ".repeat(120) + "End of receipt"
	bag.finds.last_loot = ["Ore"]
	bag.refresh(bag.state)
	await process_frame
	check(bag.capacity.visible and bag.capacity.get_rect().end.y <= bag.frame.size.y - 12, "Footer clears frame")
	check(bag.details.get_rect().end.y < bag.capacity.position.y and bag.capacity.get_rect().end.x < bag.last_loot.position.x, "Separate loot controls")
	bag.capacity.grab_focus()
	await key(KEY_ENTER)
	check(bag.report.visible and bag.report_body.get_parsed_text().contains(bag.state.message), "Full plain text receipt")
	check(not bag.filters.visible and not bag.details.visible and not bag.scroll.visible, "Hide item actions during review")
	await key(KEY_PAGEDOWN)
	check(bag.report_body.get_v_scroll_bar().value > 0, "Read long receipts")
	await key(KEY_TAB)
	check(bag.last_loot.has_focus(), "Tab reaches Last loot")
	await key(KEY_ESCAPE)
	check(bag.capacity.has_focus() and bag.scroll.visible and bag.selection == selected, "Return to selected item")
	bag.bag_help.grab_focus()
	await key(KEY_ENTER)
	check(bag.bag_guide.visible, "Focused help opens with Enter")
	bag.show_page("equipment")
	check(not bag.bag_guide.visible and not bag.bag_help.visible and not bag.capacity.visible, "Help belongs to Bags")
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
	_check_departure()
	_check_chapters()
	await _check_journal_keys()
	await _check_craft_keys()
	await _check_party_pages()
	check(commands.is_empty(), "Browsing must not submit actions")
	_check_battle_supplies()
	await _check_recovery_focus()
	check(commands.is_empty(), "Focusing recovery must not consume supplies")
	await _check_companion_keys()
	bag.queue_free()
	await process_frame
	print("Bag navigation failures: ", failures)
	quit(int(failures > 0))


func _check_craft_keys() -> void:
	var recipes := []
	for i in 14:
		recipes.append({
			"id": "tonic%d" % i, "name": "Tonic %d" % i, "station": "still", "station_name": "Still",
			"profession": "Alchemy", "level": 1, "can_make": true,
			"description": "Steep slowly.\n".repeat(24)
		})
	bag.handle_escape()
	bag.refresh({
		"gold": 4, "message": "", "combat": false, "station": "still",
		"leader": 0, "party": [{"name": "Mira", "primaries": []}], "primary_limit": 2,
		"professions": [], "recipes": recipes
	})
	bag.state.seeds = [{"id": "flax", "name": "Flax", "quantity": -1, "level": 1, "duration": 24, "yield": 1, "description": "Weave cloth."}]
	bag.notebook.notes = {"mint": {"name": "River mint", "hint": "Herbalism"}}
	for recipe_data in recipes:
		recipe_data.needs = {"mint": 1}
	recipes[1].description = "Steep slowly."
	bag.show_page("craft")
	bag._filter(0)
	await process_frame
	var recipe: Button = bag.rows["craft/tonic1"]
	var pointer := InputEventMouseMotion.new()
	pointer.position = recipe.get_global_rect().get_center()
	root.push_input(pointer, true)
	await process_frame
	recipe._show_bill()
	await process_frame
	check(recipe._make_custom_tooltip(recipe.tooltip_text) == null, "No second tooltip over the craft button")
	check(is_instance_valid(recipe._bill), "Hover opens a supply list")
	if is_instance_valid(recipe._bill):
		check(recipe._bill.mouse_filter == Control.MOUSE_FILTER_IGNORE and recipe._hint_body.mouse_filter == Control.MOUSE_FILTER_IGNORE, "Recipe bill passes clicks")
		check(not recipe._bill.get_global_rect().intersects(bag.action.get_global_rect()), "Recipe bill leaves Craft clear")
		pointer.position = bag.action.get_global_rect().get_center()
		root.push_input(pointer, true)
		await process_frame
		check(not is_instance_valid(recipe._bill), "Moving to Craft dismisses supplies")
	bag.craft_search.grab_focus()
	await key(KEY_ENTER)
	check(bag.list.get_child(0).has_focus(), "Enter moves from search to the recipe")
	for i in 14:
		await key(KEY_DOWN)
	check(bag.selection == "craft/tonic13" and bag.scroll.scroll_vertical > 0, "Scroll down through recipes")
	await key(KEY_UP)
	check(bag.selection == "craft/tonic12", "Previous recipe")
	await process_frame
	await key(KEY_PAGEDOWN)
	check(bag.lore.get_v_scroll_bar().value > 0, "Read recipe instructions")
	await key(KEY_PAGEUP)
	check(bag.lore.get_v_scroll_bar().value == 0, "Return to recipe title")
	await key(KEY_TAB)
	check(bag.action.has_focus(), "Tab reaches the craft action")
	await key(KEY_TAB, true)
	check(bag.rows[bag.selection].has_focus(), "Return to the same recipe")
	await key(KEY_TAB, true)
	check(bag.craft_search.has_focus(), "Return to search")
	bag.craft_search.text = "tonic 12"
	bag._search_craft(bag.craft_search.text)
	await key(KEY_ENTER)
	await bag.notebook.follow("tonic7", bag)
	check(bag.rows["craft/tonic7"].has_focus(), "Linked recipe receives focus")
	bag.notebook.follow("garden/flax", bag)
	check(bag.selection == "garden/flax", "Open the matching seed")
	var craft := bag.tabs.get_child(bag.PAGES.keys().find("craft")) as Button
	check("Back to recipe" in craft.text, "Garden lacks a return to the recipe")
	craft.pressed.emit()
	await process_frame
	check(bag.selection == "craft/tonic7" and bag.rows["craft/tonic7"].has_focus(), "Restore the linked recipe")
	await bag.notebook.follow("back", bag)
	check(bag.craft_search.text == "tonic 12" and bag.items.size() == 1, "Restore filtered results")
	check(bag.rows["craft/tonic12"].has_focus(), "Restore recipe focus")
	bag.notebook.follow("garden/flax", bag)
	bag.handle_escape()
	bag.show_page("craft")
	await process_frame
	check(bag.craft_search.text == "tonic 12" and bag.selection == "craft/tonic12", "Reopen filtered recipe after leaving the garden")
	check(bag.notebook.source_trail.is_empty(), "Consume the garden return only once")
	var markers: Array[String] = []
	bag.locate_service.connect(func(site: String): markers.append(site))
	bag.state.services = {"merchant": {"id": "dock"}}
	bag.state.merchant_prices = {"mint": 3}
	bag.notebook.notes.mint.hint = "Herbalism or Merchant"
	var bill: String = bag.notebook.ingredients(bag, recipes[12])
	check("[url=merchant/mint]" in bill and "3g" in bill, "Quote the merchant selling mint")
	var before := commands.size()
	bag.notebook.follow("merchant/mint", bag)
	check(markers == ["dock"] and commands.size() == before, "Map the seller without walking or buying")
	bag.handle_escape()
	bag.show_page("craft")
	await process_frame
	check(bag.craft_search.text == "tonic 12" and bag.selection == "craft/tonic12", "Return from merchant map to recipe")
	bag.notebook.follow("merchant/mint", bag)
	bag.handle_escape()
	bag.state.vendor = true
	bag.state.market = "Dock"
	bag.state.shop = [
		{"id": "flax", "name": "Flax", "slot": "", "description": "Weave.", "icon": "herb", "value": 1, "quantity": 1, "equipped": false},
		{"id": "mint", "name": "River mint", "slot": "", "description": "Steep.", "icon": "herb", "value": 3, "quantity": 1, "equipped": false}
	]
	bag.show_page("shop", "dock")
	check(bag.selection == "shop/mint" and commands.size() == before, "Select only the requested supply without purchasing")
	bag.show_page("craft")
	await process_frame
	check(bag.selection == "craft/tonic12", "Return from trade to the recipe")
	markers.clear()
	bag.state.services.clear()
	bag.notebook.follow("merchant/mint", bag)
	check(markers.is_empty() and "merchant/mint" not in bag.notebook.ingredients(bag, recipes[12]), "Ignore an unreachable seller")
	await key(KEY_TAB, true)
	bag.craft_search.text = "missing"
	bag._search_craft("missing")
	await key(KEY_ENTER)
	check(bag.craft_search.has_focus() and bag.items.is_empty(), "Correct an empty search")
	for letter in "tonic":
		var typed := InputEventKey.new()
		typed.keycode = letter.to_upper().unicode_at(0)
		typed.unicode = letter.unicode_at(0)
		typed.pressed = true
		root.push_input(typed)
		typed.pressed = false
		root.push_input(typed)
		await process_frame
	check(bag.craft_search.text == "tonic" and bag.items.size() == 14, "Retype after no matches")


func _check_departure() -> void:
	var saved: Dictionary = bag.state.duplicate(true)
	var entry := {
		"id": "confluence", "name": "Crownwater Rescue", "level": 10,
		"available": true, "accepted": true, "active": false, "done": false,
		"action": "frontier:go", "label": "Depart for Crownwater",
		"objective": "Depart", "progress": "0 / 18", "description": "", "reward": "", "checkpoint": "",
		"cancel": "frontier:cancel:rescue"
	}
	bag.state.frontier = entry
	var first: Dictionary = bag.state.inventory[0]
	var second: Dictionary = bag.state.inventory[1]
	first.change = {"armor": 2, "power": -1}
	second.change = {"armor": 2, "loss": "Willow"}
	bag.show_page("quests")
	bag._filter(bag.Journal.Tab.RESCUE)
	check(not bag.lore.text.contains("review_departure"), "Exclude tradeoffs")
	first.change = {"ward": 1}
	bag.refresh(bag.state)
	check(bag.lore.text.contains("Review 1 upgrade in Bags"), "Show a single upgrade")
	bag.state.combat = true
	bag.lore.meta_clicked.emit("review_departure")
	check(bag.page == "quests", "Ignore a stale link in combat")
	bag.state.combat = false
	second.change = {"haste": 1}
	bag.refresh(bag.state)
	check(bag.lore.text.contains("Review 2 upgrades in Bags"), "Count available upgrades")
	bag.lore.meta_clicked.emit("review_departure")
	check(bag.page == "bag" and bag.category == 6 and bag.items.size() == 2, "Show only better items")
	first.erase("change")
	bag.refresh(bag.state)
	check(bag.items.size() == 1 and bag.selection == "bag/" + second.id, "Stay in Better as items change")
	second.erase("change")
	bag.refresh(bag.state)
	check(bag.items.is_empty() and bag.shortcut.text == "Back to Rescue", "Finish reviewing")
	bag.shortcut.pressed.emit()
	check(bag.page == "quests" and bag.selection == "quests/confluence", "Return to the voyage")
	check(bag.action_id == "frontier:go" and not bag.lore.text.contains("review_departure"), "Keep departure manual")
	bag.show_page("bag")
	check(bag.category == 2 and bag.shortcut.text == "Bags & vault", "Restore normal bag navigation")
	bag.refresh(saved)


func _check_chapters() -> void:
	var watch := {
		"id": "watch", "name": "Watch", "level": 1, "done": true, "ready": false,
		"icon": "guard", "action": "", "description": "Three roads", "reward": "16 XP"
	}
	var quests := [watch]
	for branch in [["mine", 4], ["orchard", 6], ["waterline", 2]]:
		var offer := watch.duplicate()
		offer.merge({
			"id": branch[0], "name": branch[0], "previous": "watch", "level": branch[1],
			"done": false, "offer": true, "objective": "Speak to a local"
		}, true)
		quests.append(offer)
	bag.state.merge({"quests": quests, "level": 2, "pinned": "mine"}, true)
	bag.show_page("quests")
	var buttons := [bag.action, bag.secondary, bag.chapter]
	for i in buttons.size():
		bag._filter(bag.Journal.Tab.DONE, "quests/watch")
		var choice: Button = buttons[i]
		check(choice.visible and choice.text.contains("Lv %d" % (2 + i * 2)), "Follow-up level")
		check(not choice.get_rect().intersects(bag.lore.get_rect()), "Follow-up covers rewards")
		choice.pressed.emit()
		check(bag.selection == "quests/" + ["waterline", "mine", "orchard"][i], "Follow-up selection")
		check(not bag.chapter.visible and bag.state.pinned == "mine", "Follow-up changed tracking")
	check(quests[1].id == "mine" and quests[2].id == "orchard", "Changed quest data order")
	bag.state.level = 6
	bag._filter(bag.Journal.Tab.DONE, "quests/watch")
	check(bag.action_id == "chapter:orchard", "Level 6 offer missing")
	quests[2].done = true
	bag._filter(bag.Journal.Tab.DONE, "quests/watch")
	check(bag.action_id == "chapter:mine" and bag.chapter_id == "chapter:orchard", "Completed follow-up first")


func _check_journal_keys() -> void:
	for quest in bag.state.quests:
		quest.description = "Follow the trail.\n".repeat(36)
	for i in 12:
		var offer: Dictionary = bag.state.quests[1].duplicate()
		offer.id = "route%d" % i
		offer.name = "Route %d" % i
		bag.state.quests.append(offer)
	bag._filter(bag.Journal.Tab.OFFERS)
	await process_frame
	await process_frame
	if root.gui_get_focus_owner():
		root.gui_get_focus_owner().release_focus()
	await key(KEY_TAB)
	check(root.gui_get_focus_owner() == bag.filters.get_child(0), "Tab enters Journal")
	await key(KEY_TAB, true)
	check(root.gui_get_focus_owner() == bag.close_button, "Reverse Tab stays inside Journal")
	var last := bag.list.get_child(-1)
	for i in bag.filters.get_child_count() + bag.list.get_child_count():
		await key(KEY_TAB)
	check(root.gui_get_focus_owner() == last and bag.scroll.scroll_vertical > 0, "Reveal last quest")
	await key(KEY_ENTER)
	check(bag.rows[bag.selection] == last, "Select last quest")
	await key(KEY_PAGEDOWN)
	check(bag.lore.get_v_scroll_bar().value > 0, "Read long quest")
	await key(KEY_PAGEUP)
	check(bag.lore.get_v_scroll_bar().value == 0, "Return to quest start")
	var openings := []
	bag.gestures_requested.connect(func(): openings.append(bag.visible))
	bag._filter(bag.Journal.Tab.GUIDE)
	check(bag.action_id == "open_log" and bag.secondary.visible and bag.secondary.text == "Gestures", "Gesture picker from first guide page")
	bag._select("quests/guide_song")
	check("/emotes" in bag.lore.get_parsed_text(), "Show gesture commands")
	bag.secondary.pressed.emit()
	check(openings == [false], "Close guide before opening gesture picker")


func _check_party_pages() -> void:
	bag.handle_escape()
	var members := []
	var roster := []
	for id in ["alden", "mira"]:
		members.append({
			"id": str(members.size()), "hero_id": id, "name": id.capitalize(),
			"role": "Tank" if id == "alden" else "Healer", "hp": 32, "max_hp": 35,
			"mana": 70, "max_mana": 100, "level": 4,
		})
		var choices := []
		for i in 54:
			choices.append({
				"name": "Talent %d" % i, "rank": 2 if i == 52 else 0, "max_rank": 5,
				"learned": i == 52, "detail": "Benefit", "requires": [],
				"tier": floori((i % 18) / 4.), "column": i % 4
			})
		roster.append({"id": id, "role": members.back().role, "talents": {
			"trees": ["First", "Second", "Third"], "xp": 190, "next": 220,
			"spent": 2, "available": 3, "max_points": 51, "choices": choices,
			"techniques": [], "at_camp": true
		}})
	bag.refresh({
		"gold": 6, "message": "", "inventory": [], "skills": [], "combat": false, "level": 4,
		"leader": 0, "party": members, "roster": roster, "mount": {"model": "bay"}
	})
	bag.show_page("spellbook")
	bag.grimoire.faces[1].pressed.emit()
	var bounds := bag.grimoire.get_global_rect()
	bag.grimoire.party.pressed.emit()
	await process_frame
	check(bag.company.is_visible_in_tree() and bag.shortcut.is_visible_in_tree(), "Party with stable")
	check(bag.company.kit.get_parsed_text().contains("Talent 52   2/5"), "Party shows talent rank")
	check(bag.training.murals == null and bag.training.portraits.is_empty(), "Talent art loaded before visiting Talents")
	bag.company.kit.meta_clicked.emit("52")
	var mural := bag.training.murals
	var first_icon: AtlasTexture = bag.training.portraits.front()
	check(mural != null and first_icon.atlas != null, "Missing talent art")
	check(bag.training.selected == 52 and bag.training.is_visible_in_tree(), "Inspect learned talent")
	for test in ["party", "talents", "spellbook", "party"]:
		bag.show_page(test)
		check(bag.current_page() == test and bag.selection == "party/1", "Keep selected hero on " + test)
		check(bag.grimoire.get_global_rect() == bounds and not bag.frame.visible, "Keep grimoire on " + test)
	check(bag.training.murals == mural and bag.training.portraits.front() == first_icon, "Talent art reloaded")
	bag.company.sections[4].pressed.emit()
	check(bag.details.is_visible_in_tree() and bag.scroll.is_visible_in_tree(), "Boons visible")
	bag.grimoire.books.pressed.emit()
	check(bag.selection == "party/1" and bag.book.visible, "Return to hero from boons")
	bag.show_page("party")
	bag.company.options.pressed.emit()
	bag.handle_escape()
	check(bag.visible and not bag.company.menu.visible, "Dismiss Party navigation")
	bag.show_page("bag")
	check(bag.scroll.get_parent() == bag.frame and bag.shortcut.get_parent() == bag.frame, "Restore bag controls")

func _check_battle_supplies() -> void:
	var bottle := {
		"id": "fen_draught", "name": "Moonrush draught", "icon": "potion", "use": "Restore mana",
		"restore_mana": 32, "quantity": 1, "slot": "", "description": "", "value": 4, "equipped": false
	}
	bag.state.combat = true
	bag.state.inventory = [bottle]
	bag.refresh(bag.state)
	bag._detail(bottle)
	check(not bag.action.disabled and bag.action_id == "consume:fen_draught", "Use draught in combat")
	bottle.use_block = "Potion 9s"
	bag._detail(bottle)
	check(bag.action.disabled and bag.action.text == "Potion 9s", "Show shared potion cooldown")
	bottle.erase("use_block")
	bottle.erase("restore_mana")
	bottle.dispel = "curse"
	bottle.id = "ferry_seal"
	bottle.use = "Break curse"
	bag._detail(bottle)
	check(not bag.action.disabled and bag.action_id == "consume:ferry_seal", "Break curse in combat")
	bottle.use_block = "No nearby curse"
	bag._detail(bottle)
	check(bag.action.disabled and bag.action.text == "No nearby curse", "Keep seal when healthy")
	bottle.erase("dispel")
	bottle.erase("use_block")
	bottle.use = "Drink"
	bag._detail(bottle)
	check(bag.action.disabled and bag.action.text == "In combat", "Keep water out of combat")


func _check_recovery_focus() -> void:
	var stock := []
	for use in ["", "Drink", "Bandage", "Eat"]:
		var id: String = "filings" if use.is_empty() else use.to_lower()
		stock.append({
			"id": id, "name": id.capitalize(), "icon": "gem", "use": use, "quantity": 2,
			"slot": "", "description": "", "value": 1, "equipped": false
		})
	bag.show_page("party")
	bag.bag_selection = ""
	bag.bag_filter = 0
	bag.state.inventory = stock
	bag.state.combat = false
	bag.state.leader = 0
	bag.state.party[0].merge({"hp": 19, "max_hp": 37, "mana": 56}, true)
	bag.state.party[1].mana = 20
	bag.show_page("bag")
	await process_frame
	check(bag.selection == "bag/eat", "Prefer food over water for a wounded leader")
	check(bag.Journal.supply_label(bag.state) == "Eat", "Bags label • Prefer food over water for a wounded leader")
	stock[3].manual_supply = true
	check(bag.Journal.supply_label(bag.state) == "Bandage", "Save a special meal when a bandage is ready")
	check(bag.Journal.supply_key(bag) == "bag/eat", "Manual supply browsing includes special meals")
	stock[2].manual_supply = true
	stock[1].manual_supply = true
	check(bag.Journal.supply_label(bag.state).is_empty(), "Never recommend quest stock to the party")
	for item in stock:
		item.erase("manual_supply")
	bag._filter(2, "bag/drink")
	bag.close_all()
	bag.show_page("bag")
	check(bag.category == 2 and bag.selection == "bag/drink", "Keep an explicit choice while wounded")
	bag.state.leader = 1
	check(bag.Journal.supply_key(bag, true) == "bag/drink", "Use the current leader's mana")
	bag.state.combat = true
	check(bag.Journal.supply_key(bag, true).is_empty(), "No water during combat")
	check(bag.Journal.supply_label(bag.state) == "", "Bags label • No water during combat")
	bag.state.leader = 0
	check(bag.Journal.supply_key(bag, true) == "bag/bandage", "Bandage a wounded leader in combat")
	stock[2].use_block = "Requires First Aid"
	check(bag.Journal.supply_key(bag, true).is_empty(), "Respect bandage requirements")
	bag.state.combat = false
	stock.pop_back()
	check(bag.Journal.supply_key(bag, true) == "bag/drink", "Still offer water without food")
	bag.state.party[0].mana = 100
	check(bag.Journal.supply_key(bag, true).is_empty(), "Never focus a blocked bandage")
	check(bag.Journal.supply_label(bag.state) == "", "Bags label • Never focus a blocked bandage")
	stock[2].erase("use_block")
	check(bag.Journal.supply_key(bag, true) == "bag/bandage", "Fall back to a ready bandage")
	check(bag.Journal.supply_label(bag.state) == "Bandage", "Bags label • Fall back to a ready bandage")
	bag.state.party[0].hp = 35
	check(bag.Journal.supply_key(bag, true).is_empty(), "Leave normal Bags alone above the threshold")
	check(bag.Journal.supply_key(bag) == "bag/bandage", "Guide can focus supplies for light wounds")
	bag.state.party[1].merge({"name":"Mira", "hero_id":"mira", "hp":30, "max_hp":30, "mana":10, "max_mana":100}, true)
	stock[1].share = [{"hero":"mira"}]
	check(bag.Journal.supply_key(bag, true) == "bag/drink", "Open on a thirsty companion’s drink")
	check(bag.Journal.supply_label(bag.state) == "Drink", "Bags label • Open on a thirsty companion’s drink")
	bag.state.party[1].hp = 8
	stock[2].share = [{"hero":"mira", "block":"Move closer"}]
	check(bag.Journal.supply_key(bag, true) == "bag/drink", "Skip an unreachable dressing")
	stock[2].share[0].erase("block")
	stock[2].use_block = "Recently bandaged"
	check(bag.Journal.supply_key(bag, true) == "bag/bandage", "Separate the helper and patient cooldowns")
	bag.state.combat = true
	check(bag.Journal.supply_key(bag, true) == "bag/bandage", "Find the combat dressing")
	bag.state.combat = false
	bag.state.party[0].hp = 0
	check(bag.Journal.supply_key(bag, true).is_empty(), "No supplies for a fallen leader")
	bag.state.party[0] = {}
	check(bag.Journal.supply_key(bag, true).is_empty(), "Ignore preview characters without vitals")
	bag.state.leader = -1
	check(bag.Journal.supply_key(bag, true).is_empty(), "Ignore missing leaders")


func _check_companion_keys() -> void:
	bag.state.leader = 0
	bag.state.party = [
		{"name":"Alden", "hero_id":"alden", "hp":37, "max_hp":37, "mana":100, "max_mana":100},
		{"name":"Rook", "hero_id":"rook", "hp":18, "max_hp":30, "mana":12, "max_mana":100},
		{"name":"Mira", "hero_id":"mira", "hp":10, "max_hp":30, "mana":6, "max_mana":100},
	]
	for use in ["Bandage", "Drink"]:
		var item := {
			"id":use.to_lower(), "name":use, "icon":"gem", "use":use, "quantity":3, "value":2,
			"slot":"", "description":"", "equipped":false, "share":[{"hero":"rook"}, {"hero":"mira"}]
		}
		bag.state.inventory = [item]
		bag.refresh(bag.state)
		bag.show_page("bag")
		bag._filter(0, "bag/" + item.id)
		await process_frame
		bag.secondary.grab_focus()
		await key(KEY_TAB)
		check(bag.chapter.has_focus(), "Tab reaches the second patient")
		bag.state.party[2].hp += 1
		bag.refresh(bag.state)
		check(bag.chapter.has_focus(), "Keep the focused patient on refresh")
		bag.secondary.grab_focus()
		item.share.pop_front()
		bag.refresh(bag.state)
		check(not bag.secondary.has_focus(), "Do not transfer focus when a recovered patient drops out")
		item.share.push_front({"hero":"rook", "block":"Move closer"})
		bag.refresh(bag.state)
		bag.capacity.grab_focus()
		await key(KEY_TAB, true)
		check(bag.chapter.has_focus(), "Reverse Tab reaches a companion when the other is unavailable")
		check(commands.is_empty(), "Focusing a patient must not spend an item")
		await key(KEY_ENTER)
		check(commands == ["consume:" + item.id + ":alden:mira"] and not bag.visible, "Confirm the second recipient and resume play")
		commands.clear()

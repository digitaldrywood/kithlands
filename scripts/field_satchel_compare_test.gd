extends SceneTree
## Two live inventory records, no server commands from changing focus.
const Satchel := preload("res://satchel.gd")
var failures := 0
var orders := PackedStringArray()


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
	var bag := Satchel.new()
	root.add_child(bag)
	bag.ordered.connect(func(id): orders.append(id))
	var worn := {
		"id":"gear-1", "equipped":true, "owner_name":"Alden", "owner_id":"alden",
		"slot":"body", "role":"Tank", "name":"Heron", "icon":"armor", "level":6,
		"armor":7, "description":"", "rarity":"uncommon", "quantity":1, "value":12
	}
	var oak := worn.duplicate()
	oak.merge({
		"id":"gear-2", "name":"Oak", "equipped":false, "armor":10, "change":{"armor":3}
	}, true)
	oak.erase("owner_name")
	oak.erase("owner_id")
	var frame := {
		"inventory":[worn, oak], "leader":0, "skills":[], "combat":false,
		"message":"", "gold":0, "level":6, "cast":"",
		"party":[{"name":"Mira","role":"Healer","hero_id":"mira"},{"name":"Alden","role":"Tank","hero_id":"alden"}]
	}
	bag.refresh(frame)
	bag.show_page("bag", "departure")
	bag.secondary.pressed.emit()
	check(bag.page == "equipment" and orders.is_empty(), "Inspect a departure upgrade")
	bag.handle_escape()
	check(bag.page == "bag" and bag.category == 6 and bag.selection == "bag/gear-2", "Restore departure selection")
	check(bag.shortcut.text == "Back to Rescue" and orders.is_empty(), "Keep voyage return after inspection")
	bag.show_page("bag")
	bag._filter(6) # Better
	check(bag.selection == "bag/gear-2" and bag.action.text == "Equip Alden", "active wearer")
	check(bag.compare.visible and bag.compare.text == "View worn", "worn shortcut")
	check(not bag.action.get_rect().intersects(bag.compare.get_rect()), "overlap on left")
	check(not bag.secondary.get_rect().intersects(bag.compare.get_rect()), "overlap on right")
	bag.compare.pressed.emit()
	check(bag.category == 0 and bag.selection == "bag/gear-1", "reach worn outside filter")
	check("On Alden" in bag.subtitle.text and "switch to Oak" in bag.lore.text, "wearer and swap")
	bag.compare.pressed.emit()
	check(bag.selection == "bag/gear-2" and orders.is_empty(), "browse without equip")
	bag._filter(6)
	bag.secondary.grab_focus()
	await key(KEY_ENTER)
	check(bag.page == "equipment" and orders.is_empty(), "inspect without equip")
	var gear := bag.equipment
	gear.inspected = oak
	gear.inspected.salvage_hint = "Recover leather"
	await key(KEY_TAB)
	check(gear.try_on.has_focus(), "start with preview")
	await key(KEY_ENTER)
	check(gear.compare and orders.is_empty(), "preview without equipping")
	await key(KEY_TAB)
	check(gear.equip.has_focus(), "equip after preview")
	await key(KEY_TAB)
	check(gear.protect.has_focus(), "lock after equip")
	gear.improve.salvage.grab_focus()
	await key(KEY_ENTER)
	check(gear.modal.visible and gear.back.has_focus(), "default to Back before salvage")
	await key(KEY_TAB, true)
	check(gear.confirm.has_focus(), "reverse tab inside confirmation")
	await key(KEY_RIGHT)
	check(gear.back.has_focus(), "confirmation retains arrow focus")
	bag.handle_escape()
	check(not gear.modal.visible and gear.improve.salvage.has_focus(), "cancel restores focus")
	gear.try_on.disabled = true
	gear.equip.grab_focus()
	await key(KEY_TAB, true)
	check(bag.close_button.has_focus(), "skip disabled preview")
	await key(KEY_TAB)
	check(gear.equip.has_focus() and orders.is_empty(), "wrap to equip without ordering")
	await key(KEY_ENTER)
	check(orders == PackedStringArray(["outfit:alden:wear:gear-2"]), "keyboard equip once")
	orders.clear()
	gear.fitting_until = 0
	bag.show_page("bag")
	check(bag.category == 6 and bag.selection == "bag/gear-2", "return from inspect")
	bag._perform(false)
	bag._perform(false)
	var wear := "outfit:alden:wear:gear-2"
	check(orders == PackedStringArray([wear]), "double tap sent a second wear request")
	orders.clear()
	check(bag.category == 6 and bag.action.text == "Equip Alden", "no optimistic equip")
	var changed := frame.duplicate(true)
	var now: Dictionary = changed.inventory[1]
	now.equipped = true
	now.owner_name = "Alden"
	now.owner_id = "alden"
	now.erase("change")
	var old: Dictionary = changed.inventory[0]
	old.equipped = false
	old.erase("owner_id")
	old.erase("owner_name")
	old.change = {"armor":-3}
	bag.refresh(changed)
	check(bag.category == 0 and bag.selection == "bag/gear-2", "follow confirmed equip")
	bag._perform(false)
	bag._perform(false)
	check(orders.is_empty(), "fast refresh turned the tap into unequip")
	bag.equipment.fitting_until = 0
	bag._perform(false)
	bag._perform(false)
	var remove := "outfit:alden:remove:gear-2"
	check(orders == PackedStringArray([remove]), "double tap sent a second removal request")
	orders.clear()
	check("switch to Heron" in bag.lore.text and "Lose" in bag.lore.text, "reverse comparison")
	bag.compare.pressed.emit()
	check(bag.selection == "bag/gear-1", "former gear reachable")
	bag.compare.pressed.emit()
	changed.inventory.pop_front()
	bag.refresh(changed)
	check(not bag.compare.visible, "removed item leaked into comparison")
	bag._filter(3)
	bag.refresh(frame)
	check(bag.selection == "bag/gear-2" and bag.category == 0, "follow item leaving Worn")
	var blocked := frame.duplicate(true)
	blocked.inventory[1].erase("change")
	blocked.inventory[1].requirement = "Requires level 8"
	bag.refresh(blocked)
	check(not bag.compare.visible and bag.action.disabled, "respect requirements")
	check(orders.is_empty(), "comparison produced additional commands")
	bag.hide()
	var contract := {"id":"brin", "active":false, "bring":"alden", "available":true, "booked":true, "description":"Protect the stair.", "bonus":"Bring Brin", "objective":"Ready", "reward":"30 gold"}
	var hero := {"id":"brin", "name":"Brin", "title":"Stonebreaker", "swap":{"slot":1, "orders":"auto", "max_hp":44, "power":7, "armor":6, "worn":1}}
	frame.roster = [hero]
	frame.can_swap = true
	frame.party[1].merge({"max_hp":38, "power":5, "armor":3})
	bag.state = frame
	var lines := PackedStringArray()
	bag._contract_details(contract, lines)
	check(bag.chapter_id == "review_contract:contract:bring:brin:alden", "missing booked review")
	bag.contract_review = bag.chapter_id.trim_prefix("review_contract:")
	lines.clear()
	bag._contract_details(contract, lines)
	check(bag.action_id == bag.contract_review and "Replaces Alden" in "\\n".join(lines), "wrong swap preview")
	frame.party[1].hero_id = "sol"
	bag._contract_details(contract, PackedStringArray())
	check(bag.contract_review == "" and bag.action_id == "contract:depart:brin", "stale contract review")
	bag.contract_swap_until = Time.get_ticks_msec() + 450
	bag._perform(false)
	check(orders.is_empty(), "double click departed")
	await process_frame
	await process_frame
	bag.queue_free()
	await process_frame
	print("Satchel comparison failures: ", failures)
	quit(1 if failures else 0)

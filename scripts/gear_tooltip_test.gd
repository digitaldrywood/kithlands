extends SceneTree
const Equipment := preload("res://equipment.gd")


func _initialize() -> void:
	call_deferred("_test")


func _test() -> void:
	var panel := Equipment.new()
	root.add_child(panel)
	var item := {"change": {"power": -1, "armor": 0, "mana": 0, "haste": 1, "ward": -1}}
	var original := item.duplicate(true)
	var hint := panel.change_summary(item, false).replace("\u00a0", " ")
	assert(hint == "Gain   +1% Haste\nLose   -1 Power   ·   -1% Ward")
	assert(panel.is_tradeoff(item) and not panel.is_upgrade(item))
	assert(not panel.bag_filter(item, 6))
	assert(panel.change_summary(item).count("[/color]") == 2)
	assert(item == original)
	item.change = {"armor": 1, "loss": "Weirguard 2pc"}
	assert(not panel.is_upgrade(item) and panel.is_tradeoff(item))
	assert(panel.change_summary(item, false).contains("Lose   Weirguard 2pc"))
	item.change = {"power": 0, "mana": 0, "armor": 0}
	assert(panel.change_summary(item) == "No change to rated stats")
	assert(not panel.is_upgrade(item) and not panel.is_tradeoff(item))
	item.change = {"gain": "Weirguard 2pc"}
	assert(panel.is_upgrade(item) and panel.bag_filter(item, 6))
	assert(not panel.is_tradeoff(item))
	assert(not panel.is_upgrade({}) and not panel.is_tradeoff({}))
	var worn := {"id": "old", "equipped": true, "level": 1, "slot": "head"}
	var spare := {"id": "new", "equipped": false, "level": 1, "slot": "head", "change": {"armor": 1}}
	var better := spare.merged({"id": "better", "level": 2}, true)
	var locked := spare.merged({"id": "locked", "level": 3, "requirement": "Level 3"}, true)
	var reserved := spare.merged({"id": "reserved", "level": 4, "owner_id": "other"}, true)
	var trade := spare.merged({"id": "trade", "level": 5, "change": {"armor": 2, "power": -1}}, true)
	for candidate in [locked, worn, reserved, trade]:
		panel._consider_upgrade(candidate)
	assert(panel.upgrades.is_empty())
	for candidate in [spare, better, locked, reserved, trade]:
		panel._consider_upgrade(candidate)
	assert(panel.upgrades.head.id == "better")
	var options := [trade, better, worn, spare]
	options.sort_custom(panel._choice_before)
	assert(options[0] == worn and options[1] == panel.upgrades.head)
	var kit := panel.change_kit
	var owner := {"head": worn.merged({"name": "Watch helm"})}
	var helm := spare.merged({"pack_id": "alden", "name": "Fitted helm", "upgrade": 2})
	var boots := {"id": "feet", "slot": "feet", "name": "Felt boots", "pack_id": "alden"}
	var slots := {"head": "Head", "feet": "Boots"}
	kit.refresh([helm, boots], "alden", slots, owner)
	assert(not kit.blocked and kit.detail.contains("Fitted helm +2"))
	assert(kit.detail.contains("To pack   ·   Watch helm") and kit.detail.contains("Felt boots"))
	panel.current = {"name": "Alden"}
	panel.who = "alden"
	var commands := PackedStringArray()
	panel.ordered.connect(func(command): commands.append(command))
	panel._review("kit")
	kit.refresh([helm.merged({"id": "lookalike"}, true), boots], "alden", slots, owner)
	panel._commit()
	assert(commands.is_empty() and not panel.modal.visible)
	kit.refresh([helm, boots], "alden", slots, owner)
	panel._review("kit")
	panel._commit()
	assert(commands == PackedStringArray(["kit:alden:new,feet"]))
	kit.refresh([helm, boots, helm.merged({"id": "another", "requirement": "Level 6"}, true)], "alden", slots, owner)
	assert(kit.blocked and kit.detail.contains("Level 6") and kit.detail.contains("one spare for Head"))
	panel.free()
	print("PASS gear gains, losses, neutral swaps, set changes and upgrade filter")
	quit()

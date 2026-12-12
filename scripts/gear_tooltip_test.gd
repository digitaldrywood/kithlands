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
	panel.free()
	print("PASS gear gains, losses, neutral swaps, set changes and upgrade filter")
	quit()

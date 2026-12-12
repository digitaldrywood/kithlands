extends SceneTree
## A handoff can replace the available filters while the menu is open.
const Compass := preload("res://compass_options.gd")
const Satchel := preload("res://satchel.gd")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var compass := Compass.new()
	root.add_child(compass)
	compass.permission(true)
	compass.enemies = true
	var herb := {"name": "Herbalism", "icon": "herb", "learned": true}
	var ore := {"name": "Mining", "icon": "ore", "learned": false}
	compass.surveys({"survey_filters": [herb, ore], "survey": true})
	assert(compass.trades == [herb])
	compass.trade_page = true
	compass.permission(false)
	compass.surveys({"survey_filters": [ore]})
	assert(not compass.trade_page and not compass.allowed and compass.trades.is_empty())
	compass._trade_pressed(2)
	var bag := Satchel.new()
	root.add_child(bag)
	bag.hide()
	bag.state = {
		"party": [{"primaries": ["Weaving"]}, {"primaries": ["Alchemy"]}],
		"leader": 0,
		"recipes": [
			{"profession": "Alchemy", "needs": {"leaf": 2}},
			{"profession": "Weaving", "needs": {"leaf": 1}},
			{"profession": "Alchemy", "needs": {"leaf": 1}},
		],
	}
	bag._group_supplies()
	assert(bag.material_uses.leaf == "Weaving")
	bag.state.leader = 1
	bag._group_supplies()
	assert(bag.material_uses.leaf == "Alchemy")
	print("Handoff filters, stale input and shared ingredient grouping passed")
	quit()

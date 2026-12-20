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
	var commands: Array[String] = []
	bag.ordered.connect(func(command): commands.append(command))
	bag.page = "craft"
	bag.notebook.notes = {
		"leaf": {"name": "Leaf", "hint": "Herbalism", "trade": "Herbalism"},
		"root": {"name": "Root", "hint": "Herbalism", "trade": "Herbalism", "also": "Mining"}
	}
	var recipe := {"needs": {"leaf": 2, "root": 1}}
	bag.state.survey_filters = [herb, ore]
	var text := bag.notebook.ingredients(bag, recipe)
	assert(text.count("survey/Herbalism/track") == 1 and not "survey/Mining" in text)
	bag.state.professions = [{"name": "Herbalism", "learned": false}]
	assert("Learn Herbalism to gather" in bag.notebook.ingredients(bag, recipe))
	bag.state.professions[0].learned = true
	assert(not "Learn Herbalism to gather" in bag.notebook.ingredients(bag, recipe))
	bag.notebook.follow("survey/Herbalism/track", bag)
	assert(commands == ["survey:Herbalism:track"])
	bag.state.survey = true
	assert("survey/Herbalism/off" in bag.notebook.ingredients(bag, recipe))
	bag.notebook.follow("survey/Herbalism/track", bag)
	bag.notebook.follow("survey/Mining/track", bag)
	assert(commands.size() == 1)
	bag.notebook.follow("survey/Herbalism/off", bag)
	assert(commands.back() == "survey:Herbalism:off")
	bag.state.muted_trades = ["Herbalism"]
	assert("survey/Herbalism/track" in bag.notebook.ingredients(bag, recipe))
	bag.state.inventory = [{"id": "leaf", "quantity": 2}, {"id": "root", "quantity": 1}]
	assert(not "survey/" in bag.notebook.ingredients(bag, recipe))
	bag.state.survey_filters = [ore]
	bag.notebook.follow("survey/Herbalism/track", bag)
	assert(commands.size() == 2)
	bag.notebook.notes.hide = {"name": "River hide", "recipe": "cure"}
	var local := {
		"id": "local_alden", "name": "Breadboat curing", "station": "cook",
		"output": "hide", "technique": {"learned": false}
	}
	bag.state.workshop = {"station": "cook"}
	bag.state.recipes.append(local)
	var hunt := {"id": "call_rare_alden", "needs": {"hide": 1}}
	text = bag.notebook.ingredients(bag, hunt)
	assert("[url=cure]" in text and "[url=local_alden]How to learn" in text)
	local.technique.learned = true
	assert("[url=local_alden]Local recipe" in bag.notebook.ingredients(bag, hunt))
	bag.state.workshop.station = "forge"
	assert("local_alden" not in bag.notebook.ingredients(bag, hunt))
	bag.state.workshop.station = "cook"
	bag.state.inventory.append({"id": "hide", "quantity": 1})
	assert("local_alden" not in bag.notebook.ingredients(bag, hunt))
	print("Recipe tracking and stale actions passed")
	print("Handoff filters, stale input and shared ingredient grouping passed")
	quit()

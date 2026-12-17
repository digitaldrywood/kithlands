extends SceneTree
## Run with the staged expedition project and this script's absolute path.

const Satchel := preload("res://satchel.gd")
var commands := PackedStringArray()
var failures := 0


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, what: String) -> void:
	if not ok:
		push_error(what)
		failures += 1


func _run() -> void:
	var bag := Satchel.new()
	root.add_child(bag)
	bag.ordered.connect(func(id): commands.append(id))
	bag.state = {
		"professions": [
			{"name": "Blacksmithing", "supports": ["Mining"], "learned": false},
			{"name": "Herbalism", "supports": [], "learned": true},
			{"name": "Logging", "supports": [], "learned": true}
		],
		"party": [{"primaries": ["Herbalism"]}, {"primaries": ["Logging"]}],
		"leader": 0
	}
	check(bag._gather_trade() == "Herbalism", "directly learned gathering")
	bag.state.leader = 1
	check(bag._gather_trade() == "Logging", "gathering after handoff")
	bag.state.nearby = [{"id": "iron", "missing_trade": "Mining"}]
	check(bag._gather_trade() == "Mining", "nearby resource requirement")
	var item := {
		"id": "mint", "name": "River mint", "slot": "", "description": "For weaving.",
		"icon": "herb", "value": 5, "quantity": 1, "equipped": false,
		"lot": {"label": "Buy ×3", "command": "lot:buy:test", "detail": "15 gold"}
	}
	var state := {
		"vendor": true, "combat": false, "market": "Test market", "gold": 15, "message": "",
		"shop": [item], "inventory": [{"id": "mint", "quantity": 7}]
	}
	bag.refresh(state)
	bag.show_page("shop")
	check("In bag    7" in bag.lore.text, "stock must come from inventory")
	bag._perform(false)
	check("7 to 8" in bag.lore.text and "15 to 10" in bag.lore.text, "purchase projection")
	bag._perform(true)
	check(commands.is_empty() and bag.review_ids == "", "cancel")
	for change in ["gold", "market", "vendor", "combat", "stock", "price", "gone"]:
		bag._perform(false)
		var stale: String = bag.action_id
		var next := state.duplicate(true)
		match change:
			"gold": next.gold += 1
			"market": next.market = "Another stall"
			"vendor": next.vendor = false
			"combat": next.combat = true
			"stock": next.inventory[0].quantity -= 1
			"price": next.shop[0].value += 1
			"gone": next.shop = []
		bag.refresh(next)
		check(bag.review_ids == "", "discard stale review on " + change)
		bag.Exchange.handle_review(bag, stale)
		check(commands.is_empty(), "stale action on " + change)
		bag.refresh(state)
	bag._perform(true)
	check("In bag    7" in bag.lore.text and "15 gold" in bag.lore.text, "batch review")
	bag._perform(false)
	check(commands == PackedStringArray(["lot:buy:test"]), "pass through exact batch quote")
	state.inventory = []
	state.shop[0].erase("lot")
	state.gold = 5
	bag.refresh(state)
	check("In bag    0" in bag.lore.text, "missing inventory entry")
	bag._perform(false)
	var paid: String = bag.action_id
	bag._perform(false)
	bag.Exchange.handle_review(bag, paid)
	check(commands == PackedStringArray(["lot:buy:test", "buy:mint"]), "single confirmation")
	state.gold = 4
	bag.refresh(state)
	check(bag.action.disabled and "Need 1 more gold" == bag.action.text, "insufficient gold")
	var trade := state.duplicate(true)
	var fish := item.duplicate(true)
	fish.merge({"id": "brook", "name": "Brook trout", "value": 3}, true)
	fish.erase("lot")
	trade.inventory = [item, fish]
	trade.pinned = "brew"
	trade.quests = [{"id": "brew", "action": "use:market", "sale": "brook", "done": false}]
	trade.nearby = [{"id": "market", "label": "Trade"}]
	trade.market += "  ·  Market notes"
	bag.refresh(trade)
	bag.show_page("shop", "market")
	check(bag.category == 0 and bag.selection == "shop/mint", "keep opening on buy")
	bag._filter(1)
	check(bag.selection == "shop/brook" and bag.action_id == "sell:brook", "select fish after choosing Sell")
	check(commands == PackedStringArray(["lot:buy:test", "buy:mint"]), "no automatic sale")
	bag._perform(false)
	bag._perform(false)
	var after_sale := PackedStringArray(["lot:buy:test", "buy:mint", "sell:brook"])
	check(commands == after_sale, "one quest sale before the next frame")
	trade.inventory = [item]
	trade.gold += 3
	trade.quests[0].erase("sale")
	trade.quests[0].supply = "mint"
	trade.quests[0].objective = "Buy River mint"
	bag.refresh(trade)
	check(bag.selection.is_empty() and bag.action_id == "shop/mint", "offer a purchase preview after funding")
	bag._perform(false)
	check(bag.category == 0 and bag.selection == "shop/mint" and commands == after_sale, "view without purchasing")
	trade.quests[0].erase("supply")
	trade.quests[0].sale = "brook"
	trade.inventory = [item, fish]
	trade.market = "Other market"
	trade.nearby = [{"id": "other", "label": "Trade"}]
	bag.refresh(trade)
	bag._filter(1)
	check(bag.selection.is_empty() and not bag.action.visible, "no default sale at another market")
	bag._select("shop/brook")
	check(bag.action_id == "sell:brook", "manual sale selection")
	trade.inventory = [item]
	bag.refresh(trade)
	bag._perform(false)
	check(bag.selection.is_empty() and bag.action_id.is_empty() and commands == after_sale, "never sell the next stack")
	_recipe_preview(bag)
	await _scaled_list(bag)
	bag.queue_free()
	await process_frame
	print("Trade review failures: ", failures)
	quit(1 if failures else 0)


func _scaled_list(bag: Satchel) -> void:
	for i in 12:
		var recipe: Dictionary = bag.state.recipes[0].duplicate(true)
		recipe.id = "example%d" % i
		bag.state.recipes.append(recipe)
	bag._update()
	bag.frame.scale = Vector2.ONE * 1.7
	bag.scroll.size.y = 220
	await process_frame
	await process_frame
	for key in ["craft/example5", "craft/example2", "craft/example11", "craft/first"]:
		bag._select(key)
		await bag._reveal_selection()
		await process_frame
		var row: Rect2 = bag.rows[key].get_global_rect()
		var clip := bag.scroll.get_global_rect().grow(1.)
		check(row.position.y >= clip.position.y and row.end.y <= clip.end.y, "clipped choice " + key)


func _recipe_preview(bag: Satchel) -> void:
	var starter := {
		"id": "bind", "name": "River bindings", "output": "wrap", "level": 1,
		"needs": {"flax": 2}, "station": "craft", "station_name": "Camp workbench",
		"profession": "Weaving", "can_make": false, "ingredients": "2 Flax"
	}
	var cloth := {"slot": "wrists", "armor_type": "Cloth", "role": "Healer", "fit": "Healer/Cloth", "base": "+1 armor"}
	var harder := starter.duplicate(true)
	harder.id = "second"
	harder.needs.mint = 1
	var first := starter.duplicate(true)
	first.id = "first"
	first.output = "broth"
	var recipes := [first, harder, starter]
	var state := {
		"recipes": recipes, "craft_wearers": {"Healer/Cloth": "Alden"}, "level": 1,
		"gold": 0, "message": "", "combat": false, "inventory": [],
		"professions": [{"name": "Weaving", "level": 1, "learned": true}],
		"world": {"sites": [{"id": "bench", "name": "Bench", "x": 0., "z": 0.}], "recipe_gear": {"wrap": cloth}}
	}
	bag.refresh(state)
	bag.show_page("craft")
	check(bag._source() == [first, starter, harder] and recipes[1] == harder, "simple wearable recipe first")
	bag._select("craft/bind")
	check("Cloth Wrists" in bag.lore.text and "Alden" in bag.lore.text, "armor type and wearer")
	check("+1 armor" in bag.lore.text and "Empty slot" in bag.lore.text, "base stats and slot")
	check(bag.illustration.texture.region == bag.equipment.emblem("wrists").region, "wrist recipe icon")
	state.erase("world")
	var previews := PackedStringArray()
	bag.locate_service.connect(func(id): previews.append(id))
	var previous := commands.duplicate()
	state.services = {"craft": {"id": "bench", "name": "Camp workbench"}}
	bag.refresh(state)
	check(bag.secondary_id == "locate:bench", "map a distant bench")
	bag._perform(true)
	check(previews == PackedStringArray(["bench"]) and previous == commands, "preview without travel")
	state.station = "craft"
	state.nearby = [{"id": "bench", "label": "Open bench"}]
	bag.refresh(state)
	bag.show_page("craft", "bench")
	check(bag.selection == "craft/bind", "restore the chosen recipe at the station")
	var order := starter.duplicate(true)
	order.reserved = true
	order.can_make = true
	order.description = "Next batch for the weaver."
	state.recipes = [first, harder, order]
	bag.refresh(state)
	check(bag.action.text == "Fill order" and bag.action_id == "make:bind", "order action")
	check(order.description in bag.lore.text and "Alden" not in bag.lore.text, "order recipient")
	check("Cloth Wrists" not in bag.lore.text and "+1 armor" not in bag.lore.text, "no personal gear for an order")
	state.recipes = recipes
	bag.refresh(state)
	check("Cloth Wrists" in bag.lore.text and "Alden" in bag.lore.text, "personal preview after delivery")
	state.erase("station")
	state.erase("services")
	state.nearby = [{"id": "shop", "label": "Trade"}]
	bag.Exchange._service(bag, "shop", true, true)
	check(bag.action_id == "use:shop", "trade locally")
	state.nearby = []
	bag.Exchange._service(bag, "shop", true, true)
	check(bag.action_id == "locate:shop", "map a distant merchant")
	bag.show_page("craft")
	bag._select("craft/bind")
	state.inventory = [{"equipped": true, "role": "Healer", "slot": "wrists", "name": "Old cuffs"}]
	bag.refresh(state)
	check("Old cuffs" in bag.lore.text and "Empty slot" not in bag.lore.text, "current equipment")
	state.craft_wearers = {}
	bag.refresh(state)
	check("Alden" not in bag.lore.text and bag._source() == recipes, "no stale wearer after switching")
	state.party = [{"role": "DPS", "starter_prop": "Longbow"}]
	bag.notebook.gear["test"] = {"slot": "main_hand", "role": "DPS"}
	check(bag._art({"output": "test"}) == bag.HUD.RELICS.WORN.Longbow, "class-specific recipe icon")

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


func _gather_focus() -> void:
	var focus := preload("res://site_prompt.gd").GatherFocus.new()
	var source := {"id": "mint", "trade_helper": {"hero": "rook"}}
	var plant := {"id": "mint", "label": "River mint"}
	var rest := {"id": "camp", "label": "Rest"}
	var sites := {"mint": {"name": "River mint", "x": 3., "z": 0.}}
	var leader := {"hero_id": "rook", "hp": 12, "x": 0., "z": 0.}
	var data := {"leader": 0, "party": [{"hero_id": "alden"}, leader], "combat": false, "available": ["mint"]}
	focus.select(source)
	var options := [source]
	focus.prioritize(data, sites, options)
	check(options == [source], "wait for actual handoff")
	data.leader = 1
	options = [rest]
	focus.prioritize(data, sites, options)
	check(options[0].id == "mint" and options[0].preview == "3 m", "keep selected plant ahead of rest")
	options = [rest, plant]
	focus.prioritize(data, sites, options)
	check(options == [plant, rest], "reuse nearby action once")
	for change in ["move", "switch", "combat", "gone", "gathering", "other"]:
		focus.select(source)
		focus.prioritize(data, sites, [rest])
		var frame := data.duplicate(true)
		match change:
			"move": frame.party[1].x = 1.
			"switch": frame.leader = 0
			"combat": frame.combat = true
			"gone": frame.available = []
			"gathering": frame.gathering = "mint"
			"other": focus.select(rest)
		options = [rest]
		focus.prioritize(frame, sites, options)
		focus.prioritize(data, sites, options)
		check(options == [rest], "release resource after " + change)


func _run() -> void:
	_gather_focus()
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
	bag.state.survey_filters = [{"name": "Logging", "learned": true}, {"name": "Herbalism", "learned": false}]
	bag.notebook.notes = {
		"moss": {"name": "Lantern nettle", "plate": "moss", "trade": "Herbalism", "also": "Logging", "hint": "Herbalism · Logging yields Fallen timber here."},
		"deadfall": {"name": "Fallen timber", "trade": "Logging", "hint": "Logging · Gather at woodland sites."}
	}
	var nettle := bag.notebook.ingredients(bag, {"needs": {"moss": 1}})
	check("trade/Herbalism" in nettle and "trade/Logging" not in nettle and "Track Logging" not in nettle, "nettle requires Herbalism")
	var timber := bag.notebook.ingredients(bag, {"needs": {"deadfall": 2}})
	check("trade/Logging" in timber and "survey/Logging/track" in timber, "track missing timber")
	var specimens := PackedStringArray()
	bag.notebook._samples(bag, {"name": "Logging"}, specimens)
	check("sample/moss" in "".join(specimens) and "sample/deadfall" not in "".join(specimens), "shared woodland specimen")
	bag.notebook.notes = {}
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
	check(not bag.mailbox.visible, "hide mail without server access")
	state.storage = {"mailbox": true}
	bag.refresh(state)
	check(bag.mailbox.visible and not bag.mailbox.get_rect().intersects(bag.coins.get_rect()), "separate mail from gold")
	state.erase("storage")
	bag.refresh(state)
	bag.mailbox.pressed.emit()
	check(not bag.mailbox.visible and bag.page == "shop", "reject stale mailbox press")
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
	fish.quest_sale = {"command": "lot:reserved:brook:test", "label": "Sell one fish", "detail": "Needed for supper"}
	bag.refresh(trade)
	bag._perform(false)
	check(bag.action_id == fish.quest_sale.command and commands == after_sale, "review protected sale")
	bag._perform(true)
	check(commands == after_sale and bag.review_ids.is_empty(), "cancel protected sale")
	bag._perform(false)
	bag._perform(false)
	after_sale.append(fish.quest_sale.command)
	check(commands == after_sale, "confirm protected sale")
	fish.erase("quest_sale")
	trade.inventory = [item]
	bag.refresh(trade)
	bag._perform(false)
	check(bag.selection.is_empty() and bag.action_id.is_empty() and commands == after_sale, "never sell the next stack")
	_works_review(bag)
	_release_review(bag)
	_after_training(bag)
	_secondary_training(bag)
	_recipe_preview(bag)
	await _scaled_list(bag)
	bag.queue_free()
	await process_frame
	print("Trade review failures: ", failures)
	quit(1 if failures else 0)


func _works_review(bag: Satchel) -> void:
	var process := {"command": "works:a:b:process:1", "verb": "Process", "cost": "Fern", "payout": "Paper"}
	var ship := {"command": "works:a:b:export:1", "verb": "Export", "cost": "Paper", "payout": "Gold"}
	var mill := {"id": "mill", "name": "Paper mill", "description": "Vale", "progress": "Open", "ready": true, "options": [process, ship]}
	var state := {"vendor": true, "combat": false, "market": "Vale", "gold": 12, "message": "", "works": [mill]}
	var expected := commands.duplicate()
	bag.refresh(state)
	bag.show_page("shop")
	bag._filter(4)
	for opt in mill.options:
		var secondary: bool = opt == ship
		var quote := {"label": opt.verb, "command": opt.command + ":review:1", "detail": "Needed for Mira"}
		opt.lot = quote
		bag.refresh(state)
		bag._perform(secondary)
		check(commands == expected and bag.action_id == quote.command and quote.detail in bag.lore.text, "review " + opt.verb)
		bag._perform(true)
		check(commands == expected and bag.review_ids.is_empty(), "cancel " + opt.verb)
		bag._perform(secondary)
		opt.erase("lot")
		bag.refresh(state)
		bag.Exchange.handle_review(bag, quote.command)
		check(commands == expected and bag.review_ids.is_empty(), "discard stale " + opt.verb)
		opt.lot = quote
		bag.refresh(state)
		bag._perform(secondary)
		bag._perform(false)
		expected.append(quote.command)
		check(commands == expected, "confirm " + opt.verb)
		opt.erase("lot")
		bag.refresh(state)
		bag._perform(secondary)
		expected.append(opt.command)
		check(commands == expected, "spend spare " + opt.verb)


func _after_training(bag: Satchel) -> void:
	var focus := preload("res://site_prompt.gd").GatherFocus.new()
	var plant := {"id": "mint", "label": "Gather mint", "missing_trade": "Herbalism"}
	var plot := {"id": "plot", "label": "Plant flax"}
	var hero := {"hero_id": "alden", "name": "Alden", "primaries": [], "x": 1., "z": 2., "hp": 24}
	var trade := {
		"name": "Alchemy", "level": 1, "xp": 0, "icon": "potion", "specialty": "",
		"editable": true, "learned": false, "primary": true, "supports": ["Herbalism"]
	}
	var data := {
		"party": [hero], "leader": 0, "combat": false, "professions": [trade],
		"gold": 10, "message": "", "inventory": [], "recipes": [],
		"available": ["mint"], "nearby": [plot, plant]
	}
	var sites := {"mint": {"name": "River mint"}}
	var before := commands.duplicate()
	bag.hide()
	bag.refresh(data)
	focus.study("mint", "Herbalism", hero)
	bag.show_trade("Alchemy", focus)
	check(bag.action_id == "trade:learn:Alchemy", "offer a supporting profession")
	bag._perform(false)
	before.append("trade:learn:Alchemy")
	hero.primaries.append("Alchemy")
	trade.learned = true
	plant.erase("missing_trade")
	bag.refresh(data)
	var options: Array = data.nearby.duplicate()
	focus.prioritize(data, sites, options)
	check(options == [plant, plot] and data.nearby[0] == plot, "return focus to the plant")
	check(bag.action_id == "gather_here:mint" and bag.action.text == "Gather mint", "offer the original harvest")
	bag.notebook.gather_after = Time.get_ticks_msec() + 1000
	bag._perform(false)
	check(commands == before and bag.visible, "repeated training click cannot gather")
	bag.notebook.gather_after = 0
	for key in ["combat", "gathering", "nearby", "available", "party"]:
		var stale := data.duplicate(true)
		match key:
			"combat": stale.combat = true
			"gathering": stale.gathering = "other"
			"nearby": stale.nearby = [plot]
			"available": stale.available = []
			"party": stale.party[0].hero_id = "rook"
		bag.state = stale
		bag._perform(false)
		check(commands == before and bag.visible, "discard stale gather after " + key)
	bag.state = data
	bag._perform(false)
	bag._perform(false)
	before.append("use:mint")
	check(commands == before and not bag.visible, "gather once and return to the field")
	bag.show_trade("Alchemy")
	check(bag.action_id == "review_release", "ordinary trade page retains profession management")
	bag.hide()


func _release_review(bag: Satchel) -> void:
	var trade := {
		"name": "Leatherworking", "level": 2, "xp": 1, "icon": "armor", "specialty": "",
		"editable": true, "learned": true, "primary": true, "supports": ["Logging", "Herbalism"],
		"loses": ["Leatherworking", "Logging"], "keeps": ["Herbalism"]
	}
	var party := []
	for id in ["alden", "rook"]:
		party.append({"hero_id": id, "name": id.capitalize(), "primaries": ["Leatherworking", "Alchemy"]})
	var data := {
		"party": party, "leader": 0, "combat": false, "professions": [trade],
		"gold": 10, "message": "", "inventory": [], "recipes": []
	}
	bag.hide()
	bag.refresh(data)
	bag.show_trade(trade.name)
	var before := commands.duplicate()
	var review_area := bag.action.get_rect()
	bag._perform(false)
	check(not review_area.intersects(bag.secondary.get_rect()), "confirmation clear of review button")
	check("Logging" in bag.lore.text and "Still available" in bag.lore.text, "review shared gathering")
	bag._perform(false)
	check(commands == before and bag.review_ids.is_empty(), "repeat click keeps profession")
	trade.choice = true
	trade.path = "Maker"
	bag.refresh(data)
	bag.notebook.follow("release/Leatherworking", bag)
	var stale: String = bag.secondary_id
	data.leader = 1
	bag.refresh(data)
	bag.Exchange.handle_review(bag, stale)
	check(commands == before and bag.review_ids.is_empty(), "discard release after handoff")
	bag.notebook.follow("release/Leatherworking", bag)
	var approved: String = bag.secondary_id
	bag._perform(true)
	bag.Exchange.handle_review(bag, approved)
	before.append("trade:forget:Leatherworking:rook")
	check(commands == before, "confirm once for the reviewed hero")
	bag.hide()


func _secondary_training(bag: Satchel) -> void:
	var aid := {
		"name": "First Aid", "rank": "Untrained", "lesson": "Learn at the workbench.",
		"train": "trade:train:First Aid:75:alden", "level": 1, "learned": false
	}
	var recipe := {
		"id": "bandage", "name": "Flax bandage", "profession": "First Aid",
		"station": "craft", "station_name": "Workbench", "level": 1, "needs": {"flax": 1},
		"can_make": false, "skill_required": 1, "difficulty": "Locked", "skill_hint": "Train first."
	}
	var data := {
		"party": [{"hero_id": "alden", "name": "Alden"}], "leader": 0,
		"professions": [aid], "recipes": [recipe], "level": 1, "station": "craft",
		"gold": 1, "message": "", "combat": false, "inventory": []
	}
	bag.hide()
	bag.notebook.notes = {}
	bag.refresh(data)
	bag.show_trade(aid.name)
	check("Untrained" in bag.subtitle.text and aid.lesson in bag.lore.text, "secondary skill training hint")
	check(not bag.action.disabled and bag.action.text == "Learn First Aid", "first lesson")
	bag._perform(false)
	check(commands[-1] == aid.train, "use the trainer quote")
	bag._filter(0, "craft/bandage")
	check("First Aid 1" in bag.subtitle.text and "Locked" in bag.subtitle.text, "recipe threshold")
	check(bag.action_id == "notebook/trade/First Aid" and recipe.skill_hint in bag.lore.text, "locked recipe leads to training")
	aid.merge({"rank": "Apprentice", "skill": 1, "cap": 75, "learned": true}, true)
	aid.erase("train")
	recipe.merge({"difficulty": "Orange", "skill_hint": "Practice here.", "can_make": true}, true)
	bag.refresh(data)
	check("Orange" in bag.subtitle.text and bag.action_id == "make:bandage", "trained recipe")
	bag.show_trade(aid.name)
	check("1 / 75" in bag.subtitle.text and "[url=bandage]" in bag.lore.text, "rank and recipe link")
	aid.merge({"skill": 50, "cost": 3, "train": "trade:train:First Aid:150:alden"}, true)
	bag.refresh(data)
	check(bag.action.disabled and "3g" in bag.action.text, "training price")
	data.gold = 3
	bag.refresh(data)
	check(not bag.action.disabled and bag.action_id == aid.train, "training affordable")
	bag.hide()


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
		"quality_range": "uncommon or rare", "description": "Learn at camp.",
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
	bag.notebook.notes = {"mint": {"name": "River mint", "hint": "Herbalism"}, "flax": {"name": "Flax", "hint": "Garden"}}
	state.world.material_notes = bag.notebook.notes
	for quantity in [0, 1, 2, 4]:
		state.inventory = [{"id": "flax", "name": "Flax", "slot": "", "quantity": quantity}] if quantity else []
		bag.refresh(state)
		var row: Button = bag.rows["craft/bind"]
		var summary := "Need %d Flax" % (2 - quantity) if quantity < 2 else "Stocked"
		check("Quality   uncommon or rare" in row.recipe_hint and "Learn at camp." in row.recipe_hint, "quality and guidance")
		check(row.get_node("Supplies").text == summary, "binding supplies " + summary)
		check("Weaving Lv 1  ·  Camp workbench" in row.recipe_hint and "Flax    %d / 2" % quantity in row.recipe_hint, "live recipe bill")
		check(row.tooltip_text.is_empty() and row.accessibility_description in row.recipe_hint and "Flax" in row.accessibility_description, "accessible recipe bill")
	state.inventory = []
	bag.refresh(state)
	var mixed: Button = bag.rows["craft/second"]
	check(mixed.get_node("Supplies").text == "Missing 3", "sum shortages across different materials")
	check("Flax    0 / 2" in mixed.recipe_hint and "River mint    0 / 1" in mixed.recipe_hint, "separate ingredient counts")
	var kit := {"needs": {"mint": 1}, "caption": "Field kit"}
	check(bag.notebook.supply_hint(mixed, kit, {}).is_empty() and not mixed.get_node("Supplies").visible, "kit keeps its own bill")
	state.inventory = [{"id": "mint", "name": "River mint", "slot": "", "icon": "herb", "quantity": 1, "value": 2, "equipped": false, "rarity": "common", "description": "Mint"}]
	state.station = "forge"
	first.name = "River mint bowl"
	bag.show_page("bag")
	check(bag.action_id == "recipes", "craft from bag stack")
	bag._perform(false)
	check(bag.page == "craft" and bag.category == 0 and bag.items.keys() == ["craft/second"], "only recipes that consume mint, even at another bench")
	check(bag.craft_search.text == "River mint", "visible stack filter")
	bag._search_craft("bowl")
	check(bag.items.keys() == ["craft/first"], "typing releases stack filter")
	check(bag._matches_craft({"name": "Bowl"}), "ordinary search")
	bag._search_craft("rare hunt")
	check(bag._matches_craft({"name": "Call Aurik", "quarry": "mine"}) and not bag._matches_craft(first), "search for rare hunts")
	state.inventory = []
	state.erase("station")
	first.name = "River bindings"
	bag._search_craft("  MINT  Weav bench ")
	check(bag.items.keys() == ["craft/second"] and bag.selection == "craft/second", "ingredient, profession and station search")
	bag._search_craft("unmatched")
	check(bag.items.is_empty() and bag.heading.text == "No matches" and bag.action_id == "", "empty craft search")
	bag._filter(0)
	bag.notebook.notes = {}
	check(bag.items.size() == 3 and bag.search_terms.is_empty(), "reset search on tab change")
	bag._select("craft/bind")
	check("uncommon or rare" in bag.lore.text and "Learn at camp." in bag.lore.text, "quality alongside recipe instructions")
	check("Cloth Wrists" in bag.lore.text and "Alden" in bag.lore.text, "armor type and wearer")
	check("+1 armor" in bag.lore.text and "Empty slot" in bag.lore.text, "base stats and slot")
	check(bag.illustration.texture.region == bag.equipment.emblem("wrists").region, "wrist recipe icon")
	starter.higher_recipe = "second"
	starter.quality_range = "uncommon"
	bag._update()
	check("Max uncommon" in bag.lore.text and "[url=second]" in bag.lore.text, "recipe cap and alternative")
	var orders := commands.duplicate()
	bag.notebook.follow("second", bag)
	check(bag.selection == "craft/second" and "[url=back]" in bag.lore.text, "inspect the other recipe")
	bag.notebook.follow("back", bag)
	check(bag.selection == "craft/bind" and commands == orders, "return without crafting or travelling")
	starter.erase("higher_recipe")
	starter.quality_range = "uncommon or rare"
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
	var receipt := state.duplicate(true)
	receipt.message = "Crafted River bindings"
	receipt.inventory = [{"id": "old", "slot": "wrists", "equipped": false}, {"id": "new", "slot": "wrists", "equipped": false}]
	receipt.events = [{"kind": "craft", "gear_id": "new"}]
	bag.refresh(receipt)
	check(bag.crafted_button.visible and not bag.notice.visible and bag.crafted_id == "new", "craft receipt selects the new pair")
	receipt.events = []
	bag.refresh(receipt)
	check(bag.crafted_button.visible and bag.crafted_id == "new", "receipt survives idle frames")
	receipt.inventory.pop_back()
	bag.refresh(receipt)
	check(not bag.crafted_button.visible and bag.notice.visible, "discard stale craft receipt")
	bag.refresh(state)
	var order := starter.duplicate(true)
	order.reserved = true
	order.can_make = true
	order.can_keep = true
	order.description = "Next batch for the weaver."
	state.recipes = [first, harder, order]
	bag.refresh(state)
	check(bag.action.text == "Fill order" and bag.action_id == "make:bind", "order action")
	check(bag.secondary.visible and bag.secondary_id == "make:keep:bind", "personal craft during order")
	order.keep_review = {"command": "make:keep:bind:review:bench", "label": "Craft for self", "detail": "Needed for the weaver"}
	bag.refresh(state)
	var sent := commands.size()
	bag._perform(true)
	check(bag.action_id == order.keep_review.command and commands.size() == sent, "review personal supplies")
	bag._perform(true)
	check(bag.action_id == "make:bind" and commands.size() == sent, "cancel personal batch")
	bag._perform(true)
	bag._perform(false)
	check(commands.size() == sent + 1 and commands[-1] == order.keep_review.command, "confirm personal batch")
	order.erase("keep_review")
	bag.refresh(state)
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
	var bow := bag._art({"output": "test"})
	check(bow == bag.HUD.RELICS.gear_icon({"slot": "main_hand", "form": "Longbow"}, null), "class-specific recipe icon")
	state.party[0].class_name = "Skald"
	var harp := bag._art({"output": "test"})
	check(harp != bow and harp != null, "Skald bow")
	bag.notebook.gear.test.slot = "off_hand"
	var horn := bag._art({"output": "test"})
	check(horn == bag.HUD.RELICS.gear_icon({"slot": "off_hand", "form": "Longbow", "regalia": "song"}, null) and horn != harp, "Skald horn")

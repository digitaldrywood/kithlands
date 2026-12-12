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
	bag.queue_free()
	await process_frame
	print("Trade review failures: ", failures)
	quit(1 if failures else 0)

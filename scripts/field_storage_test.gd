extends SceneTree
## Verify the equipment panel's command contract without a network or save.
const Equipment := preload("res://equipment.gd")
var orders := PackedStringArray()
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, reason: String) -> void:
	if not ok:
		push_error(reason)
		failed = true


func _run() -> void:
	var host := Equipment.new()
	root.add_child(host)
	host.ordered.connect(func(cmd): orders.append(cmd))
	host.who = "hero"
	host.current = {"name": "Test", "role": "Tank"}
	host.members = {"hero": host.current}
	var offer := {
		"id": "extra",
		"name": "Lining",
		"capacity": 8,
		"price": 10,
		"profession": "Weaving",
		"station_name": "Workbench",
		"level": 1,
		"ingredients": "Flax 3/3",
		"can_buy": true,
		"can_make": false,
		"buy_hint": "",
		"craft_hint": "Visit workbench."
	}
	var piece := {
		"slot": "head",
		"role": "Tank",
		"name": "Test helm",
		"power": 2,
		"armor": 1,
		"id": "helm",
		"equipped": false,
		"level": 1
	}
	var storage := {
		"fitting": "hero",
		"accessible": true,
		"count": 1.0,
		"vault": [piece],
		"packs":
		{"hero": {"used": 0, "capacity": 4, "next": offer}, "company": {"used": 12, "capacity": 12}}
	}
	host.state = {"inventory": [], "storage": storage, "gold": 12}
	var bags := host.personal
	bags.open()
	bags.tabs[3].pressed.emit()
	var row: Control = bags.list.get_child(0)
	_check(
		row.get_child(2).disabled and not row.get_child(1).disabled, "wrong destination capacity"
	)
	_check(bags.tabs[3].text == "Vault 1", "decimal count")
	row.get_child(1).pressed.emit()
	_check(storage.vault.size() == 1, "optimistic vault update")
	bags.tabs[1].pressed.emit()
	bags.expand.pressed.emit()
	var buttons: Control = bags.list.get_child(-1)
	_check(buttons.get_child(1).disabled, "unavailable craft")
	buttons.get_child(0).pressed.emit()
	_check(orders.size() == 1, "no confirmation")
	bags.list.get_child(-1).get_child(0).pressed.emit()
	_check(
		orders == PackedStringArray(["vault:withdraw:helm:hero", "bag:buy:hero:extra"]),
		"wrong storage commands"
	)
	host.state = host.state.duplicate(true)
	host.state.storage.accessible = false
	bags.tabs[3].pressed.emit()
	_check(bags.list.get_child(0) is Label, "vault accessible remotely")
	bags.tabs[2].pressed.emit()
	bags.route.pressed.emit()
	_check(orders[-1] == "bag:route:on" and bags.route.text == "Bag first", "route pending")
	host.state = host.state.duplicate(true)
	host.state.storage.route_loot = true
	bags.refresh()
	bags.route.pressed.emit()
	_check(orders[-1] == "bag:route:off" and bags.route.text == "Packs first", "route active")
	host.state = host.state.duplicate(true)
	host.state.storage.filters = [
		{"id": "any", "name": "Any gear", "description": "All slots"},
		{"id": "manual", "name": "Manual", "description": "By hand only"}
	]
	bags.tabs[1].pressed.emit()
	_check(bags.filter_button.visible, "pack filter missing")
	bags.filter_button.pressed.emit()
	await process_frame
	await process_frame
	var description: Label = bags.list.get_child(0).get_child(1)
	_check(description.size.x >= 240 and description.size.y >= 44, "hidden filter description")
	_check(bags.list.get_child(0).get_child(0).disabled, "missing default filter")
	bags.list.get_child(1).get_child(0).pressed.emit()
	_check(orders[-1] == "bag:filter:hero:manual", "wrong filter request")
	_check(bags.filter_button.text == "Filter · Any gear", "premature change")
	host.state = host.state.duplicate(true)
	host.state.storage.packs.hero.filter = "manual"
	bags.refresh()
	_check(bags.filter_button.text == "Filter · Manual", "missing filter confirmation")
	bags.filter_button.pressed.emit()
	bags.tabs[2].pressed.emit()
	_check(not bags.filtering and not bags.filter_button.visible, "filter leaked into Bag")
	host.state = host.state.duplicate(true)
	host.state.combat = true
	bags.tabs[1].pressed.emit()
	_check(bags.filter_button.disabled, "combat filter enabled")
	host.state = host.state.duplicate(true)
	host.state.combat = false
	host.state.storage.mailbox = true
	host.state.storage.mail = {"helm": ["reserve"]}
	host.state.roster = [{"id": "reserve", "name": "Test reserve", "title": "Test class"}]
	host.state.inventory = [piece]
	host.inventory = [piece]
	bags.open()
	_check(bags.category == 2, "merchant mailbox tab")
	bags.list.get_child(0).get_child(1).pressed.emit()
	_check(bags.mailing == "helm", "address mail")
	bags.list.get_child(1).pressed.emit()
	_check(bags.mailing.is_empty() and orders[-1] == "bag:filter:hero:manual", "cancel mail")
	bags.list.get_child(0).get_child(1).pressed.emit()
	bags.list.get_child(2).pressed.emit()
	_check(orders[-1] == "outfit:reserve:mail:helm", "recipient command")
	_check(not piece.has("pack_id"), "premature delivery")
	host.queue_free()
	await process_frame
	print("Storage controls ", "failed" if failed else "passed")
	quit(int(failed))

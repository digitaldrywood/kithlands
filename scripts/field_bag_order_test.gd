extends SceneTree
## Exercise the same list used by B without a running company or a save.


func _initialize() -> void:
	_run.call_deferred()


func _run() -> void:
	var bag := preload("res://satchel.gd").new()
	root.add_child(bag)
	var items := [
		{"name": "A", "id": "a", "slot": "head", "quantity": 1, "value": 10},
		{"name": "B", "id": "b", "slot": "", "quantity": 7, "value": 2},
		{"name": "C", "id": "c", "slot": "", "quantity": 9, "value": 1},
		{"name": "D", "id": "d", "slot": "", "quantity": 1, "value": 3},
	]
	bag.state = {"inventory": items}
	var orders := {"stacks": "CBDA", "value": "BACD", "name": "ABCD"}
	var failed := false
	for mode in orders:
		bag.sort_order = bag.SORT_KEYS.find(mode)
		var names := ""
		for item in bag._source():
			names += item.name
		if names != orders[mode] or items[0].id != "a":
			push_error("Unexpected %s order %s or mutated inventory" % [mode, names])
			failed = true
	bag.free()
	quit(int(failed))

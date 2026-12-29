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
	var recipes := [
		{"id":"locked", "stocked":true, "can_make":false},
		{"id":"salve", "can_make":true},
		{"id":"lesson", "lesson_source":"Tess"},
		{"id":"soup", "can_make":true}
	]
	bag.page = "craft"
	bag.state = {"recipes":recipes, "level":14}
	bag.category = 1
	if bag._source() != [recipes[2], recipes[1], recipes[3], recipes[0]]:
		push_error("Station must preserve lessons and prioritize usable recipes")
		failed = true
	bag.category = 0
	if bag._source() != [recipes[2], recipes[0], recipes[1], recipes[3]] or recipes[0].id != "locked":
		push_error("Station changed general recipe order")
		failed = true
	bag.free()
	quit(int(failed))

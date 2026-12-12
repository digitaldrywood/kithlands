extends SceneTree
## Test selection without network requests or player profiles.
const Journal := preload("res://field_journal.gd")


func _initialize() -> void:
	var open := {"id": "one", "done": false, "action": "use:inn", "ready": false}
	var local := {"id": "two", "done": false, "local": true, "action": "use:inn", "ready": false}
	var claim := {"id": "three", "done": false, "action": "quest:three", "ready": true}
	var entries := {"quests/one": open, "quests/two": local, "quests/three": claim}
	var state := {"quests": [open, claim, local]}
	assert(Journal.route_id(state) == "two")
	assert(Journal.preferred(entries, Journal.route_id(state), "") == "quests/two")
	state.pinned = "one"
	assert(Journal.route_id(state) == "one")
	state.hide_objective = true
	assert(Journal.route_id(state) == "")
	assert(Journal.preferred(entries, "", state.pinned) == "quests/one")
	state.hide_objective = false
	state.story = {"id": "fenn"}
	assert(Journal.route_id(state) == "fenn")
	state.town_work = {"route": {"id": "project"}}
	assert(Journal.route_id(state) == "fenn")
	state.erase("town_work")
	state.pinned = "detour_fenn"
	state.quests.append({"id": state.pinned, "done": false})
	assert(Journal.route_id(state) == state.pinned)
	state.frontier = {"active": true}
	assert(Journal.route_id(state) == "confluence")
	assert(Journal.preferred(entries, "", "") == "quests/three")
	var book := {
		"state": {"party": [{"x": 0, "z": 0}], "leader": 0, "pinned": "one"},
		"route_id": "one",
		"journal_sites": {"inn": Vector2(3., 4.)}
	}
	open.progress = "1 / 2"
	assert(Journal.heading(book, open, "").ends_with("5 m"))
	open.action = "use:unmarked"
	assert(not Journal.heading(book, open, "").ends_with(" m"))
	book.route_id = ""
	assert(Journal.heading(book, open, "").begins_with("Pin paused"))
	assert(Journal.heading(book, {"help": true}, "Guide") == "Guide")
	print("Journal mission priority, hidden pins, selection and visible site range passed")
	quit()

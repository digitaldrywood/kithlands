extends SceneTree
## Exercise the real satchel with server-shaped snapshots and no player save.

const Satchel := preload("res://satchel.gd")
var commands := PackedStringArray()
var failures := 0


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, what: String) -> void:
	if not ok:
		push_error(what)
		failures += 1


func _recipe(id: String, station := "still") -> Dictionary:
	return {
		"id": id, "name": id.capitalize(), "station": station, "station_name": station.capitalize(),
		"profession": "Alchemy", "level": 1, "can_make": false
	}


func _run() -> void:
	var bag := Satchel.new()
	root.add_child(bag)
	bag.ordered.connect(func(id): commands.append(id))
	var state := {
		"gold": 0, "message": "", "combat": false, "station": "still",
		"leader": 0, "party": [{"name": "Mira", "primaries": []}], "primary_limit": 2,
		"professions": [
			{"name": "Cooking", "level": 1, "xp": 0, "common": true, "specialty": "Meals"},
			{
				"name": "Alchemy", "level": 1, "xp": 0, "primary": true,
				"learned": false, "editable": true, "specialty": "Potions"
			}
		],
		"recipes": [
			_recipe("zinc"), _recipe("away", "bench"), _recipe("tonic"),
			_recipe("ash"), _recipe("balm")
		]
	}
	bag.refresh(state)
	bag.show_page("craft")
	bag._filter(0)
	check(
		bag.items.keys() == ["craft/zinc", "craft/away", "craft/tonic", "craft/ash", "craft/balm"],
		"Without lessons, Recipes must retain the server order"
	)
	bag._filter(1)
	check(
		bag.items.keys() == ["craft/zinc", "craft/tonic", "craft/ash", "craft/balm"],
		"Without lessons, Here must retain the local order"
	)

	state = state.duplicate(true)
	for i in [1, 2, 4]:
		state.recipes[i].lesson_source = "Courier’s trunk"
	var original: Array = state.recipes.duplicate(true)
	bag.refresh(state)
	bag._filter(0)
	check(
		bag.items.keys() == ["craft/away", "craft/tonic", "craft/balm", "craft/zinc", "craft/ash"],
		"Recipes must group lessons first, stably"
	)
	check(bag.selection == "craft/away" and "Cache lesson" in bag.subtitle.text, "Lesson caption")
	bag._filter(1)
	check(
		bag.items.keys() == ["craft/tonic", "craft/balm", "craft/zinc", "craft/ash"],
		"Here must filter out distant lessons and keep both groups stable"
	)
	check(state.recipes == original, "Browsing mutated the shared recipe snapshot")
	# Pick the second local lesson so falling back to the first row cannot pass.
	bag._select("craft/balm")
	check(bag.action.text == "Review trade" and not bag.action.disabled, "Missing review action")
	check("Not learned" in bag.lore.text and "Your Alchemy level" not in bag.lore.text, "Untrained rank")
	bag._perform(false)
	await process_frame
	check(bag.category == 2 and bag.selection == "craft/Alchemy", "Wrong trade selected")
	check(commands.is_empty(), "Review enrolled without confirmation")
	check(bag.action_id == "trade:learn:Alchemy", "Missing learn action")
	bag._perform(false)
	check(commands == PackedStringArray(["trade:learn:Alchemy"]), "Wrong enrollment request")
	check(not state.professions[1].learned, "Learning must wait for the server")
	commands.clear()

	var trained := state.duplicate(true)
	trained.party[0].primaries = ["Alchemy"]
	trained.professions[1].learned = true
	trained.professions[1].level = 1
	trained.recipes[4].can_make = true
	bag.refresh(trained)
	check(bag.secondary.text == "Back to recipe" and bag.secondary.visible, "Missing return action")
	bag._perform(true)
	await process_frame
	check(bag.category == 1 and bag.selection == "craft/balm", "Return lost Here or recipe")
	check(bag.action_id == "make:balm" and not bag.action.disabled, "Stale recipe after learning")
	check(commands.is_empty(), "Returning crafted or released a trade")

	var full := state.duplicate(true)
	full.party[0].primaries = ["Tailoring", "Blacksmithing"]
	full.professions[1].editable = false
	full.professions[1].reason = "Both slots full. Release a primary at a rest stop."
	bag.refresh(full)
	bag._filter(0)
	bag._select("craft/balm")
	bag._perform(false)
	await process_frame
	check(bag.selection == "craft/Alchemy" and "Both slots full" in bag.lore.text, "Missing limit")
	check(not bag.action.visible and bag.action_id.is_empty(), "Full slots offered enrollment")
	bag._perform(false)
	bag._perform(true)
	await process_frame
	check(bag.category == 0 and bag.selection == "craft/balm", "Return lost Recipes or recipe")
	check(commands.is_empty(), "Full slots leaked a trade or crafting request")
	check(state.recipes == original, "Navigation mutated the original recipes")
	var before := state.duplicate(true)
	before.recipes[4].erase("lesson_source")
	bag.finds.collect(before, state)
	bag._filter(0)
	check(bag.finds.new_lesson and bag.selection == "craft/balm", "Select the newest lesson")
	bag.finds.collect(state, state.duplicate(true))
	check(not bag.finds.new_lesson and bag.finds.latest_lesson == "balm", "Repeated receipt")
	bag.finds.collect(state, {"world": {}, "recipes": state.recipes})
	check(bag.finds.latest_lesson.is_empty(), "Stale lesson after load")
	bag.queue_free()
	await process_frame
	print("Cache lesson failures: ", failures)
	quit(1 if failures else 0)

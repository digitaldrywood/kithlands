extends SceneTree
## Exercise the actual dialogue controls without opening a player save.
const Council := preload("res://council.gd")
var panel := Council.new()
var actions := PackedStringArray()
var failed := 0


func check(ok: bool, what: String) -> void:
	if not ok:
		push_error(what)
		failed += 1


func _initialize() -> void:
	call_deferred("_run")


func check_copy(label: Label) -> void:
	if label.text:
		var needed := label.get_line_count() * label.get_line_height()
		check(label.size.y >= needed, "Clipped text: " + label.text)


func check_layout() -> void:
	check_copy(panel.clue)
	check_copy(panel.question)
	check_copy(panel.response)
	check_copy(panel.gift)
	var y := panel.question.get_rect().end.y
	check(panel.clue.get_rect().end.y <= panel.question.position.y, "overlapping paragraphs")
	if panel.response.text:
		check(y <= panel.response.position.y, "clipped response")
		y = panel.response.get_rect().end.y
	for b in panel.replies:
		if b.visible:
			check(y <= b.position.y, "overlapping replies")
			check_copy(b.get_child(1))
			check_copy(b.get_child(2))
			y = b.get_rect().end.y
	for b in [panel.farewell, panel.confirm]:
		if b.visible:
			check(y <= b.position.y, "overlapping action")
			y = b.get_rect().end.y
	check(y <= panel.gift.position.y, "overlapping footer")
	var size := root.get_visible_rect().size
	check(panel.panel.size.y * panel.panel.scale.y <= size.y, "panel taller than screen")


func _run() -> void:
	root.add_child(panel)
	panel.ordered.connect(func(id): actions.append(id))
	var card := {
		"hero_id":"kest", "name":"Scout Yara", "place":"The High Pines",
		"clue":"A broken branch points north. A second trail turns toward the village. ".repeat(3),
		"question":"How will the lost patrol find the way back?",
		"response":"", "reward":"Rare material + local quest", "solved":false,
		"replies":[
			{"id":"pledge:kest:0","label":"Hang white ribbons above the trail  ·  Sunfibre"},
			{"id":"pledge:kest:1","label":"Leave a scent trail for the hounds  ·  Dewheart"}
		]
	}
	panel.refresh({"council":card})
	panel.show_dialogue()
	await process_frame
	check_layout()
	check(panel.confirm.disabled, "wait for selection")
	panel._choose(1)
	panel._choose(0)
	check(actions.is_empty() and "Sunfibre" in panel.confirm.text, "change selection")
	panel.handle_escape()
	panel.show_dialogue()
	panel._commit()
	check(actions.is_empty() and panel.selected.is_empty(), "leave without choosing")
	panel._choose(1)
	panel._commit()
	panel._commit()
	check(actions == PackedStringArray(["reply:pledge:kest:1"]), "confirm once")
	panel.handle_escape()
	card = card.duplicate(true)
	card.replies = [{"id":"aid:kest:1", "label":"Find the boat · Timber"}]
	panel.refresh({"council":card})
	panel.show_dialogue()
	panel._choose(0)
	panel.refresh({"combat":true})
	panel._commit()
	check(actions.size() == 1 and not panel.visible, "combat cancels review")
	card.replies = [{"id":"kest-0", "label":"The bird has seen her prey"}]
	panel.refresh({"council":card})
	panel.show_dialogue()
	panel._choose(0)
	check(actions[-1] == "reply:kest-0", "ordinary reply stays direct")
	panel.handle_escape()
	card = card.duplicate(true)
	card.solved = true
	card.response = "Try the practice yard beyond the tower."
	card.replies = [{"id":"lesson:kest:abc:1", "label":"Train the falcon"}]
	panel.refresh({"council":card})
	panel.show_dialogue()
	panel._choose(0)
	check(actions[-1] == "lesson:kest:abc:1", "lesson stays direct")
	card = card.duplicate(true)
	card.replies = []
	card.response = "The route is safe. ".repeat(8)
	panel.refresh({"council":card})
	await process_frame
	check_layout()
	check(panel.farewell.visible and not panel.confirm.visible, "resolved state")
	panel.queue_free()
	await process_frame
	print("Dialogue failures: ", failed)
	quit(1 if failed else 0)

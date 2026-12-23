extends SceneTree
## Exercise the same talent panel at desktop and compact portrait dimensions.

const PanelView := preload("res://talents.gd")
var commands := PackedStringArray()


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var host := Control.new()
	root.add_child(host)
	var view := PanelView.new()
	host.add_child(view)
	view.ordered.connect(func(command: String): commands.append(command))
	var book := {
		"available": 1, "spent": 1, "xp": 91, "next": 146, "technique_rank": 0,
		"technique_next": 450, "reset": "refund-token",
		"choices": [
			{"name": "First", "learned": true, "detail": "First effect"},
			{"name": "Second", "learned": false, "detail": "Upgrade", "action": "upgrade-token"},
		],
		"techniques": []
	}
	for i in 4:
		book.choices.append({
			"name": "Branch %d" % i, "detail": "New path", "learned": false,
			"reason": "Requires another choice."
		})
	for i in 2:
		book.techniques.append({
			"name": "Fork %d" % i, "detail": "Distinct benefit %d" % i,
			"learned": false, "reason": "Still training."
		})
	var hero := {"id": "qa", "trait": "test", "talents": book}
	for size_px in [Vector2(494, 463), Vector2(741, 482)]:
		host.size = size_px
		commands.clear()
		view.refresh(hero.duplicate(true))
		assert(view.selected == 1 and view.milestone.text.contains("55 XP"))
		assert(view.options[1].tooltip_text.is_empty())
		assert(view.options[1].accessibility_description == book.choices[1].detail)
		assert(view.options[3].tooltip_text == book.choices[3].detail)
		view.learn.pressed.emit()
		assert(commands == PackedStringArray(["upgrade-token"]))
		view.options[3].pressed.emit()
		assert(view.options[3].tooltip_text.is_empty())
		assert(view.options[1].tooltip_text == book.choices[1].detail)
		assert(view.learn.disabled and view.description.text.contains("Requires another"))
		view.swap.pressed.emit()
		assert(view.advanced and view.learn.disabled and view.milestone.text.contains("359 XP"))
		for index in 2:
			var card := view.forks[index]
			var effect := card.get_node("Card/Effect") as Label
			assert(effect.text == book.techniques[index].detail)
			assert(card.tooltip_text.is_empty() and card.accessibility_description == effect.text)
		var earned: Dictionary = hero.duplicate(true)
		var offer: Dictionary = earned.talents
		offer.xp = 600
		offer.available = 0
		offer.next = 0
		offer.technique_rank = 1
		offer.technique_next = 900
		offer.techniques[1].erase("reason")
		offer.techniques[1].action = "offer-token"
		offer.techniques[1].preview = "5 seconds"
		view.refresh(earned.duplicate(true))
		view.forks[1].pressed.emit()
		var preview := view.forks[1].get_node("Card/Title/State") as Label
		assert(preview.text.contains("5 seconds") and preview.text.contains("Rank 2"))
		view.learn.pressed.emit()
		assert(commands[-1] == "offer-token")
		view.refund.pressed.emit()
		view.learn.pressed.emit()
		assert(not view.confirming and commands.size() == 2)
		view.refund.pressed.emit()
		host.hide()
		host.show()
		assert(not view.confirming and commands.size() == 2)
		view.refund.pressed.emit()
		view.refund.pressed.emit()
		assert(commands[-1] == "refund-token")
		offer.technique_next = 0
		offer.techniques[1].erase("preview")
		offer.techniques[1].erase("action")
		offer.techniques[1].learned = true
		offer.techniques[1].reason = "Active in a full party."
		view.refresh(earned)
		assert(not view.xp.visible and preview.text == "Chosen" and view.learn.disabled)
		for frame in 5:
			await process_frame
		assert(view.get_v_scroll_bar().max_value <= view.size.y)
		view.swap.pressed.emit()
		hero.id += "b"
	view.hide()
	var map := preload("res://spellbook.gd").new()
	host.add_child(map)
	var moves := [
		{"kind": "basic", "name": "Strike", "level": 1, "learned": true, "detail": "Attack", "id": "first", "icon": "slash"},
		{"kind": "ability", "name": "Counter", "level": 2, "learned": false, "detail": "Requires a shield.", "next": true},
		{"kind": "talent", "name": "Point", "xp": 25, "learned": true, "detail": "Spend at camp."},
		{"kind": "technique", "name": "Rank", "xp": 500, "learned": false, "detail": "Choose one."},
		{"kind": "lesson", "name": "Study", "learned": false, "detail": "Solve a council."}
	]
	book.roadmap = moves
	var bar := [moves[0]]
	for width in [494, 741, 332]:
		host.size = Vector2(width, 463)
		map.refresh(hero, bar, "5")
		await process_frame
		assert(map.path.get_child_count() == 2 and map.prompt.text.contains("Counter"))
		assert(map.bindings.Strike == "5")
		var card := map.path.get_child(1).get_child(1).get_child(0) as Button
		var compact := card.size.y
		card.pressed.emit()
		for frame in 5:
			await process_frame
		assert(card.size.y > compact and map.expanded == 1)
		map.refresh(hero.duplicate(true), bar, "5")
		assert(is_instance_valid(card) and map.expanded == 1)
		map.tabs.get_child(1).pressed.emit()
		assert(map.path.get_child_count() == 3)
		map.tabs.get_child(2).pressed.emit()
		assert(map.path.get_child_count() == 2 and map.prompt.text.contains("91"))
		map.tabs.get_child(3).pressed.emit()
		assert(map.path.get_child_count() == 1)
		hero.id += "b"
	host.queue_free()
	print("Talent milestones, comparison, actions, refund and max rank passed.")
	quit()

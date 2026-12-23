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
		"reset_cost": 5, "next_reset_cost": 10, "gold": 12,
		"choices": [
			{"name": "First", "learned": true, "detail": "First effect"},
			{"name": "Second", "learned": false, "detail": "Upgrade", "action": "upgrade-token"},
		],
		"techniques": []
	}
	for i in 34:
		book.choices.append({
			"name": "Branch %d" % i, "detail": "New path", "learned": false,
			"reason": "Requires another choice."
		})
	book.trees = ["Sentinel", "Duelist", "Vanguard"]
	book.at_camp = true
	book.max_points = 51
	for choice in book.choices:
		choice.rank = int(choice.learned)
		choice.max_rank = 5
		choice.requires = []
	book.choices[1].requires = [0]
	for i in 2:
		book.techniques.append({
			"name": "Fork %d" % i, "detail": "Distinct benefit %d" % i,
			"learned": false, "reason": "Still training."
		})
	var hero := {"id": "qa", "trait": "test", "talents": book}
	for size_px in [Vector2(948, 490), Vector2(430, 640), Vector2(494, 463), Vector2(741, 482), Vector2(332, 463)]:
		host.size = size_px
		commands.clear()
		view.refresh(hero.duplicate(true))
		for frame in 5:
			await process_frame
		assert(view.narrow == (size_px.x < 740.))
		assert(not view.progress.get_rect().intersects(view.swap.get_rect()))
		assert(not view.milestone.get_rect().intersects(view.swap.get_rect()))
		assert(not view.paths.get_rect().intersects(view.inspect.get_rect()))
		assert(view.description.get_rect().end.y < view.learn.position.y)
		assert(view.learn.size.y >= 44 and view.refund.size.y >= 44)
		for branch in 3:
			var top := view.options[branch * 2]
			var bottom := view.options[branch * 2 + 1]
			assert(top.get_rect().end.x < bottom.position.x and top.position.y == bottom.position.y)
			assert(top.find_valid_focus_neighbor(SIDE_RIGHT) == bottom)
			for slot in 12:
				var b := view.options[view._index(branch, slot)]
				assert(view.paths.get_rect().encloses(b.get_rect()))
				for other in view.options:
					assert(b == other or not b.get_rect().intersects(other.get_rect()))
			assert(top.focus_mode == Control.FOCUS_ALL and bottom.focus_mode == Control.FOCUS_ALL)
		if size_px == Vector2(948, 490):
			assert(view.get_v_scroll_bar().max_value <= view.size.y)
			assert(view.learn.get_global_rect().get_center() == Vector2(782, 389))
		assert(view.selected == 1 and view.milestone.text.contains("55 XP"))
		assert(view.options[1].tooltip_text.is_empty())
		assert(view.options[1].accessibility_description == book.choices[1].detail)
		assert(view.options[3].tooltip_text.contains(book.choices[3].detail))
		view.learn.pressed.emit()
		assert(commands == PackedStringArray(["upgrade-token"]))
		view.options[3].pressed.emit()
		assert(view.options[3].tooltip_text.is_empty())
		assert(view.options[1].tooltip_text.contains(book.choices[1].detail))
		assert(view.learn.disabled and view.guide.text.contains("Requires another"))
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
		assert(view.refund.text.contains("5 gold"))
		view.refund.pressed.emit()
		assert(view.confirming and view.learn.text == "Cancel")
		assert(view.refund.text.contains("Pay 5 gold") and view.guide.text.contains("10 gold"))
		for frame in 3:
			await process_frame
		assert(view.guide.get_rect().end.y < view.learn.position.y)
		view.learn.pressed.emit()
		assert(not view.confirming and commands.size() == 2)
		view.refund.pressed.emit()
		host.hide()
		host.show()
		assert(not view.confirming and commands.size() == 2)
		view.refund.pressed.emit()
		view.refund.pressed.emit()
		assert(commands[-1] == "refund-token" and commands.size() == 3)
		view.refund.pressed.emit()
		var changed := earned.duplicate(true)
		changed.talents.reset_cost = 10
		changed.talents.next_reset_cost = 15
		changed.talents.reset = "new-token"
		view.refresh(changed)
		assert(not view.confirming and view.refund.text.contains("10 gold"))
		view.refund.pressed.emit()
		assert(view.confirming and commands.size() == 3)
		changed.talents.gold = 7
		changed.talents.erase("reset")
		view.refresh(changed)
		assert(not view.confirming and view.refund.disabled and view.refund.text.contains("Have 7"))
		view.refund.pressed.emit()
		assert(not view.confirming and commands.size() == 3)
		offer.technique_next = 0
		offer.techniques[1].erase("preview")
		offer.techniques[1].erase("action")
		offer.techniques[1].learned = true
		offer.techniques[1].reason = "Active in a full party."
		view.refresh(earned)
		assert(not view.xp.visible and preview.text == "Chosen" and view.learn.disabled)
		for frame in 5:
			await process_frame
		assert(not view.techniques.get_rect().intersects(view.inspect.get_rect()))
		assert(not view.milestone.get_rect().intersects(view.swap.get_rect()))
		assert(view.description.get_rect().end.y < view.learn.position.y)
		if size_px.y >= 480:
			assert(view.get_v_scroll_bar().max_value <= view.size.y)
		else:
			view.ensure_control_visible(view.refund)
			await process_frame
			assert(view.refund.get_global_rect().end.y <= view.get_global_rect().end.y)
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
	for width in [948, 494, 741, 332]:
		host.size = Vector2(width, 463)
		map.refresh(hero, bar, "5")
		await process_frame
		assert(map.path.get_child_count() == 2 and map.prompt.text.contains("Counter"))
		assert(map.bindings.Strike == "5")
		var card := map.path.get_child(1) as Button
		var compact := card.size.y
		card.pressed.emit()
		for frame in 5:
			await process_frame
		assert(card.size.y == compact and map.expanded == 1)
		assert(map.notes.get_children().any(func(c): return c is Label and c.text == "Requires a shield."))
		assert(not map.inspector.get_rect().intersects(map.scroll.get_rect()))
		assert(map.scroll.get_rect().end.x <= map.size.x)
		assert(map.inspector.get_rect().end.y <= map.size.y)
		assert(card.get_rect().end.x <= map.path.size.x)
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

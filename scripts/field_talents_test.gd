extends SceneTree
## Exercise the same talent panel at desktop and compact portrait dimensions.

const PanelView := preload("res://talents.gd")
const ROWS := [
	[0, 1, 2, 12], [3, 4, -1, 13], [5, -1, 6, 14], [-1, 7, 15, -1],
	[8, 16, -1, 9], [-1, 10, 17, -1], [-1, 11, -1, -1]
]
const PARENTS := {
	3: [0], 5: [3], 7: [5], 8: [7], 10: [8], 13: [12], 14: [13],
	15: [14], 9: [15], 17: [9], 4: [1], 6: [2], 11: [10, 17]
}
const RANKS := [5, 3, 2, 5, 3, 5, 2, 5, 3, 5, 2, 1, 5, 3, 3, 2, 3, 1]
var commands := PackedStringArray()


func _initialize() -> void:
	call_deferred("_run")


func _populate(view: PanelView, book: Dictionary) -> void:
	book.choices.resize(54)
	for branch in 3:
		for tier in ROWS.size():
			for col in 4:
				var slot: int = ROWS[tier][col]
				if slot < 0:
					continue
				var index := view._index(branch, slot)
				var parents := []
				for parent in PARENTS.get(slot, []):
					parents.append(view._index(branch, parent))
				var choice := {
					"tree": branch, "tier": tier, "column": 3 - col if branch == 1 else col,
					"rank": int(index == 0), "max_rank": RANKS[slot], "learned": index == 0,
					"requires": parents, "required_rank": 0 if parents.is_empty() else 1 if slot == 11 else 2,
					"required_points": tier * 5, "excludes": [],
					"name": "Branch %d" % index, "detail": "Effect %d" % index,
				}
				if index == 1:
					choice.action = "upgrade-token"
				else:
					choice.reason = "Requires another choice."
				book.choices[index] = choice
	assert(not book.choices.has(null))


func _check_tree(view: PanelView, book: Dictionary, branch: int) -> void:
	assert(view.tabs.size() == book.trees.size())
	var tab: Button = view.tabs[branch]
	assert(tab.is_visible_in_tree() and not tab.disabled)
	assert(tab.text.contains(book.trees[branch]))
	assert(tab.text.contains("(%d)" % (1 if branch == 0 else 0)))
	tab.pressed.emit()
	await process_frame
	assert(view.active_tree == branch and view._tree(view.selected) == branch)
	assert(view.paths.is_visible_in_tree() and not view.techniques.is_visible_in_tree())
	var bounds := view.paths.get_global_rect()
	for other: Button in view.tabs:
		assert(other.is_visible_in_tree() and bounds.encloses(other.get_global_rect()))
		assert(other == tab or not tab.get_global_rect().intersects(other.get_global_rect()))
	var active: Array[Button] = []
	for slot in 18:
		var index := view._index(branch, slot)
		var button := view.options[index]
		var choice: Dictionary = book.choices[index]
		assert(button.is_visible_in_tree() and button.focus_mode == Control.FOCUS_ALL)
		assert(button.tooltip_text.is_empty())
		assert(view._tree(index) == choice.tree and choice.tree == branch)
		assert(button.accessibility_name.contains(choice.name))
		assert(button.accessibility_name.contains("%d of %d" % [choice.rank, choice.max_rank]))
		var rect := button.get_global_rect()
		assert(rect.has_area() and bounds.encloses(rect))
		for header: Button in view.tabs:
			assert(not rect.intersects(header.get_global_rect()))
		for sibling in active:
			assert(not rect.intersects(sibling.get_global_rect()))
		active.append(button)
	for button in view.options:
		assert(button.is_visible_in_tree() == active.has(button))
	for tier in ROWS.size():
		var previous: Button
		var row: Array = ROWS[tier].duplicate()
		if branch == 1:
			row.reverse()
		for slot in row:
			if slot < 0:
				continue
			var button := active[slot]
			var choice: Dictionary = book.choices[view._index(branch, slot)]
			var first_row := active[ROWS[0][3 - choice.column if branch == 1 else choice.column]]
			assert(is_equal_approx(first_row.position.x, button.position.x))
			if previous:
				assert(previous.get_rect().end.x <= button.position.x)
				assert(previous.position.y == button.position.y)
				assert(previous.find_valid_focus_neighbor(SIDE_RIGHT) == button)
				assert(button.find_valid_focus_neighbor(SIDE_LEFT) == previous)
			previous = button
	assert(active[0].find_valid_focus_neighbor(SIDE_BOTTOM) == active[3])
	assert(active[3].find_valid_focus_neighbor(SIDE_TOP) == active[0])


func _run() -> void:
	var host := Control.new()
	root.add_child(host)
	var view := PanelView.new()
	host.add_child(view)
	assert(view.murals == null and view.portraits.is_empty())
	view.ordered.connect(func(command: String): commands.append(command))
	var book := {
		"available": 1, "spent": 1, "xp": 91, "next": 146, "technique_rank": 0,
		"technique_next": 450, "reset": "refund-token",
		"reset_cost": 5, "next_reset_cost": 10, "gold": 12,
		"choices": [], "techniques": [],
		"trees": ["Sentinel", "Duelist", "Vanguard"], "at_camp": true, "max_points": 51
	}
	_populate(view, book)
	book.choices[0].kind = "cooldown"
	book.choices[1].kind = "slayer"
	book.choices[6].kind = "slayer"
	for i in 2:
		book.techniques.append({
			"name": "Fork %d" % i, "detail": "Distinct benefit %d" % i,
			"learned": false, "reason": "Still training."
		})
	var hero := {"id": "qa", "trait": "test", "talents": book}
	var starter := hero.duplicate(true)
	starter.talents.spent = 0
	starter.talents.choices[0].rank = 0
	starter.talents.choices[0].learned = false
	starter.talents.choices[0].action = "group-only"
	starter.talents.choices[0].requirement = "Useful in a party."
	host.size = Vector2(948, 490)
	view.refresh(starter)
	assert(view.selected == 1)
	await process_frame
	view.options[1].pressed.emit()
	assert(commands.is_empty() and view.selected == 1 and view.guide.text.contains("first point"))
	assert(view.tabs[1].tooltip_text.contains("Effect 2") and view.tabs[2].tooltip_text.contains("Effect 4"))
	view.learn.pressed.emit()
	assert(commands == PackedStringArray(["upgrade-token"]))
	commands.clear()
	var opening := starter.duplicate(true)
	opening.id = "rook"
	opening.talents.at_camp = false
	opening.talents.training_hint = "Finish the opening story."
	opening.talents.choices[0].erase("action")
	opening.talents.choices[1].erase("action")
	opening.talents.choices[1].reason = "Visit camp to train."
	view.refresh(opening)
	assert(view.selected == 1 and view.learn.disabled and view.guide.text == opening.talents.training_hint)
	view.refresh(hero)
	assert(view.murals.get_size() == Vector2(1536, 1024))
	assert(view.portraits.size() == 75)
	var atlas := view.portraits[0].atlas
	assert(atlas.get_size() == Vector2(560, 1680))
	for portrait in view.portraits:
		assert(portrait.atlas == atlas)
		assert(Rect2(Vector2.ZERO, atlas.get_size()).encloses(portrait.region))
	for size_px in [Vector2(948, 490), Vector2(430, 640), Vector2(494, 463), Vector2(741, 482), Vector2(332, 463)]:
		host.size = size_px
		commands.clear()
		var capped := hero.duplicate(true)
		capped.talents.next = 0
		capped.talents.available = capped.talents.max_points - capped.talents.spent
		view.refresh(capped)
		for frame in 5:
			await process_frame
		assert(view.milestone.text.begins_with("All 51 points earned"))
		assert(not view.milestone.get_rect().intersects(view.swap.get_rect()))
		view.refresh(hero.duplicate(true))
		for frame in 5:
			await process_frame
		assert(view._art(0, false) == view.portraits[PanelView.GLYPHS.cooldown[0]])
		assert(view._art(1, false) == view.portraits[PanelView.GLYPHS.slayer[0]])
		assert(view._art(6, false) == view.portraits[PanelView.GLYPHS.slayer[1]])
		assert(view.narrow == (size_px.x < 740.))
		assert(not view.progress.get_rect().intersects(view.swap.get_rect()))
		assert(not view.milestone.get_rect().intersects(view.swap.get_rect()))
		assert(not view.paths.get_rect().intersects(view.inspect.get_rect()))
		assert(view.description.get_rect().end.y < view.learn.position.y)
		assert(view.learn.size.y >= 44 and view.refund.size.y >= 44)
		assert(view.active_tree == 0 and view.options[1].is_visible_in_tree())
		if size_px == Vector2(948, 490):
			assert(view.get_v_scroll_bar().max_value <= view.size.y)
			assert(view.learn.get_global_rect().get_center() == Vector2(738, 389))
		assert(view.selected == 1 and view.milestone.text.contains("55 XP"))
		assert(view.options[1].tooltip_text.is_empty())
		assert(view.options[1].accessibility_description == book.choices[1].detail)
		if not view.narrow:
			view.options[0].mouse_entered.emit()
			assert(view.description.text.contains(book.choices[0].detail))
			view.options[1].mouse_entered.emit()
			assert(view.description.text.contains(book.choices[1].detail))
			assert(commands.is_empty())
		if not view.narrow:
			var touch := InputEventScreenTouch.new()
			touch.pressed = true
			view.options[1].gui_input.emit(touch)
			view.options[1].pressed.emit()
			assert(commands.is_empty())
			var mouse := InputEventMouseButton.new()
			mouse.pressed = true
			view.options[1].gui_input.emit(mouse)
			view.options[1].pressed.emit()
			assert(commands == PackedStringArray(["upgrade-token"]))
			commands.clear()
			view.data.choices[1].warning = "Locks the other path."
			view.options[1].pressed.emit()
			view.options[0].mouse_entered.emit()
			assert(view.selected == 1 and commands.is_empty() and view.guide.text.contains("confirm"))
			view.options[0].focus_entered.emit()
			assert(view.selected == 0)
			view.data.choices[1].erase("warning")
			view.options[1].mouse_entered.emit()
		else:
			view.options[1].pressed.emit()
			assert(commands.is_empty())
		view.learn.pressed.emit()
		assert(commands == PackedStringArray(["upgrade-token"]))
		for branch in [0, 2, 1]:
			await _check_tree(view, book, branch)
		assert(commands == PackedStringArray(["upgrade-token"]))
		view.options[3].pressed.emit()
		assert(view.options[3].tooltip_text.is_empty())
		assert(view.options[2].tooltip_text.is_empty())
		assert(view.learn.disabled and view.guide.text.contains("Requires another"))
		view.tabs[0].pressed.emit()
		assert(view.active_tree == 0 and view.selected == 1 and not view.learn.disabled)
		view.tabs[1].pressed.emit()
		assert(view.active_tree == 1 and view.selected == 3 and view.learn.disabled)
		var alone := hero.duplicate(true)
		var training: Dictionary = alone.talents
		training.at_camp = false
		var choice: Dictionary = training.choices[3]
		choice.combined = "12.25%"
		choice.requirement = "Takes effect at party level 4 with 3 heroes."
		choice.detail = "Below half health, take 5% less damage per hit.\nOn Crescent hit · Recover 5% of max HP."
		choice.reason = "Requires Clear mind"
		view.refresh(alone)
		assert(view.guide.text == "Requires Clear mind. Train at a rest or recruitment site outside combat.")
		assert(view.description.text.contains(choice.requirement))
		assert(view.description.text.contains("Combined bonus   12.25%"))
		for frame in 3:
			await process_frame
		assert(view.description.get_rect().end.y + 6. <= view.guide.position.y)
		assert(view.guide.get_rect().end.y + 6. <= view.learn.position.y)
		choice.reason = "Visit camp to train."
		view.refresh(alone)
		assert(view.guide.text == "Train at a rest or recruitment site outside combat.")
		choice.learned = true
		choice.rank = choice.max_rank
		choice.reason = "Max rank"
		view.refresh(alone)
		assert(view.description.text.contains(choice.requirement) and not view.guide.text.contains("Active"))
		assert(view.learn.disabled and not view.guide.text.contains("Train at"))
		view.refresh(hero.duplicate(true))
		assert(not view.description.text.contains(choice.requirement))
		view.swap.pressed.emit()
		assert(view.advanced and view.learn.disabled and view.milestone.text.contains("359 XP"))
		assert(view.techniques.is_visible_in_tree() and not view.paths.is_visible_in_tree())
		for tab: Button in view.tabs:
			assert(not tab.is_visible_in_tree())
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
		assert(view.milestone.text.begins_with("Max technique rank"))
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
		assert(view.active_tree == 1 and view.selected == 3 and view.options[3].is_visible_in_tree())
		hero.id += "b"
	assert(not view.review_button.visible and not view.review and not view.stance_button.visible)
	for bounds in [Vector2(948, 490), Vector2(332, 463)]:
		host.size = bounds
		var trained := hero.duplicate(true)
		trained.talents.conversion = {"mode":"rebuild", "open":"trial-token"}
		trained.talents.stance = {"name":"Keel strike", "original":"Crescent", "chosen":false, "effect":"Hit one foe for Crescent’s damage and generate twice its threat. No sweep.", "switch":"stance-token"}
		view.refresh(trained)
		for frame in 5:
			await process_frame
		assert(view.stance_button.visible and view.stance_button.text == "Use Keel strike")
		assert(view.stance_note.text.contains("Crescent selected"))
		assert(view.stance_note.position.y > view.refund.get_rect().end.y)
		assert(view.stance_note.get_rect().end.y <= view.stance_button.position.y)
		assert(view.stance_button.get_rect().end.y <= view.review_button.position.y)
		view.stance_button.pressed.emit()
		assert(commands[-1] == "stance-token")
		trained.talents.stance.chosen = true
		trained.talents.stance.erase("switch")
		view.refresh(trained)
		assert(view.stance_button.disabled and view.stance_note.text.contains("Keel strike selected"))
		view.refresh(hero)
		assert(not view.stance_button.visible and not view.stance_note.visible)
	if OS.has_environment("KITHLANDS_CAMP_FIXTURE"):
		var fixture: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(OS.get_environment("KITHLANDS_CAMP_FIXTURE")))
		for bounds in [Vector2(948, 490), Vector2(430, 640), Vector2(332, 463)]:
			host.size = bounds
			await _check_conversion(view, fixture)
		print("Camp conversion previews, fees, confirmation and cancellation passed.")
	if OS.has_environment("KITHLANDS_TRAINING_FRAMES"):
		await _founder_training(host, view, OS.get_environment("KITHLANDS_TRAINING_FRAMES"))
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


func _check_conversion(view: PanelView, fixture: Dictionary) -> void:
	var hero := {"id": "alden", "name": "Alden", "class_id": "cleave"}
	for mode in ["rebuild", "restore", "resume"]:
		hero.talents = fixture[mode + "_open"]
		view.refresh(hero)
		for frame in 5:
			await process_frame
		assert(view.body.visible and view.review_button.is_visible_in_tree())
		assert(not view.review_button.get_rect().intersects(view.refund.get_rect()))
		assert(view.guide.get_rect().end.y < view.learn.position.y)
		view.review_button.pressed.emit()
		assert(commands[-1] == hero.talents.conversion.open)
		for choice in ["Cancel", "Confirm"]:
			hero.talents = fixture[mode]
			view.refresh(hero)
			for frame in 5:
				await process_frame
			assert(not view.body.visible and view.review.is_visible_in_tree())
			var button := view.review.find_child(choice, true, false) as Button
			assert(button and button.is_visible_in_tree() and button.size.y >= 44.)
			assert(button.get_global_rect().end.x <= view.get_global_rect().end.x)
			assert(not view.review.find_child("Cancel", true, false).get_rect().intersects(view.review.find_child("Confirm", true, false).get_rect()))
			var content := ""
			for label in view.review.find_children("*", "Label", true, false):
				content += label.text + " "
				assert(label.get_global_rect().end.x <= view.get_global_rect().end.x)
			assert(content.contains("Turn the mill") and content.contains("Iron watch"))
			assert(content.contains("51 points") and content.contains("6 points"))
			assert(content.contains("Paid resets") and content.contains("Free change"))
			assert(content.contains("Gain Turn the mill" if mode == "restore" else "Lose Turn the mill"))
			assert(content.contains("permanently") == (mode == "resume"))
			button.pressed.emit()
			assert(commands[-1] == hero.talents.conversion[choice.to_lower()])
			hero.talents = fixture[mode + "_open"]
			view.refresh(hero)
			assert(not view.review and view.body.visible)
	hero.talents = fixture.trial
	view.refresh(hero)
	assert(not view.review and not view.review_button.visible and not view.swap.visible)


func _founder_training(host: Control, view: PanelView, directory: String) -> void:
	var frames := DirAccess.get_files_at(directory)
	var runs := 0
	for file in frames:
		if file.get_extension() != "json":
			continue
		var data: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(directory.path_join(file)))
		var index := int(data.index)
		var choice: Dictionary = data.camp.talents.choices[index]
		for bounds in [Vector2(948, 490), Vector2(332, 463)]:
			host.size = bounds
			commands.clear()
			view.refresh(data.preview)
			await process_frame
			assert(view.selected == index and view.learn.disabled, file)
			assert(view.guide.text.contains(data.preview.talents.training_hint), file)
			assert(view.description.text.contains(choice.detail), file)
			view.refresh(data.camp)
			await process_frame
			assert(view.selected == index and not view.learn.disabled, file)
			assert(view.guide.text.contains("first point"), file)
			assert(view.guide.get_rect().end.y <= view.learn.position.y, file)
			assert(view.options[index].is_visible_in_tree(), file)
			view.options[index].pressed.emit()
			assert(commands.is_empty(), file)
			view.learn.pressed.emit()
			assert(commands == PackedStringArray([choice.action]), file)
			view.refresh(data.trained)
			await process_frame
			assert(view.data.spent == 1 and view.data.available == data.camp.talents.available - 1, file)
			assert(view.data.choices[index].learned and view.totals[0] == 1, file)
			runs += 1
	assert(runs > 0)
	print("Founder previews, purchases and reloads passed at ", runs, " class and size combinations.")

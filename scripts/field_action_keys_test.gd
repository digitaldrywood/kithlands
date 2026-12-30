extends SceneTree
## Exercise dynamic names, keyboard swaps and safe fallback before creation.
const Keys := preload("res://action_keys.gd")
var failures := 0


class Shelf extends RefCounted:
	func _button(button: Button, caption: String, parent: Control) -> void:
		parent.add_child(button)
		button.text = caption
		for mode in ["normal", "hover", "pressed", "disabled"]:
			var style := StyleBoxFlat.new()
			style.set_border_width_all(1)
			button.add_theme_stylebox_override(mode, style)


class Prefs extends Control:
	var shelf := Shelf.new()
	var game := {"hud": {"skills":[]}}
	var values := {"motion":0}
	var busy := false
	var bindings := Keys.new()

	func _apply() -> void:
		bindings.select(bindings.chosen)


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, msg: String) -> void:
	if not ok:
		failures += 1
		push_error(msg)


func _healer_controls() -> void:
	const Focus := preload("res://battle_focus.gd")
	const Book := preload("res://spellbook.gd")
	var info := {"origin_step": 1, "story": {"id": "fenn"}, "party": [{}]}
	var skills := [{"id": "strike"}, {"id": "mend", "name": "Salve", "learned": true, "basic": true}]
	check(Focus.bound_warning("Use Salve now", "mend", skills, "2Q") == "Use Salve [Q] now", "counter uses rebound key")
	check(Focus.bound_warning("Use Salve now", "mend", skills, "2") == "Use Salve now", "unbound counter")
	var desktop := Focus.first_heal(info, skills, "2Q", false)
	check(desktop.size() == 2 and "Enter" in desktop[0] and "Q" in desktop[1] and "Salve" in desktop[1], "bound heal prompt")
	var touch := Focus.first_heal(info, skills, "", true)
	check(touch.size() == 2 and "Tap" in touch[0] and "Tap Salve" in touch[1], "touch heal prompt")
	check(Book.skill_label({"kind": "basic", "id": "mend"}) == "Basic heal", "salve classified as attack")
	check(Book.skill_label({"kind": "apprentice", "id": "mend"}) == "Class heal", "spark salve classified as attack")
	check(Book.skill_label({"kind": "basic", "id": "strike"}) == "Basic attack", "strike classified as heal")
	info.combat = true
	check(Focus.first_heal(info, skills, "12", false).is_empty(), "heal lesson obscured combat")
	info.combat = false
	info.origin_step = 2
	check(Focus.first_heal(info, skills, "12", false).is_empty(), "heal lesson persisted after battle")


func _class_progression() -> void:
	var book := preload("res://spellbook.gd").new()
	var host := Control.new()
	host.size = Vector2(810, 450)
	root.add_child(host)
	host.add_child(book)
	var skill := {"id":"art_cleave_alden", "kind":"ability", "level":8, "name":"Crosscut", "detail":"Strike", "learned":true}
	var master := skill.duplicate()
	master.merge({"name":"Crosscut II", "level":12, "replaces":"Crosscut"}, true)
	var rows := [skill, master]
	var primary := skill.duplicate()
	primary.merge({"kind":"basic", "id":"slash", "name":"Strike", "level":1}, true)
	rows.push_front(primary)
	book.refresh({"id":"alden", "talents":{"roadmap":rows}}, [master], "0")
	book._open(1)
	await process_frame
	await process_frame
	check(book.visible_indices.size() == 3 and book.expanded == 2, "class tab missed mastery")
	check(book._status(skill) == "Upgraded" and book._status(master) == "Key 0", "class key or rank")
	check(book.path.get_child(2).get_rect().position.y > book.path.get_child(1).get_rect().end.y, "overlapping class ranks")
	host.free()


func _run() -> void:
	_healer_controls()
	await _class_progression()
	var p := Prefs.new()
	root.add_child(p)
	var ui := p.bindings
	for i in 10:
		p.values["action_%d" % i] = i
	p.add_child(ui)
	ui.setup(p)
	ui.show()
	ui.layout(false)
	check(ui.keys[0].text == "1\nSlot 1" and ui.keys[9].text == "0\nSlot 10", "founder fallback")
	check(ui.keys[10].text == "Q\nStrafe left", "Q looked free in turn mode")
	p.values.movement = 1
	ui.select(0)
	check(ui.keys[10].text == "Q\nFree", "arrow movement reserved Q")
	p.values.movement = 0
	for i in 10:
		p.game.hud.skills.append({"name":"Glasshouse Tide", "icon":"tide"})
	for wide in [true, false, true]:
		ui.layout(wide)
		ui.select(8)
		await process_frame
		await process_frame
		for a in ui.keys + ui.options + [ui.prompt]:
			for b in ui.keys + ui.options + [ui.prompt]:
				if a != b and a.get_rect().intersects(b.get_rect()):
					check(false, "controls overlap %s %s" % [a.get_rect(), b.get_rect()])
					break
			check(a.get_rect().end.y < (558 if wide else 1062), "footer collision")
	check(ui.options[8].icon != null, "missing action artwork")
	check(ui.keys[8].disabled and ui.options[8].button_pressed, "selected key")
	var key := InputEventKey.new()
	key.pressed = true
	key.keycode = KEY_RIGHT
	ui._input(key)
	check(ui.chosen == 9, "tenth action not selectable")
	ui._input(key)
	check(ui.chosen == 0, "arrow navigation")
	ui.assign(10)
	ui.select(1)
	ui.assign(10)
	check(p.values.action_0 == 1 and p.values.action_1 == 10, "occupied key swap")
	p.values.motion = 1
	ui._undo()
	check(p.values.action_0 == 10 and p.values.action_1 == 1, "undo should preserve first edit")
	check(not ui.undo.visible and p.values.motion == 1, "undo should only change keys")
	ui.select(0)
	ui.assign(Keys.KEYS.find("Y"))
	check(ui.keys[0].text == "1\nLoot" and ui.keys[13].button_pressed, "Y did not release loot to 1")
	ui.select(1)
	ui.assign(0)
	check(ui.keys[1].text == "2\nLoot", "loot took another skill's key")
	var journal := preload("res://field_journal.gd")
	var notes := journal.notes()
	check("? for this guide" in notes[1].description, "field guide shortcut")
	check(notes.any(func(note): return "/emotes" in note.description), "gesture list shortcut")
	check("Q/E" in journal.notes()[0].description, "default strafe missing")
	check("Q/E" not in journal.notes("Q23456789")[0].description, "assigned Q still advertised")
	check("arrow keys" in journal.notes("", 1)[0].description, "arrow help")
	check("W/S" not in journal.notes("", 2)[0].description, "pointer help")
	check("A/D strafe" in journal.notes("", 3)[0].description, "strafe help")
	var help: Array = journal.notes("Y03456789").filter(func(note): return note.id == "guide_coffer")
	check(help.size() == 1 and "Shift+1" in help[0].description, "guide kept old shortcut")
	ui._undo()
	check(ui.keys[0].text == "1\nLoot", "undo did not restore loot")
	for digit in "012345678":
		var actions := "Y" + "012345678".replace(digit, "")
		check(journal.loot_key(actions) == digit, "loot collided with " + actions)
	p.busy = true
	ui.assign(2)
	check(p.values.action_1 == 1, "edits during save")
	p.free()
	await process_frame
	print("Action key failures: ", failures)
	quit(1 if failures else 0)

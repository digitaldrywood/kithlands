extends SceneTree
## Exercise the range of class counts without an account, field or network.
const Founding := preload("res://founding.gd")
const Picker := preload("res://class_picker.gd")
const Satchel := preload("res://satchel.gd")
var commands: Array[String] = []


func _initialize() -> void:
	call_deferred("_run")


func _check_preview(gallery: Founding) -> void:
	var angle := gallery.turn
	var touch := InputEventScreenTouch.new()
	touch.pressed = true
	touch.position = Vector2(100, 200)
	gallery._rotate(touch)
	touch.index = 1
	touch.position.x = 160
	gallery._rotate(touch)
	var motion := InputEventScreenDrag.new()
	motion.index = 1
	motion.relative.x = 90
	motion.position = Vector2(250, 200)
	gallery._rotate(motion)
	assert(is_equal_approx(gallery.zoom, 2.5) and gallery.turn == angle)
	touch.pressed = false
	gallery._input(touch)
	motion.index = 0
	gallery._rotate(motion)
	assert(gallery.turn == angle)
	touch.index = 0
	gallery._input(touch)
	touch.pressed = true
	gallery._rotate(touch)
	gallery._rotate(motion)
	assert(is_equal_approx(gallery.turn, angle + 90. * .014))
	gallery._notification(Node.NOTIFICATION_APPLICATION_FOCUS_OUT)
	assert(gallery.preview_touches.is_empty() and not gallery.drag)
	gallery.turn = angle
	gallery._zoom(1.)


func _check_back(gallery: Founding) -> void:
	var escape := InputEventKey.new()
	escape.keycode = KEY_ESCAPE
	escape.pressed = true
	gallery.roster = [{"classes": []}]
	gallery.index = 0
	gallery.show()
	gallery._toggle_homeland(false)
	assert(gallery.exploring and not gallery.begin.visible)
	gallery._unhandled_input(escape)
	assert(not gallery.exploring and gallery.begin.visible and gallery.homeland_button.has_focus())
	gallery.heritage_button.show()
	gallery._toggle_homeland(true)
	assert(gallery.heritage and gallery.exploring and not gallery.begin.visible)
	gallery._unhandled_input(escape)
	assert(not gallery.exploring and gallery.begin.visible and gallery.heritage_button.has_focus())
	gallery._toggle_style()
	gallery._unhandled_input(escape)
	assert(not gallery.editing and gallery.edit_button.has_focus())
	gallery._toggle_comparison()
	gallery._unhandled_input(escape)
	assert(not gallery.comparing and gallery.compare_button.has_focus())
	gallery._zoom(3.)
	gallery._unhandled_input(escape)
	assert(gallery.zoom == 1.)
	gallery.hide()
	gallery.index = -1


func _check_catalog(options: Array) -> void:
	var gallery := Founding.new()
	root.add_child(gallery)
	var origins: Array = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_roster.json"))
	for h in origins:
		h.classes = []
		h.passive.description = h.passive.name
		for key in h.paths:
			var c: Dictionary = options[0].duplicate(true)
			c.id = key
			h.classes.append(c)
	gallery.roster = origins
	gallery.index = 0
	gallery._build_catalog()
	assert(gallery.careers.size() == 12)
	gallery._layout_classes()
	gallery.browse_button.pressed.emit()
	for key in gallery.careers:
		var button: Button = gallery.careers[key]
		assert(button.visible and gallery.card.encloses(button.get_rect()))
		button.pressed.emit()
		assert(not gallery.compare_tabs[Founding.Comparison.SKILLS].visible)
		assert(gallery.showing_career and not gallery.practice.visible and not gallery.compare_button.visible)
		assert(gallery.compare_tabs[Founding.Comparison.RACES].visible)
		assert(not gallery.classes.any(func(b): return b.visible))
		var last := Rect2()
		for i in origins.size():
			var match_button := gallery.matches[i]
			assert(match_button.visible == (key in origins[i].paths))
			assert(match_button.visible != gallery.heroes[i].disabled)
			var hint: String = gallery.heroes[i].accessibility_description
			assert(origins[i].ancestry in hint)
			assert(("cannot choose" in hint) == gallery.heroes[i].disabled)
			if match_button.visible:
				assert(origins[i].ancestry in match_button.accessibility_name)
				assert(not last.intersects(match_button.get_rect()))
				last = match_button.get_rect()
				assert(gallery.card.encloses(last))
		assert(gallery.index == 0 and gallery.path == 0)
		gallery.compare_tabs[Founding.Comparison.RACES].pressed.emit()
	gallery.careers[origins[0].paths.back()].pressed.emit()
	gallery.heroes[0].pressed.emit()
	assert(not gallery.heroes.any(func(b): return b.disabled))
	assert(not gallery.comparing and gallery.path == origins[0].paths.size() - 1)
	gallery.palette = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_appearance.json"))
	for i in origins.size():
		gallery.index = i
		for j in gallery.palette.size():
			var feature: Dictionary = gallery.palette[j]
			var choices: Array = feature.get("lineage", {}).get(origins[i].id, feature.choices)
			for k in choices.size():
				gallery.appearance[j] = k
				gallery._label_adjustments()
				for step in 2:
					var label: String = gallery.adjustments[2 * j + step].accessibility_name
					assert(label.begins_with("Previous " if step == 0 else "Next "))
					assert(feature.label in label and choices[k] in label)
	gallery.free()


func _check_phone_loadout(gallery: Founding, option: Dictionary) -> void:
	var width := gallery.card.size.x - 20.
	for line in [
		[gallery.bold, gallery._level_weapon(option), width, 24],
		[gallery.regular, gallery._armor_label(option), width, 24],
		[gallery.regular, gallery._starting_stats(option), 800., 28],
	]:
		var font: Font = line[0]
		var size := gallery._fit_size(font, line[1], line[2], line[3])
		assert(size >= 24, option.title)
		assert(font.get_string_size(line[1], HORIZONTAL_ALIGNMENT_LEFT, -1, size).x <= line[2], option.title)
	assert(gallery.card.end.y - gallery.crop.get_rect().end.y == 60.)
	assert(gallery.style_buttons[0].get_rect().end.y < 699.)
	assert(gallery.heritage_button.position.y > 872 + gallery.regular.get_descent(29))


func _check_phone_classes(gallery: Founding, count: int) -> void:
	for screen in [Vector2(390, 844), Vector2(360, 800), Vector2(720, 1152)]:
		gallery._fit_screen(screen)
		assert(gallery.tall_portrait)
		var scale := gallery.panel.scale.x
		var min_touch := 41. if screen.x < 390 else 44.
		var controls := [gallery.compare_button, gallery.practice, gallery.begin]
		var extra := gallery.ancestry_space
		assert(gallery.back_to_classes.size.y * scale >= 44.)
		assert(gallery.back_to_classes.position.y >= 1150 + extra)
		if screen.x < 400:
			assert(extra == 336. and gallery.panel.position.y + 76. * scale >= 47.)
			for option in gallery.roster[gallery.index].classes:
				_check_phone_loadout(gallery, option)
			gallery._toggle_style()
			var editor := gallery.adjustments + gallery.tools + [gallery.edit_button]
			for i in editor.size():
				var rect: Rect2 = editor[i].get_rect()
				assert(rect.size.x * scale >= min_touch and rect.size.y * scale >= min_touch)
				assert(Rect2(Vector2.ZERO, gallery.panel.size).encloses(rect))
				assert(not rect.intersects(gallery.card))
				for j in i:
					assert(not rect.intersects(editor[j].get_rect()))
			gallery._toggle_style()
			controls.append_array(gallery.heroes)
			for control in gallery.turns + gallery.style_buttons + [gallery.zoom_button, gallery.armor_button]:
				assert(control.size.x * scale >= min_touch and control.size.y * scale >= min_touch)
				assert(not control.get_rect().intersects(gallery.nickname.get_rect()))
				controls.append(control)
			controls.append_array([gallery.edit_button, gallery.browse_button, gallery.heritage_button, gallery.homeland_button])
			assert(gallery.heritage_button.size.y * scale >= 44. and gallery.homeland_button.size.y * scale >= 44.)
			assert(gallery.back_to_classes.get_rect().end.y <= gallery.panel.size.y)
		else:
			assert(extra == 0.)
		for i in count:
			var button := gallery.classes[i]
			assert(button.size.x * scale >= screen.x * .46 and button.size.y * scale >= min_touch)
			assert(button.position.y >= 780. + extra and button.get_rect().end.y <= 1100. + extra)
			button.pressed.emit()
			assert(gallery.path == i)
			controls.append(button)
		assert(gallery.practice.size.y * scale >= min_touch and gallery.begin.size.y * scale >= min_touch)
		for i in controls.size():
			var box: Rect2 = controls[i].get_rect()
			assert(Rect2(Vector2.ZERO, gallery.panel.size).encloses(box))
			for j in i:
				assert(not box.intersects(controls[j].get_rect()))
		gallery.classes[0].pressed.emit()
	gallery._fit_screen(Vector2(840, 1020))
	assert(not gallery.tall_portrait and gallery.practice.size.y == 58. and gallery.begin.size.y == 66.)


func _run() -> void:
	create_timer(10.).timeout.connect(func(): quit(1))
	var gallery := Founding.new()
	root.add_child(gallery)
	var shot := {"skill_range": 9., "duration": 0., "signature_duration": 1.1}
	assert(gallery._skill_timing(shot, false) == "9 m   ·   Instant")
	assert(gallery._skill_timing(shot, true) == "9 m   ·   1.1 s cast")
	assert(gallery._skill_timing({"skill_range": 0., "signature_duration": 1.2}, true) == "1.2 s cast")
	_check_preview(gallery)
	_check_back(gallery)
	var combat: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_combat.json"))
	for rank in combat.apprentice.values():
		rank.description = rank.description.replace("#%", str(int(rank.get("percent", 0))) + "%")
		var size := gallery._fit_size(gallery.regular, rank.description, 432, 16)
		assert(gallery.regular.get_string_size(rank.description, HORIZONTAL_ALIGNMENT_LEFT, -1, size).x <= 432, rank.description)
	var holder := Control.new()
	holder.size = Vector2(494, 463)
	root.add_child(holder)
	var picker := Picker.new()
	holder.add_child(picker)
	picker.ordered.connect(func(order): commands.append(order))
	var hero := {
		"id": "alden", "name": "Alden", "class_id": "cleave",
		"available": true, "active": false, "classes": []
	}
	var options := []
	for info in [
		["cleave", "Mill Warden", "Tank", "Mail"],
		["barrier", "Field Alchemist", "Healer", "Leather"],
		["oath", "Oathkeeper", "Healer", "Plate"],
		["song", "Skald", "DPS", "Mail"],
		["anchor", "Ironbound", "Tank", "Plate"],
	]:
		options.append({
			"id": info[0], "title": info[1], "role": info[2],
			"starter_armor": info[3], "armor_type": info[3],
			"difficulty": "Easy", "playstyle": "Hold the front line",
			"lesson": {"name": "Lesson", "description": "Preview an ability.", "cost": 8, "cooldown": 3.8,
				"level": 4, "party": 3, "signature_description": "Protect the party.", "signature_cost": 12, "signature_cooldown": 7.,
				"rank_name": "Pledge", "rank_level": 2, "rank_description": combat.apprentice.oath.description},
			"signature": "Signature", "starter_prop": "Equipment",
			"description": "A sweeping strike keeps packs at bay."
		})
	var names := gallery._race_names([
		{"ancestry": "Riverfolk Human"}, {"ancestry": "Brightleaf Elf"},
		{"ancestry": "Rime Elf"}, {"ancestry": "Tideglass Merfolk"}
	])
	assert(names == ["Human", "Brightleaf Elf", "Rime Elf", "Merfolk"])
	gallery.starting_level = 1
	assert(gallery._loadout(options[0]) == "Level 1   ·   Equipment   ·   Mail armor")
	var hunter: Dictionary = options[0].duplicate(true)
	hunter.starter_armor = "Leather"
	assert(gallery._loadout(hunter).ends_with("Leather armor (up to Mail)"))
	hunter.lesson.merge({"weapon": "Pinewatch longbow", "max_hp": 25, "power": 3, "armor": 1, "reach": 8.0})
	assert(gallery._loadout(hunter).contains("Pinewatch longbow"))
	assert(gallery._starting_stats(hunter) == "25 HP   ·   3 power   ·   1 armor   ·   8 m reach")
	var warden: Dictionary = options[0].duplicate(true)
	warden.lesson.merge({"max_hp": 35, "power": 3, "armor": 4, "reach": 1.75})
	hunter.id = "hunt"
	hunter.title = "Pine Hunter"
	assert(gallery._level_weapon(hunter) == "Level 1   ·   Pinewatch longbow")
	assert(gallery._armor_label(hunter) == "Leather armor (up to Mail)")
	assert(gallery._armor_label(warden) == "Mail armor")
	gallery._fit_screen(Vector2(390, 844))
	_check_phone_loadout(gallery, hunter)
	_check_phone_loadout(gallery, warden)
	gallery._layout()
	assert(gallery._stat_change(8., 1.75) == "+6.25")
	assert(gallery._stat_change(1.75, 8.) == "-6.25")
	assert(gallery._stat_change(1.751, 1.75).is_empty())
	var hint := gallery._class_delta(hunter, warden)
	assert("-10 HP" in hint and "-3 armor" in hint)
	assert("+6.25 m reach" in hint and "power" not in hint)
	assert("+10 HP" in gallery._class_delta(warden, hunter))
	assert("Same starting stats" == gallery._class_delta(hunter, hunter))
	for i in options.size():
		options[i].lesson.merge({"max_hp": 35 - i, "power": 3, "armor": 4, "reach": 1.75})
	_check_catalog(options)
	gallery.roster = [hero]
	gallery.race_names = ["Human"]
	gallery.index = 0
	var frame := {"creating": true, "roster": [hero]}
	gallery._set_entering(true)
	gallery.refresh(frame, true)
	assert(gallery.begin.disabled and not gallery.nickname.editable)
	assert(gallery.heroes[0].get_mouse_filter_with_override() == Control.MOUSE_FILTER_IGNORE)
	assert(gallery.compare_button.get_focus_mode_with_override() == Control.FOCUS_NONE)
	gallery.refresh(frame)
	assert(not gallery.begin.disabled and gallery.nickname.editable)
	assert(gallery.heroes[0].get_mouse_filter_with_override() == Control.MOUSE_FILTER_STOP)
	gallery.hide()
	var data := {"party": [], "can_swap": true}
	for count in [3, 4, 5, 3]:
		hero.classes = options.slice(0, count)
		_check_phone_classes(gallery, count)
		for portrait in [false, true]:
			gallery.portrait = portrait
			gallery._layout_classes()
			var area := Rect2(20, 747, 800, 83) if portrait else Rect2(896, 151, 338, 273)
			var previous := Rect2()
			for i in gallery.classes.size():
				var button := gallery.classes[i]
				assert(button.visible == (i < count))
				if not button.visible:
					continue
				var box := button.get_rect()
				assert(area.encloses(box) and not previous.intersects(box))
				assert(box.size.y >= 44. and button.focus_mode == Control.FOCUS_ALL)
				previous = box
				button.pressed.emit()
				assert(gallery.path == i)
				var option: Dictionary = hero.classes[i]
				assert(button.accessibility_name.contains(option.lesson.name))
				button.grab_focus()
				assert(gallery._inspected_class(hero.classes) == i)
				assert(gallery.practice.accessibility_name.contains(option.lesson.description))
				for key in ["title", "role", "starter_armor", "playstyle", "starter_prop"]:
					assert(button.accessibility_name.contains(option[key]))
			gallery.compare_button.pressed.emit()
			assert(gallery.comparing and not gallery.crop.visible and not gallery.armor_button.visible)
			assert(not gallery.compare_tabs[Founding.Comparison.RACES].visible)
			for tab in gallery.compare_tabs.slice(0, Founding.Comparison.RACES):
				assert(tab.visible and gallery.card.encloses(tab.get_rect()))
				assert(not tab.get_rect().intersects(gallery.comparisons[0].get_rect()))
			gallery.compare_tabs[Founding.Comparison.OUTFITS].pressed.emit()
			assert(gallery.crop.visible and gallery.outfits)
			assert(gallery.next_outfit.disabled and gallery.take_outfit.disabled)
			assert(not gallery.next_outfit.get_rect().intersects(gallery.take_outfit.get_rect()))
			assert(gallery.card.encloses(gallery.take_outfit.get_rect()))
			assert(not gallery.comparisons.any(func(row): return row.visible))
			gallery.compare_tabs[Founding.Comparison.SKILLS].pressed.emit()
			assert(gallery.comparison == Founding.Comparison.SKILLS and "8 mana" in gallery.comparisons[0].accessibility_name)
			var selected := gallery.path
			for stage in gallery.skill_tabs.size():
				var tab := gallery.skill_tabs[stage] as Button
				assert(tab.visible and gallery.card.encloses(tab.get_rect()))
				assert(not tab.get_rect().intersects(gallery.comparisons[0].get_rect()))
				tab.pressed.emit()
				assert(gallery.skill_stage == stage and gallery.path == selected)
				assert(tab.accessibility_name.begins_with("Selected, "))
			assert("12 mana" in gallery.comparisons[0].accessibility_name)
			previous = Rect2()
			for i in gallery.comparisons.size():
				var row := gallery.comparisons[i]
				assert(row.visible == (i < count))
				if not row.visible:
					continue
				var rect := row.get_rect()
				assert(gallery.card.encloses(rect) and not previous.intersects(rect))
				assert(rect.size.y >= 44 and row.accessibility_name.begins_with(gallery.classes[i].accessibility_name))
				var baseline: Dictionary = hero.classes[gallery.path]
				assert(("Compared with %s, " % baseline.title) in row.accessibility_name)
				assert(gallery._class_delta(hero.classes[i], baseline) in row.accessibility_name)
				previous = rect
				row.pressed.emit()
				assert(gallery.path == i and gallery.comparing)
				assert(row.accessibility_name == gallery.classes[i].accessibility_name)
			gallery.compare_button.pressed.emit()
			assert(not gallery.compare_tabs[0].visible and gallery.comparison == Founding.Comparison.STATS)
			assert(not gallery.comparing and gallery.crop.visible and gallery.armor_button.visible)
			assert(gallery.skill_stage == Founding.SkillStage.START)
			assert(not gallery.skill_tabs.any(func(tab): return tab.visible))
			assert(gallery.path == count - 1)
			gallery.show()
			gallery.classes[0].grab_focus()
			_accept()
			assert(gallery.path == 0)
			gallery.hide()
		picker.refresh(hero, data)
		picker._expand(true)
		await process_frame
		await process_frame
		assert(picker.body.get_rect().end.y <= holder.size.y)
		assert(picker.buttons[0].disabled)
		for i in picker.buttons.size():
			var button := picker.buttons[i]
			assert(button.visible == (i < count))
			if button.visible:
				var id: String = hero.classes[i].id
				assert(button.icon == Founding.HUD.class_icon(id))
				assert(button.icon != Founding.HUD.COMPASS_ICON)
				if id in ["oath", "song", "anchor"]:
					assert(button.icon == Founding.HUD.ICONS.get(id))
					assert(button.icon.resource_path == "res://icons/%s.svg" % id)
		var last := picker.buttons[count - 1]
		assert(last.accessibility_name.begins_with(Picker.describe(hero.classes.back(), false)))
		assert(last.accessibility_name.contains(hero.classes.back().description))
		assert(picker.scroll.scroll_vertical == 0)
		assert(picker.scroll.get_global_rect().encloses(last.get_global_rect()))
		last.grab_focus()
		await process_frame
		assert(picker.scroll.get_global_rect().encloses(last.get_global_rect()))
		_accept()
		assert(commands.pop_back() == "class:alden:" + hero.classes.back().id)
		picker.refresh(hero, {"can_swap": false, "party": []})
		assert(last.disabled)
		picker._expand(false)
	_check_paired_lessons(gallery)
	hero.available = false
	picker.refresh(hero, {"can_swap": true, "party": [{"role": "Tank", "name": "Brin", "hero_id": "brin"}]})
	picker._expand(true)
	assert(picker.buttons[0].text.contains("Reserve · Brin fills Tank"))
	assert(picker.buttons[1].text.contains("Joins party · Open Healer slot"))
	assert(picker.buttons[1].tooltip_text.contains("Signature"))
	var solo := {
		"can_swap": false,
		"party": [{"role": "Healer", "name": "Mira"}],
		"roster": [{"role": "Tank", "name": "Brin", "at_camp": true}, {"role": "Healer", "name": "Mira"}]
	}
	picker.refresh(hero, solo)
	assert(picker.party.text.begins_with("At camp"))
	assert(picker.buttons[0].text.contains("Reserve · Brin fills Tank"))
	assert(picker.buttons[1].accessibility_name.contains("Joins party · Open Healer slot"))
	assert(picker.buttons[1].disabled)
	hero.available = true
	var vacancy := {"can_swap": true, "party": [{"role": "Tank", "name": "Brin"}], "recruit_pick": hero.id, "recruit_class": "barrier"}
	picker.refresh(hero, vacancy)
	assert(picker.buttons[0].text.contains("Shares Tank with Brin"))
	assert(picker.buttons[1].text.contains("Suggested   ·   Open Healer slot"))
	assert(picker.legend.text.contains("Field Alchemist"))
	vacancy.recruit_pick = "other"
	picker.refresh(hero, vacancy)
	assert(not picker.buttons[1].text.contains("Suggested"))
	hero.active = false
	hero.available = true
	hero.open_class = "barrier"
	hero.join_preview = {"slots": ["brin", "", "alden"], "leader": "brin"}
	vacancy.party[0].hero_id = "brin"
	vacancy.roster = [hero, {"id": "brin", "name": "Brin", "active": true}]
	picker.refresh(hero, vacancy)
	picker.review_join(hero.id)
	assert(picker.joining and picker.review.visible and commands.is_empty())
	assert("Leader" in picker.lineup[0].text and "Joins" in picker.lineup[2].text)
	picker.cancel.pressed.emit()
	assert(not picker.body.visible and commands.is_empty())
	picker.review_join(hero.id)
	hero.erase("join_preview")
	picker.refresh(hero, vacancy)
	picker.change.pressed.emit()
	assert(not picker.body.visible and commands.is_empty())
	hero.join_preview = {"slots": ["brin", "", "alden"], "leader": "brin"}
	picker.review_join(hero.id)
	picker.change.pressed.emit()
	assert(commands.pop_back() == "join-class:alden:barrier")
	hero.erase("join_preview")
	hero.erase("open_class")
	picker._expand(true)
	hero.active = true
	hero.class_previews = {"barrier": {"slots": ["brin", "", "alden"], "leader": "brin"}}
	data.party = [{"role": "Healer", "name": "Mira", "hero_id": "mira"}, {"role": "Tank", "name": "Alden", "hero_id": "alden"}]
	data.roster = [hero, {"id": "brin", "name": "Brin", "active": false}]
	picker.refresh(hero, data)
	picker.buttons[1].pressed.emit()
	picker.refresh(hero.duplicate(true), data)
	assert(picker.review.visible and not picker.toggle.visible and commands.is_empty())
	assert(picker.lineup[0].text.contains("Brin   ·   Joins   ·   Leader"))
	assert(picker.lineup[1].text.contains("Open slot") and picker.party.text.contains("Mira"))
	picker.cancel.pressed.emit()
	assert(not picker.review.visible and picker.toggle.visible and picker.scroll.visible and commands.is_empty())
	picker.buttons[1].pressed.emit()
	data.can_swap = false
	picker.refresh(hero, data)
	assert(not picker.review.visible and commands.is_empty())
	data.can_swap = true
	hero.class_previews.barrier.stow = {"names": ["Keeper’s Ring", "Iron boots"], "overflow": 1}
	picker.refresh(hero, data)
	picker.buttons[1].pressed.emit()
	assert(picker.gear.visible and "Keeper’s Ring" in picker.gear.text and "1 over capacity" in picker.gear.text)
	hero.class_previews.barrier = {"slots": ["brin", "", "alden"], "leader": "brin"}
	picker.refresh(hero, data)
	assert(not picker.review.visible and commands.is_empty())
	picker.buttons[1].pressed.emit()
	assert(not picker.gear.visible)
	picker.change.pressed.emit()
	assert(commands.pop_back() == "class:alden:barrier" and not picker.body.visible)
	_test_reserve_actions()
	print("Founding and camp class selection passed")
	quit()


func _check_paired_lessons(gallery: Founding) -> void:
	gallery.show()
	gallery.ordered.connect(func(order): commands.append(order))
	gallery.alternate = 1
	var hero: Dictionary = gallery.roster[gallery.index]
	hero.classes[gallery.path].starter_prop = "Stonecut"
	gallery._arrived(hero.id, true)
	gallery._returned_at = -1000
	gallery.nickname.insert_text_at_caret("RiverwatcherFox")
	gallery.begin.pressed.emit()
	assert(gallery.nickname.text == "RiverwatcherFox" and not gallery._valid)
	assert(gallery.nickname.has_focus() and gallery.nickname.get_selected_text() == "RiverwatcherFox")
	assert(commands.is_empty() and not gallery.begin.disabled)
	for name in ["RiverwatcherOx", "Ash-Fall", ""]:
		gallery.nickname.text = name
		gallery._check_name(name)
		assert(gallery._valid and gallery._name_hint.is_empty())
	gallery.nickname.release_focus()
	gallery.armor_button.pressed.emit()
	assert(gallery.actor.attire.relics.inspect_hands)
	var palm := gallery.actor.rig.find_child("WristR", true, false) as MeshInstance3D
	var relax := palm.find_blend_shape_by_name("Relax")
	assert(relax >= 0)
	gallery.actor._process(.05)
	assert(not gallery.actor.attire.relics.hand.visible)
	assert(palm.get_blend_shape_value(relax) > 0. and palm.get_blend_shape_value(relax) < .5)
	for tick in 3:
		gallery.actor._process(.05)
	var release := palm.find_blend_shape_by_name("Release")
	assert(release >= 0 and palm.get_blend_shape_value(release) > 0.)
	assert(is_equal_approx(palm.get_blend_shape_value(relax) + palm.get_blend_shape_value(release), 1.))
	gallery._practice()
	assert(gallery.actor.practicing and not gallery.actor.attire.relics.inspect_hands)
	gallery.actor._process(1. / 60.)
	assert(gallery.actor.attire.relics.hand.visible and is_zero_approx(palm.get_blend_shape_value(relax)))
	assert(is_zero_approx(palm.get_blend_shape_value(release)))
	gallery._cancel_practice()
	assert(gallery.actor.attire.relics.inspect_hands)
	gallery._practice()
	gallery.zoom_button.pressed.emit()
	assert(not gallery.actor.practicing and gallery.resume_zoom == 0.)
	assert(gallery.zoom == 5. and not gallery.actor.attire.relics.inspect_hands)
	gallery._practice()
	gallery.armor_button.pressed.emit()
	assert(not gallery.actor.practicing and gallery.actor.attire.relics.inspect_hands)
	gallery.armor_button.pressed.emit()
	assert(not gallery.actor.attire.relics.inspect_hands)
	var scroll := InputEventMouseButton.new()
	scroll.button_index = gallery.zoom_in_button
	scroll.pressed = true
	scroll.factor = .25
	gallery._practice()
	gallery._rotate(scroll)
	assert(not gallery.actor.practicing and is_equal_approx(gallery.zoom, 1.055))
	gallery._zoom(1.)
	gallery.compare_button.pressed.emit()
	gallery.compare_tabs[Founding.Comparison.OUTFITS].pressed.emit()
	for action in [gallery.next_outfit, gallery.take_outfit, gallery.compare_tabs[Founding.Comparison.SKILLS]]:
		var selected := gallery.path
		var other := gallery.alternate
		var twin := gallery.twin
		var span := gallery.camera.size
		assert(gallery.inspect_pair.visible and not gallery.inspect_pair.disabled)
		gallery.inspect_pair.pressed.emit()
		assert(gallery.camera.size < span * .6)
		assert(gallery.turn_pair.visible and not gallery.turn_pair.disabled)
		assert(not gallery.turn_pair.get_rect().intersects(gallery.inspect_pair.get_rect()))
		gallery.turn_pair.pressed.emit()
		assert(is_equal_approx(gallery.turn, PI) and gallery.manual_angle)
		assert(gallery.pair_zoom == 1.85 and gallery.twin == twin)
		gallery.turn_pair.pressed.emit()
		assert(is_zero_approx(gallery.turn))
		assert(gallery.actor.attire.relics.inspect_hands and twin.attire.relics.inspect_hands)
		assert(is_equal_approx(gallery.actor.position.x, -twin.position.x))
		assert(gallery.actor.position.x < 0. and gallery.actor.position.x == gallery.actor.goal.x)
		assert(twin.position.x == twin.goal.x)
		assert(gallery.path == selected and gallery.alternate == other)
		gallery.inspect_pair.pressed.emit()
		assert(is_equal_approx(gallery.camera.size, span))
		var solo_zoom := gallery.zoom
		var wheel := InputEventMouseButton.new()
		wheel.pressed = true
		wheel.button_index = gallery.zoom_in_button
		for tick in 6:
			gallery._rotate(wheel)
		assert(gallery.pair_zoom == 1.85 and gallery.zoom == solo_zoom)
		var pinch := InputEventMagnifyGesture.new()
		pinch.factor = .45
		gallery._rotate(pinch)
		assert(gallery.pair_zoom == 1. and gallery.zoom == solo_zoom)
		gallery._frame_pair(1.43)
		gallery.practice.pressed.emit()
		gallery.actor.cancel_lesson()
		gallery._process(.05)
		assert(gallery.pair_zoom == 1. and twin.practicing)
		twin.cancel_lesson()
		gallery._process(.05)
		assert(is_equal_approx(gallery.pair_zoom, 1.43))
		gallery.practice.pressed.emit()
		gallery._preview_zoom(1.22)
		gallery._process(.05)
		assert(is_equal_approx(gallery.pair_zoom, 1.22))
		gallery._frame_pair(1.85)
		gallery.practice.pressed.emit()
		assert(is_equal_approx(gallery.camera.size, span))
		assert(gallery.comparing and gallery.outfits and gallery.twin == twin)
		assert(gallery.path == selected and gallery.alternate == other)
		assert(gallery.actor.practicing and twin.practicing)
		assert(not gallery.actor.attire.relics.inspect_hands and not twin.attire.relics.inspect_hands)
		assert(gallery.actor.healing == (hero.classes[selected].role == "Healer"))
		assert(twin.healing == (hero.classes[other].role == "Healer"))
		for model in [gallery.actor, twin]:
			model._process(.05)
			assert(model.progress() > 0.)
		gallery.turn_pair.pressed.emit()
		action.pressed.emit()
		assert(is_equal_approx(gallery.turn, PI))
		if gallery.outfits:
			assert(gallery.pair_zoom == 1.85)
			gallery.inspect_pair.pressed.emit()
			gallery.turn_pair.pressed.emit()
			assert(is_zero_approx(gallery.turn))
		assert(not gallery.actor.practicing and not twin.practicing)
		if action == gallery.next_outfit:
			assert(gallery.path == selected and gallery.alternate == 2)
		elif action == gallery.take_outfit:
			assert(gallery.path == other and gallery.alternate == selected)
		else:
			assert(not gallery.twin and gallery.comparison == Founding.Comparison.SKILLS)
			assert(not gallery.turn_pair.visible and not gallery.inspect_pair.visible and not gallery.actor.attire.relics.inspect_hands)
		assert(commands.is_empty())
	gallery.hide()


func _test_reserve_actions() -> void:
	var bag := Satchel.new()
	root.add_child(bag)
	bag.ordered.connect(func(id): commands.append(id))
	bag.page = "roster"
	bag.state = {"can_swap": true, "party": [{"name": "Alden", "role": "Tank"}]}
	var hero := {"id": "kest", "role": "Healer", "active": false, "available": true, "signature": "", "description": ""}
	bag.show()
	var opening := hero.merged({"available": false, "pending_guide": {"action": "story:guide:kest", "name": "Supply run", "progress": "1 / 3", "objective": "Find wheat"}}, true)
	bag._hero_details(opening, PackedStringArray())
	assert(bag.action_id == "story:chapter:kest" and bag.action.text == "Start recruitment story")
	assert(bag.secondary_id == "story:guide:kest" and bag.secondary.text == "Resume Supply run")
	bag._hero_details(hero, PackedStringArray())
	assert(bag.action_id == "swap:kest" and bag.action.text == "Join party")
	assert(bag.secondary_id == "story:kest")
	bag._perform(false)
	assert(not bag.visible and commands.pop_back() == "swap:kest")
	bag.state.party.append({"name": "Mira", "role": "Healer"})
	bag._hero_details(hero, PackedStringArray())
	assert(bag.action_id == "swap:kest" and bag.action.text == "Replace Mira")
	assert(bag.secondary_id == "story:kest")
	bag._perform(false)
	assert(commands.pop_back() == "swap:kest")
	hero.active = true
	hero.visit_open = true
	hero.checkpoint = {"progress": "5 / 10", "story": "Council", "recap": "At the tower"}
	bag.state.party[1].hero_id = hero.id
	bag.state.roster = [hero]
	bag.state.recruit_pick = "rook"
	assert(bag._roster_focus() == "rook")
	bag.state.leader = 1
	assert(bag._roster_focus() == hero.id)
	bag.state.contracts = [{"id": "alden"}, {"id": "rook", "available": true}, {"id": hero.id, "available": true}]
	assert(bag._contract_focus() == hero.id)
	bag.state.contracts[2].available = false
	assert(bag._contract_focus() == "rook")
	bag.state.contracts[1].available = false
	assert(bag._contract_focus().is_empty())
	bag.state.contracts[1].booked = true
	assert(bag._contract_focus() == "rook")
	bag.state.contracts[1].booked = false
	bag.state.camp_contract = "brin"
	assert(bag._contract_focus() == "brin")
	bag.state.contract_id = hero.id
	assert(bag._contract_focus() == hero.id)
	bag.state.erase("contract_id")
	bag.state.erase("camp_contract")
	bag.state.erase("contracts")
	bag.state.quests = [{"companion": hero.id, "id": "water", "name": "Water", "objective": "Visit", "done": false, "offer": true, "ready": false}]
	bag._hero_details(hero, PackedStringArray())
	assert(bag.action_id == "story:chapter:kest" and bag.secondary_id == "view_bond:water")
	bag.state.quests[0].offer = false
	bag.state.quests[0].ready = true
	bag._hero_details(hero, PackedStringArray())
	assert(bag.action_id == "view_bond:water" and bag.secondary_id == "story:chapter:kest")
	hero.erase("checkpoint")
	assert(bag._roster_focus() == "rook")
	var hunt := {"active": true, "pending": {"id": "rare_kest", "description": "Return to the fallen quarry."}, "level": 5, "name": "Quarry", "lead": "Eyrie", "trophy": "Plume"}
	hero.hunt = hunt
	hero.guide_offer = {"action": "story:visit:kest:aid_kest_0", "level": 1, "name": "Supply run", "objective": "Visit"}
	for unclaimed in [false, true]:
		hunt.unclaimed = unclaimed
		hunt.active = not unclaimed
		for ready in [false, true]:
			bag.state.can_swap = ready
			bag.show()
			var lines := PackedStringArray()
			Satchel.Roster.describe(bag, hero, lines)
			assert(bag.action.disabled != ready)
			assert(bag.action.text == ("Return & track trophy" if unclaimed else "Return & track hunt"))
			assert(lines.has("Follow the marker and loot the remains for Plume.") == unclaimed)
			if ready:
				assert(bag.secondary_id == hero.guide_offer.action)
				bag._perform(false)
				assert(not bag.visible and commands.pop_back() == "story:visit:kest:rare_kest")
	hero.erase("guide_offer")
	Satchel.Roster.describe(bag, hero, PackedStringArray())
	assert(bag.secondary_id == "story:visit:kest")
	hunt.erase("pending")
	hunt.unclaimed = false
	Satchel.Roster.describe(bag, hero, PackedStringArray())
	assert(bag.action_id == "story:visit:kest")
	bag.queue_free()


func _accept() -> void:
	for down in [true, false]:
		var event := InputEventKey.new()
		event.keycode = KEY_ENTER
		event.pressed = down
		root.push_input(event)

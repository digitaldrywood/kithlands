extends Panel
## The orientation replaces ordinary hints. Movement advances it without
## pausing play, and opening the journal dismisses it for the company.
signal preview_recruit(id: String)
signal review_join(id: String)
signal review_bond(id: String)
signal preview_quest(id: String)
signal manual
signal dismiss
signal inspect_gear(id: String)
signal review_orders(id: String)
signal select_member(index: int)
const Profiles := preload("res://companion_profiles.gd")
var candidates: Array[Button] = [Button.new(), Button.new()]
var join_review := Button.new()
var bond_review := Button.new()
var bond_id := ""
var party_quest_id := ""
var movement_mode := 0
var orders := Button.new()
var plans := {}
var handoff := Button.new()
var handoff_slot := -1
var previous_hero := ""
var gear := Button.new()
var gear_id := ""
var title := Label.new()
var text := Label.new()
var help := Button.new()
var skip := Button.new()
var origin := Vector2.INF
var opening_id := ""
var destination_offset := Vector3.ZERO
var direction := Vector2.ZERO
var advanced := false
var recruiting := false
var quest_solo := false
var recruit_id := ""


func _ready() -> void:
	oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	hide()
	size = Vector2(280, 136)
	var plate := StyleBoxFlat.new()
	plate.bg_color = Color("0c1523ed")
	plate.border_color = Color("ac8549")
	plate.set_corner_radius_all(7)
	plate.set_border_width_all(1)
	add_theme_stylebox_override("panel", plate)
	mouse_filter = Control.MOUSE_FILTER_IGNORE
	for node in [title, text, help, skip, gear, orders, handoff, join_review, bond_review] + candidates:
		add_child(node)
		node.add_theme_font_size_override("font_size", 16)
		node.add_theme_font_override("font", preload("res://folio.gd").small_print())
		node.add_theme_color_override(
			"font_color", Color("f5d69b") if node != text else Color("f1f1e1")
		)
	for key in [help, skip, gear, orders, handoff, join_review, bond_review] + candidates:
		key.focus_mode = Control.FOCUS_NONE
		key.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
		var bg := plate.duplicate() as StyleBoxFlat
		bg.bg_color = Color("183d40" if key in [help, handoff, join_review] else "111c26")
		key.add_theme_stylebox_override("normal", bg)
	for i in candidates.size():
		var choice := candidates[i]
		choice.position = Vector2(11 + 132 * i, 33)
		choice.size = Vector2(126, 46)
		choice.add_theme_font_size_override("font_size", 15)
		choice.add_theme_color_override("font_color", Color("ffe1a1"))
		choice.hide()
		choice.pressed.connect(func():
			if choice.is_visible_in_tree():
				preview_recruit.emit(choice.get_meta("hero"))
		)
	title.position = Vector2(13, 9)
	text.position = Vector2(13, 34)
	text.size = Vector2(256, 45)
	text.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	for button in [gear, help, skip]:
		button.clip_text = true
	help.position = Vector2(11, 84)
	help.size = Vector2(164, 41)
	skip.text = "Skip"
	skip.position = Vector2(184, 84)
	skip.size = Vector2(85, 41)
	handoff.position = Vector2(11, 33)
	handoff.size = Vector2(109, 46)
	handoff.add_theme_font_size_override("font_size", 15)
	handoff.hide()
	handoff.pressed.connect(func():
		if visible and handoff.visible and handoff_slot >= 0:
			select_member.emit(handoff_slot)
	)
	orders.position = Vector2(11, 33)
	orders.size = Vector2(258, 46)
	orders.add_theme_font_size_override("font_size", 15)
	orders.hide()
	orders.pressed.connect(func():
		if orders.visible and recruit_id:
			review_orders.emit(recruit_id)
	)
	join_review.position = orders.position
	join_review.size = orders.size
	join_review.add_theme_font_size_override("font_size", 15)
	join_review.hide()
	join_review.pressed.connect(func():
		if visible and join_review.visible and recruit_id:
			review_join.emit(recruit_id)
	)
	bond_review.position = Vector2(11, 6)
	bond_review.size = Vector2(258, 44)
	bond_review.clip_text = true
	bond_review.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	bond_review.add_theme_font_size_override("font_size", 15)
	bond_review.hide()
	bond_review.pressed.connect(func():
		if not visible or not bond_review.visible:
			return
		if party_quest_id:
			preview_quest.emit(party_quest_id)
		elif bond_id:
			review_bond.emit(bond_id)
	)
	gear.text = "Inspect gear"
	gear.position = Vector2(11, 84)
	gear.size = Vector2(106, 41)
	gear.hide()
	gear.pressed.connect(func():
		if gear_id:
			inspect_gear.emit(gear_id)
	)
	help.pressed.connect(manual.emit)
	skip.pressed.connect(dismiss.emit)


func _heirloom(info: Dictionary, hero: Dictionary) -> String:
	for reward in info.get("recent", []):
		if reward.get("gear_hero_id") != hero.id or not reward.get("gear_id"):
			continue
		for item in info.get("inventory", []):
			if item.id != reward.gear_id or item.role != hero.role:
				continue
			if item.get("owner_id", "") == "" and item.get("pack_id", hero.id) == hero.id:
				return item.id
	return ""


func _handoff(info: Dictionary, touch: bool) -> void:
	handoff_slot = -1
	var current: Dictionary = info.party[info.leader]
	var target := recruit_id
	if current.get("hero_id") == recruit_id:
		target = previous_hero
	elif recruit_id:
		previous_hero = current.get("hero_id", "")
	else:
		previous_hero = ""
	if target:
		for i in info.party.size():
			var member: Dictionary = info.party[i]
			if member.get("hero_id") == target and member.get("hp", 1) > 0:
				handoff_slot = i
				var key := "" if touch else "F%d  ·  " % (i + 1)
				handoff.text = key + member.name + "\nTake control"
				break
	handoff.visible = handoff_slot >= 0
	orders.position.x = 125 if handoff.visible else 11
	orders.size.x = 144 if handoff.visible else 258


func _order_caption(info: Dictionary) -> String:
	for i in info.party.size():
		var member: Dictionary = info.party[i]
		if member.get("hero_id") != recruit_id or not member.get("tactic"):
			continue
		var tactic: Dictionary = member.tactic
		var slot: String = tactic.get("active", "preset")
		var mode: String = tactic.get("label", "Preset")
		var rule := ""
		if slot in ["normal", "boss"] and tactic.get(slot):
			var plan: Dictionary = tactic[slot]
			mode = Profiles.MODES.get(tactic.get("switch"), slot.capitalize())
			rule = Profiles.rule_summary(member.role, plan, true)
		if handoff.visible:
			if i == info.leader:
				return "You lead\nEdit orders ›"
			var dodge := Profiles.dodge_status(member, plans)
			var detail := dodge if dodge else rule
			var status := mode + " · " + detail if detail else mode
			orders.tooltip_text = member.name + " · " + status + ("\n" + rule if rule and dodge else "")
			orders.accessibility_name = "Edit orders · " + orders.tooltip_text
			if orders.get_theme_font("font").get_string_size(status, HORIZONTAL_ALIGNMENT_LEFT, -1, 15).x > 134:
				status = dodge if dodge else mode + " · " + member.role
			return status + "\nEdit orders ›"
		var subject: String = "On handoff" if i == info.get("leader") else member.role
		var detail := rule + " · " if rule else ""
		return subject + " · " + mode + "\n" + detail + "Edit orders ›"
	return ""


func _show_candidates(info: Dictionary) -> bool:
	var options: Array = info.get("recruit_options", [])
	if options.size() != candidates.size():
		return false
	for i in options.size():
		var option: Dictionary = options[i]
		for hero in info.roster:
			if hero.id != option.hero:
				continue
			var choice := candidates[i]
			var status := "View story"
			if hero.available:
				status = "In reserve"
			elif hero.get("checkpoint"):
				status = "In progress"
			choice.text = "%s · %s\n%s ›" % [hero.name, option.role, status]
			choice.set_meta("hero", hero.id)
			choice.accessibility_name = "Review %s, %s, %s" % [hero.name, option.role, status]
			choice.show()
			break
	title.text = "Recruit or quest solo"
	text.hide()
	help.text = "Roster" if gear.visible else "All heroes"
	skip.text = "Quest solo"
	skip.tooltip_text = "Open the journal. Recruit later from the roster."
	skip.position.x = 168
	skip.size.x = 101
	help.position.x = 91 if gear.visible else 11
	help.size.x = 72 if gear.visible else 151
	if gear.visible:
		gear.text = "Gear"
		gear.size.x = 74
	return true


func _recruitment(info: Dictionary) -> void:
	title.text = "Grow your company"
	text.text = "Finish a new hero’s story to recruit them."
	help.text = "Choose a hero"
	for hero in info.get("roster", []):
		if hero.id != info.get("recruit_pick") or hero.get("active"):
			continue
		help.text = "View " + hero.name
		var last_slot: bool = info.party.size() == 2
		title.text = "Last slot   ·   " + hero.role if last_slot else "Recruit %s   ·   %s" % [hero.name, hero.role]
		for option in hero.get("classes", []):
			if option.id == info.get("recruit_class"):
				title.text = "Last slot   ·   " + option.role if last_slot else "Recruit %s   ·   %s" % [hero.name, option.role]
				var action := "Join party" if hero.available else "finish the story"
				text.text = "Choose %s in Classes, then %s." % [option.title, action]
				return
		if hero.available:
			text.text = "Already in reserve. Select Join party to travel together."
		elif hero.get("checkpoint"):
			text.text = "Resume %s’s solo story. Finish it to travel together." % hero.name
		else:
			text.text = "Play %s’s solo story. Finish it to travel together." % hero.name
		return


func _welcome_quest(info: Dictionary, joined: Dictionary, tracked: Dictionary) -> void:
	var party := {}
	var bond := {}
	if joined.get("active") and info.get("quests") and not (info.get("story") and info.story.get("id")):
		if info.party.size() == 3 and not info.get("hide_objective"):
			party = preload("res://field_journal.gd").party_alternative(info.quests, tracked)
		if not party and joined.get("visit_open"):
			bond = preload("res://field_journal.gd").current_bond(info.quests, joined.id)
	party_quest_id = party.get("id", "")
	bond_id = bond.get("id", "")
	bond_review.visible = not bond_id.is_empty() or not party_quest_id.is_empty()
	title.visible = not bond_review.visible
	var shift := 22 if bond_review.visible else 0
	size.y = 136 + shift
	for button in [handoff, orders]:
		button.position.y = 33 + shift
	text.position.y = 34 + shift
	for button in [gear, help, skip]:
		button.position.y = 84 + shift
	if party:
		bond_review.text = "%s joined  ·  Lv %d party quest  ›\n%s" % [joined.name, party.level, party.name]
	elif bond:
		var task: String = bond.objective if bond.get("offer") else bond.name
		bond_review.text = "%s joined   ·   Lv %d quest  ›\n%s" % [joined.name, bond.level, task]


func refresh(hud, at: Vector2) -> void:
	recruit_id = ""
	var joined: Dictionary = {}
	if hud.info.get("can_swap") and hud.info.get("new_recruit"):
		for hero in hud.info.roster:
			if hero.id == hud.info.new_recruit and hero.available:
				joined = hero
				recruit_id = hero.id
				break
	for choice in candidates:
		choice.hide()
	handoff.hide()
	join_review.hide()
	_welcome_quest(hud.info, joined, hud.tracked)
	if joined.get("active"):
		_handoff(hud.info, hud.touch)
	else:
		previous_hero = ""
	orders.tooltip_text = ""
	orders.accessibility_name = ""
	orders.text = _order_caption(hud.info) if joined.get("active") else ""
	orders.visible = not orders.text.is_empty()
	text.visible = not orders.visible
	recruiting = hud.info.get("recruit_guide", false)
	visible = (
		(not joined.is_empty() or recruiting or hud.info.get("first_steps", false))
		and not hud.collapsed
		and not hud.info.combat
	)
	if not visible:
		return
	position = at
	destination_offset = Vector3.ZERO
	var recipient := joined
	if recruiting and not joined and hud.info.party.size() == 1:
		var member: Dictionary = hud.info.party[0]
		if member.get("hero_id"):
			recipient = {"id": member.hero_id, "role": member.role}
	gear_id = _heirloom(hud.info, recipient) if recipient else ""
	gear.visible = not gear_id.is_empty()
	quest_solo = recruiting and joined.is_empty() and hud.info.party.size() == 1 and _show_candidates(hud.info)
	if quest_solo:
		return
	skip.tooltip_text = ""
	gear.text = "Inspect gear"
	gear.size.x = 106
	if joined:
		help.text = "Roster" if gear.visible else "View in roster"
	help.position.x = 122 if gear.visible else 11
	help.size.x = 76 if gear.visible else 164
	skip.position.x = 203 if gear.visible else 184
	skip.size.x = 66 if gear.visible else 85
	skip.text = "Done" if joined else "Skip"
	if joined:
		title.text = joined.name + (" joined the party" if joined.active else " is in reserve")
		text.text = "Your %s travels with you. Set tactics in Party orders." % joined.role
		if not joined.active:
			text.text = "Open the roster to change your party."
			for member in hud.info.party:
				if member.role == joined.role:
					text.text = "%s fills %s. Swap heroes in the roster." % [member.name, joined.role]
					if joined.get("join_preview"):
						for option in joined.get("classes", []):
							if option.id == joined.get("open_class"):
								text.hide()
								join_review.text = "Keep %s as %s\nReview %s as %s ›" % [member.name, member.role, joined.name, option.role]
								join_review.show()
								break
					break
		return
	if recruiting:
		_recruitment(hud.info)
		if gear.visible:
			help.text = "Recruit"
		return
	var leader: Dictionary = hud.info.party[int(hud.info.leader)]
	var here := Vector2(leader.x, leader.z)
	var story: Dictionary = hud.info.get("story", {})
	var target: String = story.get("action", "").trim_prefix("use:") if story.get("offer") and hud.tracked == story else ""
	if opening_id != target:
		opening_id = target
		origin = here
		advanced = false
	if target and hud.sites.has(target):
		_opening(hud, hud.sites[target])
		return
	if origin == Vector2.INF:
		origin = here
	advanced = advanced or here.distance_to(origin) >= .85
	title.text = "2 / 2    Find a quest giver" if advanced else "1 / 2    Take a few steps"
	if advanced:
		text.text = (
			"Tap the person under the gold ! to hear their offer."
			if hud.touch
			else "Click the person under the gold ! or press F nearby."
		)
		if hud.tracked and hud.tracked == hud.info.get("story") and not hud.tracked.get("offer"):
			title.text = "2 / 2    Inspect the marker"
			text.text = (
				"Walk to the marked object and tap it to inspect."
				if hud.touch
				else "Click the marked object or press F nearby to inspect."
			)
		help.text = "Open journal" if hud.touch else "Open journal   J"
	else:
		text.text = (
			"Tap the ground or drag the stick to move."
			if hud.touch
			else _travel_input() + " to move."
		)
		help.text = "Field guide" if hud.touch else "Field guide   ?"


func _travel_input() -> String:
	if movement_mode == 2:
		return "Click the ground"
	return "Click the ground or use " + ("arrow keys" if movement_mode == 1 else "WASD")


func _opening(hud, site: Dictionary) -> void:
	var person: bool = site.get("prop") == "npc"
	var first: bool = not hud.options.is_empty() and hud.options[0].id == opening_id
	advanced = first or hud.options.any(func(option): return option.id == opening_id)
	title.text = ("2 / 2    " if advanced else "1 / 2    ") + site.name
	var landmark: String = site.get("landmark", "the speaker" if person else "the clue")
	if not advanced:
		var leader: Dictionary = hud.info.party[int(hud.info.leader)]
		destination_offset = Vector3(site.x - leader.x, 0, site.z - leader.z)
		var travel := "Click or use WASD"
		if hud.touch:
			travel = "Tap or use the stick"
		elif movement_mode == 1:
			travel = "Click or use arrows"
		elif movement_mode == 2:
			travel = "Click the ground"
		text.text = travel + " to reach\n" + landmark + "."
		help.text = "Field guide" if hud.touch else "Field guide   ?"
		return
	var action := "Tap" if hud.touch else "Click"
	if first and not hud.touch:
		action = "Press F or click"
	text.text = action + (" the speaker\nto hear the offer." if person else " to inspect\n" + landmark + ".")
	help.text = "Open journal" if hud.touch else "Open journal   J"


func _process(_delta: float) -> void:
	if not is_visible_in_tree():
		return
	var heading := Vector2.ZERO
	if not destination_offset.is_zero_approx():
		var camera := get_viewport().get_camera_3d()
		if camera:
			var local := camera.global_basis.transposed() * destination_offset
			heading = Vector2(local.x, -local.y).normalized()
	if not heading.is_equal_approx(direction):
		direction = heading
		queue_redraw()


func _draw() -> void:
	if direction.is_zero_approx():
		return
	var center := Vector2(254, 21)
	var gold := Color("ffd378")
	draw_circle(center, 14, Color("101821"))
	draw_arc(center, 14, 0, TAU, 32, Color("ac8549"), 1.5, true)
	var tail := center - direction * 7
	var wing := direction.orthogonal() * 7
	draw_colored_polygon(PackedVector2Array([center + direction * 11, tail + wing, center - direction * 3, tail - wing]), gold)

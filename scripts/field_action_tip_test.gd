extends SceneTree
const HUD := preload("res://field_hud.gd")
var orders := []


func _initialize() -> void:
	call_deferred("run")


func _phone_tracker() -> void:
	var hud := HUD.new()
	root.add_child(hud)
	hud.touch = true
	hud.joystick.position.y = 975.
	var member := {"x": 0., "z": 0., "tactic": {"switch": "preset"}}
	hud.info = {"leader": 0, "party": [member], "combat": false, "first_steps": true, "can_swap": true}
	hud.tracked = {"id": "first", "action": "use:inn", "offer": true}
	hud.sites = {"inn": {"id": "inn", "x": -3., "z": 4.}}
	for width in [320., 390., 430., 540.]:
		var units: float = 672. / width
		hud._layout_tracker(189., units, false)
		for button in [hud.journal_button, hud.fold, hud.route]:
			assert(button.visible and button.size.y >= units * 44. and button.size.x >= units * 44.)
		assert(hud.route.point >= units * 13.)
		assert(hud.journal_button.get_rect().end.x < hud.fold.position.x)
		assert(hud.fold.get_rect().end.y < hud.route.position.y)
		assert(hud.steps.visible and hud.steps.position.y > hud.route.get_rect().end.y)
		assert(hud.steps.get_rect().size.y > hud.steps.size.y)
		assert(hud.separate_tutorial and hud.steps.position.y >= hud.route.get_rect().end.y + 180.)
		assert(hud.steps.get_rect().end.y <= hud.joystick.position.y - 15.)
		assert(preload("res://field_reticle.gd").guide_rect(hud).end.x >= hud.route.get_rect().end.x)
	hud.info.first_steps = false
	hud.info.party.append_array([member, member])
	hud.tracked.choice_site = "inn"
	hud._layout_tracker(377., 672. / 390., false)
	assert(hud.route.secondary.visible and hud.route.secondary.position.y > hud.route.get_rect().end.y)
	assert(hud.route.secondary.size.y >= 44. * 672. / 390.)
	hud.tracked.name = "The First Watch"
	var original := hud.route.order
	var room := preload("res://heritage_house.gd").new()
	assert(not room.showing_puzzle())
	room.inside = true
	hud.heritage_focus = room.showing_puzzle()
	hud.info.legacy = {"name": "The Ferry Winch", "complete": false}
	for mode in ["sequence", "links", "dials"]:
		hud.info.legacy.mode = mode
		hud._layout_tracker(377., 672. / 390., false)
		assert(hud._puzzle_active() and hud.journal_button.visible)
		assert(not hud.route.visible and not hud.route.secondary.visible and not hud.steps.visible)
		assert(hud._return_instruction() == PackedStringArray(["Step outside to resume", "The First Watch"]))
	hud.info.combat = true
	hud._layout_tracker(377., 672. / 390., true)
	assert(not hud._puzzle_active() and not hud.journal_button.visible)
	hud.info.combat = false
	hud.info.legacy.complete = true
	hud._layout_tracker(377., 672. / 390., false)
	assert(hud.route.visible and hud.route.secondary.visible and hud.route.order == original)
	hud.info.legacy.complete = false
	room._helping = true
	assert(not room.showing_puzzle())
	room._helping = false
	room.inside = false
	hud.heritage_focus = room.showing_puzzle()
	hud._layout_tracker(377., 672. / 390., false)
	assert(hud.route.visible and hud.route.secondary.visible and hud.route.order == original)
	room._hint.free()
	room.free()
	for kind in preload("res://field_trial.gd").KEYS:
		hud.info.trial = {"kind": kind}
		hud._layout_tracker(377., 672. / 390., false)
		assert(not hud.route.visible and not hud.journal_button.visible and not hud.route.secondary.visible)
		hud.info.erase("trial")
		hud._layout_tracker(377., 672. / 390., false)
		assert(hud.route.visible and hud.route.secondary.visible and hud.route.order == original)
	hud.tracked.erase("choice_site")
	hud._layout_tracker(377., 672. / 390., false)
	hud.coach_party(.01, true, false)
	assert(hud.party_tip.visible and hud.party_tip.position.y > hud.route.get_rect().end.y)
	hud.info.combat = true
	hud._layout_tracker(377., 672. / 390., true)
	assert(not hud.journal_button.visible and not hud.route.visible and not hud.fold.visible)
	hud.info.combat = false
	hud._layout_tracker(189., 0., false)
	assert(hud.fold.size == Vector2(39, 39) and hud.route.size == Vector2(276, 54))
	hud.free()


class MovementProbe extends "res://field_link.gd":
	var samples: Array[Vector2] = []

	func _send(direction: Vector2) -> void:
		samples.append(direction)


func _touch_movement() -> void:
	var hud := HUD.new()
	root.add_child(hud)
	hud.joystick.size = Vector2.ONE * 144.
	var probe := MovementProbe.new()
	probe.initialized = true
	probe.movement_sent.connect(hud.stick_sent)
	var press := InputEventScreenTouch.new()
	press.pressed = true
	press.position = hud.joystick.size * .5
	var drag := InputEventScreenDrag.new()
	drag.position = press.position + Vector2.RIGHT * 50.
	var release := InputEventScreenTouch.new()
	hud._move_stick(press)
	hud._move_stick(drag)
	hud._move_stick(release)
	assert(hud.stick == Vector2.ZERO and hud.finger == -1)
	probe.in_flight = true
	probe.axis = hud.movement_stick(true)
	probe._process(3.)
	assert(probe.samples.is_empty())
	probe.in_flight = false
	for i in 2:
		probe.axis = hud.movement_stick(true)
		probe._process(.1)
	assert(probe.samples == [Vector2.RIGHT, Vector2.ZERO])
	hud._move_stick(press)
	hud._move_stick(drag)
	probe.axis = hud.movement_stick(true)
	probe._process(.1)
	hud._move_stick(drag)
	hud._move_stick(release)
	assert(hud.movement_stick(true) == Vector2.ZERO)
	for mode in ["cancel", "menu", "focus", "superseded", "center"]:
		hud._move_stick(press)
		hud._move_stick(drag)
		if mode == "center":
			drag.position = press.position
			hud._move_stick(drag)
		release.canceled = mode == "cancel"
		hud._move_stick(release)
		if mode == "menu":
			assert(hud.movement_stick(false) == Vector2.ZERO)
		if mode == "focus":
			root.focus_exited.emit()
		if mode == "superseded":
			assert(hud.movement_stick(true, true) == Vector2.ZERO)
		assert(hud.movement_stick(true) == Vector2.ZERO, mode)
	probe.free()
	hud.free()


func _healing_redraw() -> bool:
	var passed := true
	var hud := HUD.new()
	root.add_child(hud)
	hud.set_process(false)
	hud.reticle.free()
	hud.touch = true
	var probe := MovementProbe.new()
	probe.initialized = true
	probe.in_flight = true
	probe.set_process(true)
	hud.frame_age = probe.frame_age
	await process_frame
	await process_frame
	var frames := []
	hud.sheet.draw.connect(func(): frames.append(hud.age))
	var patient := {"hp": 12, "max_hp": 28}
	var data := {"party": [patient, {"hp": 28}], "cast": "", "step_limit": .4}
	for mode in ["mend", "auto_heal_in"]:
		hud.age = 0.
		frames.clear()
		if mode == "mend":
			hud.skills = [{"id": "mend", "remaining": .2, "basic": true, "learned": true}]
		else:
			hud.skills = []
			patient.auto_heal_in = .2
		data.skills = hud.skills
		for delta in [.1, .2, .1]:
			hud.info = data
			hud._process(delta)
			hud.info = {}
			await process_frame
		if frames.size() != 2 or not is_equal_approx(frames[0], .1) or not is_equal_approx(frames[1], .3):
			push_error("Expected two party redraws through expiry for %s, got %s" % [mode, frames])
			passed = false
	probe.free()
	hud.free()
	return passed


func _label_fit() -> void:
	var hud := HUD.new()
	root.add_child(hud)
	var text := "Bell keeper · 12 m"
	var narrow := hud.font.get_string_size("Bell…", HORIZONTAL_ALIGNMENT_LEFT, -1, 16).x
	assert(hud._fit_label(text, 16, narrow) == "Bell…")
	assert(hud._fit_label(text, 16, narrow) == "Bell…")
	assert(hud._fit_label(text, 16, 500.) == text)
	assert(hud._fit_label(text, 16, narrow) == "Bell…")
	assert(hud._fit_label(text, 32, narrow).length() < 5)
	var face := FontVariation.new()
	face.base_font = hud.font
	hud.font = face
	assert(hud._labels.is_empty())
	for i in HUD.FIT_LIMIT + 5:
		var timer := "Ready in %ds" % i
		assert(hud._fit_label(timer, 16, 500.) == timer)
		assert(hud._labels.size() <= HUD.FIT_LIMIT)
	face.emit_changed()
	assert(hud._labels.is_empty())
	hud.free()


func run() -> void:
	_label_fit()
	if not await _healing_redraw():
		quit(1)
		return
	_touch_movement()
	_phone_tracker()
	assert(HUD.BAR.countdown(7.01) == "7.1")
	assert(HUD.BAR.countdown(0.001) == "0.1")
	assert(HUD.BAR.countdown(12.5) == "13")
	var party := {"party": [{"name": "Alden"}, {"name": "Mira"}]}
	var potion := {"owner": 0, "potion": {"count": 2, "recipient": 1}}
	assert(HUD.BAR.portrait_slot(potion) == 1)
	assert(HUD.GUIDE.source(potion, party) == "Heals Mira    ·    2 in bags")
	potion.potion = {"count": 0, "recipient": -1}
	assert(HUD.BAR.portrait_slot(potion) == -1)
	assert(HUD.GUIDE.source(potion, party) == "Party supply    ·    0 in bags")
	var caster := {"hp": 23, "mana": 14}
	var power := {"owner": 1, "cost": 12, "learned": true}
	assert(HUD.PARTY_FRAME.mana_cost(power, 1, caster) == 12)
	assert(HUD.PARTY_FRAME.mana_cost(power, 0, caster) == 0)
	assert(HUD.PARTY_FRAME.mana_label(14, 12) == "14 → 2")
	assert(HUD.PARTY_FRAME.mana_label(12, 12) == "12 → 0")
	power.locked = true
	assert(HUD.PARTY_FRAME.mana_cost(power, 1, caster) == 0)
	caster.mana = 7
	assert(HUD.PARTY_FRAME.mana_cost(power, 1, caster) == 12)
	assert(HUD.PARTY_FRAME.mana_label(7, 12) == "Need 5 more")
	power.remaining = .8
	assert(HUD.PARTY_FRAME.mana_cost(power, 1, caster) == 0)
	power.remaining = 0.
	caster.hp = 0
	assert(HUD.PARTY_FRAME.mana_cost(power, 1, caster) == 0)
	var gear := {
		"party": [{"name": "Mira", "hero_id": "mira"}],
		"storage": {"packs": {
			"company": {"capacity": 12, "used": 11},
			"mira": {"capacity": 4, "used": 2, "filter": "hands"},
			"rook": {"capacity": 4, "used": 1}
		}, "filters": [{"id": "hands", "name": "Hand slots"}]}
	}
	assert(HUD.BAR.company_free({}) == -1)
	assert(HUD.BAR.company_free(gear) == 1)
	assert(HUD.BAR.bag_rows(gear) == [["Company bag", "Shared", 11, 12], ["Mira", "Hand slots", 2, 4]])
	gear.storage.packs.company.used = 13
	assert(HUD.BAR.company_free(gear) == 0)
	var hud := HUD.new()
	root.add_child(hud)
	hud.ordered.connect(func(id): orders.append(id))
	hud.touch = true
	hud.skills = [{"id": "guard", "locked": false, "owner": 0}]
	hud.info = {"party": [{}]}
	var openings := []
	hud.bag.connect(func(): openings.append(true))
	hud.pack.button_down.emit()
	hud._preview(hud.hotkeys.size())
	hud.inspecting = true
	hud.pack.button_up.emit()
	hud.pack.pressed.emit()
	assert(openings.is_empty() and hud.hovered == hud.hotkeys.size())
	hud._advance_skill_tip(3.)
	hud.pack.button_down.emit()
	hud.pack.button_up.emit()
	hud.pack.pressed.emit()
	assert(openings.size() == 1 and hud.hovered == -1 and orders.is_empty())
	var guard: Button = hud.hotkeys[0]
	guard.mouse_entered.emit()
	assert(hud.hovered == -1)
	guard.button_down.emit()
	guard.pressed.emit()
	assert(hud.hovered == -1 and orders == ["guard"])
	# Simulate the completed inspection delay, then release without an order.
	hud._preview(0)
	hud.inspecting = true
	hud._advance_skill_tip(6.)
	assert(hud.hovered == 0 and hud.touch_tip_left == 2.7)
	guard.button_up.emit()
	guard.pressed.emit()
	assert(orders.size() == 1 and hud.hovered == 0)
	guard.mouse_exited.emit()
	assert(hud.hovered == 0)
	hud._advance_skill_tip(2.5)
	assert(hud.hovered == 0)
	hud._advance_skill_tip(.3)
	assert(hud.hovered == -1)
	guard.button_down.emit()
	assert(hud.hovered == -1 and hud.touch_tip_left == 0)
	hud.skills[0].locked = true
	hud.skills[0].reason = "Recovering"
	guard.pressed.emit()
	assert(hud.toast == "Recovering" and orders.size() == 1 and hud.hovered == -1)
	hud.touch = false
	# Opening a panel under a stationary cursor must not replace a reward.
	guard.mouse_entered.emit()
	assert(hud.hovered == -1)
	var motion := InputEventMouseMotion.new()
	guard.gui_input.emit(motion)
	assert(hud.hovered == -1)
	motion.relative = Vector2.RIGHT
	guard.gui_input.emit(motion)
	assert(hud.hovered == 0)
	guard.mouse_exited.emit()
	assert(hud.hovered == -1)
	hud.bag_open = true
	hud._preview(0)
	hud._advance_skill_tip(.1)
	assert(hud.hovered == -1 and hud.held_skill == -1)
	hud.bag_open = false
	hud.info.combat = true
	hud.sheet.size = Vector2(1280, 720)
	var middle := Rect2(400, 380, 448, 200)
	hud.skill_obstacles.append(Rect2(528, 320, 120, 145))
	var right := HUD.BAR._combat_tip(hud, middle)
	assert(right.position.x > 800 and not right.intersects(hud.skill_obstacles[0]))
	hud.info.combat = false
	assert(HUD.BAR._combat_tip(hud, middle) == middle)
	hud.foe = {"id": "target", "cast": ""}
	assert(HUD.BAR._combat_tip(hud, middle) == right)
	hud.skill_obstacles.append(Rect2(970, 420, 100, 82))
	var left := HUD.BAR._combat_tip(hud, middle)
	assert(left.position.x < 20 and not left.intersects(hud.skill_obstacles[1]))
	hud._preview(0)
	hud.preferred_tip_x = left.position.x
	hud.skill_obstacles.pop_back()
	var shorter := Rect2(middle.position + Vector2(0, 28), middle.size - Vector2(0, 28))
	assert(HUD.BAR._combat_tip(hud, shorter).position.x == left.position.x, "Keep a clear side while recovering mana")
	hud._preview(0)
	assert(HUD.BAR._combat_tip(hud, middle) == left, "Keep the side when the forecast appears")
	hud.guide_bottom = 381
	var adjusted := HUD.BAR._combat_tip(hud, middle, 16.)
	assert(adjusted.position == Vector2(left.position.x, 387), "Fit below the quest tracker")
	assert(HUD.BAR._combat_tip(hud, middle, 4.) == right, "Preserve the action bar")
	hud.loot_button = Button.new()
	hud.add_child(hud.loot_button)
	assert(HUD.BAR._combat_tip(hud, middle, 16.) == right, "Preserve the loot prompt")
	hud.loot_button.hide()
	hud.guide_bottom = 0
	hud.overlay_areas.append(left)
	assert(HUD.BAR._combat_tip(hud, middle) == right, "Move away from a warning")
	hud.overlay_areas.clear()
	hud.skill_obstacles.append(left)
	assert(HUD.BAR._combat_tip(hud, middle) == right, "Move away from a companion")
	hud.skill_obstacles[1] = Rect2()
	hud._leave_skill(0)
	assert(HUD.BAR._combat_tip(hud, middle) == right, "Reset placement when inspection ends")
	hud.overlay_areas.append(left)
	hud.skill_obstacles[1] = Rect2(818, 380, 448, 200)
	assert(HUD.BAR._combat_tip(hud, middle) == right)
	hud.touch = true
	hud.joystick.show()
	hud.joystick.position = Vector2(34, 519)
	hud.joystick.size = Vector2(144, 144)
	hud.overlay_areas.clear()
	hud.skill_obstacles.assign([Rect2(871, 405, 120, 155)])
	var beside := HUD.BAR._combat_tip(hud, Rect2(740, 362, 515, 198))
	assert(beside.position.x > hud.joystick.get_rect().end.x)
	assert(not beside.intersects(hud.skill_obstacles[0]))
	hud.joystick.hide()
	hud.touch = false
	hud.sheet.size = Vector2(672, 940)
	assert(HUD.BAR._combat_tip(hud, middle) == middle)
	hud.touch = true
	hud.overlay_areas.clear()
	hud.skill_obstacles.assign([Rect2(350, 635, 100, 110)])
	var low := Rect2(212, 623, 448, 143)
	var upper := HUD.BAR._combat_tip(hud, low)
	assert(upper.end.y <= 500 and not upper.intersects(hud.skill_obstacles[0]))
	hud._preview(0)
	hud.preferred_tip_x = upper.position.x
	hud.skill_obstacles.clear()
	assert(HUD.BAR._combat_tip(hud, low) == upper, "Keep the upper panel when both fit")
	hud.overlay_areas.append(upper)
	assert(HUD.BAR._combat_tip(hud, low) == low)
	hud.overlay_areas.clear()
	hud.hovered = -1
	hud.sheet.size = Vector2(688, 1489)
	hud.info.combat = true
	hud.info.focus = {"quest": {"name": "Watch"}}
	hud.collapsed = false
	hud.journal_button.position.y = 346
	hud.target.show()
	hud.target.position = Vector2(596, 298)
	hud.target.size = Vector2(74, 79)
	hud.skill_obstacles.assign([Rect2(390, 1040, 100, 100)])
	var phone_low := Rect2(228, 1022, 448, 143)
	var phone_high := HUD.BAR._combat_tip(hud, phone_low)
	assert(phone_high.position.y >= 448 and phone_high.end.y < phone_low.position.y, "Skill inspection obscures target or quest credit")
	hud.info.focus.clear()
	hud.info.ally_answered = true
	hud.info.ally_cue = "Cover"
	assert(HUD.BAR._combat_tip(hud, phone_low) == phone_high)
	hud.info.ally_cue = ""
	var clear := HUD.BAR._combat_tip(hud, phone_low)
	assert(clear.position.y >= 418 and clear.position.y < phone_high.position.y)
	hud.overlay_areas.append(clear)
	assert(HUD.BAR._combat_tip(hud, phone_low) == phone_low)
	_lineage_handoff(hud)
	hud.info = {"leader": 0, "party": party.party, "gold": 0}
	potion.merge({"id": "potion", "icon": "potion", "locked": false, "remaining": 0., "name": "Potion"})
	potion.potion = {"count": 3, "recipient": 1}
	hud.skills = [potion]
	hud.hotkeys[0].show()
	hud._refresh_bar()
	var prior: Array = hud._slot_display[0]
	potion.potion.count = 4
	hud._refresh_bar()
	assert(hud._slot_display[0] != prior, "Collecting a potion must update the count")
	prior = hud._slot_display[0]
	potion.potion.recipient = 0
	hud._refresh_bar()
	assert(hud._slot_display[0] != prior, "The new patient must replace the old portrait")
	hud.free()
	print("Healing redraw, touch movement, action tip tap, hold, dismissal, unavailable skill and hover passed")
	quit()


func _lineage_handoff(hud: HUD) -> void:
	hud.info.roster = [{"id": "mira", "lineage_id": "moonwell"}, {"id": "alden", "lineage_id": "rally"}]
	hud.skills[0].locked = false
	hud.skills.resize(9)
	hud.skills[8] = {"id": "rally", "locked": false}
	var mira: Array = hud.skills.duplicate()
	mira[8] = {"id": "moonwell", "locked": false}
	var lineage: Button = hud.hotkeys[8]
	orders.clear()
	lineage.button_down.emit()
	hud.incoming_hero = "mira"
	lineage.button_up.emit()
	lineage.pressed.emit()
	assert(orders.is_empty(), "A handoff redirected an earlier tap")
	lineage.button_down.emit()
	lineage.button_up.emit()
	lineage.pressed.emit()
	assert(orders == ["moonwell"])
	lineage.button_down.emit()
	hud.incoming_hero = ""
	hud.skills = mira
	lineage.button_up.emit()
	lineage.pressed.emit()
	assert(orders == ["moonwell", "moonwell"])
	lineage.button_down.emit()
	hud._preview(8)
	hud.inspecting = true
	hud.incoming_hero = "alden"
	assert(hud.hovered == -1 and hud.held_skill == -1 and hud.touch_tip_left == 0.)
	lineage.button_up.emit()
	lineage.pressed.emit()
	assert(orders.size() == 2)
	hud.incoming_hero = ""
	var alden: Array = mira.duplicate()
	alden[8] = {"id": "rally", "locked": false}
	lineage.button_down.emit()
	hud.skills = alden
	lineage.button_up.emit()
	lineage.pressed.emit()
	assert(orders.size() == 2)
	hud._preview(8)
	hud.skills = mira
	assert(hud.hovered == -1 and hud.touch_tip_left == 0.)
	var guard: Button = hud.hotkeys[0]
	guard.button_down.emit()
	hud.incoming_hero = "alden"
	guard.button_up.emit()
	guard.pressed.emit()
	hud.use_slot(8)
	assert(orders == ["moonwell", "moonwell", "guard", "rally"])

	hud.incoming_hero = ""
	hud.skills.resize(10)
	hud.skills[9] = {"id": "art_bloom_mira", "locked": false}
	var move: Button = hud.hotkeys[9]
	orders.clear()
	move.button_down.emit()
	hud._preview(9)
	hud.incoming_hero = "alden"
	hud.use_slot(9)
	move.button_up.emit()
	move.pressed.emit()
	assert(orders.is_empty() and hud.held_skill == -1 and hud.hovered == -1)
	hud.incoming_hero = ""
	alden.resize(10)
	alden[9] = {"id": "art_cleave_alden", "locked": false}
	move.button_down.emit()
	hud.skills = alden
	move.button_up.emit()
	move.pressed.emit()
	assert(orders.is_empty(), "A different hero inherited a class move")
	move.button_down.emit()
	move.button_up.emit()
	move.pressed.emit()
	assert(orders == ["art_cleave_alden"])

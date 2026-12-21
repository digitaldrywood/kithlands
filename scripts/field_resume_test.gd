extends SceneTree

const Frame := preload("res://party_frame.gd")


func _initialize() -> void:
	var plan := {"switch": "auto", "active": "normal", "threat": 74, "label": "Guard"}
	var member := {"name": "Tank", "role": "Tank", "tactic": plan, "hp": 6}
	member.id = "0"
	var basic := {"tactic": {"switch": "preset", "mode": 0, "label": "Manual"}, "hp": 6}
	assert(Frame.summary(basic, false, 3).contains("Auto basics · Manual skills"))
	var fight := {"party": [member, {}], "leader": 0, "enemies": [
		{"victim": "0", "name": "Wolf", "hp": 9},
		{"victim": "1", "name": "Bat", "hp": 8},
		{"victim": "0", "name": "Slime", "hp": 5},
		{"victim": "0", "name": "Wolf", "hp": 0},
		{"hp": 8}
	]}
	var threats := Frame.attackers(fight)
	assert(threats == {"0": ["Wolf", "Slime"], "1": ["Bat"]})
	assert(Frame.notice(fight, 0).contains("Targeted by Wolf, Slime"))
	assert(Frame.hint(member, true, 0, false, 2, threats["0"]).contains("Targeted by Wolf, Slime"))
	fight.enemies.append({"name": "Queen", "cast": "Peal", "impact_slots": 3, "remaining": 1.2, "hp": 4})
	fight.enemies.append({"name": "Wisp", "cast": "Burn", "impact_slots": 2, "remaining": .4, "hp": 8})
	threats = Frame.attackers(fight)
	assert(threats["0"] == ["Queen · Peal", "Wolf", "Slime"])
	assert(threats["1"] == ["Wisp · Burn", "Queen · Peal", "Bat"])
	fight.enemies = null
	assert(Frame.attackers(fight).is_empty())
	assert(not Frame.hint(member, true, 0, false, 1).contains("handoff"))
	var tip := Frame.hint(member, true, 0, false, 3)
	assert(tip.contains("Auto · Normal") and tip.contains("Threat 74%"))
	plan.active = "boss"
	assert(Frame.summary(member, true, 3).contains("Auto · Boss"))
	plan.switch = "boss"
	assert(Frame.summary(member, true, 3).contains("Boss (pinned)"))
	plan.switch = "preset"
	assert(Frame.summary(member, true, 3).contains("Guard"))
	assert(not Frame.summary(member, false, 3).contains("handoff"))
	assert(Frame.post_status(member).is_empty())
	member.x = 1.
	member.z = 0.
	member.post = {"x": 2., "z": 0.}
	assert(Frame.post_status(member) == "To post")
	assert(Frame.hint(member, false, 1, false, 3).contains("Moving to post"))
	member.x = 2.
	assert(Frame.post_status(member) == "Holding")
	plan.detail = "Evade and heal"
	var posted := Frame.hint(member, false, 1, true, 3)
	assert(posted.contains("Follow to release") and posted.contains("Auto-dodge off"))
	assert(not posted.contains("Evade and heal"))
	assert(Frame.notice({"party": [{}, member], "leader": 0}, 1) == posted)
	plan.erase("detail")
	assert(Frame.notice({"party": [{}, member], "leader": 0}, 1).contains("Holding position"))
	assert(not Frame.summary(member, true, 3).contains("Holding position"))
	member.hp = 0
	assert(Frame.post_status(member).is_empty())
	member.hp = 6
	member.erase("post")
	var bar := Rect2(81., 41., 114., 15.)
	assert(Frame.aid_segment(bar, member) == Rect2())
	member.max_hp = 24
	member.impact_damage = 4
	member.impact = .75
	assert(Frame.impact_segment(bar, member, .2) == Rect2(90.5, 41., 19., 15.))
	assert(Frame.impact_segment(bar, member, .75) == Rect2())
	assert(Frame.hint(member, true, 0, false, 3).contains("If hit   ·   −4 HP"))
	member.incoming_heal = 3
	assert(Frame.impact_segment(bar, member, 0.).end.x == Frame.aid_segment(bar, member).position.x)
	member.impact_damage = 99
	assert(Frame.impact_segment(bar, member, 0.).position == bar.position)
	member.erase("incoming_heal")
	member.erase("impact_damage")
	member.erase("impact")
	plan.order_name = "Iron Steward"
	plan.reason = "Waiting for tank"
	member.auto_heal_in = 1.75
	assert(Frame.auto_heal_label(member, .5) == "1.3s")
	assert(Frame.auto_heal_label(member, 2.) == "Now")
	var preview := Frame.hint(member, false, 0, false, 3, ["Ink moth"])
	assert(preview.contains("6/24 HP") and preview.contains("Targeted by Ink moth"))
	assert(preview.contains("automatic heal\nTarget   ·   Iron Steward\nWaiting for tank"))
	assert(Frame.aid_segment(bar, member) == Rect2())
	member.incoming_heal = 12
	assert(Frame.auto_heal_label(member, 0.).is_empty())
	member.erase("auto_heal_in")
	var area := Frame.aid_segment(bar, member)
	assert(area == Rect2(109.5, 41., 57., 15.))
	for leading in [true, false]:
		for touch in [true, false]:
			var text := Frame.hint(member, leading, 0, touch, 3)
			assert(text.contains("Incoming heal") and text.contains("+12 HP"))
	var data := {"party": [member], "leader": 0}
	assert(Frame.notice(data, 0).contains("+12 HP"))
	member.incoming_heal = 30
	assert(Frame.aid_segment(bar, member).end == bar.end)
	member.erase("incoming_heal")
	assert(not Frame.notice(data, 0).contains("Incoming heal"))
	assert(not Frame.aid_segment(bar, member).has_area())
	member.incoming_heal = 12
	member.hp = 0
	assert(not Frame.aid_segment(bar, member).has_area())
	assert(not Frame.summary(member, false, 3).contains("Incoming heal"))
	assert(not Frame.summary(member, true, 3).contains("handoff"))
	print("Handoff previews passed")
	quit()

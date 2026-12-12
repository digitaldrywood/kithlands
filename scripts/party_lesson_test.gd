extends SceneTree
const HUD := preload("res://field_hud.gd")


func _initialize() -> void:
	call_deferred("_test")


func _test() -> void:
	var hud := HUD.new()
	root.add_child(hud)
	var member := {"tactic": {"switch": "preset"}}
	hud.info = {"party": [member], "leader": 0, "can_swap": true, "combat": false}
	hud.touch = true
	hud.journal_button.position = Vector2(17, 305)
	hud.joystick.position = Vector2(34, 519)
	hud.coach_party(5, true, false)
	assert(not hud.party_tip.visible)
	hud.info.party.append(member.duplicate(true))
	var duration := hud.party_tip_left
	hud.coach_party(1, false, false)
	assert(not hud.party_tip.visible)
	hud.collapsed = true
	hud.coach_party(1, true, false)
	assert(not hud.party_tip.visible)
	hud.collapsed = false
	for key in ["combat", "hide_objective"]:
		hud.info[key] = true
		hud.coach_party(1, true, false)
		assert(not hud.party_tip.visible)
		hud.info[key] = false
	hud.info.party[1].tactic.switch = "auto"
	hud.coach_party(1, true, false)
	assert(not hud.party_tip.visible)
	hud.info.party[1].tactic.switch = "preset"
	hud.joystick.position.y = 490
	hud.coach_party(1, true, false)
	assert(not hud.party_tip.visible and hud.party_tip_left == duration)
	hud.joystick.position.y = 519
	hud.coach_party(1, true, false)
	assert(hud.party_tip.visible and hud.party_tip.get_rect().end.y < hud.joystick.position.y)
	hud.info.leader = 1
	hud.coach_party(1, true, false)
	assert(not hud.party_tip.visible and hud.party_tip_left == 0)
	hud.party_tip_left = duration
	hud.tip_leader = -1
	hud.coach_party(1, true, false)
	assert(hud.party_tip.visible)
	hud.coach_party(1, false, true)
	assert(not hud.party_tip.visible and hud.party_tip_left == 0)
	hud.party_tip_left = duration
	hud.coach_party(duration, true, false)
	assert(not hud.party_tip.visible and hud.party_tip_left == 0)
	hud.free()
	print("PASS party lesson visibility, timeout, handoff, controls and menu dismissal")
	quit()

extends SceneTree

const Frame := preload("res://party_frame.gd")


func _initialize() -> void:
	var plan := {"switch": "auto", "active": "normal", "threat": 74, "label": "Guard"}
	var member := {"name": "Tank", "role": "Tank", "tactic": plan, "hp": 6}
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
	member.hp = 0
	assert(not Frame.summary(member, true, 3).contains("handoff"))
	print("Handoff previews passed")
	quit()

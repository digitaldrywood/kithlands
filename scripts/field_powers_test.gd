extends SceneTree

const Guide := preload("res://power_guide.gd")


func _initialize() -> void:
	const Hud := preload("res://field_hud.gd")
	var party := {"leader": 0, "party": [{"hero_id": "a"}, {"hero_id": "b"}], "roster": [
		{"id": "b", "talents": {"available": 6, "xp": 224}},
		{"id": "a", "name": "Alden", "talents": {"available": 0, "xp": 23, "spent": 0, "technique_rank": 0}}
	]}
	assert(Hud.leader_training(party).available == 0)
	var previous := party.duplicate(true)
	party.roster[1].talents.available = 1
	party.roster[1].talents.xp = 24
	assert(Hud.leader_training(party).available == 1)
	assert(Guide.training_gains(previous, party, false) == ["Alden · +1 talent point [N]"])
	party.roster[1].talents.training_hint = "Finish the story."
	assert(Hud.leader_training(party).training_hint == "Finish the story.")
	previous = party.duplicate(true)
	party.roster[1].talents.erase("training_hint")
	party.roster[1].talents.at_camp = true
	assert(Guide.training_gains(previous, party, false) == ["Alden · Train your first talent [N]"])
	assert(Guide.training_gains(party, party, false).is_empty())
	party.roster[1].talents.xp = 65
	party.roster[1].talents.available = 2
	assert(Guide.training_gains(previous, party, true) == ["Alden · Train your first talent"])
	party.leader = 1
	assert(Hud.leader_training(party).available == 6)
	party.roster[0].talents.available = 0
	assert(Hud.leader_training(party).available == 0)
	var skill := {
		"owner": 0,
		"id": "test",
		"locked": true,
		"learned": true,
		"reason": "Not enough mana.",
		"description": "Sweep.",
		"follow_through": "Bonus",
		"cost": 8,
		"duration": .8,
		"range": 2.55,
		"cooldown": 5.2,
		"aoe": true,
	}
	var slots := [{"id": "other"}, skill]
	assert(Guide.binding(skill, slots, "5Q") == "Key Q   ·   ")
	assert(Guide.binding(skill, slots, "Z").is_empty())
	assert(Guide.binding(skill, [], "5Q").is_empty())
	var stats := Guide.costs(skill)
	assert(stats == PackedStringArray(["8 mana", "5.2s cooldown", "0.8s cast", "2.55 m"]))
	var info := {"party": [{"name": "Test", "role": "Tank"}]}
	var lines := PackedStringArray()
	Guide.detail(skill, info, lines)
	assert(lines[1].contains("2.55 m") and lines[1].contains("Area"))
	assert(lines[2].contains(skill.reason))
	assert(lines[3].contains(skill.description))
	skill.learned = false
	assert(Guide.binding(skill, slots, "5Q").is_empty())
	var absent := skill.duplicate()
	absent.owner = 2
	absent.role = "Healer"
	assert("Roster" in Guide.source(absent, info))
	absent.solo_locked = true
	absent.reason = "Finish this solo story to rejoin your party."
	lines.clear()
	Guide.detail(absent, info, lines)
	assert("Healer" in lines[0] and "Roster" not in lines[0] and absent.reason in lines[2])
	var boon := {"seconds": 4, "source": "Kitchen", "description": "Food"}
	lines.clear()
	Guide.detail(boon, info, lines)
	assert(lines.size() == 2 and lines[1] == "Food")
	var link := {"link_by": 3.8, "link_time": 5.0}
	assert(is_equal_approx(Guide.link_left(link, 1.), 2.8))
	assert(Guide.link_left(link, 3.8) == 0.)
	assert(Guide.link_left({"link_time": 5.}, 4.5) == .5)
	assert(Guide.link_left({}, 0.) == 0.)
	_badges()
	print("Powers binding, range, reason and boon checks passed")
	quit()


func _badges() -> void:
	var hud := {"sheet": {"size": Vector2(740, 1120)}, "hotkeys": [], "skills": [], "age": 0.}
	for i in 4:
		var key := Button.new()
		key.position = Vector2(20 + i * 70, 1016)
		key.size = Vector2(64, 64)
		hud.hotkeys.append(key)
		hud.skills.append({"link_time": 2. if i != 1 else 0.})
	var first := Guide.badge_rect(hud, hud.hotkeys[0].get_rect(), 86.)
	assert(first.position.x >= 4 and first.size.x >= 86.)
	var third := Guide.badge_rect(hud, hud.hotkeys[2].get_rect(), 77.)
	var fourth := Guide.badge_rect(hud, hud.hotkeys[3].get_rect(), 70.)
	assert(third.size.x >= 77. and third.end.x < fourth.position.x)
	for key in hud.hotkeys:
		key.free()

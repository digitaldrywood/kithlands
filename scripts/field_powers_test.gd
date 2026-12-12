extends SceneTree

const Guide := preload("res://power_guide.gd")


func _initialize() -> void:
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
	var boon := {"seconds": 4, "source": "Kitchen", "description": "Food"}
	lines.clear()
	Guide.detail(boon, info, lines)
	assert(lines.size() == 2 and lines[1] == "Food")
	print("Powers binding, range, reason and boon checks passed")
	quit()

extends SceneTree
## Saved order previews must fit the 280-unit portrait button even when full.


func _initialize() -> void:
	var editor := preload("res://companion_profiles.gd").new()
	var plan := {
		"moves": ["guard", "mend"], "heal": 60., "threat": 75., "mana": 40., "avoid": true, "damage": true, "cooldowns": "burst"
	}
	editor.draft = {"mana": 5}
	assert(editor.summary("Healer", plan) == "Heal 60% · Keep 40 MP · Save burst")
	assert(editor.summary("Tank", plan).begins_with("Guard 60%"))
	assert(editor.summary("DPS", plan).begins_with("Threat 75%"))
	plan.moves = null
	assert(editor.summary("Healer", plan).begins_with("Heal off"))
	plan.moves = ["guard"]
	plan.cooldowns = "hold"
	assert(editor.summary("Tank", plan).begins_with("Guard off"))
	plan.moves = ["guard", "mend"]
	plan.mana = 100
	plan.heal = 100
	plan.threat = 100
	var widest := 0.
	for policy in editor.SPENDING:
		plan.cooldowns = policy
		for role in ["Healer", "Tank", "DPS"]:
			for avoid in [true, false]:
				plan.avoid = avoid
				for damage in [true, false]:
					plan.damage = damage
					var text := editor.summary(role, plan)
					var font := ThemeDB.fallback_font
					widest = maxf(widest, font.get_string_size(text, 0, -1, 13).x)
	if widest > 274:
		push_error("Portrait summary clips at %d" % widest)
		quit(1)
		return
	print("Widest summary ", widest)
	quit(0)

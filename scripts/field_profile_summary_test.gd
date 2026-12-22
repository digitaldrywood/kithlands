extends SceneTree


func _initialize() -> void:
	var editor := preload("res://companion_profiles.gd").new()
	var party := [
		{"name": "Alden", "max_hp": 89.}, {"name": "Rook", "max_hp": 79.}, {"name": "Mira", "max_hp": 82.}
	]
	assert(editor.heal_limits(party, 80, 570.) == "Heal at or below   ·   Alden 71 HP   ·   Rook 63 HP   ·   Mira 65 HP")
	assert(editor.heal_limits(party, 80, 435., true) == "Heal at or below\nAlden 71 HP   ·   Rook 63 HP   ·   Mira 65 HP")
	assert(editor.heal_limits(party, 75, 570.).contains("Rook 59 HP"))
	assert(editor.heal_limits(party, 100, 570.) == "Heal any injured ally")
	assert(editor.heal_limits(party, 0, 570.).contains("off"))
	party[0].name = "ROOK"
	assert(editor.heal_limits(party, 80, 570.).contains("#1 71 HP   ·   #2 63 HP"))
	party[0].name = "An exceptionally long display name"
	assert(editor.heal_limits(party, 80, 570.).ends_with("#3 65 HP"))
	var plan := {
		"moves": ["guard", "mend"], "heal": 60., "threat": 75., "mana": 40., "avoid": true, "damage": true, "cooldowns": "burst"
	}
	editor.draft = {"mana": 5}
	assert(editor.summary("Healer", plan) == "Heal 60% · Keep 40 MP · Save burst")
	assert(editor.summary("Tank", plan).begins_with("Guard 60%"))
	assert(editor.summary("DPS", plan).begins_with("Threat 75%"))
	var names := {"guard": "Bulwark", "interrupt": "Daze"}
	plan.moves = ["guard", "interrupt"]
	assert(editor.tank_response(plan, names).begins_with("Try Bulwark first"))
	plan.moves.reverse()
	assert(editor.tank_response(plan, names).begins_with("Try Daze first"))
	plan.moves = null
	assert(editor.summary("Healer", plan).begins_with("Basic 60%"))
	plan.heal = 0
	assert(editor.summary("Healer", plan).begins_with("Heal off"))
	plan.moves = ["guard"]
	plan.cooldowns = "hold"
	assert(editor.summary("Tank", plan).begins_with("Guard off"))
	plan.moves = ["guard", "mend"]
	plan.heal = 60
	assert(editor.summary("Healer", plan).begins_with("Basic 60%"))
	assert(editor.tank_response(plan, names).begins_with("You handle"))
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
					widest = maxf(widest, font.get_string_size(text, 0, -1, 21).x)
	if widest > 558:
		push_error("Portrait summary clips at %d" % widest)
		quit(1)
		return
	print("Widest summary ", widest)
	quit(0)

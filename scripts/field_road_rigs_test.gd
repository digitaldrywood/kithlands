extends SceneTree
## Roadside crews can include residents absent from the active lineup.
const Packs := preload("res://world_packs.gd")


func _initialize() -> void:
	var map := {
		"almanac": {"circles": {"bay": {"race": "oren"}}},
		"sites":
		[
			{"id": "bay_camp", "wild": true, "kind": "rest"},
			{"wild": true, "race": "mira"},
			{"wild": true, "race": "oren"},
			{"wild": true, "delta": true, "race": "fenn"},
			{"race": "alden"}
		]
	}
	var ids := Packs.roadside_rigs(map)
	ids.sort()
	if ids != ["mira", "oren"]:
		push_error("Incorrect Far Roads rig dependencies %s" % [ids])
		quit(1)
		return
	print("Roadside rigs include civic circles and traders, omit valley and delta")
	quit()

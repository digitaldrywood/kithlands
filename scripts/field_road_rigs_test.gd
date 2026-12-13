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
	# Ilyra's arena shares its Z coordinate with a real Far Roads camp lane.
	var wild := {"x": 0, "z": 381, "w": 218, "d": 530}
	var district := {"x": 600, "z": 0, "w": 300, "d": 300}
	var arena := {"x": 720, "z": 121}
	if (
		Packs.inside(arena, wild) or not Packs.inside(arena, district)
		or not Packs.inside({"x": 0, "z": 121}, wild)
		or Packs.inside({"x": 109, "z": 121}, wild)
		or not Packs.inside({"x": -109, "z": 116}, wild)
	):
		push_error("Roadside rig selection differs from the visible region")
		quit(1)
		return
	var ids := Packs.roadside_rigs(map)
	ids.sort()
	if ids != ["mira", "oren"]:
		push_error("Incorrect Far Roads rig dependencies %s" % [ids])
		quit(1)
		return
	print("Roadside rigs include civic circles and traders, omit valley and delta")
	quit()

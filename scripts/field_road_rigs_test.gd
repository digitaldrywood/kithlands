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
	map.wilderness = wild
	map.sunwash = {"z": 530, "d": 120, "residents": [{"race": "fenn"}, {"race": "oren"}]}
	map.origins = [{"id": "alden"}, {"id": "mira"}, {"id": "fenn"}, {"id": "oren"}]
	var packs := Packs.new()
	for sample in [
		[arena, ["alden", "fenn", "mira", "oren"]],
		[{"x": 0, "z": 381}, ["mira", "oren"]],
		[{"x": 0, "z": Packs.sunwash_entry(map.sunwash) - 2.}, ["fenn", "mira", "oren"]],
		[{"x": 0, "z": 530}, ["fenn", "mira", "oren"]],
		[{"x": 0, "z": 381}, ["mira", "oren"]]
	]:
		var rigs := packs.town_rigs(sample[0], map).duplicate()
		rigs.sort()
		if rigs != sample[1]:
			push_error("Incorrect town rigs %s at %s" % [rigs, sample[0]])
			quit(1)
			return
	packs.heroes.free()
	packs.free()
	print("Town rigs cover Confluence, Far Roads and Sunwash")
	quit()

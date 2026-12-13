extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/atlas_test.gd"
const ROUTE := preload("res://atlas_route.gd")
const JOURNAL := preload("res://field_journal.gd")
const PANEL := preload("res://atlas_panel.gd")
const ATLAS := preload("res://atlas.gd")
var failures := 0


func check(value: bool, label: String) -> void:
	if not value:
		push_error(label)
		failures += 1


# Put all three members on exactly the same point as after a warp.
class Cluster:
	var center := Vector2.ZERO
	var expanded := false
	var map := Rect2(0, 0, 200, 200)
	var options := {"party": true, "objective": false}
	var frame := {"party": [{"role":"Tank"}, {"role":"DPS"}, {"role":"Healer"}], "leader":0}

	func project(point: Vector2) -> Vector2:
		return map.get_center() + point

	func world_point(_member: Dictionary) -> Vector2:
		return center

	func draw_line(_a: Vector2, _b: Vector2, _color: Color, _width: float, _aa: bool) -> void:
		pass


func _check_companions() -> void:
	var a := Cluster.new()
	var map := preload("res://wayfinder.gd").new()
	for wide in [false, true]:
		a.expanded = wide
		for leader in 3:
			a.frame.leader = leader
			map._reserve(a)
			var expected := ["defender", "striker", "mender"]
			expected.remove_at(leader)
			check(map.allies.size() == 2, "Both clustered companions visible")
			for i in map.allies.size():
				check(map.allies[i].icon == expected[i], "Correct companion after takeover")
				check(map.allies[i].at.distance_to(a.map.get_center()) >= 21, "Clear of leader")
			if map.allies.size() == 2:
				check(map.allies[0].at.distance_to(map.allies[1].at) >= 21, "Separate marks")
	a.options.party = false
	map._reserve(a)
	check(map.allies.is_empty(), "Party overlay disabled")


func _check_trail() -> void:
	const Labels := preload("res://homeland_labels.gd")
	var tiles := [
		{"story": "shore", "name": "Jetty", "x": 12., "z": 6.},
		{"story": "shore", "name": "Jetty", "x": 9., "z": 6.},
		{"story": "shore", "name": "Jetty", "x": 6., "z": 6., "trail_label": true},
	]
	var stop := Labels.approach(tiles, 2)
	check(stop.get("id") == "@trail" and stop.get("x") == 12., "Trail stops short of gathering site")
	tiles[0].name = "Bridge"
	check(Labels.approach(tiles, 2).is_empty(), "Do not cross a trail boundary")
	tiles[0].name = "Jetty"
	tiles[0].story = "grove"
	check(Labels.approach(tiles, 2).is_empty(), "Do not cross a homeland boundary")


func _initialize() -> void:
	_check_trail()
	_check_companions()
	var box := Rect2(-5, -5, 10, 10)
	for round_map in [true, false]:
		var edge := ROUTE.clip(box, round_map, Vector2.ZERO, Vector2(50, 0))
		check(edge.is_equal_approx(Vector2(0, .1)), "Long route must meet rim")
		var cross := ROUTE.clip(box, round_map, Vector2(10, 0), Vector2(-10, 0))
		check(cross.is_equal_approx(Vector2(.25, .75)), "Route crosses chart in reverse")
		var outside := ROUTE.clip(box, round_map, Vector2(-9, 6), Vector2(9, 6))
		check(outside.y <= outside.x, "Outside segment")
		var still := ROUTE.clip(box, round_map, Vector2.ZERO, Vector2.ZERO)
		check(still.y <= still.x, "Repeated points")
	var chord := ROUTE.clip(box, true, Vector2(-5, 4), Vector2(5, 4))
	check(chord.is_equal_approx(Vector2(.2, .8)), "Circular border")
	var atlas := ATLAS.new()
	var sites: Array = []
	var ids: Array = []
	for id in ["main", "detour", "plant", "secret", "chest", "contract"]:
		var kind: String = id if id in ["plant", "secret", "chest"] else "story"
		sites.append({"id": id, "kind": kind, "x": 1, "z": 3, "story": "fenn"})
		ids.append(id)
	atlas.world = {"sites": sites}
	atlas.story = {"id": "fenn"}
	atlas.frame = {
		"story": {"id": "fenn", "action": "use:main"},
		"available": ids,
		"pinned": "detour_fenn",
		"detour": {"destination": "detour"},
		"quests": [{"id": "detour_fenn", "done": false, "action": "use:detour"}]
	}
	atlas.tracked = JOURNAL.tracked(atlas.frame)
	atlas.compass.inspect(atlas)
	var rows := PANEL._rows(atlas, false)
	check(
		rows.size() == 1 and rows.front().id == "detour",
		"Pinned errand takes priority without duplication"
	)
	atlas.frame.pinned = ""
	atlas.frame.contract_id = "fenn"
	atlas.frame.story.action = "use:contract"
	atlas.tracked = JOURNAL.tracked(atlas.frame)
	atlas.compass.inspect(atlas)
	check(PANEL._rows(atlas, false).front().id == "contract", "Follow contract stage")
	for id in ["plant", "secret", "chest", "closed"]:
		atlas.tracked = {"action": "use:" + id}
		atlas.compass.inspect(atlas)
		check(not atlas.compass.target_id, "No objective bearing for " + id)
		for site in PANEL._rows(atlas, false):
			check(site.id != id, "No travel shortcut to " + id)
	atlas.options.objective = false
	atlas.tracked = JOURNAL.tracked(atlas.frame)
	atlas.compass.inspect(atlas)
	check(not atlas.compass.target_id, "Hidden bearing")
	atlas.options.free()
	atlas.free()
	if failures == 0:
		print("Atlas trails, clipping, journal priorities, contract and hidden markers passed")
	quit(int(failures > 0))

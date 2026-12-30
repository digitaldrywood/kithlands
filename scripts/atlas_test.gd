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


func _check_parked_guide() -> void:
	var chart := ATLAS.new()
	var site := {"id": "guide", "x": 2., "z": 1.}
	chart.frame = {"fellow": {"visit": "guide", "paused": true, "guide": {"x": 7., "z": 9.}}}
	check(chart.world_point(site) == Vector2(7, 9), "Paused guide marks the conversation location")
	check(chart.world_point({"x": 0., "z": 3.}) == Vector2(0, 3), "Unrelated points stay fixed")
	chart.frame.fellow.paused = false
	check(chart.world_point(site) == Vector2(2, 1), "Resuming restores the home objective")
	chart.options.free()
	chart.free()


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


func _check_homeland_shortcuts() -> void:
	var chart := ATLAS.new()
	root.add_child(chart)
	var camp := {"id": "home", "prop": "gate", "kind": "story", "story": "shore", "x": -330., "z": 2.}
	var trainer := {"id": "shore_-2", "prop": "npc", "kind": "story", "story": "shore", "x": -324., "z": -12.}
	chart.expanded = true
	chart.world = {"areas": [], "sites": [camp, trainer]}
	chart.frame = {"available": [camp.id, trainer.id]}
	chart.story = {"id": "shore", "x": -315., "z": 0.}
	chart.center = Vector2(-272, -2)
	chart.nearby_chart = true
	check(PANEL._rows(chart, false).is_empty(), "Do not reveal unexplored services")
	chart.fog.receive({"survey_rev": 2, "surveyed": [[-83, 0], [-81, -3]]})
	check(PANEL._rows(chart, false) == [camp, trainer], "Keep discovered services beyond the nearby map")
	chart.window = Rect2(0, 0, 600, 440)
	chart.map = Rect2(0, 0, 440, 440)
	chart.factor = 440. / 96.
	var row := Rect2(450, 110, 140, 40)
	chart.shortcuts[row] = camp
	var click := InputEventMouseButton.new()
	click.button_index = MOUSE_BUTTON_LEFT
	click.pressed = true
	click.position = row.get_center()
	chart._gui_input(click)
	check(chart.landmark_id == camp.id and not chart.nearby_chart and chart.expanded, "Reveal distant camp")
	chart.shortcuts[row] = trainer
	chart._gui_input(click)
	check(chart.landmark_id == trainer.id, "Switch to trainer")
	chart._gui_input(click)
	check(chart.landmark_id.is_empty(), "Clear trainer")
	chart.frame.available = [camp.id]
	check(PANEL._rows(chart, false) == [camp], "Hide unavailable services")
	chart.free()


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


func _check_vault() -> void:
	var a := ATLAS.new()
	var chest := {"id": "strongbox", "kind": "chest", "name": "Toll keeper’s chest", "x": 233., "z": 22.}
	var other := {"id": "reliquary", "kind": "chest", "name": "Chorister’s cache", "x": 271., "z": -22.}
	var exit := {"id": "vault_return", "kind": "dungeon", "x": 289., "z": 5.}
	var dawn := {"id": "dawn", "kind": "sigil", "x": 274., "z": 41.}
	var dusk := {"id": "dusk", "kind": "sigil", "x": 230., "z": -41.}
	a.world = {"areas": [], "sites": [chest, other, exit, dawn, dusk]}
	var frame := {"leader": 0, "party": [{"x": 208., "z": 0.}], "available": ["reliquary"]}
	a.update_state(frame)
	a.tracked = {"id": "bell_diver", "local": true, "action": "use:strongbox"}
	a.compass.inspect(a)
	check(a.compass.target_id == chest.id and a.compass.bearing == Vector2(25, 22), "Replay finds the guard at a spent chest on cold start")
	check(a._site_badge(chest) == "quest" and not a._on_layer(other), "Only the requested guard is marked")
	check(PANEL._rows(a, true) == [chest, dawn, dusk], "No unreachable belfry shortcut")
	a.tracked.label = "Tollhouse guard"
	check(a._map_site(chest).name == a.tracked.label and chest.name == "Toll keeper’s chest", "Spent chest identifies the verse guard without renaming loot")
	a.tracked.action = "use:reliquary"
	a.tracked.label = "Choir Loft guard"
	a.expanded = true
	a.compass.inspect(a)
	check(a.compass.target_id == other.id and not a._on_layer(chest), "Switch guards without leaving a marker at the first room")
	check(not a.fog.known(a.world_point(other)) and a.found.is_empty(), "Tracking a verse does not reveal the room or treasure")
	check(a._map_site(other).name == a.tracked.label and a._map_site(chest).name == chest.name, "Map labels follow the selected guard")
	a.frame.hide_objective = true
	a.compass.inspect(a)
	check(not a.compass.target_id and not a._on_layer(other), "Hidden objectives do not leave a guard badge on the map")
	a.frame.erase("hide_objective")
	a.expanded = false
	a.options.objective = false
	a.compass.inspect(a)
	check(a._map_site(other).name == other.name and not a._on_layer(other), "Hide the guard with bearings off")
	check(not a.compass.target_id and not a._on_layer(chest), "Replay does not discover the chest")
	a.options.objective = true
	a.tracked = {"id": "bells", "action": "use:dusk"}
	a.compass.inspect(a)
	check(a.compass.bearing == Vector2(22, -41), "Dusk follows the seeded room")
	frame.party[0] = {"x": 271., "z": -21.}
	a.update_state(frame)
	check(a._on_layer(other), "Nearby available treasure is discovered")
	frame.erase("available")
	a.update_state(frame)
	check(a._on_layer(other), "Partial frame does not forget available treasure")
	frame.available = []
	a.update_state(frame)
	check(not a._on_layer(other), "Opened chest removed from the map")
	frame.party[0] = {"x": 296., "z": 0.}
	a.update_state(frame)
	a.compass.inspect(a)
	check(not a.compass.target_id and PANEL._rows(a, true) == [exit], "Belfry points only to its own exit")
	a.options.free()
	a.free()


func _check_layer_sites() -> void:
	var chart := ATLAS.new()
	var sites := [
		{"id":"field", "kind":"plant", "x":-303, "z":0, "story":"alden"},
		{"id":"pier", "kind":"ferry", "x":2, "z":1},
		{"id":"oven", "kind":"npc", "x":-307, "z":2, "story":"alden"},
		{"id":"wild", "kind":"story", "x":5, "z":182, "wild":true},
		{"id":"mill", "kind":"npc", "x":-15, "z":0},
		{"id":"lock", "kind":"dungeon", "x":251, "z":-124},
		{"id":"hall", "kind":"frontier", "x":540, "z":12}
	]
	chart.world = {"sites": sites}
	for layer in ["alden", "wild", "vale", "vault", "frontier"]:
		chart.story = {"id":layer} if layer == "alden" else {}
		chart.expedition = {"id":layer} if layer in ["wild", "frontier"] else {}
		chart.center = Vector2(251., -124.) if layer == "vault" else Vector2.ZERO
		for available in [["field", "oven", "wild"], ["oven"]]:
			chart.frame = {"available":available}
			var expected := sites.filter(chart._on_layer)
			var actual := chart.layer_sites().filter(chart._on_layer)
			check(actual == expected, "Site selection or order changed in " + layer)
	chart.expedition = {}
	chart.story = {"id":"alden"}
	chart.world = {"sites":sites.duplicate(true)}
	chart.world.sites[0].story = "rook"
	check(chart.layer_sites() == [sites[2]], "Stale sites after world replacement")
	chart.world.sites.append(sites[0])
	check(chart.layer_sites() == [sites[2], sites[0]], "Missing appended sites")
	chart.options.free()
	chart.free()


func _check_local_sites() -> void:
	var chart := ATLAS.new()
	var guide := {"id":"guide", "kind":"npc", "wild":true, "x":300, "z":600}
	var herb := {"id":"herb", "kind":"herbs", "wild":true, "x":303, "z":610}
	var dock := {"id":"dock", "kind":"toll", "wild":true, "x":10, "z":5}
	var closed := {"id":"closed", "kind":"npc", "wild":true, "x":9, "z":6}
	var chest := {"id":"chest", "kind":"chest", "wild":true, "x":2, "z":4}
	chart.world = {"sites":[dock, herb, guide, closed, chest]}
	chart.expedition = {"id":"wild"}
	chart.map = Rect2(0, 0, 166, 166)
	chart.tracked = {"action":"use:guide"}
	chart.frame = {"available":["dock","guide","herb","chest"], "fellow":{"visit":"guide", "paused":true, "guide":{"x":7,"z":8}}}
	chart.options.objective = true
	for zoom in [2.1, 3.2, 5.2]:
		chart.factor = zoom
		chart.bearing += .8
		chart.compass.inspect(chart)
		check(chart.compass.local_sites(chart) == [guide, dock], "Paused guide takes priority over nearby sites")
		check(chart.compass.is_resource_point(Vector2(303, 610)), "Distant resource paths remain hidden")
	chart.frame.fellow.paused = false
	chart.compass.inspect(chart)
	check(chart.compass.local_sites(chart) == [dock], "Moving guide leaves the minimap")
	check(chart.compass.bearing == Vector2(300, 600), "Distant quest keeps its compass arrow")
	chart.frame.available = ["closed"]
	chart.compass.inspect(chart)
	check(chart.compass.local_sites(chart) == [closed] and not chart.compass.target_id, "Site access refreshes in place")
	check(not chart.compass.resource_points, "Unavailable resources stop hiding route lines")
	chart.options.free()
	chart.free()


func _check_supplies() -> void:
	var a := ATLAS.new()
	var wood := {"id":"aid_alden_2", "story":"alden", "kind":"aid", "prop":"trail", "x":0, "z":0}
	var iron := {"id":"aid_alden_5", "story":"alden", "kind":"aid", "prop":"trail", "x":40, "z":0}
	a.story = {"id":"alden"}
	a.world = {"sites":[wood, iron]}
	a.frame = {"available":[wood.id, iron.id], "fellow":{"sources":[{"id":wood.id, "name":"Ash haft"}, {"id":iron.id, "name":"Iron wedge"}]}}
	a.tracked = {"id":"alden", "action":"use:" + wood.id}
	a.fog.receive({"survey_rev":1, "surveyed":[[0,0]]})
	a.expanded = true
	a.compass.inspect(a)
	check(PANEL._rows(a, false) == [wood] and not a._on_layer(iron), "Hide unexplored alternate supply")
	a.fog.receive({"survey_rev":2, "surveyed":[[10,0]]})
	check(PANEL._rows(a, false) == [wood, iron] and a._tracked_station(iron), "Reveal both quest supplies")
	a.tracked.action = "use:" + iron.id
	a.compass.inspect(a)
	check(PANEL._rows(a, false) == [iron, wood], "Prefer selected material")
	a.frame.hide_objective = true
	a.compass.inspect(a)
	check(PANEL._rows(a, false).is_empty() and not a._on_layer(iron), "Respect tracking switch")
	a.frame.hide_objective = false
	a.options.objective = false
	a.compass.inspect(a)
	check(not a._on_layer(wood) and not a._on_layer(iron), "Respect compass filter")
	a.options.free()
	a.free()


func _check_puzzle() -> void:
	var a := ATLAS.new()
	a.story = {"id":"vara"}
	var ids := ["detour_vara_1", "detour_vara_2", "detour_vara_3"]
	a.world = {"sites":[]}
	a.frame = {"available":ids, "detour":{"stations":ids, "destination":""}}
	a.tracked = {"id":"detour_vara", "action":""}
	for i in ids.size():
		a.world.sites.append({"id":ids[i], "story":"vara", "kind":"detour", "prop":"trail", "x":i * 40, "z":0})
	a.fog.receive({"survey_rev":1, "surveyed":[[0,0]]})
	for expanded in [true, false]:
		a.expanded = expanded
		check(a._on_layer(a.world.sites[0]), "Known puzzle station")
		check(not a._on_layer(a.world.sites[1]), "Puzzle station hidden by fog")
		check(PANEL._rows(a, false) == [a.world.sites[0]], "Only discovered stations in the list")
		check(not a.puzzle_landmark(a.world.sites[1]), "No bearing for an unseen station")
	a.fog.receive({"survey_rev":3, "surveyed":[[10,0], [20,0]]})
	a.compass.inspect(a)
	check(not a.compass.target_id and a.compass.bearing == Vector2.ZERO, "No solution bearing")
	check(PANEL._rows(a, false) == a.world.sites, "Station list follows the map order")
	for site in a.world.sites:
		check(a.puzzle_landmark(site) and a._site_badge(site) == "quest", "Equal candidate markers")
		a.options.objective = false
		check(a._site_badge(site) != "quest", "No candidate with tracking off")
		check(PANEL._rows(a, false).is_empty() and not a.puzzle_landmark(site), "No station shortcut with tracking off")
		a.options.objective = true
		a.frame.hide_objective = true
		check(a._site_badge(site) != "quest", "No candidate with journal hidden")
		a.frame.hide_objective = false
		a.tracked.id = "vara"
		check(a._site_badge(site) != "quest", "Unpinned puzzle")
		check(PANEL._rows(a, false).is_empty(), "Unpinned puzzle shortcuts hidden")
		a.tracked.id = "detour_vara"
	root.add_child(a)
	a.expanded = true
	a.window = Rect2(0, 0, 600, 440)
	a.map = Rect2(0, 0, 440, 440)
	var click := InputEventMouseButton.new()
	click.button_index = MOUSE_BUTTON_LEFT
	click.pressed = true
	click.position = Vector2(220, 200)
	a.pins.append({"site": a.world.sites[1], "at": click.position})
	a._gui_input(click)
	check(a.landmark_id == ids[1] and a.expanded and a.waypoint == null, "Inspect a puzzle pin without walking")
	check(a.tracked.id == "detour_vara" and not a.compass.target_id, "Manual focus preserves the quest")
	a._gui_input(click)
	check(a.landmark_id.is_empty(), "Tap a station again to clear the highlight")
	a.options.free()
	a.free()


func _check_fog() -> void:
	var a := ATLAS.new()
	var gate := {"id":"gateway", "kind":"dungeon", "x":36., "z":2.}
	a.world = {"areas":[], "sites":[gate]}
	a.expanded = true
	var data := {"leader":0, "party":[{"x":-1., "z":2.}], "survey_rev":1, "surveyed":[[-1, 0]]}
	a.update_state(data)
	check(a.fog.known(Vector2(-1, 2)), "Reveal the starting cell at negative coordinates")
	check(a.fog.known(Vector2(14, 2)) and not a.fog.scouted(Vector2(14, 2)), "Distant terrain does not unlock a trail")
	check(a.fog.scouted(Vector2(5, 2)), "Scouting a trail reveals the shortcut")
	check(not a.fog.known(Vector2(36, 2)) and PANEL._rows(a, false).is_empty(), "Hide unexplored shortcut")
	a.tracked = {"next_site":"gateway", "search_nearby":true}
	a.expanded = false
	a.compass.inspect(a)
	check(not a.compass.target_id and a.compass.bearing == Vector2.ZERO, "Stop steering to a landmark in the search area")
	a.expanded = true
	a.compass.inspect(a)
	check(a.compass.target_id == "gateway", "Keep the search landmark on the full map")
	a.tracked = {"action":"use:gateway"}
	a.compass.inspect(a)
	check(a.compass.target_id == "gateway" and PANEL._rows(a, false) == [gate], "Allow quest guidance")
	var barge := {"id":"barge", "kind":"search", "x":10., "z":2., "prop":"quest", "name":"Infirmary barge"}
	a.tracked.beacon = barge
	a.compass.inspect(a)
	check(a.compass.target_id == barge.id and a.compass.bearing == a.world_point(barge) - a.center, "Regroup at the barge instead of its berth")
	check(PANEL._rows(a, false) == [barge], "List the moving objective")
	a.options.objective = false
	a.compass.inspect(a)
	check(not a.compass.target_id and not a.compass.field_target, "Hide the barge with tracking off")
	a.options.objective = true
	a.tracked = {"trophy_site":barge}
	a.compass.inspect(a)
	check(a.compass.target_id == barge.id, "Locate unclaimed loot")
	a.tracked = {}
	a.compass.inspect(a)
	a.fog.bounds = Rect2i(-30, -30, 60, 60)
	a.fog.texture = a.fog._paint()
	check(a.fog.canvas.get_pixel(48, 31).a == 1., "Unseen ground covered")
	a.fog.receive({"survey_rev":2, "surveyed":[[9, 0]]})
	check(a.fog.dirty and a.fog.canvas.get_pixel(48, 31).a == 0., "Exploration clears cached fog")
	check(a.fog.canvas.get_pixel(39, 31).a == 1., "Unvisited gap stays covered")
	check(a.fog.known(Vector2(-1, 2)) and PANEL._rows(a, false) == [gate], "Remember both stops")
	check(not a.fog.known(Vector2(18, 2)), "Teleports leave unexplored space between stops")
	a.fog.receive({"survey_rev":2, "surveyed":[[87, -8], [70, 0]]})
	check(not a.fog.known(Vector2(-1, 2)) and not a.fog.texture, "A replacement survey clears another adventure")
	check(not a.fog.known(Vector2(350, -36)), "Den stays hidden across the arch")
	check(not a.fog.known(Vector2(288, 0)), "Belfry stays hidden across the seal")
	a.fog.receive({"survey_rev":4, "surveyed":[[1, 1]]})
	check(a.fog.revision == 0, "Request a complete survey after a gap")
	a.options.free()
	a.free()


func _check_court() -> void:
	var a := ATLAS.new()
	var tree := {"id":"ash_key", "name":"Ash", "kind":"dial", "x":376., "z":0.}
	var exit := {"id":"amber_return", "kind":"dungeon", "x":345., "z":-44.}
	a.world = {"areas": [], "sites": [tree, exit]}
	var frame := {"leader":0, "party":[{"x":350., "z":22.}], "available":["ash_key","amber_return"]}
	a.update_state(frame)
	check(a._on_layer(tree) and not a._on_layer(exit), "Court hides the den exit")
	check(a._across_seal(Vector2(350, -44)), "Court blocks clicks into den")
	check(PANEL._tree_status(tree, 5).ends_with("Off"), "Ash off between two lit trees")
	check(PANEL._tree_status(tree, 2).ends_with("Lit"), "Only Ash lit")
	frame.party[0].z = -40.
	a.update_state(frame)
	check(a._on_layer(exit) and not a._on_layer(tree), "Den hides court switches")
	check(not a._across_seal(Vector2(350, -44)), "Den floor available")
	a.options.free()
	a.free()


func _check_inlays() -> void:
	var vault := preload("res://buried.gd")
	for side: int in [-1, 1]:
		for dawn in [230, 252, 274]:
			for dusk in [230, 252, 274]:
				var rooms := [
					{"id":"dawn", "kind":"shrine", "x":dawn, "z":44 * side},
					{"id":"dusk", "kind":"shrine", "x":dusk, "z":-44 * side},
					{"id":"toll", "kind":"forge", "x":dawn + 22, "z":22 * side},
					{"id":"box", "kind":"passage", "x":dawn + 22, "z":11 * side},
					{"id":"outer", "kind":"passage", "x":dawn, "z":11 * side},
					{"id":"inner", "kind":"passage", "x":dawn, "z":33 * side},
					{"id":"pool", "kind":"passage", "x":dusk, "z":-11 * side},
					{"id":"spine", "kind":"passage", "x":dusk, "z":0},
					{"id":"lock", "kind":"passage", "x":dawn, "z":-139}
				]
				var marks := vault.branch_marks(rooms)
				check(marks == {"outer":"dawn", "inner":"dawn", "pool":"dusk", "box":"coffer"}, "Seeded vault inlays")


func _check_channel() -> void:
	var chart := ATLAS.new()
	chart.world = {"blocks": [
		{"house":"RaftSnag", "x":14, "z":42, "w":4, "d":6},
		{"house":"RaftSnag", "x":14, "z":64, "w":4, "d":6},
		{"house":"Kettle", "x":10, "z":42, "w":2, "d":2}
	]}
	var image := Image.create_empty(48, 48, false, Image.FORMAT_RGB8)
	chart._paint_channel(image, Rect2i(4, 14, 40, 20), Vector2(10, 42), 2.)
	var water := image.get_pixel(24, 24)
	check(water.b > water.r and water.g > water.r, "Open water replaced by a non-reef prop")
	check(image.get_pixel(32, 24).is_equal_approx(Color("463936")), "Missing reef core")
	check(image.get_pixel(28, 24).is_equal_approx(Color("f7c48d")), "Missing reef edge")
	check(image.get_pixel(32, 38) == Color.BLACK, "Paint escaped the channel")
	for side in [-.33, 0., .33]:
		var crest := ATLAS.breaker(Vector2(7, 12), side)
		check(crest[0].y == -6. and crest[-1].y == 6., "White water length diverged from the hazard")
		for point in crest:
			check(absf(point.x) <= 3.5, "White water outside hazard")
	chart.options.free()
	chart.free()


func _check_region_levels() -> void:
	var chart := ATLAS.new()
	root.add_child(chart)
	var coast := {"id":"wild","quest":"brine","x":0,"z":160,"w":169,"d":158,"south":200}
	var forest := {"id":"wild","quest":"rowan","x":0,"z":240,"w":169,"d":158,"south":280}
	chart.world = {
		"wilderness":{"charts":[coast,forest]},
		"patrols":[
			{"x":0,"z":0,"level":1}, {"x":50,"z":20,"level":5},
			{"x":0,"z":160,"level":2}, {"x":2,"z":212,"level":4},
			{"x":-300,"z":0,"level":1}, {"x":240,"z":0,"level":7}
		]
	}
	check(PANEL._levels(chart) == "Lv 1–5", "Vale excludes neighboring regions")
	check(PANEL.district_range(chart, forest) == Vector2i(4, 4), "Remote chart used local levels")
	check(PANEL.district_range(chart, coast) == Vector2i(2, 2), "District range lost northern patrol")
	check(chart.expedition.is_empty(), "Comparing routes changed the open map")
	chart.world.areas = [{"wild":true,"x":0,"z":160,"w":24,"d":12,"district":"reef"}]
	var landing := chart.world_point(coast)
	var departure := chart.origin()
	check(chart.prepare_crossing(200.), "First arrival did not prepare its chart")
	check(chart.terrain.size() == 1 and chart.terrain.has(landing), "Wrong side of the chart boundary")
	check(chart.origin() == departure and chart.expedition.is_empty(), "Ferry changed the open map in transit")
	check(not chart.fog.known(landing), "Preparing a chart uncovered unexplored land")
	check(not chart.prepare_crossing(160.), "A return crossing repainted the same district")
	chart.expedition = coast
	check(PANEL._levels(chart) == "Lv 2", "Overlapping charts use district boundaries")
	chart.expedition = forest
	check(PANEL._levels(chart) == "Lv 4", "Preview uses district patrol levels")
	chart.world = {"wilderness": chart.world.wilderness, "patrols": []}
	check(PANEL.district_range(chart, forest) == Vector2i.ZERO, "Old district levels survived reload")
	chart.free()


func _check_ferries() -> void:
	var a := ATLAS.new()
	var pier := {"id":"near", "kind":"ferry", "name":"Dock", "x":1., "z":3., "destination":"far", "requires":"roof"}
	var far := {"id":"far", "kind":"ferry", "name":"Quay", "x":1., "z":43., "destination":"near", "requires":"roof"}
	a.world = {"areas":[], "sites":[pier, far]}
	var lead := {"id":"weaver", "label":"Weaver", "preview":"Cloth"}
	var data := {"leader":0, "party":[{"x":1., "z":2.}], "ferry_leads":{"roof":lead}}
	a.update_state(data)
	check(PANEL.ferry_details(a, pier).is_empty(), "No ferry details in fog")
	data.survey_rev = 1
	data.surveyed = [[0,0]]
	a.update_state(data)
	check(a._site_badge(pier) == "ferry_closed", "Closed ferry badge")
	check(PANEL.ferry_details(a, pier).detail == "Cloth", "First ferry requirement")
	lead.bank_route = {"bridge":"Bridge", "shore":"Shore", "via":[{"x":1., "z":2.}, {"x":1., "z":43.}]}
	a.map = Rect2(0., 0., 500., 500.)
	var dots := PANEL.bank_dots(a, PANEL.ferry_details(a, pier).route)
	check(not dots.is_empty(), "Missing explored part of the shore path")
	for dot in dots:
		check(a.fog.known(a.unproject(dot)), "Shore path leaked into fog")
	lead.preview = "Patch"
	check(PANEL.ferry_details(a, pier).detail == "Patch", "Updated ferry requirement")
	data.open_ferries = ["near", "far"]
	data.erase("ferry_leads")
	a.update_state(data)
	check(a._site_badge(pier) == "ferry", "Open ferry badge")
	check(PANEL.ferry_details(a, pier).detail == "Sail to Quay", "Show the free destination")
	check(PANEL.ferry_details(a, far).is_empty(), "Opening a ferry cannot reveal the far shore")
	a.options.free()
	a.free()


func _check_hosts() -> void:
	var a := ATLAS.new()
	var host := {"id":"warden", "kind":"npc", "name":"Elin", "x":1., "z":3.}
	a.world = {"areas":[], "sites":[host]}
	var data := {"leader":0, "party":[{"x":1., "z":2.}], "quest_hosts":{"warden":"offer"}}
	a.update_state(data)
	a.hover = host
	a.bearing = PI * .5
	a.leader_yaw = PI
	check(a.leader_direction().is_equal_approx(Vector2.RIGHT), "Turn north while the camera faces west")
	a.expanded = true
	check(a.leader_direction().is_equal_approx(Vector2.UP), "Full map stays north up")
	a.leader_yaw = PI * .5
	check(a.leader_direction().is_equal_approx(Vector2.RIGHT), "Turn east on the atlas")
	a.expanded = false
	check(a.leader_direction().is_equal_approx(Vector2.DOWN), "Facing away from the camera heading")
	for expanded in [false, true]:
		a.expanded = expanded
		check(a._site_badge(host) == "folk", "No status through unexplored fog")
	data.survey_rev = 1
	data.surveyed = [[0,0]]
	a.update_state(data)
	for expanded in [false, true]:
		a.expanded = expanded
		for status in ["offer", "active", "ready"]:
			data.quest_hosts.warden = status
			check(a._site_badge(host) == status, "Current quest status")
			check(PANEL._hint(a).contains(ATLAS.HOST_LABELS[status]), "Host hover status")
			a.compass.target_id = host.id
			check(a._site_badge(host) == status, "Service lookup keeps host status")
			a.tracked = {"action": "use:warden"}
			check(a._site_badge(host) == ("quest" if status == "offer" else status), "Tracked offer matches the field crest")
			a.compass.target_id = ""
			a.tracked = {}
		a.tracked = {"next_site":"warden"}
		a.compass.inspect(a)
		check(a._site_badge(host) == "ready", "Turn-in takes priority over tracked site")
		a.tracked = {"next_site":"other"}
		a.compass.inspect(a)
		check(a._site_badge(host) == "ready" and not a.compass.target_id, "Other quests keep a gold turn-in")
		a.tracked = {}
		data.hide_objective = true
		check(a._site_badge(host) == "folk", "Journal tracking off")
		data.hide_objective = false
		a.options.objective = false
		check(a._site_badge(host) == "folk", "Compass tracking off")
		a.options.objective = true
	data.erase("quest_hosts")
	check(a._site_badge(host) == "folk", "No stale quest marker")
	data.detour = {"host":"warden", "status":"offer"}
	check(a._site_badge(host) == "offer", "Starter errand host")
	data.detour.status = "done"
	check(a._site_badge(host) == "folk", "Finished errand")
	a.options.free()
	a.free()


func _host_proof(out: String) -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(1088, 842)
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var chart := ATLAS.new()
	stage.add_child(chart)
	var path := ProjectSettings.globalize_path("res://../shared/field_world.json")
	chart.world = JSON.parse_string(FileAccess.get_file_as_string(path))
	chart.options.magnification = 0
	chart.tracked = {"next_site":"farmer"}
	chart.leader_yaw = PI * .75
	var cells := [[-7,-1], [-14,-9], [-5,-14], [-9,-8]]
	chart.update_state({
		"leader":0, "party":[{"x":-34., "z":-30.}], "available":[],
		"survey_rev":cells.size(), "surveyed":cells,
		"quest_hosts":{"warden":"offer", "farmer":"ready", "hermit":"active", "shaft":"offer"}
	})
	for expanded in [false, true]:
		chart.expanded = expanded
		chart.layout()
		await process_frame
		await RenderingServer.frame_post_draw
		var image := stage.get_texture().get_image()
		if not expanded:
			image = image.get_region(Rect2i(chart.position, chart.size))
		var file := "atlas.png" if expanded else "minimap.png"
		check(image.save_png(out.path_join(file)) == OK, "Atlas host proof")
	stage.free()


func _check_story_markers() -> void:
	var chart := ATLAS.new()
	root.add_child(chart)
	var mill := {"id":"origin_alden_2", "name":"Align the millstone pointers", "kind":"story", "story":"alden", "x":4., "z":2.}
	var guard := {"id":"origin_alden_7", "name":"Defeat Siltbell", "kind":"story", "story":"alden", "x":6., "z":2.}
	chart.world = {"areas":[], "sites":[mill, guard], "origins":[{"id":"alden", "x":0., "z":0., "d":260.}]}
	for site: Dictionary in [mill, guard]:
		var original := site.duplicate()
		var task := "Trace the cistern pipe" if site == mill else "Open a channel for Siltbell"
		var chapter := {"id":"alden", "action":"use:" + site.id, "objective":task}
		chart.tracked = chapter
		chart.update_state({"story":chapter, "leader":0, "party":[{"x":4., "z":2.}], "available":[mill.id, guard.id], "guidance":"@story", "survey_rev":1, "surveyed":[[1, 0]]})
		chart.toggle(site)
		chart.factor = 2.
		chart.compass.inspect(chart)
		chart.pins.assign([{"site":chart._map_site(site), "at":chart.project(chart.world_point(site))}])
		check(chart.service.get("name") == task, "Chart request still shows " + original.name)
		var pin_seen := false
		for pin in chart.pins:
			if pin.site.id == site.id:
				chart.hover = chart._hit(pin.at)
				pin_seen = PANEL._hint(chart).begins_with(task)
		check(pin_seen, "Explored pin missing " + task)
		check(site == original, "Changed permanent chapter site")
		chart.toggle()
	chart.free()


func _check_drydock_bunk() -> void:
	var chart := ATLAS.new()
	root.add_child(chart)
	var bunk := {"id": "shoal_bunk", "kind": "rest", "name": "Riggers’ bunk", "x": -8., "z": 1590., "wild": true}
	var latch := {"id": "latch", "kind": "toll", "name": "Latch", "x": 8., "z": 1629., "wild": true}
	chart.world = {"areas": [], "sites": [bunk, latch], "wilderness": {"id": "wild", "x": 0., "z": 1590., "d": 240., "w": 220.}}
	chart.tracked = {"action": "use:latch"}
	var frame := {"leader": 0, "party": [{"x": 8., "z": 1590.}], "available": [bunk.id, latch.id]}
	chart.update_state(frame)
	var request := bunk.duplicate()
	request.erase("wild")
	chart.toggle(request)
	chart.update_state(frame)
	chart.compass.inspect(chart)
	check(chart.service == bunk and chart.compass.target_id == bunk.id and chart.compass.bearing == Vector2(-16, 0), "Map the bunk west of Aster")
	chart.toggle()
	chart.compass.inspect(chart)
	check(chart.service.is_empty() and chart.compass.target_id == latch.id, "Restore the shutter latch when the map closes")
	frame.available = [latch.id]
	chart.update_state(frame)
	chart.toggle(request)
	check(chart.service.is_empty(), "Do not reveal a disabled bunk")
	chart.free()


func _check_service_map() -> void:
	var chart := ATLAS.new()
	root.add_child(chart)
	var kitchen := {"id": "hearth", "kind": "cook", "name": "Kitchen", "x": 36., "z": 2.}
	var quest := {"id": "warden", "kind": "npc", "name": "Elin", "x": 4., "z": 2.}
	chart.world = {"areas": [], "sites": [kitchen, quest]}
	chart.tracked = {"action": "use:warden"}
	chart.update_state({
		"leader": 0, "party": [{"x": -1., "z": 2.}], "survey_rev": 1,
		"surveyed": [[-1, 0]], "hide_objective": true
	})
	var rest := {"id":"rest", "kind":"rest", "name":"Inn", "x":1., "z":2.}
	var flag := {"id":"flag", "kind":"recruit", "name":"Banner", "x":-1., "z":2.}
	chart.world.sites.append_array([rest, flag, {"id":"unseen", "kind":"rest", "x":36., "z":2.}])
	check(chart.training_site() == flag, "Nearest training site")
	flag.story = "far"
	check(chart.training_site() == rest, "Training on current map")
	chart.world.sites = [kitchen, quest, chart.world.sites.back()]
	check(chart.training_site().is_empty(), "Training must respect fog")
	chart.world.sites = [kitchen, quest]
	chart.toggle(kitchen)
	chart.story = {"id": "shore", "x": -12., "z": 19., "d": 260.}
	chart.chart_switch = Rect2(chart.map.end + Vector2(5, -60), Vector2(90, 44))
	var tap := InputEventMouseButton.new()
	tap.button_index = MOUSE_BUTTON_LEFT
	tap.pressed = true
	tap.position = chart.chart_switch.get_center()
	chart._gui_input(tap)
	check(chart.nearby_chart and chart.project(chart.center) == chart.map.get_center(), "Nearby chart centers party")
	var occupied: Array[Rect2] = []
	preload("res://homeland_labels.gd")._trail(chart, occupied, {"name": "Jetty", "x": 2000., "z": 0.})
	check(occupied.is_empty() and chart.shortcuts.is_empty(), "Offscreen trails must not cross the chart border")
	check(not chart.fog.known(chart.world_point(kitchen)), "Nearby chart keeps undiscovered terrain hidden")
	check(chart.unproject(chart.project(chart.world_point(kitchen))).is_equal_approx(chart.world_point(kitchen)), "Nearby projection")
	chart._gui_input(tap)
	check(not chart.nearby_chart and chart.project(chart.origin()) == chart.map.get_center(), "Restore region chart")
	chart._gui_input(tap)
	chart.toggle()
	check(not chart.nearby_chart and not chart.expanded, "Close clears nearby view")
	chart.story = {}
	chart.toggle(kitchen)
	chart.compass.inspect(chart)
	check(chart.compass.target_id == kitchen.id, "Explicit map request with tracking off")
	check(chart.compass.bearing == Vector2(37, 0), "Directions from current position")
	check(not chart.fog.known(chart.world_point(kitchen)), "Directions never uncover terrain")
	check(PANEL._rows(chart, false).front() == kitchen, "Station first on the map")
	chart.toggle()
	chart.compass.inspect(chart)
	check(chart.compass.target_id == "" and chart.service.is_empty(), "Clear preview on close")
	chart.frame.hide_objective = false
	chart.options.objective = true
	chart.compass.inspect(chart)
	check(chart.compass.target_id == quest.id, "Restore existing quest")
	chart.frame.story = {"choice_site": kitchen.id, "choice_name": "River chart"}
	chart.toggle(kitchen)
	chart.compass.inspect(chart)
	var pin := chart._map_site(kitchen)
	check(chart.service == pin and pin.name == "River chart" and chart._site_badge(pin) == "quest", "Decision name and symbol match the map card")
	check(kitchen.name == "Kitchen" and not chart.fog.known(chart.world_point(kitchen)), "Preview preserves the original site and fog")
	chart.frame.guidance = "@story"
	check(chart.can_pin_choice(), "Offer directions for an unanswered decision")
	chart.pin_button = Rect2(chart.window.get_center(), Vector2(100, 50))
	tap.position = chart.pin_button.get_center()
	chart._gui_input(tap)
	chart.compass.inspect(chart)
	check(not chart.expanded and chart.choice_pin == pin and chart.compass.target_id == kitchen.id, "Keep the chosen speaker on the minimap")
	check(not chart.fog.known(chart.world_point(kitchen)) and chart.tracked.action == "use:warden", "Keep the journal and fog intact")
	var switched := chart.frame.duplicate(true)
	switched.party.append({"x": 12., "z": -5.})
	switched.leader = 1
	chart.update_state(switched)
	chart.compass.inspect(chart)
	check(chart.compass.bearing == Vector2(24, 7), "Recompute the pinned bearing after a handoff")
	chart.toggle({}, false)
	chart.compass.inspect(chart)
	check(chart.service.is_empty() and chart.compass.target_id == quest.id, "Explicit objective requests override the pin")
	chart.toggle()
	chart.compass.inspect(chart)
	check(chart.compass.target_id == kitchen.id, "Viewing the main objective keeps the speaker pinned")
	chart.toggle()
	check(chart.service == pin, "Reopen the pinned destination")
	chart.pin_button = Rect2(chart.window.get_center(), Vector2(100, 50))
	chart._gui_input(tap)
	chart.compass.inspect(chart)
	check(chart.choice_pin.is_empty() and chart.compass.target_id == quest.id, "Unpin restores the original objective")
	chart.toggle(kitchen)
	chart.options.objective = false
	check(not chart.can_pin_choice(), "Respect disabled bearings")
	chart.options.objective = true
	chart.choice_pin = pin
	var next := chart.frame.duplicate(true)
	next.guidance = "another_task"
	chart.update_state(next)
	check(chart.choice_pin.is_empty() and chart.service.is_empty(), "A different tracked task clears the optional bearing")
	var fight := chart.frame.duplicate(true)
	fight.combat = true
	chart.update_state(fight)
	check(not chart.expanded and chart.service.is_empty(), "Clear decision map on combat entry")
	if not chart.expanded:
		chart.toggle()
	chart.update_state(fight)
	check(chart.expanded, "Allow reopening the map during combat")
	chart.toggle()
	chart.update_state(switched)
	chart.choice_pin = pin
	var answered := switched.duplicate(true)
	answered.story = {}
	chart.update_state(answered)
	check(chart.choice_pin.is_empty(), "Answered decisions no longer take priority")
	chart.compass.inspect(chart)
	check(chart._map_site(kitchen) == kitchen and chart.compass.target_id == quest.id, "Restore site and tracking after a decision")
	chart.toggle({"id": "pool", "kind": "fish", "x": 3., "z": 4.})
	check(chart.service.is_empty(), "Do not preview resources as stations")
	chart.free()


func _check_coach_payment() -> void:
	var chart := ATLAS.new()
	root.add_child(chart)
	var orders := []
	chart.options.ordered.connect(func(command): orders.append(command))
	var click := InputEventMouseButton.new()
	click.pressed = true
	click.position = Vector2(50, 50)
	var area := Rect2(0, 0, 100, 100)
	chart.options.panel = area
	chart.options.zones.resize(7)
	chart.options.zones[6] = area
	for button in [MOUSE_BUTTON_WHEEL_UP, MOUSE_BUTTON_WHEEL_DOWN, MOUSE_BUTTON_MIDDLE]:
		click.button_index = button
		chart._gui_input(click)
		chart.options._gui_input(click)
		check(not chart.expanded and chart.options.objective, "Scroll changed the compass")
	for device in [0, InputEvent.DEVICE_ID_EMULATION]:
		chart.toggle()
		chart.coaches.opened = true
		chart.coaches.route = "Candlefen"
		chart.coaches.chosen = "brine:pass:120"
		chart.coaches.buttons[area] = "confirm"
		click.device = device
		for button in [MOUSE_BUTTON_RIGHT, MOUSE_BUTTON_MIDDLE, MOUSE_BUTTON_WHEEL_UP, MOUSE_BUTTON_WHEEL_DOWN]:
			click.button_index = button
			chart._gui_input(click)
			check(orders.is_empty() and chart.coaches.opened, "Payment without a primary click")
		click.button_index = MOUSE_BUTTON_LEFT
		chart._gui_input(click)
		check(orders == ["coach:brine:pass:120"] and not chart.expanded, "Pass confirmation failed")
		orders.clear()
	chart.free()


func _check_spirit_chart() -> void:
	var chart := ATLAS.new()
	root.add_child(chart)
	chart.frame = {"recovery": {"stage": "spirit", "x": -42., "z": 14.}}
	chart.center = Vector2(20., -12.)
	chart.tracked = {"id": "mine", "action": "use:shaft"}
	var moves := []
	chart.destination.connect(func(point): moves.append(point))
	chart.toggle()
	check(chart.position == Vector2.ZERO and chart.window.has_point(chart.size * .5), "Spirit map inherited minimap offset")
	check(chart._spirit_chart() and chart._map_center() == Vector2(-11., 1.), "Spirit chart lost the midpoint")
	var click := InputEventMouseButton.new()
	click.pressed = true
	click.button_index = MOUSE_BUTTON_LEFT
	click.position = chart.map.get_center()
	chart._gui_input(click)
	check(chart.expanded and moves.is_empty(), "Inspecting recovery started travel")
	click.position = chart.close.get_center()
	chart._gui_input(click)
	check(not chart.expanded and chart.tracked.id == "mine", "Closing recovery lost the quest")
	chart.frame.clear()
	chart.toggle()
	check(not chart._spirit_chart() and chart._map_center() == chart.origin(), "Living map retained spirit bounds")
	chart.free()


func _check_road_bends() -> void:
	var box := Rect2(0, 0, 8, 8)
	check(not ATLAS._road_join(box, Rect2(8, 8, 4, 4)).is_finite(), "Corner contact created a road")
	check(ATLAS._road_join(box, Rect2(8, 2, 3, 4)) == Vector2(8, 4), "Lost a shared edge")
	var areas: Array[Rect2] = []
	var labels: Array[String] = []
	for region in ["wilderness", "crossing", "sunwash"]:
		var path := ProjectSettings.globalize_path("res://../shared/field_%s.json" % region)
		var data: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(path))
		for area in data.areas:
			var extent := Vector2(area.w, area.d)
			areas.append(Rect2(Vector2(area.x, area.z) - extent * .5, extent))
			labels.append(area.id)
	var tested := 0
	for i in areas.size():
		for j in i:
			var join := ATLAS._road_join(areas[i], areas[j])
			if not join.is_finite():
				continue
			for k in [i, j]:
				var bend := ATLAS._road_bend(areas[k], join, .26)
				check(areas[k].grow(-.259).has_point(bend), "Road bend outside %s at %s" % [labels[k], bend])
				tested += 1
	check(tested > 0, "No Far Roads bends checked")


func _check_map_clicks() -> void:
	var chart := ATLAS.new()
	root.add_child(chart)
	chart.expanded = true
	chart.window = Rect2(0, 0, 600, 440)
	chart.map = Rect2(0, 0, 440, 440)
	var target := {"id": "inn", "name": "Inn", "x": 1, "z": 3}
	chart.compass.target_id = target.id
	chart.pins.append({"site": target, "at": Vector2(220, 220)})
	chart.shortcuts[Rect2(450, 110, 140, 40)] = target
	chart.guide_arrow = Vector2(190, 220)
	chart.mouse = chart.guide_arrow
	chart.compass.bearing = Vector2(0, -42)
	check(PANEL._hint(chart) == "Objective  ·  N  ·  42 m", "Arrow inspection lost the bearing")
	chart.service = target
	check(PANEL._hint(chart) == "Inn  ·  N  ·  42 m", "Service arrow showed a quest")
	chart.service = {}
	chart.mouse = Vector2(220, 220)
	check(PANEL._hint(chart) == "Unexplored", "Inspection revealed a hidden site")
	var moves := []
	chart.destination.connect(func(point): moves.append(point))
	var click := InputEventMouseButton.new()
	click.pressed = true
	click.button_index = MOUSE_BUTTON_LEFT
	for point in [Vector2(220, 220), Vector2(470, 120), Vector2(190, 220)]:
		click.position = point
		chart.fog.clearings[Vector2i((chart.unproject(point) * .5).floor())] = true
		chart._gui_input(click)
		check(moves.is_empty() and chart.expanded, "Quest marks never move the party")
	click.position = Vector2(260, 220)
	var ground := chart.unproject(click.position)
	chart.fog.clearings[Vector2i((ground * .5).floor())] = true
	chart._gui_input(click)
	check(moves == [ground] and not chart.expanded, "Open ground still accepts movement")
	moves.clear()
	chart.expanded = true
	chart.window = Rect2(0, 0, 600, 440)
	chart.map = Rect2(0, 0, 440, 440)
	var local := {"x":0, "z":160, "id":"wild", "south":200}
	var remote := {"x":0, "z":240, "id":"wild", "south":280}
	chart.world = {"wilderness":{"id":"wild", "x":0, "z":200, "charts":[local, remote]}}
	chart.center = Vector2(0,160)
	chart.wide_chart = true
	chart.expedition = chart.world.wilderness
	chart.district_tabs[Rect2(10, 10, 40, 40)] = remote
	chart.factor = 2.
	click.position = chart.project(Vector2(20,240))
	chart._gui_input(click)
	check(chart.wide_chart and moves.is_empty(), "Unexplored ground opened a chart")
	chart.fog.clearings[Vector2i(10,120)] = true
	chart._gui_input(click)
	check(chart.preview == remote and moves.is_empty(), "Revealed ground should preview its district")
	click.position = chart.project(Vector2(20,240))
	chart._gui_input(click)
	check(chart.expanded and moves.is_empty(), "Distant ground moved the party")
	chart.shortcuts[Rect2(450, 190, 140, 40)] = {"id":"@local"}
	click.position = Vector2(470, 210)
	chart._gui_input(click)
	check(chart.preview.is_empty() and chart.expedition == local and moves.is_empty(), "Lost local chart")
	chart.free()


func _initialize() -> void:
	_run.call_deferred()


func _run() -> void:
	_check_hosts()
	_check_ferries()
	var out := OS.get_environment("STUDIO_OUT")
	if out and DisplayServer.get_name() != "headless":
		await _host_proof(out)
	_check_channel()
	_check_region_levels()
	_check_map_clicks()
	_check_road_bends()
	_check_spirit_chart()
	_check_coach_payment()
	_check_story_markers()
	_check_drydock_bunk()
	_check_service_map()
	_check_vault()
	_check_inlays()
	_check_court()
	_check_fog()
	_check_puzzle()
	_check_layer_sites()
	_check_local_sites()
	_check_supplies()
	_check_trail()
	_check_homeland_shortcuts()
	_check_parked_guide()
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

extends SceneTree
## Compare placements against the actual exported triangle split, including distant hills.
## Pass a path to an init frame via -- "$frame". Use a disposable field process:
## curl -s -d '{"init":true}' "http://127.0.0.1:$FIELD_PORT/step" > "$frame"
## godot --headless --path godot --script "$PWD/scripts/field_terrain_test.gd" -- "$frame"
const SHELVES := preload("res://homeland_shelves.gd")
const LAND := preload("res://homeland_terrain.gd")
const VISTAS := preload("res://homeland_vistas.gd")
const REGION := preload("res://region.gd")
const TRADES := preload("res://homeland_trades.gd")
var failed := false
var tested := 0
var paving := 0
var apertures := 0
var traces := 0
var contacts := 0


func _initialize() -> void:
	call_deferred("run")


func _verify(point: Vector3, heights: PackedVector2Array) -> void:
	tested += 1
	var sample := LAND.height_at(Vector2(point.x, point.z), heights)
	if absf(sample - point.y) > .0004 and not failed:
		failed = true
		push_error("Surface at %s returned %.5f" % [point, sample])


class SurfaceHost extends Node3D:
	var surfaces: Array[ShaderMaterial] = []
	var noise := NoiseTexture2D.new()


func _check_roots(region: REGION, id: String, focus: Vector2, heights: PackedVector2Array) -> void:
	var lifted := 0
	var max_lift := 0.
	var total := 0
	var displaced := 0
	var worst := 0.
	var at := Vector3.ZERO
	for key in region.batches:
		if key[0] != REGION.VERGE[id] and key[0] != "Tuft":
			continue
		var mesh: Mesh = region.library[key[0]]
		var bases := PackedVector3Array()
		for surface in mesh.get_surface_count():
			for vertex: Vector3 in mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]:
				if vertex.y < -.015 and not bases.has(vertex):
					bases.append(vertex)
		if bases.is_empty():
			push_error("Missing bases for " + key[0])
			failed = true
		for pose: Transform3D in region.batches[key]:
			var lift := 0.
			for base in bases:
				var root_pos := pose * base
				lift = maxf(lift, root_pos.y - LAND.height_at(Vector2(root_pos.x, root_pos.z) - focus, heights))
			if lift > .01:
				lifted += 1
			max_lift = maxf(max_lift, lift)
			var point := pose.origin
			var ground := LAND.height_at(Vector2(point.x, point.z) - focus, heights)
			var gap := maxf(point.y - ground, ground - point.y - .08 * pose.basis.y.y)
			total += 1
			if gap > .01:
				displaced += 1
			if gap > worst:
				worst = gap
				at = point
	print("EDGE ", id, " ", lifted, " ", max_lift)
	print("ROOTS ", id, " ", total, " ", displaced, " ", worst, " ", at)
	if not total or worst > .0004 or max_lift > .01:
		push_error(id + " verge placement missed the terrain")
		failed = true


func _check_hearth(region: REGION, id: String, sites: Array) -> void:
	var gates := sites.filter(func(site): return site.get("story") == id and site.get("prop") == "gate")
	if gates.size() != 1 or not region.library.has(id + "Hearth"):
		push_error(id + " missing return gate")
		failed = true
		return
	region.batches.clear()
	var weather := SurfaceHost.new()
	REGION.SURFACES.create(region.materials, weather)
	region.story_site(gates[0])
	region.flush()
	var gate := region.get_child(-1) as MultiMeshInstance3D
	if not gate or gate.multimesh.mesh != region.library[id + "Hearth"] or gate.material_override != region.materials.Hearth:
		push_error(id + " missing gate surface")
		failed = true
	elif not gate.material_override.get_shader_parameter("hearth") or region.materials.Craft.get_shader_parameter("hearth"):
		push_error(id + " gate fade also affects quest props")
		failed = true
	if id in ["rook", "fenn"] and gate:
		var center := Vector3(0., 1.202, .326)
		var faces := gate.multimesh.mesh.get_faces()
		for direction in [Vector3.BACK, Vector3(-.5, .7, 1.), Vector3(.5, .7, 1.)]:
			var eye: Vector3 = center + direction * 4.
			var distance := INF
			for i in range(0, faces.size(), 3):
				var hit = Geometry3D.segment_intersects_triangle(eye, center, faces[i], faces[i + 1], faces[i + 2])
				if hit != null:
					distance = minf(distance, eye.distance_to(hit))
			var relief := eye.distance_to(center) - distance
			if relief < .1 or relief > .21:
				push_error("%s return stone missing or obscured from %s" % [id, direction])
				failed = true
	if id == "brin":
		_check_siding(region, sites)
	weather.free()


func _check_siding(region: REGION, sites: Array) -> void:
	var trolley := sites.filter(func(site): return site.id == "origin_brin_2")
	if trolley.size() != 1 or not region.library.has("brinTrace2"):
		push_error("Missing chain trolley")
		failed = true
		return
	var index := region.get_child_count()
	region.story_site(trolley[0])
	var siding := region.get_child(index) as MeshInstance3D
	var cart: Mesh = region.library.brinTrace2
	if not siding or not region.story_bounds.origin_brin_2.is_equal_approx(siding.transform * cart.get_aabb()):
		push_error("Siding must line up with the cart and leave its selection bounds intact")
		failed = true
		return
	for end: float in [-1., 1.]:
		for side: float in [-1., 1.]:
			for outside: bool in [false, true]:
				var faces := (siding.mesh if outside else cart).get_faces()
				var eye := Vector3(end * (1.134 if outside else 1.126), 1., side * .438)
				var top := -INF
				for i in range(0, faces.size(), 3):
					var hit = Geometry3D.ray_intersects_triangle(eye, Vector3.DOWN, faces[i], faces[i + 1], faces[i + 2])
					if hit != null:
						top = maxf(top, hit.y)
				if absf(top - .172) > .002:
					push_error("Broken trolley rail at %s, height %s" % [eye, top])
					failed = true


func _check_blades() -> void:
	var kit := preload("res://assets/verge.glb").instantiate()
	for kind in ["Briar", "Clover", "Campion", "Anemone", "Rime", "Hummock"]:
		var plant: MeshInstance3D = kit.get_node(kind)
		var arrays := plant.mesh.surface_get_arrays(0)
		var coords: PackedVector2Array = arrays[Mesh.ARRAY_TEX_UV]
		var veins := {}
		for uv in coords:
			if uv.x >= 1.99:
				veins[roundi(uv.y * 100.)] = true
		if veins.size() < 5:
			push_error(kind + " missing leaf rib coordinates")
			failed = true
	kit.free()


func _check_foothills(id: String) -> void:
	for wet: bool in [true, false]:
		var toe := 7.5 if wet else 3.25
		var raised := false
		for n in range(-12, 13):
			var point := Vector2(n * 1.8, n * 3.1)
			var wave := sin(n)
			var summit := LAND._relief(id, point, wave)
			var edge := LAND._foothill(id, point, wave, toe, 1., wet)
			var crest := LAND._foothill(id, point, wave, LAND.RIDGE_LIMIT, 1., wet)
			var shoulder := LAND._foothill(id, point, wave, 10., 1., wet)
			raised = raised or shoulder > smoothstep(8., LAND.RIDGE_LIMIT, 10.) * summit + .01
			if edge != 0. or not is_equal_approx(crest, summit):
				push_error("Road edge or outer ridge changed for " + id)
				failed = true
		if not raised:
			push_error("No foothills on the approach to " + id)
			failed = true


func _repeat_land(region: REGION, id: String, chapter: Dictionary, water: bool) -> PackedVector2Array:
	var cache := region._terrain_rasters
	var hits := cache.hits
	var begin := Time.get_ticks_usec()
	var first := LAND.build(region, id, chapter, water, region._floor_rows)
	var cold := Time.get_ticks_usec() - begin
	var expected := region.rng.state
	var batches := region.batches.duplicate(true)
	var surfaces := []
	for part in region.find_children("*", "MeshInstance3D", false, false):
		surfaces.append(part.mesh.surface_get_arrays(0))
		part.free()
	region._floor_rows.clear()
	region.batches.clear()
	region.rng.seed = id.hash()
	begin = Time.get_ticks_usec()
	var second := LAND.build(region, id, chapter, water, region._floor_rows)
	var warm := Time.get_ticks_usec() - begin
	var parts := region.find_children("*", "MeshInstance3D", false, false)
	if (
		cache.hits != hits + 1 or first != second or expected != region.rng.state
		or batches != region.batches or parts.size() != surfaces.size()
		or region._floor_rows.is_empty()
	):
		push_error("Terrain replay diverged in " + id)
		failed = true
	for i in mini(parts.size(), surfaces.size()):
		if parts[i].mesh.surface_get_arrays(0) != surfaces[i]:
			push_error("Terrain tile %d changed on return to %s" % [i, id])
			failed = true
	print("Terrain replay %s cold %d us warm %d us retained %d bytes" % [id, cold, warm, cache.bytes()])
	return second


func _check_crossings(world: Dictionary, scenery: Node) -> void:
	var spans: Array = world.decor.filter(func(item): return item.kind == "Crossing")
	var deck := scenery.get_node_or_null("Crossing") as MeshInstance3D
	if not deck or spans.size() != 2:
		push_error("Expected both river crossings")
		failed = true
		return
	var planks := {}
	var piers := {}
	for v: Vector3 in deck.mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]:
		if absf(v.z) < 1.6 and v.y > .01:
			push_error("Blocked bridge lane")
			failed = true
			return
		if absf(v.y) < .001 and absf(v.z) > 2.:
			var plank := roundi(v.x / .36)
			if absf(v.x - plank * .36 + .1745) < .001:
				planks[plank] = true
		if v.y < -.57 and absf(v.x) > 1.6 and absf(v.z) > 1.6:
			piers[Vector2i(signf(v.x), signf(v.z))] = true
	if planks.size() != 13 or piers.size() != 4:
		push_error("Missing bridge boards or submerged supports")
		failed = true
	for name in ["PilgrimDial", "RavenCrest"]:
		var marker := scenery.get_node_or_null(name) as MeshInstance3D
		if not marker or marker.get_aabb().end.z > -1.6 or marker.get_aabb().end.y < 2.:
			push_error("Missing or obstructive bridge crest " + name)
			failed = true


func _check_starfall(world: Dictionary, scenery: Node) -> void:
	var shaft := scenery.get_node_or_null("StarfallShaft") as MeshInstance3D
	var entrances: Array = world.decor.filter(func(item): return item.kind == "StarfallShaft")
	if not shaft or entrances.size() != 1 or not scenery.has_node("Portal"):
		push_error("Expected separate quarry and vault entrances")
		failed = true
		return
	var tags := {}
	var uv = shaft.mesh.surface_get_arrays(0)[Mesh.ARRAY_TEX_UV]
	if uv != null:
		for pair: Vector2 in uv:
			tags[roundi(pair.x)] = true
	for tag in [0, 1, 2, 6, 7, 13]:
		if not tags.has(tag):
			push_error("Missing quarry finish %d" % tag)
			failed = true
	var region := REGION.new()
	region.add_child(region.residents)
	root.add_child(region)
	for item in scenery.get_children():
		region.library[item.name] = item.mesh
	region.settlements()
	region.materials = {"Craft": null, "Market": null, "Wood": null}
	var door: Dictionary = entrances[0]
	var entrance_pose := Transform3D(Basis.IDENTITY, Vector3(door.x, 0, door.z))
	region._mount_line(entrance_pose)
	var receipt := {"selected": "mine", "solved": true}
	region._refresh_line([{"id": "mine", "ready": true}])
	if region._rescue_line.visible or not region.shaft_tones(receipt).is_empty():
		push_error("The shaft was repaired before the rescue was handed in")
		failed = true
	var lift = region._hoist
	var cleared := [{"id": "mine", "done": true}]
	region._refresh_line(cleared, receipt)
	region._refresh_line([], receipt)
	if not region._lift_waiting or not is_equal_approx(lift.cage.position.y, -2.2):
		push_error("Cage moved behind the handoff")
		failed = true
	region._refresh_line([])
	var motion: Tween = region._lift_motion
	motion.custom_step(1.2)
	region._refresh_line(cleared)
	if motion != region._lift_motion or not is_equal_approx(lift.cage.position.y, -.9) or not is_equal_approx(lift.counterweight.position.y, 2.36) or not is_equal_approx(lift.wheel.rotation.z, -1.3 / .535):
		push_error("Cage, sheave and counterweight lost sync")
		failed = true
	for rope in [lift._fall, lift._return]:
		if not is_equal_approx(rope.position.y + rope.scale.y, 3.9):
			push_error("Hoist rope missed the wheel")
			failed = true
	if lift.crew.size() != 2 or not is_equal_approx(lift.crew[0].rig.position.y, -.838):
		push_error("The missing shift did not ride the cage")
		failed = true
	motion.custom_step(2.8)
	if lift.gate.rotation.x < 1.8 or lift.crew[0].rig.position.z <= lift.crew[1].rig.position.z:
		push_error("Miners failed to cross the ramp in sequence")
		failed = true
	region.still_apparatus = true
	region._refresh_line([])
	if motion.is_valid() or not is_equal_approx(lift.cage.position.y, .4):
		push_error("Reduced motion failed to finish the lift")
		failed = true
	region.still_apparatus = false
	var survivor: Node3D = lift.crew[0].rig
	var landing := survivor.position
	if landing.z < 2. or not is_zero_approx(landing.y) or not is_zero_approx(lift.gate.rotation.x):
		push_error("Reduced motion stranded a worker")
		failed = true
	region._refresh_line([{"id": "mine"}])
	if survivor.visible:
		push_error("Reset left the rescued shift above ground")
		failed = true
	region._refresh_line(cleared)
	if lift.crew.size() != 2 or not survivor.visible or not survivor.position.is_equal_approx(landing):
		push_error("Reload lost or duplicated the shift")
		failed = true
	if region._lift_waiting or not is_equal_approx(lift.cage.position.y, .4):
		push_error("Reload replayed the lift")
		failed = true
	if not region._rescue_line.visible or region._foreman_lamp.visible or region.shaft_tones(receipt).size() != 2:
		push_error("Expected a repaired hoist and two replies without the lamp")
		failed = true
	region._refresh_line([{"id": "mine", "done": true, "discovery": {"source": "lamp"}}])
	region._refresh_line([{"id": "watch", "done": true}])
	var bell: Dictionary = region._vault_bells.shaft
	if not region._foreman_lamp.visible or region.shaft_tones(receipt).size() != 1 or bell.has("swing"):
		push_error("Restored lamp lost its ending or replayed the bell")
		failed = true
	if not region.shaft_tones({"selected": "smith", "solved": true}).is_empty() or not region.shaft_tones({"selected": "mine"}).is_empty():
		push_error("Unrelated handoff rang the shaft bell")
		failed = true
	region.ring_bell("shaft")
	bell.swing.custom_step(.19)
	if absf(bell.shell.rotation.x) < .1 or absf(bell.clapper.rotation.x) < .1:
		push_error("Shaft bell failed to swing")
		failed = true
	region.still_apparatus = true
	region.ring_bell("shaft")
	if bell.shell.rotation.x != 0. or bell.clapper.rotation.x != 0. or bell.swing.is_valid():
		push_error("Shaft bell ignored reduced motion")
		failed = true
	var sections := 0
	var track: Mesh = region.library.Track
	var vertices: PackedVector3Array = track.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]
	for key in region.batches:
		if key[0] != "Track":
			continue
		for pose: Transform3D in region.batches[key]:
			if not is_equal_approx(pose.origin.x, float(entrances[0].x)):
				push_error("Quarry rails missed the shaft")
				failed = true
			for vertex in vertices:
				if absf(vertex.x) > .6 and (pose * vertex).y > .01:
					sections += 1
					break
	if sections != 3:
		push_error("Expected exposed sleepers on all three quarry track sections")
		failed = true
	region.free()


func run() -> void:
	var args := OS.get_cmdline_user_args()
	if args.is_empty():
		push_error("Supply an init frame with the nine full origin layouts")
		quit(1)
		return
	var frame: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0]))
	var world: Dictionary = frame.get("world", {})
	if world.get("origins", []).size() != 9:
		push_error("Expected all nine homelands")
		quit(1)
		return
	var uniforms := preload("res://region.gdshader").get_shader_uniform_list()
	if not uniforms.any(func(info): return info.name == "conservatory"):
		push_error("Region shader failed to expose the conservatory material")
		quit(1)
		return
	_check_bank_filter()
	_check_shore_extremes()
	_check_spill()
	_check_story_contacts()
	_check_pearl_and_basalt()
	_check_thresholds()
	_check_blades()
	var kit: Node = load(REGION.ORIGINS).instantiate()
	_check_foundations(kit)
	var plants := preload("res://assets/specimens.glb").instantiate()
	var scenery := REGION.KIT.instantiate()
	_check_crossings(world, scenery)
	_check_starfall(world, scenery)
	var cache := LAND.RasterCache.new()
	for origin in world.origins:
		_check_foothills(origin.id)
		var region := REGION.new()
		region.add_child(region.residents)
		root.add_child(region)
		var focus := Vector2(origin.x, origin.z)
		var rooms := []
		for area in world.areas:
			if area.get("story", "") == origin.id:
				var extent := Vector2(area.w, area.d)
				var rect := Rect2(Vector2(area.x, area.z) - extent * .5, extent)
				rooms.append({"key": area.id.trim_prefix(origin.id + "_"), "rect": rect})
		region.materials = {"Craft": null, "Pool": null, "Lava": null, "Rock": null, "Firebrick": null}
		region.materials[origin.id] = null
		region.rng.seed = origin.id.hash()
		var verge := preload("res://assets/verge.glb").instantiate()
		for pack in [verge, scenery, kit, plants]:
			for item in pack.find_children("*", "MeshInstance3D", true, false):
				region.library[str(item.name)] = item.mesh
		verge.free()
		var chapter := {"rooms": rooms, "center": focus}
		var water: bool = origin.id in ["alden", "oren", "sol", "rook"]
		region.footing.configure(world, region.residents)
		region._terrain_rasters = cache
		var heights := _repeat_land(region, origin.id, chapter, water)
		_check_roots(region, origin.id, focus, heights)
		if origin.id == "rook":
			_check_clinkers(kit.find_child("Embers", true, false).mesh, heights)
		_check_bluffs(region, origin.id, chapter, heights)
		_check_blocks(region, origin.id, focus, rooms)
		_check_contacts(origin.id, focus, region.batches)
		var parts := region.find_children("*", "MeshInstance3D", false, false)
		var mesh: Mesh = parts[0].mesh
		var surface := mesh.surface_get_arrays(0)
		if water:
			# Check emitted indices first, then retain the complete lattice for
			# picking and slope tests, including every hidden bed triangle.
			var liquid: Mesh = parts[1].mesh
			var overlay := liquid.surface_get_arrays(0)
			var rows := heights.size() / LAND.N - 1
			_check_cover(origin.id, heights, LAND.N - 1, rows,
				surface[Mesh.ARRAY_INDEX], overlay[Mesh.ARRAY_INDEX])
			surface[Mesh.ARRAY_INDEX] = LAND._grid(LAND.N - 1, rows)
		_check_tiles(origin.id, surface, water)
		var triangles: PackedInt32Array = surface[Mesh.ARRAY_INDEX]
		var points: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		for i in range(0, triangles.size(), 3):
			var a := points[triangles[i]]
			var b := points[triangles[i + 1]]
			var c := points[triangles[i + 2]]
			var p := a * .27 + b * .32 + c * .41 - Vector3(focus.x, 0., focus.y)
			_verify(p, heights)
		for room in rooms:
			if water:
				_verify_edge(room.rect, focus, region.footing, heights)
			var middle: Vector2 = room.rect.get_center() - focus
			var world_point := Vector3(middle.x + focus.x, 0, middle.y + focus.y)
			var grade: float = region.footing.height(world_point)
			_verify(Vector3(middle.x, grade - .018, middle.y), heights)
			if (
				room.key in ["gallery", "shop", "hall", "refuge", "door", "porch", "steps"]
				and grade > .0001
			):
				push_error("Raised interior " + origin.id + " " + room.key)
				failed = true
			var from := world_point + Vector3(-4, 6, 7)
			var target := world_point + Vector3.UP * grade
			var picked = region.footing.pick(from, from.direction_to(target))
			if picked == null or picked.distance_to(target) > .002:
				push_error("Ray mismatch " + origin.id + " " + room.key)
				failed = true
		_check_approach(region, origin.id, focus, heights)
		_check_vista(region, origin.id, chapter)
		_check_lanes(region, origin.id, chapter, kit)
		for site in world.sites:
			if site.id == "detour_" + origin.id + "_0":
				_check_booth(region, origin.id, rooms, Vector2(site.x, site.z))
		chapter.hollows = world.sites.filter(
			func(site): return site.get("story") == origin.id and site.has("hollow")
		)
		var stops: Array = chapter.hollows.map(func(site): return site.id)
		var contact_ids: Array[int] = []
		var missing_mesh := false
		for site in chapter.hollows:
			if not region.library.has(site.hollow):
				missing_mesh = true
				push_error("Missing harvest mesh for " + site.id + " (" + site.hollow + ")")
				failed = true
		if (
			stops.size() != 3
			or not stops.has("byway_" + origin.id)
			or not stops.has("upland_" + origin.id)
			or not stops.has("relic_" + origin.id)
			or missing_mesh
		):
			push_error(origin.id + " missing harvest, branch or chest")
			failed = true
		else:
			var nearby: Array[Vector2] = []
			preload("res://homeland_hollows.gd").new(origin.id).mount(
				region, origin.id, chapter, nearby
			)
			preload("res://homeland_farms.gd").new(origin.id + "-farm").mount(
				region, origin.id, chapter, heights, nearby
			)
			_check_geometry(region, origin.id + " croft", rooms, region.get_node("Croft"))
			var produce := region.find_child("Produce", true, false) as MeshInstance3D
			_check_geometry(region, origin.id + " yield", rooms, produce)
			produce.get_parent().hide()
			if produce.is_visible_in_tree() or not region.get_node("Croft").is_visible_in_tree():
				push_error(origin.id + " farm did not empty after harvest")
				failed = true
			produce.get_parent().show()
			if not produce.is_visible_in_tree():
				push_error(origin.id + " farm did not regrow")
				failed = true
			_check_geometry(region, origin.id + " hollow", rooms, region.get_node("Hollow"))
			for site in chapter.hollows:
				var node: MeshInstance3D = region.harvest[site.id]
				var contact := node.get_node_or_null("GroundContact") as MeshInstance3D
				if not contact or not contact.mesh:
					push_error(site.id + " missing ground contact")
					failed = true
				else:
					contact_ids.append(contact.get_instance_id())
					_check_harvest_contact(site.id, node, contact)
				if (
					not node.mesh
					or absf(node.position.y - region.footing.height(node.position)) > .001
				):
					push_error(site.id + " misses ground")
					failed = true
		chapter.outposts = world.sites.filter(
			func(site): return site.get("story") == origin.id and site.kind == "detour"
		)
		preload("res://homeland_tracks.gd").new(origin.id + "track").weather_paths(
			region, origin.id, chapter
		)
		_check_paving(region, origin.id, "Tracks")
		_check_hearth(region, origin.id, world.sites)
		if origin.id == "sol":
			var hits := cache.hits
			var changed := {"rooms": rooms.duplicate(true), "center": focus}
			changed.rooms.append({"key": "hall", "rect": Rect2(focus + Vector2(29., 38.), Vector2(8., 8.))})
			region.rng.seed = origin.id.hash()
			var revised := LAND.build(region, origin.id, changed, water, [])
			if hits != cache.hits or revised == heights:
				push_error("Reused terrain after moving a building")
				failed = true
		region.free()
		for contact_id in contact_ids:
			if is_instance_id_valid(contact_id):
				push_error(origin.id + " ground contact survived unload")
				failed = true
	if cache.entries.size() != world.origins.size() or cache.bytes() > LAND.RasterCache.LIMIT:
		push_error("Terrain replay exceeded the homeland budget")
		failed = true
	kit.free()
	plants.free()
	scenery.free()
	if contacts != world.origins.size() * 3:
		push_error("Expected two harvests and a cache per hollow")
		failed = true
	print("Checked %d gatherable and cache contacts" % contacts)
	print("Checked %d physical wayside clues" % traces)
	print("Inspected %d paving faces and %d bridge openings" % [paving, apertures])
	print("Inspected %d floor and slope positions in %d homelands" % [tested, world.origins.size()])
	quit(int(failed))


func _check_harvest_contact(id: String, prop: MeshInstance3D, contact: MeshInstance3D) -> void:
	if (
		contact.cast_shadow != GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		or not is_equal_approx(contact.visibility_range_end, prop.visibility_range_end)
	):
		push_error(id + " ground contact has incorrect shadow or range settings")
		failed = true
	contacts += 1
	var shade := contact.material_override as ShaderMaterial
	var shelf: Vector4 = shade.get_shader_parameter("shelf")
	var p := prop.position
	var elevation := clampf(shelf.x * p.x + shelf.y * p.z + shelf.z, 0., shelf.w)
	if absf(elevation - p.y) > .001:
		push_error(id + " contact is on the wrong shelf")
		failed = true
	var texture := shade.get_shader_parameter("footprint") as Texture2D
	if not texture or texture != prop.mesh.get_meta("root_mask"):
		push_error(id + " missing cached footprint")
		failed = true
	if id.begins_with("relic_"):
		var box := prop.mesh.get_aabb()
		if box.size.x > 1.5 or box.size.y < .72 or box.size.y > .9 or absf(box.position.y) > .002:
			push_error(id + " coffer outside the interactable envelope " + str(box))
			failed = true
	for available in [true, false, true]:
		prop.visible = available
		if contact.is_visible_in_tree() != available:
			push_error(id + " ground contact did not follow harvest visibility")
			failed = true


func _check_approach(
	region: Node3D, id: String, focus: Vector2, heights: PackedVector2Array
) -> void:
	var pass_at: Vector2 = VISTAS.PASS[id]
	var bank = region.footing.grade(Vector3(focus.x, 0, focus.y))
	var road: Vector2 = bank.gradient.normalized()
	for side in [-1.25, 0., 1.25]:
		var last := 0.
		for step in range(-23, 24):
			var offset: Vector2 = pass_at + road * step * .25 + road.orthogonal() * side
			var p := offset + focus
			var y: float = bank.height(p)
			_verify(Vector3(offset.x, y - .018, offset.y), heights)
			if y < last - .0001 or y > last + .05:
				push_error("Approach is discontinuous in " + id)
				failed = true
			last = y
			var target := Vector3(p.x, y, p.y)
			var eye := target + Vector3(-4.4, 8.25, 11.65)
			var picked = region.footing.pick(eye, eye.direction_to(target))
			if picked == null or picked.distance_to(target) > .002:
				push_error("Approach cursor missed in " + id)
				failed = true
		if absf(last - bank.rise) > .001:
			push_error("Approach failed to reach crest in " + id)
			failed = true


func _check_vista(region: Node3D, id: String, chapter: Dictionary) -> void:
	var p: Vector2 = chapter.center
	region.footing.dressing = region.footing.grade(Vector3(p.x, 0, p.y))
	var houses: Array[Vector2] = []
	VISTAS.build(region, id, chapter, houses)
	_check_clearance(region, id, chapter.rooms)
	var placed := false
	for key in region.batches:
		if key[0] == id + "Vista":
			placed = true
			var t: Transform3D = region.batches[key][0]
			var position_2d := Vector2(t.origin.x, t.origin.z)
			if (
				region.distance_to_floor(position_2d, chapter.rooms) < 2.24
				or absf(region.footing.height(t.origin) - t.origin.y) > .001
			):
				push_error("Tower overlaps route or misses grade in " + id)
				failed = true
	if not placed:
		push_error("Missing approach landmark in " + id)
		failed = true


func _check_paving(region: Node3D, id: String, kind: String) -> void:
	var paving_node := region.get_node_or_null(kind) as MeshInstance3D
	if not paving_node or not paving_node.mesh or paving_node.mesh.get_surface_count() != 1:
		push_error(id + " missing or split " + kind)
		failed = true
		return
	var mesh: Mesh = paving_node.mesh
	var faces := mesh.get_faces()
	print(id, " ", kind, " ", faces.size() / 3, " triangles")
	paving += faces.size() / 3
	for i in range(0, faces.size(), 3):
		var p: Vector3 = (faces[i] + faces[i + 1] + faces[i + 2]) / 3.
		var delta: float = p.y - region.footing.height(p)
		if delta < -.013 or delta > .013:
			push_error("%s misses slope %s at %s" % [kind, id, p])
			failed = true
			break


func _check_landing_rims(region: Node3D, id: String, rooms: Array) -> void:
	var lane := region.get_node("Crosscuts") as MeshInstance3D
	var vertices := lane.mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX] as PackedVector3Array
	var sides := 20 if id == "fenn" else 6
	for room in rooms:
		if not room.key.begins_with("landing_"):
			continue
		var origin: Vector2 = room.rect.get_center()
		var level := -.011 + .003 * float(room.key.get_slice("_", 1))
		var touches := PackedVector2Array()
		var width := 0.
		for vertex in vertices:
			var radial := Vector2(vertex.x, vertex.z) - origin
			if radial.length() > 1.47 or absf(vertex.y - region.footing.height(vertex) - level) > .0005:
				continue
			var angle := fposmod(radial.angle(), TAU / sides) - PI / sides
			var clearance := radial.length() * cos(angle) - 1.46 * cos(PI / sides)
			if clearance < -.002:
				push_error("%s %s paving intrudes on the landing by %.3f m" % [id, room.key, -clearance])
				failed = true
				break
			if clearance < .002:
				for point in touches:
					width = maxf(width, point.distance_to(radial))
				touches.append(radial)
		print(id, " ", room.key, " rim contact span ", width)
		if width < 2.18:
			push_error("%s %s paving does not meet both sides of the landing" % [id, room.key])
			failed = true


func _check_shell_joint(region: Node3D, rooms: Array) -> void:
	var crossing := Rect2()
	for room in rooms:
		if room.key == "path_7":
			crossing = room.rect
	var edge := crossing.position.x
	var joints := PackedFloat32Array()
	var lane := region.get_node_or_null("Crosscuts") as MeshInstance3D
	if lane and lane.mesh:
		for vertex in lane.mesh.get_faces():
			if absf(vertex.z - crossing.get_center().y) >= 5.98:
				continue
			if absf(vertex.x - edge + .18) < .005:
				joints.append(vertex.z)
			if crossing.has_point(Vector2(vertex.x, vertex.z)):
				push_error("Shell mosaic overlaps the Nursery Shoal crossing")
				failed = true
				return
	joints.sort()
	if joints.is_empty() or joints[-1] - joints[0] < 1.6:
		push_error("Shell mosaic stops short of the Nursery Shoal crossing")
		failed = true


func _check_byways(region: Node3D, id: String) -> void:
	var paths: Array[AABB] = []
	var original := 0
	for key in region.batches:
		if key[0] == REGION.VERGE[id] or key[0] == "Tuft":
			original += region.batches[key].size()
		if key[0].get_slice("@", 0) == TRADES.SPANS[id]:
			for pose: Transform3D in region.batches[key]:
				paths.append(pose * AABB(Vector3(-2.29, 0., -1.5), Vector3(4.58, .5, 3.)))
	TRADES.clear_decks(region, id)
	var retained := 0
	var blocked := 0
	for key in region.batches:
		if key[0] != REGION.VERGE[id] and key[0] != "Tuft":
			continue
		var mesh: Mesh = region.library[key[0]]
		for pose: Transform3D in region.batches[key]:
			retained += 1
			var bounds := pose * mesh.get_aabb()
			for path in paths:
				if path.intersects(bounds):
					blocked += 1
					break
	print("BYWAY ", id, " ", paths.size(), " ", retained, " ", blocked)
	if paths.is_empty() or retained == 0 or retained < original * .8 or blocked:
		push_error(id + " missing road, missing border or obstructed paving")
		failed = true


func _check_spans(region: Node3D, id: String, rooms: Array) -> void:
	var worst := 0.
	var at := Vector3.ZERO
	var spans: Array[Transform3D] = []
	var clearance := INF
	var raised := 0
	var blocked := 0
	for key in region.batches:
		if key[0].get_slice("@", 0) != TRADES.SPANS[id]:
			continue
		for pose: Transform3D in region.batches[key]:
			spans.append(pose)
			for v: Vector3 in region.library[key[0]].get_faces():
				if v.y < .18:
					continue
				raised += 1
				var q := pose * v
				clearance = minf(clearance, absf(v.x) * pose.basis.x.length())
				if region.distance_to_floor(Vector2(q.x, q.z), rooms) < .35:
					blocked += 1
			if id == "sol" and pose.basis.z.length() < .99:
				var ring := Vector2.ZERO
				var lamp := Vector2.ZERO
				for point: Vector3 in region.library[key[0]].get_faces():
					var radius := Vector2(absf(point.x), absf(point.z * pose.basis.z.length()))
					if absf(point.y - .021) < .0001:
						ring = ring.max(radius)
					if point.y > .78:
						lamp = lamp.max(Vector2(absf(radius.x - 2.533 - float(region.library[TRADES.SPANS[id]].get_meta("rail_setback"))), radius.y))
				if ring.x < .21 or absf(ring.x - ring.y) > .02 or (lamp.x > 0. and absf(lamp.x - lamp.y) > .01):
					push_error("Distorted bridge ornaments %s %s" % [ring, lamp])
					failed = true
			for step in range(-24, 25):
				var p := pose * Vector3(0., 0., step / 16.)
				var gap := absf(p.y - region.footing.height(p))
				if gap > worst:
					worst = gap
					at = p
	print(id, " rail offset from center ", clearance, " blocked ", blocked, " / ", raised)
	if blocked or not raised:
		push_error(id + " missing rails or insufficient path clearance")
		failed = true
	if worst > .001:
		push_error("%s bridge misses footing by %.4f at %s" % [id, worst, at])
		failed = true
	for room in rooms:
		if not room.key.begins_with("path_"):
			continue
		var rect: Rect2 = room.rect
		var along := Vector2.RIGHT if rect.size.x > rect.size.y else Vector2.DOWN
		var extent := 1.5 * ceili((maxf(rect.size.x, rect.size.y) - 14.) / 3.)
		var edges: Array[Vector2] = []
		for pose in spans:
			var center := Vector2(pose.origin.x, pose.origin.z)
			if not rect.has_point(center):
				continue
			var half := Vector2(pose.basis.z.x, pose.basis.z.z).length() * 1.5
			var middle := (center - rect.get_center()).dot(along)
			edges.append(Vector2(middle - half, middle + half))
		edges.sort()
		var last := -extent
		for edge in edges:
			if absf(edge.x - last) > .001:
				push_error("%s %s disconnected span at %.3f" % [id, room.key, last])
				failed = true
			last = edge.y
		if absf(last - extent) > .001:
			push_error("%s %s incomplete approach" % [id, room.key])
			failed = true


func _check_booth(region: REGION, id: String, rooms: Array, host: Vector2) -> void:
	var booth := region._outposts._booth(region, id, host)
	var bounds := booth.get_aabb()
	var footprint := Rect2(Vector2(bounds.position.x, bounds.position.z), Vector2(bounds.size.x, bounds.size.z))
	var previous := Vector2.INF
	var clearance := INF
	for room in rooms:
		if not room.key.begins_with("trail_"):
			continue
		var center: Vector2 = room.rect.get_center()
		if center.distance_squared_to(previous) <= 28.:
			for step in 21:
				var sample := previous.lerp(center, step / 20.)
				var local := booth.to_local(Vector3(sample.x, 0., sample.y))
				var point := Vector2(local.x, local.z)
				clearance = minf(clearance, point.distance_to(point.clamp(footprint.position, footprint.end)))
		previous = center
	print(id, " booth ", footprint, " trail clearance ", clearance)
	if not is_finite(clearance) or clearance < .85:
		push_error(id + " booth obstructs the trail")
		failed = true


func _check_lanes(region: Node3D, id: String, chapter: Dictionary, kit: Node) -> void:
	if not chapter.rooms.any(func(r): return r.key.begins_with("cut_")):
		return
	_check_paving(region, id, "Crosscuts")
	if id == "vara":
		var lane := region.get_node("Crosscuts") as MeshInstance3D
		var vertices := lane.mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX] as PackedVector3Array
		var hours := {}
		for v in vertices:
			var offset := Vector2(v.x, v.z) - Vector2(chapter.center)
			if absf(offset.length() - 2.32) < .001:
				hours[floori(fposmod(offset.angle(), TAU) * 24. / TAU)] = true
		if hours.size() != 24:
			push_error("Missing winter dial at the center of the Veiled Court")
			failed = true
	if id in ["fenn", "rook"]:
		_check_landing_rims(region, id, chapter.rooms)
	if id == "fenn":
		_check_shell_joint(region, chapter.rooms)
	var key: String = TRADES.SPANS[id]
	region.library[key] = kit.find_child(key, true, false).mesh
	var roads := TRADES.new()
	for room in chapter.rooms:
		if room.key.begins_with("landing_"):
			_check_trace(region, id, room, chapter.rooms)
		if room.key.begins_with("path_"):
			roads.byway(region, id, room.rect, chapter.rooms)
	_check_spans(region, id, chapter.rooms)
	_check_byways(region, id)
	var base: Array = region.library[key].surface_get_arrays(0)
	for variant: String in region.land_keys:
		if not variant.begins_with(key + "@"):
			continue
		var openings := variant.get_slice("@", 1).to_int()
		var deck: Mesh = region.library[variant]
		var arrays := deck.surface_get_arrays(0)
		if arrays[Mesh.ARRAY_NORMAL] != base[Mesh.ARRAY_NORMAL]:
			push_error("Changed bridge lighting on " + variant)
			failed = true
		if variant.count("@") == 1 and arrays[Mesh.ARRAY_VERTEX] != base[Mesh.ARRAY_VERTEX]:
			push_error("Shortened a full bridge span on " + variant)
			failed = true
		apertures += 1
		for vertex in deck.get_faces():
			if vertex.y > .073 and openings & (1 if vertex.x < 0 else 2):
				push_error("Raised rail on path through " + variant)
				failed = true
				break


# Conservative bounds per triangle, including overhangs and support footings.
# The closest edge must still leave the entire road and side paths walkable.
func _check_clearance(region: Node3D, id: String, rooms: Array) -> void:
	var passage := region.get_node_or_null("Passage")
	if not passage:
		failed = true
		push_error(id + " missing departure passage")
		return
	_check_geometry(region, id + " passage", rooms, passage.get_child(0))


func _check_geometry(region: Node3D, id: String, rooms: Array, model: MeshInstance3D) -> void:
	var points: PackedVector3Array = model.global_transform * model.mesh.get_faces()
	var grade = region.footing.dressing
	var close: Array[Rect2] = []
	var center := Vector2(model.global_position.x, model.global_position.z)
	for room in rooms:
		var r: Rect2 = room.rect
		if r.grow(7.).has_point(center):
			close.append(r.grow(.028))
	for i in range(0, points.size(), 3):
		var bounds := Rect2(Vector2(points[i].x, points[i].z), Vector2.ZERO)
		var clearance := INF
		for j in 3:
			var v := points[i + j]
			var p := Vector2(v.x, v.z)
			clearance = minf(clearance, v.y - grade.height(p))
			bounds = bounds.expand(p)
		if clearance >= 2.42:
			continue
		for r in close:
			if r.intersects(bounds, true):
				push_error("%s obstructed route near %s at height %.2f" % [id, bounds, clearance])
				failed = true
				return
	print(id, " clear (", points.size() / 3, " triangles)")


func _check_trace(region: Node3D, id: String, room: Dictionary, rooms: Array) -> void:
	var label: String = id + " " + room.key
	var model := region.get_node_or_null("Wayside" + room.key.get_slice("_", 1)) as MeshInstance3D
	if not model or not model.mesh:
		push_error("Missing story clue by " + label)
		failed = true
		return
	var bank := Vector2(model.position.x, model.position.z)
	var stop: Vector2 = room.rect.get_center()
	var radial := 0.
	for v in model.mesh.get_faces():
		radial = maxf(radial, Vector2(v.x, v.z).length())
	if region.distance_to_floor(bank, rooms) < radial or bank.distance_to(stop) > 7.5:
		push_error("Inaccessible or obstructing clue by " + label)
		failed = true
	traces += 1


# Wet basins are carved on a one-metre grid. Sample each walkable perimeter
# at a half-metre cadence plus both exact corners, including narrow stairs.
func _verify_edge(
	rect: Rect2, focus: Vector2, footing: RefCounted, heights: PackedVector2Array
) -> void:
	var corners := [
		rect.position,
		Vector2(rect.end.x, rect.position.y),
		rect.end,
		Vector2(rect.position.x, rect.end.y)
	]
	for j in 4:
		var a: Vector2 = corners[j - 1]
		var b: Vector2 = corners[j]
		var n := ceili(a.distance_to(b) * 2.)
		for i in n:
			var p := a.lerp(b, float(i) / n)
			var y: float = footing.height(Vector3(p.x, 0., p.y))
			_verify(Vector3(p.x - focus.x, y - .018, p.y - focus.y), heights)


func _check_blocks(region: REGION, id: String, focus: Vector2, rooms: Array) -> void:
	region._floor_rooms = rooms
	region._floor_focus = focus
	var reference := rooms.duplicate()
	for z in range(-78, 79, 3):
		for x in range(-48, 49, 3):
			var point := focus + Vector2(x + .96, z - .02)
			if region.distance_to_floor(point, rooms) != region.distance_to_floor(point, reference):
				push_error("%s changed scenery clearance at %s" % [id, point])
				failed = true
				return
	region._floor_rows = []
	var patches: Array[LAND.Patch] = []
	for room in rooms:
		patches.append(LAND.Patch.new(room))
	for row in range(0, 155, LAND.BLOCK):
		var blocks := LAND._row_blocks(focus, row, patches)
		for index in blocks.size():
			var col: int = index * LAND.BLOCK
			var nearby: Array[LAND.Patch] = blocks[index]
			for y in [row, mini(row + LAND.BLOCK, 154)]:
				for x in [col, mini(col + LAND.BLOCK, LAND.N - 1)]:
					var p := focus + Vector2(LAND._outer(x - 46), LAND._outer(y - 77, 75))
					var retained := LAND.RIDGE_LIMIT
					var omitted := INF
					for patch in patches:
						var edges := (p - patch.center).abs() - patch.half
						var distance := maxf(edges.x, edges.y)
						if patch in nearby:
							retained = minf(retained, distance)
						else:
							omitted = minf(omitted, distance)
					if omitted < retained or omitted <= LAND.DETAIL_LIMIT:
						push_error("%s lost a terrain patch at %s" % [id, p])
						failed = true
						return


func _check_story_contacts() -> void:
	const SOIL := preload("res://soil_contacts.gd")
	var midpoint := SOIL.SIZE / 2
	var table := Transform3D(Basis(Vector3.UP, PI / 2.), Vector3(.5, 0., .5) / SOIL.DENSITY)
	var bed := SOIL.bake(Vector2.ZERO, {["fennTrace0", 0]: [table]})
	var center := bed.get_pixelv(midpoint).r
	if bed.get_format() != Image.FORMAT_R8 or center < .35 or center > .55:
		push_error("The vial table needs soft shade without a light channel")
		failed = true
	for x in [-2, 2]:
		for y in [-3, 3]:
			if bed.get_pixelv(midpoint + Vector2i(x, y)).r > .18 or bed.get_pixelv(midpoint + Vector2i(y, x)).r < .3:
				push_error("Table shadow missed a rotated foot")
				failed = true


func _check_spill() -> void:
	const SOIL := preload("res://soil_contacts.gd")
	var center := Vector2(-1000., 22.)
	var base := Transform3D(Basis.IDENTITY, Vector3(center.x, 0., center.y))
	var bed := SOIL.bake(center, {["Slate", 0]: [base]})
	if bed.get_format() != Image.FORMAT_R8:
		push_error("An unlit terrain acquired a second texture channel")
		failed = true
	var stamps := {
		["Glowcaps", 0]: [base],
		["Votive", 0]: [base.translated(Vector3.RIGHT * 10.)],
		["Embers", 0]: [base.translated(Vector3.LEFT * 47.)],
	}
	bed = SOIL.bake(center, stamps)
	var unlit := SOIL.bake(center, {["Slate", 0]: [base]})
	if unlit.get_format() != Image.FORMAT_R8 or SOIL.bake(center, stamps).get_data() != bed.get_data():
		push_error("A previous homeland changed the contact map")
		failed = true
	var at := SOIL.SIZE / 2
	var step := Vector2i.RIGHT * int(SOIL.DENSITY)
	if (
		bed.get_format() != Image.FORMAT_RG8
		or bed.get_pixelv(at + step).g >= SOIL.NEUTRAL - .05
		or bed.get_pixelv(at + step * 9).g <= SOIL.NEUTRAL + .05
		or bed.get_pixelv(at).r > .2
		or absf(bed.get_pixelv(at + step * 5).g - SOIL.NEUTRAL) > .005
		or absf(bed.get_pixelv(at - step * 47).g - SOIL.NEUTRAL) > .005
	):
		push_error("Lost signed light, central contact or unlit guard band")
		failed = true


func _check_foundations(kit: Node) -> void:
	const SOIL := preload("res://soil_contacts.gd")
	var pose := Transform3D(Basis(Vector3.UP, .86).scaled(Vector3.ONE * .84), Vector3(4., 0., -3.))
	for biome in REGION.BIOMES.values():
		for kind: String in biome.slice(3, 5):
			if kind in ["Kiln", "Glasshouse", "Dispensary"]:
				continue
			var mesh: Mesh = kit.find_child(kind, true, false).mesh
			var bed := SOIL.bake(Vector2.ZERO, {[kind, 0]: [pose]}, {kind: mesh})
			var samples := SOIL._foundation(kind, mesh)
			if samples.is_empty() or bed.get_format() != Image.FORMAT_R8:
				push_error("Invalid foundation for " + kind)
				failed = true
			for foot in samples:
				var world := pose * foot
				var uv := Vector2(world.x, world.z) * SOIL.DENSITY + Vector2(SOIL.SIZE) * .5
				if bed.get_pixelv(Vector2i(uv.floor())).r > .7:
					push_error("Detached foundation for " + kind)
					failed = true
					break


func _check_thresholds() -> void:
	const SOIL := preload("res://soil_contacts.gd")
	for kind in ["Kiln", "Glasshouse", "Dispensary"]:
		for angle in [0., PI * .5, -PI * .5]:
			var size := .86 if angle else 1.
			var house := Transform3D(Basis(Vector3.UP, angle).scaled(Vector3.ONE * size), Vector3(1., 0., -2.))
			var bed := SOIL.bake(Vector2.ZERO, {[kind, 0]: [house]})
			var front := Vector3(.4, 0., 2.9) if kind == "Kiln" else Vector3(1., 0., 2.85)
			var warm: bool = kind == "Kiln"
			var points := [front, -front, Vector3(0., 0., 2.04 if warm else 2.45), Vector3(0., 0., 6.)]
			var colors: Array[Color] = []
			for p in points:
				var world: Vector3 = house * p
				var uv := Vector2(world.x, world.z) * SOIL.DENSITY + Vector2(SOIL.SIZE) * .5
				colors.append(bed.get_pixelv(Vector2i(uv.floor())))
			var spill := (colors[0].g - SOIL.NEUTRAL) * (1. if warm else -1.)
			if spill < .12 or colors[2].r > .58 or absf(colors[3].g - SOIL.NEUTRAL) > .01 or (warm and colors[1].g > SOIL.NEUTRAL + .01):
				push_error("Misaligned entrance %s at %s" % [kind, angle])
				failed = true


func _check_pearl_and_basalt() -> void:
	const SOIL := preload("res://soil_contacts.gd")
	var shell := Transform3D(Basis(Vector3.UP, PI * .5), Vector3.ZERO)
	var rocks := Transform3D(Basis.IDENTITY, Vector3(10., 0., 0.))
	var spans := {
		["NacreSpan@1", 0]: [shell],
		["KilnSpan@2", 0]: [rocks],
		["KilnSpan@3", 0]: [shell],
		["PilgrimSpan@1@1500", 0]: [shell],
		["PilgrimSpan@2", 0]: [rocks],
		["PilgrimSpan@3", 0]: [shell],
	}
	var cool := SOIL.span_lights(spans, "NacreSpan", .69)
	var warm := SOIL.span_lights(spans, "KilnSpan", .251)
	if (
		cool.size() != 1 or warm.size() != 2
		or not cool[0].origin.is_equal_approx(Vector3(0., .789, -3.252))
		or not warm[0].origin.is_equal_approx(Vector3(6.915, .823, -1.157))
	):
		push_error("A lamp no longer follows its rail or blocks an opening")
		failed = true
	var solar := SOIL.span_lights(spans, "PilgrimSpan", .467)
	if (
		solar.size() != 2
		or not solar[0].origin.is_equal_approx(Vector3(0., 1.086, -3.))
		or not solar[1].origin.is_equal_approx(Vector3(7., 1.086, 0.))
	):
		push_error("Pilgrim lanterns lost their rail setback or blocked a crossing")
		failed = true
		return
	var road := SOIL.bake(Vector2.ZERO, {["PilgrimLamp", 0]: solar})
	var mid := SOIL.SIZE / 2
	var step_z := Vector2i.DOWN * int(SOIL.DENSITY)
	if (
		road.get_pixelv(mid - step_z * 3).r > .5
		or road.get_pixelv(mid - step_z * 2).g <= SOIL.NEUTRAL + .05
		or road.get_pixelv(mid + step_z * 3).r < .99
		or absf(road.get_pixelv(mid + step_z * 3).g - SOIL.NEUTRAL) > .01
	):
		push_error("Pilgrim lantern contact or warm spill missed its rail")
		failed = true
	var rig = SOIL._haze(solar, false)
	var observer := Vector3(0., 0., -2.)
	rig.follow(observer, false, .3)
	var lamp: OmniLight3D = rig.lamps[0]
	if (
		rig.multimesh.instance_count != 2 or not lamp.visible
		or lamp.light_energy <= 0. or lamp.light_color.r <= lamp.light_color.b
	):
		push_error("Pilgrim lanterns lost their halos or warm actor light")
		failed = true
	rig.follow(observer, true, .3)
	if lamp.visible or lamp.light_energy > 0.:
		push_error("Pilgrim light followed the player indoors")
		failed = true
	rig.free()
	var bed := SOIL.bake(Vector2.ZERO, {["Scallop", 0]: [shell], ["Basalt", 0]: [rocks]})
	var at := SOIL.SIZE / 2
	var step := Vector2i.RIGHT * int(SOIL.DENSITY)
	# A quarter turn puts the pearl east of the hinge. The hinge shadow
	# stays centred. Both it and the pillar base still occlude the spill.
	if (
		bed.get_pixelv(at + step).g >= bed.get_pixelv(at - step).g - .04
		or bed.get_pixelv(at + step * 12).g <= SOIL.NEUTRAL + .02
		or bed.get_pixelv(at).r > .2
		or bed.get_pixelv(at + step * 10).r > .2
	):
		push_error("Lost rotated pearl, basalt bounce or contact shadow")
		failed = true


func _check_contacts(id: String, center: Vector2, batches: Dictionary) -> void:
	const SOIL := preload("res://soil_contacts.gd")
	var bed := SOIL.bake(center, batches)
	var size := bed.get_size()
	if bed.get_format() not in [Image.FORMAT_R8, Image.FORMAT_RG8] or not bed.has_mipmaps():
		push_error("Unexpected contact texture format for " + id)
		failed = true
	for x in size.x:
		if bed.get_pixel(x, 0).r != 1. or bed.get_pixel(x, size.y - 1).r != 1.:
			push_error("Contact crosses north or south border for " + id)
			failed = true
			break
	for y in size.y:
		if bed.get_pixel(0, y).r != 1. or bed.get_pixel(size.x - 1, y).r != 1.:
			push_error("Contact crosses east or west border for " + id)
			failed = true
			break
	var hits := 0
	for key in batches:
		if key[0] != REGION.VERGE[id]:
			continue
		for item: Transform3D in batches[key]:
			var delta := Vector2(item.origin.x, item.origin.z) - center
			var uv := Vector2i((delta * SOIL.DENSITY + Vector2(size) * .5).floor())
			if Rect2i(Vector2i.ZERO, size).grow(-22).has_point(uv):
				hits += 1
				if bed.get_pixelv(uv).r > .6:
					push_error("Unshaded plant in %s at %s" % [id, uv])
					failed = true
					return
	if hits == 0:
		push_error("No verge contacts checked for " + id)
		failed = true
	print("%s ground contacts checked: %d (%d bytes)" % [id, hits, bed.get_data_size()])


func _check_clinkers(mesh: Mesh, shore: PackedVector2Array) -> void:
	var bases := LAND.clinker_bases(mesh)
	var placed := 0
	var rejected := 0
	var floating := 0
	for i in 1800:
		var p := Vector2(sin(i * 1.12) * 24., cos(i * 1.37) * 39.)
		if LAND.height_at(p, shore) < -.044:
			continue
		var size := lerpf(.74, 1.32, float(i % 11) / 10.)
		var angle := i * 2.41
		var y := LAND.clinker_height(p, shore, bases, size, angle)
		if not is_finite(y):
			rejected += 1
			continue
		placed += 1
		var transform := Basis(Vector3.UP, angle).scaled(Vector3.ONE * size)
		for base in bases:
			var v := transform * Vector3(base.x, -.018, base.y)
			var depth := LAND.height_at(p + Vector2(v.x, v.z), shore) - (y + v.y)
			if depth < 0. or depth > .032 * size:
				floating += 1
	print("Clinker support ", placed, " seated, ", rejected, " steep, ", floating, " bad contacts")
	if bases.size() < 54 or placed == 0 or rejected == 0 or floating > 0:
		push_error("Clinkers must sit on solid ground across the full cluster")
		failed = true


func _check_bank_filter() -> void:
	var shore := PackedVector2Array()
	var points := PackedVector3Array()
	for row in 3:
		for col in LAND.N:
			var y := -.018 if col < 5 else -.678
			shore.append(Vector2(.37, y))
			points.append(Vector3(col, y, row))
	var left := LAND.N + 4
	var right := left + 1
	var before := shore.duplicate()
	LAND._round_bank(shore, points, PackedInt32Array([left, right]))
	for i in shore.size():
		var expected := -.183 if i == left else -.513 if i == right else before[i].y
		if not is_equal_approx(shore[i].y, expected) or points[i].y != shore[i].y or shore[i].x != before[i].x:
			push_error("Unexpected bank height or path weight at %d" % i)
			failed = true
			return


func _check_shore_extremes() -> void:
	# All 256 arrangements include fully hidden layers, mixed diagonals and
	# the one-millimetre strips just inside and outside both guard bands.
	var levels := [-.310, -.308, -.180, -.178]
	for pattern in 256:
		var shore := PackedVector2Array()
		for i in 4:
			shore.append(Vector2(0., levels[(pattern >> (i * 2)) & 3]))
		_check_cover(
			"bank %d" % pattern, shore, 1, 1,
			LAND._exposed(1, 1, shore, LAND.Layer.LAND),
			LAND._exposed(1, 1, shore, LAND.Layer.WATER)
		)


func _check_cover(
	id: String, heights: PackedVector2Array, w: int, h: int,
	land: PackedInt32Array, water: PackedInt32Array
) -> void:
	var full := LAND._grid(w, h)
	var kept := [land, water]
	var cursor := [0, 0]
	for i in range(0, full.size(), 3):
		var a := heights[full[i]].y
		var b := heights[full[i + 1]].y
		var c := heights[full[i + 2]].y
		var required := [maxf(a, maxf(b, c)) >= -.309, minf(a, minf(b, c)) <= -.179]
		for layer in 2:
			if not required[layer]:
				continue
			for corner in 3:
				var j: int = cursor[layer]
				if j >= kept[layer].size() or kept[layer][j] != full[i + corner]:
					push_error("%s layer %d wrong triangle %d" % [id, layer, i / 3])
					failed = true
					return
				cursor[layer] += 1
	if cursor != [land.size(), water.size()]:
		push_error(id + " surplus bank triangles")
		failed = true
	if w == LAND.N - 1:
		print(id, " exposed ", (land.size() + water.size()) / 3, " of ", 2 * full.size() / 3)


func _check_tiles(id: String, surface: Array, water: bool) -> void:
	# Streaming Performance reshapes the full mesh without changing any
	# triangle or border attributes. Compare even the short final rows.
	var rows: int = surface[Mesh.ARRAY_VERTEX].size() / LAND.N - 1
	var total := 0
	for row in range(0, rows, LAND.TILE):
		for col in range(0, LAND.N - 1, LAND.TILE):
			var w := mini(LAND.TILE, LAND.N - 1 - col)
			var h := mini(LAND.TILE, rows - row)
			var tile := LAND._tile(surface, col, row, w, h)
			var grid := LAND._grid(w, h)
			if water:
				var shore: PackedVector2Array = tile[Mesh.ARRAY_TEX_UV]
				_check_cover(id, shore, w, h,
					LAND._exposed(w, h, shore, LAND.Layer.LAND),
					LAND._exposed(w, h, shore, LAND.Layer.WATER))
			for z in h + 1:
				var start := (row + z) * LAND.N + col
				var local := z * (w + 1)
				for attr in [
					Mesh.ARRAY_VERTEX, Mesh.ARRAY_TEX_UV, Mesh.ARRAY_NORMAL, Mesh.ARRAY_COLOR
				]:
					if (
						tile[attr].slice(local, local + w + 1)
						!= surface[attr].slice(start, start + w + 1)
					):
						push_error("Terrain seam in " + id)
						failed = true
						return
			for i in grid.size():
				var src := ((row + i / (w * 6)) * (LAND.N - 1) + col) * 6 + i % (w * 6)
				var v := grid[i]
				if (
					surface[Mesh.ARRAY_INDEX][src]
					!= (row + v / (w + 1)) * LAND.N + col + v % (w + 1)
				):
					push_error("Terrain split changed in " + id)
					failed = true
					return
			total += grid.size()
	if total != surface[Mesh.ARRAY_INDEX].size():
		push_error("Incomplete Performance terrain for " + id)
		failed = true


func _check_bluffs(
	region: REGION, id: String, chapter: Dictionary, heights: PackedVector2Array
) -> void:
	var meshes: Array[Mesh] = []
	var foundations: Array[Dictionary] = []
	for suffix in ["-low", "-high"]:
		var mesh := SHELVES.PROFILE.new(id + suffix).carve(id, suffix == "-high")
		var feet := {}
		for vertex: Vector3 in mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]:
			if vertex.y < .14:
				feet[vertex] = true
		if feet.is_empty():
			push_error(id + suffix + " missing bluff foundation")
			failed = true
		foundations.append(feet)
		meshes.append(mesh)
	var batches := SHELVES.placements(region, id, chapter, heights, [], PackedVector3Array(), meshes)
	var worst := 0.
	var count := 0
	var buried := 0
	for key: Vector3i in batches:
		for pose: Transform3D in batches[key]:
			var center: Vector2 = Vector2(pose.origin.x, pose.origin.z) - chapter.center
			if (pose * meshes[key.y].get_aabb().end).y < LAND.height_at(center, heights):
				buried += 1
			for foot: Vector3 in foundations[key.y]:
				var p := pose * foot
				var floor_y := LAND.height_at(Vector2(p.x, p.z) - chapter.center, heights)
				worst = maxf(worst, p.y - floor_y)
			count += 1
	if count == 0 or worst > .001 or buried > 0:
		push_error("%s bluffs %d, largest gap %.3f, buried %d" % [id, count, worst, buried])
		failed = true
	print(id, " bluff foundations checked ", count)

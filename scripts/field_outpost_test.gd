extends SceneTree
## Pass shared/field_detours.json, then optionally the exported pack directory.
## The same station and progress checks exercise native and streamed geometry.
const Sign := preload("res://field_sign.gd")
const Stations := preload("res://homeland_outposts.gd")
const Mechanism := preload("res://homeland_apparatus.gd")
var failed := false


class Region:
	extends Node3D
	const BIOMES := preload("res://region.gd").BIOMES
	var footing := preload("res://field_footing.gd").new()
	var library: Dictionary
	var materials := {"Craft": StandardMaterial3D.new(), "Thicket": StandardMaterial3D.new()}

	func prop(key: String, x: float, z: float) -> MeshInstance3D:
		var node := MeshInstance3D.new()
		node.mesh = library.get(key)
		node.position = Vector3(x, 0, z)
		add_child(node)
		return node

	func lamp(_x: float, _z: float, _color: Color, _power: float, _height: float) -> void:
		pass


func check(ok: bool, line: String) -> void:
	if not ok:
		push_error(line)
		failed = true


func inspect(id: String, data: Dictionary, scene: Node) -> void:
	var region := Region.new()
	root.add_child(region)
	for mesh in scene.get_children():
		region.library[str(mesh.name)] = mesh.mesh
	check(region.library.has(id + "Booth"), id + " booth")
	var camera := Camera3D.new()
	region.add_child(camera)
	var stations := Stations.new()
	check(data.stops.size() == 4, id + " outpost count")
	for i in range(1, 4):
		var station := Mechanism.new()
		station.site_id = str(i)
		var spot: Dictionary = data.stops[i]
		var at := Vector2(spot.x, spot.z)
		station.install(region, id, i, at, [])
		stations.apparatus.append(station)
		var base := station.get_parent() as MeshInstance3D
		check(base.mesh != null and station.mesh != null, id + " missing mechanism")
		var shift := Vector2(base.position.x, base.position.z) - at
		check(shift.length() > 1.86, id + " stand too near interaction point")
		station._pose(0.)
		var parked := station.transform
		var marker := Sign.new()
		region.add_child(marker)
		marker.prepare({"x": at.x, "z": at.y})
		var anchor := stations.objective_anchor(station.site_id)
		check(anchor.is_finite() and base.to_local(anchor).y >= base.get_aabb().end.y - .001, id + " anchor below stand")
		var focus := base.to_global(base.get_aabb().get_center())
		var target := camera.get_viewport().get_visible_rect().get_center()
		for angle in [-.9, 0., .84]:
			camera.position = focus + Vector3(0, 4., 7.).rotated(Vector3.UP, angle)
			camera.look_at(focus)
			for touch in [false, true]:
				var areas: Array[Rect2] = []
				marker.show()
				marker.point_to(camera, anchor, touch, areas)
				check(areas.size() == 1 and marker.badge and marker.badge.visible and marker.badge.flip_v, id + " missing station pointer")
				var projected := camera.unproject_position(anchor)
				var pin := camera.unproject_position(marker.click_point())
				check(absf(pin.x - projected.x) < 1. and pin.y < projected.y, id + " pointer misses stand")
				areas.assign([camera.get_viewport().get_visible_rect()])
				marker.point_to(camera, anchor, touch, areas)
				check(not marker.badge.visible and areas.size() == 1, id + " pointer overlaps HUD")
				check(stations.pick(camera, target, [station.site_id], touch) == station.site_id, id + " station miss")
				check(stations.pick(camera, target, [], touch) == "", id + " unavailable station")
				check(stations.pick(camera, Vector2.ZERO, [station.site_id], touch) == "", id + " empty corner")
		if id == "mira":
			check(station.pollen.visible, "missing pollen before collection")
			check(station.get_child_count() == 2, "missing articulated moth wings")
			var wing := station.get_child(0) as MeshInstance3D
			var tip := wing.to_global(wing.get_aabb().get_center())
			camera.position = tip + Vector3(0., 1., 5.)
			camera.look_at(tip)
			for touch in [false, true]:
				check(stations.pick(camera, target, [station.site_id], touch) == station.site_id, "moth wing miss")
			var rest := wing.rotation.z
			station._phase = .06
			station._pose(0.)
			check(absf(wing.rotation.z - rest) > .01, "rigid moth wing")
			check(is_equal_approx(wing.rotation.z, -station.get_child(1).rotation.z), "asymmetric wing beat")
			station.still = true
			station._pose(0.)
			var quiet := station.transform
			var folded := wing.transform
			station._phase = 1.36
			station._pose(0.)
			check(quiet.is_equal_approx(station.transform) and folded.is_equal_approx(wing.transform), "moving moth in still mode")
			check(base.mesh.get_faces().size() < 24000, "garden lily geometry budget")
		if id == "alden":
			var pane := station.shutters.to_global(Vector3(0, 2.89, -.6))
			camera.position = pane + base.global_basis.z * 7.
			camera.look_at(pane)
			check(stations.pick(camera, target, [station.site_id], false) == station.site_id, "shutter miss")
		if id == "alden":
			check(not station.shutters.panes.visible, "unserved oven")
		station._pose(1.)
		if station.vent:
			var wheel := station.vent.wheel
			var grip := wheel.to_global(Vector3(0, 1.28, .648))
			check(stations.objective_anchor(station.site_id).y > grip.y, "vent marker below raised handle")
			for touch in [false, true]:
				check(stations.pick(camera, camera.unproject_position(grip), [station.site_id], touch) == station.site_id, "raised handwheel miss")
		if id == "alden":
			check(station.shutters.panes.visible, "served oven")
		check(station.visible and station.transform.is_finite(), id + " invalid active model")
		check(not parked.is_equal_approx(station.transform), id + " missing state change")
	camera.position = Vector3(0., 200., 0.)
	for mask in [0, 3, 5, 7, 0, 5, 3, 7, 2, 4, 6, 1, 0]:
		stations.refresh({"lit": mask})
		for i in 3:
			var active := bool(mask & (1 << i))
			var station := stations.apparatus[i]
			check(station.engaged == active, id + " wrong signal")
			station.still = true
			station._process(.016)
			if id == "alden":
				check(station.shutters.spill.is_visible_in_tree() == active, "distant bakehouse light")
			if id == "oren":
				check(station.spring.visible == active and station.spring.get_parent() == station.get_parent(), "root spring")
			if id == "mira":
				check(station.moths.visible == active and station.moths.get_parent() == station.get_parent(), "garden pollinators")
				check(station.pollen.visible != active, "pollen did not match saved collection")
			if id == "sol":
				check(station.visible, "missing lantern housing")
				check(station.lamp.spill.visible == active and station.lamp.halo.visible == active and station.lamp.pool.visible == active, "gate illumination")
				check(is_equal_approx(station.lamp.spill.light_energy, 4.6 * float(active)), "gate brightness")
			if id == "kest":
				check(station.ribbon.visible == active and station.ribbon.get_parent() == station, "ribbon attachment")
			if id == "fenn":
				check(station.buoy.get_parent() == station, "buoy detached from cage")
				check(station.buoy.ripple.visible == active, "buoy ripple mismatched signal")
			if id == "brin":
				check(station.mine.get_parent() == station.get_parent(), "detached mechanism")
				check(station.mine.station == i + 1, "incorrect mine mechanism")
			if id == "vara":
				check(station.mirror.get_parent() == station, "mirror detached from axle")
				check(station.mirror.reflected.visible == active, "incorrect reflected light")
				check(is_equal_approx(station.rotation.x, -.14 if active else -2.81), "mirror tilt mismatched signal")
			if id == "rook":
				check(station.vent.get_parent() == station.get_parent(), "vent moves with cap")
				check(station.vent.vapor.visible == active, "vent plume mismatched signal")
				check(station.vent.wheel.get_parent() == station, "detached handwheel")
				check(is_equal_approx(station.position.y, 1.396 if active else .806), "distant vent lift")
	if id in ["kest", "sol"]:
		check_roost(region, stations, data, id == "sol")
	region.free()


func check_roost(region: Region, stations: Stations, data: Dictionary, coastal: bool) -> void:
	var nest := preload("res://survey_roost.gd").new()
	region.add_child(nest)
	stations.roost = nest
	var stops := []
	for i in 4:
		stops.append(data.stops[i].merged({"index": i, "id": str(i)}))
	nest.prepare({"outposts": stops}, region.footing, coastal)
	stations.refresh({"lit": 1})
	check(not nest.visible and not nest.bird, "No roost before survey commitment")
	for i in range(1, 4):
		var state := {"roost": str(i)}
		var site: Vector3 = nest.sites[str(i)].at
		var party := [{"x": site.x, "z": site.z}]
		stations.refresh(state, true, "", party)
		check(nest.visible and nest.position == site and not nest.is_processing(), "Still nest at spare stop")
		check(nest.bird.position.is_equal_approx(nest.bed), "Bird must stand on nest")
		stations.refresh(state, false, "", party)
		nest._process(nest.CIRCUIT * .5)
		check(nest.bird.position.y > 3. and nest.bird.transform.is_finite(), "Bird did not rise")
		nest._process(nest.CIRCUIT * .5)
		stations.refresh(state, false, "", party)
		check(nest.flight == 0. and nest.bird.position.is_equal_approx(nest.bed), "Bird must settle without repeated launches")
		stations.refresh(state, false, "", [{"x": site.x + 40., "z": site.z}])
		check(not nest.visible and not nest.is_processing(), "Distant nest still active")
		stations.refresh({})
		check(not nest.visible and not nest.is_processing(), "Old save retained a nest")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var args := OS.get_cmdline_user_args()
	if args.is_empty():
		args.append(ProjectSettings.globalize_path("res://").path_join("../shared/field_detours.json"))
	var book: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0]))
	check(book.size() == 9, "Expected nine districts")
	if args.size() == 1:
		var library: Node = load("res://assets/region_origins.glb").instantiate()
		for id in book:
			inspect(id, book[id], library)
		library.free()
	else:
		var index: Dictionary = JSON.parse_string(
			FileAccess.get_file_as_string("res://world_index.json")
		)
		for id in book:
			var archive: String = args[1].path_join(index[id].hash + ".zip")
			check(ProjectSettings.load_resource_pack(archive), id + " archive")
			var library: Node = load("res://homelands/" + id + ".scn").instantiate()
			inspect(id, book[id], library)
			library.free()
	if not failed:
		print("9 outposts and 27 reactive apparatuses checked across all eight lighting states")
	quit(1 if failed else 0)

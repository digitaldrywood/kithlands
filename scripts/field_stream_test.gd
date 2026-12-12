extends SceneTree
## Run on an imported project with --headless --script "$PWD/scripts/field_stream_test.gd".

const FloorMap := preload("res://field_footing.gd")
const Sign := preload("res://field_sign.gd")
var failed := false


class World extends Node:
	var sites := {}
	var markers := {}

	func make_marker(site: Dictionary) -> Label3D:
		var marker := Sign.new()
		marker.prepare(site)
		add_child(marker)
		return marker


func _initialize() -> void:
	_run.call_deferred()


func check(ok: bool, issue: String) -> void:
	if not ok:
		failed = true
		push_error(issue)


func _run() -> void:
	var world := World.new()
	root.add_child(world)
	var index := Sign.Index.new()
	for i in 141:
		var site := {"id": str(i), "x": -360 + ((i * 61) % 141) * 5, "z": (i % 3 - 1) * 6}
		world.sites[site.id] = site
		index.add(site)
	for x in [-18.1, -18., -.01, .01, 17.99, 18., -262., 220., 1200., 18.]:
		var center := Vector3(x, 0., 0.)
		index.follow(center, world)
		var ordered := []
		for site in world.sites.values():
			var position := Vector3(site.x, 1.5, site.z)
			if position.distance_to(center) < 17.4:
				check(world.markers.has(site.id), "Missing click or visual candidate " + site.id)
			if world.markers.has(site.id):
				ordered.append(site.id)
		check(ordered == world.markers.keys(), "Changed server label order")
		await process_frame
		check(world.get_child_count() == ordered.size() and ordered.size() < 13, "Stale signs")
	world.free()
	var residents := preload("res://region_residents.gd").new()
	root.add_child(residents)
	residents._person("fenn", Vector3.ZERO, 0, "Warden")
	residents._person("fenn", Vector3.RIGHT, 1, "Trader")
	var first: Dictionary = residents.locals[0]
	var second: Dictionary = residents.locals[1]
	check(first.rig != second.rig and first.template == second.template, "Unshared scene template")
	var reference: WeakRef = weakref(first.template)
	first = {}
	second = {}
	residents.unload("fenn")
	await process_frame
	check(reference.get_ref() == null, "Resident template still pinned after unload")
	residents.free()
	var map := FloorMap.new()
	var eager := FloorMap.new()
	var mesh := PlaneMesh.new()
	mesh.size = Vector2(5.6, 2.75)
	for off in [-8.15, -3.99, 0., 4.02, 8.]:
		var at := Transform3D(Basis(Vector3.RIGHT, .027), Vector3(off, .075, 4.))
		map.place(mesh, at, true)
		eager._rasterize(mesh, at, eager._land)
	var crossing := Transform3D(Basis(Vector3.UP, .41), Vector3(-4., .09, 4.))
	map.place(mesh, crossing, false)
	eager._rasterize(mesh, crossing, eager._town)
	check(map._town.is_empty() and map._land.is_empty(), "Distant bridge already rasterized")
	for x in range(-209, 210):
		for z in range(16, 112):
			var p := Vector3(x / 16., 0., z / 16.)
			if map.sample(p) != eager.sample(p):
				check(false, "Deck interpolation changed at " + str(p))
				break
	check(map._land == eager._land and map._town == eager._town, "Missing deck grid corners")
	map.place(mesh, Transform3D(Basis.IDENTITY, Vector3(40., .075, 1.)), true)
	map.unload()
	check(map.sample(Vector3(40., 0., 1.)) == 0., "Stale unvisited bridge")
	check(map.sample(crossing.origin) > .08, "Permanent crossing disappeared")
	if not failed:
		print("Label order, tile release and 40,224 bridge interpolation checks passed.")
	quit(int(failed))

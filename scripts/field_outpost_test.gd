extends SceneTree
## Pass shared/field_detours.json, then optionally the exported pack directory.
## The same station and progress checks exercise native and streamed geometry.
const Stations := preload("res://homeland_outposts.gd")
const Mechanism := preload("res://homeland_apparatus.gd")
var failed := false


class Region:
	extends Node3D
	const BIOMES := preload("res://region.gd").BIOMES
	var library: Dictionary
	var materials := {"Craft": StandardMaterial3D.new()}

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
	var stations := Stations.new()
	check(data.stops.size() == 4, id + " outpost count")
	for i in range(1, 4):
		var station := Mechanism.new()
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
		station._pose(1.)
		check(station.visible and station.transform.is_finite(), id + " invalid active model")
		check(not parked.is_equal_approx(station.transform), id + " missing state change")
	for mask in [0, 2, 4, 3, 5, 1, 7, 0]:
		stations.refresh({"lit": mask})
		for i in 3:
			check(stations.apparatus[i].engaged == bool(mask & (1 << i)), id + " wrong signal")
	region.free()


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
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
		print("9 outposts and 27 reactive apparatuses checked across 8 progress transitions")
	quit(1 if failed else 0)

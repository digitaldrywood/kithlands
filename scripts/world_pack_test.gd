extends SceneTree
## Verify the exported bytes against the original imported models, without HTTP.
var failed := false


func check(ok: bool, detail: String) -> void:
	if not ok:
		push_error(detail)
		failed = true


func inspect(path: String, originals: Node, used: Dictionary) -> void:
	var template := load(path) as PackedScene
	if not template:
		check(false, "Missing scene " + path)
		return
	var scene := template.instantiate()
	for node in scene.get_children():
		var source := originals.get_node(NodePath(node.name)) as MeshInstance3D
		if not source:
			check(false, "Unexpected model " + str(node.name))
			continue
		check(source.transform.is_equal_approx(node.transform), str(node.name))
		check(node.mesh.get_aabb().is_equal_approx(source.mesh.get_aabb()), str(node.name))
		check(node.mesh.get_surface_count() == source.mesh.get_surface_count(), str(node.name))
		for i in source.mesh.get_surface_count():
			var count: int = node.mesh.surface_get_array_len(i)
			check(count == source.mesh.surface_get_array_len(i), str(node.name))
		used[node.name] = true
	scene.free()


func check_guardian(id: String) -> void:
	var source: Node = load("res://assets/%s.glb" % id).instantiate()
	var packed: Node = load("res://homelands/%s.scn" % id).instantiate()
	for part: MeshInstance3D in source.find_children("*", "MeshInstance3D", true, false):
		var copy := packed.get_node_or_null(source.get_path_to(part)) as MeshInstance3D
		check(copy != null, id + " missing joint " + part.name)
		if not copy:
			continue
		check(copy.transform.is_equal_approx(part.transform), id + " moved pivot " + part.name)
		check(
			copy.mesh.get_aabb().is_equal_approx(part.mesh.get_aabb()),
			id + " altered bounds " + part.name
		)
		check(
			copy.mesh.get_surface_count() == part.mesh.get_surface_count(),
			id + " altered materials " + part.name
		)
	packed.free()
	source.free()


func _initialize() -> void:
	var directory := OS.get_cmdline_user_args()[0]
	var index: Dictionary = JSON.parse_string(
		FileAccess.get_file_as_string("res://world_index.json")
	)
	var originals: Node = load("res://assets/region_origins.glb").instantiate()
	var heritage: Node = load("res://assets/heritage_houses.glb").instantiate()
	var halls: Node = load("res://assets/council_halls.glb").instantiate()
	var delta: Node = load("res://assets/sunwash.glb").instantiate()
	var touched := {}
	inspect("res://assets/origin_base.scn", originals, touched)
	check(index.size() == 11, "Expected nine homelands, frontier and Sunwash")
	for id in index:
		var path := directory.path_join(str(index[id].hash) + ".zip")
		check(FileAccess.get_sha256(path) == index[id].hash, path)
		check(FileAccess.open(path, FileAccess.READ).get_length() == index[id].bytes, path)
		check(ProjectSettings.load_resource_pack(path, false), path)
		inspect("res://homelands/" + id + ".scn", delta if id == "sunwash" else originals, touched)
		if id in ["frontier", "sunwash"]:
			check_guardian("tollkeeper" if id == "frontier" else "lockjaw")
		else:
			inspect("res://homelands/" + id + "_hall.scn", halls, touched)
			inspect("res://homelands/" + id + "_heritage.scn", heritage, touched)
	for kit in [originals, halls, delta, heritage]:
		for part in kit.get_children():
			check(touched.has(part.name), "Unpacked model " + str(part.name))
		kit.free()
	if not failed:
		print(
			"Verified ",
			index.size(),
			" archives and ",
			touched.size(),
			" distinct models + 2 guardian rigs"
		)
	quit(int(failed))

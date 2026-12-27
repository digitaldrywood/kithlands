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


func check_archive_bytes(archive: ZIPReader) -> void:
	var files := archive.get_files()
	for file in files:
		var body := archive.read_file(file)
		check(not body.is_empty(), file)
		var source := FileAccess.get_file_as_bytes("res://" + file)
		if file.ends_with(".import"):
			source = source.get_string_from_utf8().get_slice("[deps]", 0).to_utf8_buffer()
			var remap := ConfigFile.new()
			check(remap.parse(body.get_string_from_utf8()) == OK, file)
			var target: String = remap.get_value("remap", "path", "")
			check(files.has(target.trim_prefix("res://")), "Missing " + target)
		check(body == source, "Altered field asset " + file)


func check_heroes(directory: String) -> void:
	var index: Dictionary = JSON.parse_string(
		FileAccess.get_file_as_string("res://hero_index.json")
	)
	var vale_models := ["mill", "camp", "herbs"]
	for id in ["region", "vale", "ambience"]:
		check(index.has(id), "Missing field archive " + id)
		if not index.has(id):
			continue
		var entry: Dictionary = index[id]
		var path := directory.path_join(str(entry.hash) + ".zip")
		check(FileAccess.get_sha256(path) == entry.hash, path)
		check(FileAccess.open(path, FileAccess.READ).get_length() == entry.bytes, path)
		var field := ZIPReader.new()
		check(field.open(path) == OK, path)
		var files := field.get_files()
		var models := vale_models if id == "vale" else [] if id == "ambience" else [
			"region", "specimens", "hedgerow", "artisan", "menagerie",
			"buried", "region_vault", "verge", "crop", "plot"
		]
		var surfaces := ["pelt", "fleece", "lithic", "sward", "strandline", "leaflets", "oak", "cleft", "moraine", "millrace", "swell"] if id == "region" else []
		var tracks := ["river", "grove", "reef", "cavern", "caldera", "drizzle", "wind", "night"] if id == "ambience" else []
		var scenes := ["valley_tiles"] if id == "vale" else [] if id == "ambience" else ["origin_base", "tailor_civic"]
		var expected := 2 * (models.size() + surfaces.size() + tracks.size()) + scenes.size()
		if id == "region":
			for sound in DirAccess.get_files_at("res://audio/sfx"):
				if sound.ends_with(".wav") and sound not in ["tap.wav", "detent.wav", "page.wav"]:
					check(files.has("audio/sfx/" + sound + ".import"), "Missing sound " + sound)
					expected += 2
			for sheet in ["patrols", "quarry", "regalia"]:
				check(files.has("portraits/%s.webp" % sheet), "Missing portraits " + sheet)
				expected += 1
			check(not files.has("assets/valley_tiles.scn"), "Vale terrain in common archive")
			for model in vale_models:
				check(not files.has("assets/%s.glb.import" % model), "Vale model in common archive " + model)
		for model in models:
			check(files.has("assets/%s.glb.import" % model), "Missing field model " + model)
		for surface in surfaces:
			check(files.has("surfaces/%s.png.import" % surface), "Missing texture " + surface)
		for track in tracks:
			check(files.has("audio/%s.ogg.import" % track), "Missing sound " + track)
		for scene in scenes:
			check(files.has("assets/%s.scn" % scene), "Missing scene " + scene)
		check(files.size() == expected, "Unexpected field archive entries in " + id)
		check_archive_bytes(field)
		field.close()
		index.erase(id)
		print("Verified ", files.size(), " ", id, " entries byte for byte")
	check(index.has("talent_art"), "Missing talent artwork")
	if index.has("talent_art"):
		var entry: Dictionary = index.talent_art
		var path := directory.path_join(str(entry.hash) + ".zip")
		check(FileAccess.get_sha256(path) == entry.hash, path)
		check(FileAccess.open(path, FileAccess.READ).get_length() == entry.bytes, path)
		var art := ZIPReader.new()
		check(art.open(path) == OK, path)
		check(art.get_files().size() == 2, path)
		for sheet in ["talents", "talent_icons"]:
			var file := "gallery/%s.webp" % sheet
			var preview := Image.new()
			var original := Image.new()
			check(original.load_webp_from_buffer(art.read_file(file)) == OK, file)
			check(preview.load_webp_from_buffer(FileAccess.get_file_as_bytes("res://" + file + ".preview")) == OK, file)
			check(preview.get_size() * 4 == original.get_size(), file)
		check_archive_bytes(art)
		art.close()
		index.erase("talent_art")
	check(index.has("specimen_art"), "Missing specimen artwork")
	if index.has("specimen_art"):
		var entry: Dictionary = index.specimen_art
		var path := directory.path_join(str(entry.hash) + ".zip")
		check(FileAccess.get_sha256(path) == entry.hash, path)
		check(FileAccess.open(path, FileAccess.READ).get_length() == entry.bytes, path)
		var art := ZIPReader.new()
		check(art.open(path) == OK, path)
		var files := art.get_files()
		var samples := [
			"apiary", "apple", "barrow", "blossom", "crossing", "crystal", "fern", "iron",
			"jetty", "marsh", "millrace", "mint", "moss", "redcap", "silver", "well"
		]
		check(files.size() == samples.size() * 2, "Unexpected specimen archive entries")
		for sample in samples:
			check(files.has("specimens/%s.webp.import" % sample), "Missing specimen " + sample)
		check_archive_bytes(art)
		art.close()
		index.erase("specimen_art")
	var mounts := index.keys().filter(func(id): return id.begins_with("mount_"))
	check(mounts.size() == 9, "Expected nine mount rigs")
	const Packs := preload("res://world_packs.gd")
	for rig in Packs.ENCOUNTER_RIGS:
		check(index.has(rig), "Missing encounter rig " + rig)
	for library in Packs.REGALIA:
		check(index.has(library), "Missing regalia " + library)
	check(index.has("alden"), "Missing Vale hero rig")
	check(index.size() - mounts.size() == 9 + Packs.ENCOUNTER_RIGS.size() + Packs.REGALIA.size(), "Unexpected number of hero or encounter packs")
	for id in index:
		var path := directory.path_join(str(index[id].hash) + ".zip")
		check(FileAccess.get_sha256(path) == index[id].hash, path)
		check(FileAccess.open(path, FileAccess.READ).get_length() == index[id].bytes, path)
		var archive := ZIPReader.new()
		check(archive.open(path) == OK, path)
		var remap := "assets/%s.glb.import" % ("hero" if id == "alden" else id)
		var files := archive.get_files()
		check(files.has(remap), "Missing hero or mount " + id)
		var textures := {"oren": "bark", "mount_drake": "plumage"}
		var expected := 4 if textures.has(id) else 2
		if id != "alden" and id not in mounts and id not in Packs.ENCOUNTER_RIGS and id not in Packs.REGALIA:
			for prefix in ["tailor_", "tailor_civic_"]:
				check(files.has("assets/%s%s.scn" % [prefix, id]), "Missing " + prefix + id)
				expected += 1
		if textures.has(id):
			check(files.has("surfaces/%s.png.import" % textures[id]), "Missing coat for " + id)
		check(files.size() == expected, "Unexpected dependency: " + id)
		check_archive_bytes(archive)
		archive.close()
	print("Verified ", index.size(), " imported hero, encounter and mount scenes byte for byte")


func check_houses() -> void:
	var halls: Node = load("res://assets/council_halls.glb").instantiate()
	var heritage: Node = load("res://assets/heritage_houses.glb").instantiate()
	var used := {}
	for id in ["alden", "rook", "mira", "brin", "kest", "fenn", "vara", "oren", "sol"]:
		for suffix in ["hall", "heritage"]:
			var path := "res://homelands/%s_%s.scn" % [id, suffix]
			var source := halls if suffix == "hall" else heritage
			check(ResourceLoader.get_dependencies(path).is_empty(), "External dependency " + path)
			var touched := {}
			inspect(path, source, touched)
			check(touched.size() == (7 if suffix == "hall" else 11), "Section count " + path)
			for section: String in touched:
				check(section == "Floor" or section.begins_with(id), "Misplaced " + section)
			used.merge(touched)
	for kit in [halls, heritage]:
		for part in kit.get_children():
			check(used.has(part.name), "Unpacked section " + str(part.name))
		kit.free()
	if not failed:
		print("Verified 18 native settlement scenes, ", used.size(), " distinct sections")


func check_homeland_changes() -> void:
	var region := preload("res://region.gd").new()
	region.add_child(region.residents)
	root.add_child(region)
	var village := region.KIT.instantiate()
	var lodge: Mesh = village.get_node("Lodge").mesh
	region.library.Lodge = lodge
	var gates := preload("res://homeland_trades.gd").GATES
	for id in gates:
		region._load_kit(id)
		check(region.library.has(gates[id]), "Missing entrance for " + id)
		check(region.library.get("Lodge") == lodge, "Timber lodge replaced on entry to " + id)
		region._load_kit("")
		check(not region.library.has(gates[id]), "Entrance retained after leaving " + id)
		check(region.library.get("Lodge") == lodge, "Timber lodge lost on exit from " + id)
	village.free()
	region.free()


func _initialize() -> void:
	_run.call_deferred()


func _run() -> void:
	if OS.get_cmdline_user_args() == PackedStringArray(["--native-houses"]):
		check_houses()
		quit(int(failed))
		return
	var directory := OS.get_cmdline_user_args()[0]
	var index: Dictionary = JSON.parse_string(
		FileAccess.get_file_as_string("res://world_index.json")
	)
	index.erase("score")
	if FileAccess.file_exists("res://hero_index.json"):
		var args := OS.get_cmdline_user_args()
		check_heroes(args[1] if args.size() > 1 else directory)
	var originals: Node = load("res://assets/region_origins.glb").instantiate()
	var machines: Node = load("res://assets/frontier_salvage.glb").instantiate()
	for part in machines.get_children():
		check(not originals.has_node(NodePath(part.name)), "Duplicate machinery " + str(part.name))
		part.owner = null
		part.reparent(originals, false)
	machines.free()
	for source in ["region", "region_vault", "verge", "specimens"]:
		var base: Node = load("res://assets/" + source + ".glb").instantiate()
		for part in base.find_children("*", "MeshInstance3D", true, false):
			check(not originals.has_node(NodePath(part.name)), source + " model shadowed by homeland " + str(part.name))
		base.free()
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
	check_homeland_changes()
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

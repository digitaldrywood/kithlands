extends SceneTree
## Run only against the disposable export copy. Source GLBs remain intact.
const COMMON := "Seedbed Irrigated Squash Sapling Moon Flax Sunroot Sage Planks Lilies Reeds"
const GROUPS := {
	"alden": "Weirhouse FamilyWheel Watch Ropewalk Capstan Pollard TowSpan",
	"rook": "Kiln Cinder Coal KilnTorch MotherTree Basalt Embers BlastPortal SapTap Caldera KilnSpan",
	"mira":
	(
		"Springhouse Bower Botanist Rosewood RainPorch RainChimes ChalkBeds GardenRun "
		+ "miraMidnight miraDawn"
	),
	"brin":
	(
		"Foundry Council Azurite Lift QuarryPortal AbsentSeat CopperSeam CopperRail "
		+ "brinHoist brinCage brinBrake brinLever"
	),
	"kest": "Ranger Roost Eyrie WingGate Mews Windfall ScoutTrail",
	"fenn":
	(
		"Glasshouse Dispensary Kelp Coral Fan Scallop Starfish "
		+ "ConchPortal PearlBed Atoll NacreSpan"
	),
	"vara": "IceCourt Clocktower Frost Silverleaf Scriptorium WinterLoom IceFloe RuneRoad",
	"oren": "Nesthouse Heartwood Skiff Glowcaps RootPortal HeartSpring Elder RootSpan",
	"sol": "Sanctuary Belltower Candles Vespers Votive SunkArch PilgrimSpan",
	"frontier":
	(
		"Glasshouse Stilthouse Kiln Watch Bower Foundry Nesthouse Ranger Sanctuary Coral Fan Kelp "
		+ "Scallop Skiff Rosewood Glowcaps Basalt Azurite Cinder Frost Silverleaf Starfish Embers Candles SunkenWinch SlagSluice"
	)
}
const GUARDIANS := {"frontier": ["tollkeeper", "crownwater"], "sunwash": ["lockjaw"]}
const SALVAGE := "res://assets/frontier_salvage.glb"
const SUNWASH := "res://assets/sunwash.glb"
const ORIGINS := "res://assets/region_origins.glb"
const HERITAGE := "res://assets/heritage_houses.glb"
const HALLS := "res://assets/council_halls.glb"
const BASE := "res://assets/origin_base.scn"
# ZIP permissions 0644 and 2000-01-01 UTC. Never put the build clock in a cache key.
const ARCHIVE_MODE := 420
const ARCHIVE_DATE := 946684800
var output: String
var cache: String
var failed := false


func check(valid: bool, problem: String) -> void:
	if not valid:
		push_error(problem)
		failed = true


# These packs contain standalone meshes, no inherited scenes or scripted
# node references. Use local numbering in place of random editor IDs so
# an unchanged homeland keeps its cache key after rebuilding another.
func _stable_ids(scene: PackedScene) -> void:
	scene.resource_scene_unique_id = "Land"
	var data: Dictionary = scene._bundled
	if data.has("node_ids") and data.get("id_paths", []).is_empty():
		data.node_ids = PackedInt32Array(range(1, data.node_count + 1))
		scene._bundled = data
	var tag := 0
	for resource in data.variants:
		if resource is ArrayMesh:
			tag += 1
			resource.resource_scene_unique_id = "Mesh_%d" % tag
			if resource.shadow_mesh:
				resource.shadow_mesh.resource_scene_unique_id = "Depth_%d" % tag
			for i in resource.get_surface_count():
				var mat: Material = resource.surface_get_material(i)
				if mat:
					mat.resource_scene_unique_id = "Mat_%d_%d" % [tag, i]


func assemble(source: Node, keys: PackedStringArray, destination: String) -> void:
	var bundle := Node3D.new()
	bundle.name = "Assembly"
	for key in keys:
		var original := source.get_node(key) as MeshInstance3D
		if not original:
			check(false, "Missing mesh " + key)
			continue
		var part := MeshInstance3D.new()
		part.name = key
		part.transform = original.transform
		part.mesh = original.mesh.duplicate_deep(Resource.DEEP_DUPLICATE_ALL)
		bundle.add_child(part)
		part.owner = bundle
	var scene := PackedScene.new()
	check(scene.pack(bundle) == OK, "Scene assembly failed " + destination)
	_stable_ids(scene)
	var flags := ResourceSaver.FLAG_COMPRESS | ResourceSaver.FLAG_OMIT_EDITOR_PROPERTIES
	check(ResourceSaver.save(scene, destination, flags) == OK, destination)
	check(ResourceLoader.get_dependencies(destination).is_empty(), "External mesh " + destination)
	bundle.free()


# Keep the imported hierarchy, including all relative joint pivots. Sever
# GLB subresource references before the browser excludes the original.
func _assemble_guardian(id: String) -> void:
	var root: Node = load("res://assets/%s.glb" % id).instantiate()
	root.scene_file_path = ""
	for part: MeshInstance3D in root.find_children("*", "MeshInstance3D", true, false):
		part.mesh = part.mesh.duplicate_deep(Resource.DEEP_DUPLICATE_ALL)
	var scene := PackedScene.new()
	check(scene.pack(root) == OK, "Guardian rig " + id)
	var destination := cache + id + ".scn"
	_stable_ids(scene)
	var flags := ResourceSaver.FLAG_COMPRESS | ResourceSaver.FLAG_OMIT_EDITOR_PROPERTIES
	check(ResourceSaver.save(scene, destination, flags) == OK, destination)
	check(ResourceLoader.get_dependencies(destination).is_empty(), "External guardian " + id)
	root.free()


func _houses(id: String, heritage: Node, halls: Node, folder: String) -> void:
	var furniture := PackedStringArray(["Floor"])
	for name: String in ["Carpet", "Door", "Rear", "Left", "Right", "Roof"]:
		furniture.append(id + name)
	var legacy := PackedStringArray()
	for name: String in [
		"Deck",
		"Entry",
		"Gallery",
		"West",
		"East",
		"Canopy",
		"Relics",
		"Mechanism",
		"Signal0",
		"Signal1",
		"Signal2"
	]:
		legacy.append(id + name)
	assemble(heritage, legacy, folder + id + "_heritage.scn")
	assemble(halls, furniture, folder + id + "_hall.scn")


# Native staging can read the individual scenes directly from disk or PCK.
# Only split the two settlement libraries. No browser pack or atlas changes.
func _native_houses() -> void:
	var folder := ProjectSettings.globalize_path("res://homelands/")
	check(DirAccess.make_dir_recursive_absolute(folder) == OK, folder)
	var heritage: Node = load(HERITAGE).instantiate()
	var halls: Node = load(HALLS).instantiate()
	for id: String in GROUPS:
		if not GUARDIANS.has(id):
			_houses(id, heritage, halls, folder)
	heritage.free()
	halls.free()


func build() -> Dictionary:
	var origin: Node = load(ORIGINS).instantiate()
	var machines: Node = load(SALVAGE).instantiate()
	for part in machines.get_children():
		part.owner = null
		part.reparent(origin, false)
	machines.free()
	var heritage: Node = load(HERITAGE).instantiate()
	var halls: Node = load(HALLS).instantiate()
	var delta: Node = load(SUNWASH).instantiate()
	var groups := GROUPS.duplicate()
	var names := PackedStringArray()
	for part in delta.get_children():
		names.append(part.name)
	groups.sunwash = " ".join(names)
	var seen := COMMON.split(" ")
	assemble(origin, seen, cache + "origin_base.scn")
	var index := {}
	for id: String in groups:
		var keys: PackedStringArray = groups[id].split(" ")
		if id == "frontier":
			for prop in origin.get_children():
				if str(prop.name).begins_with("Road"):
					keys.append(prop.name)
		var parts := [id]
		if GUARDIANS.has(id):
			for guardian: String in GUARDIANS[id]:
				_assemble_guardian(guardian)
				parts.append(guardian)
		else:
			for prop in origin.get_children():
				if str(prop.name).begins_with(id + "Trace") or prop.name in [id + "Hearth", id + "Pointer"]:
					keys.append(prop.name)
			for suffix in [
				"Court",
				"Inlay",
				"Assembly",
				"Cot",
				"Counter",
				"Motion",
				"Vista",
				"Post",
				"Booth",
				"Yard",
				"Signal"
			]:
				keys.append(id + suffix)
			_houses(id, heritage, halls, cache)
			parts.append(id + "_heritage")
			parts.append(id + "_hall")
		seen.append_array(keys)
		assemble(delta if id == "sunwash" else origin, keys, cache + id + ".scn")
		var zip := ZIPPacker.new()
		var filename := cache + id + ".zip"
		check(zip.open(filename) == OK, filename)
		for part: String in parts:
			var path := part + ".scn"
			check(zip.start_file("homelands/" + path, ARCHIVE_MODE, ARCHIVE_DATE) == OK, path)
			check(zip.write_file(FileAccess.get_file_as_bytes(cache + path)) == OK, path)
			check(zip.close_file() == OK, path)
		check(zip.close() == OK, filename)
		var hash_key := FileAccess.get_sha256(filename)
		var dest := output + hash_key + ".zip"
		check(DirAccess.copy_absolute(filename, dest) == OK, dest)
		var size := FileAccess.open(dest, FileAccess.READ).get_length()
		index[id] = {"hash": hash_key, "bytes": size}
		print("Pack ", id, " ", size, " bytes")
	for item in origin.get_children():
		check(str(item.name) in seen, "Unassigned region mesh " + str(item.name))
	origin.free()
	halls.free()
	heritage.free()
	delta.free()
	return index


# Keep the opening movement in the base game. Remaining layers load
# together so combat changes never wait for individual instruments.
func _score() -> Dictionary:
	var zip := ZIPPacker.new()
	var path := cache + "score.zip"
	check(zip.open(path) == OK, path)
	for name_id in preload("res://field_score.gd").PARTS.slice(1):
		var file: String = name_id + ".ogg"
		var data := FileAccess.get_file_as_bytes("res://audio/" + file)
		check(not data.is_empty(), file)
		check(zip.start_file(file, ARCHIVE_MODE, ARCHIVE_DATE) == OK, file)
		check(zip.write_file(data) == OK, file)
		check(zip.close_file() == OK, file)
	check(zip.close() == OK, path)
	var hash_key := FileAccess.get_sha256(path)
	var dest := output + hash_key + ".zip"
	check(DirAccess.copy_absolute(path, dest) == OK, dest)
	var size := FileAccess.open(dest, FileAccess.READ).get_length()
	print("Pack score ", size, " bytes")
	return {"hash": hash_key, "bytes": size}


func valid(index: Dictionary) -> bool:
	if not FileAccess.file_exists(cache + "origin_base.scn") or index.size() != GROUPS.size() + 1:
		return false
	for group in index.values():
		var path: String = output + group.hash + ".zip"
		if not FileAccess.file_exists(path) or FileAccess.get_sha256(path) != group.hash:
			return false
	return true


func _initialize() -> void:
	if OS.get_cmdline_user_args() == PackedStringArray(["--native-houses"]):
		_native_houses()
		quit(int(failed))
		return
	for sheet in ["talents", "talent_icons"]:
		var path := "res://gallery/%s.webp" % sheet
		var image := Image.new()
		if image.load_webp_from_buffer(FileAccess.get_file_as_bytes(path)) != OK:
			push_error("Cannot read " + path)
			quit(1)
			return
		image.resize(image.get_width() >> 2, image.get_height() >> 2, Image.INTERPOLATE_LANCZOS)
		var preview := FileAccess.open(path + ".preview", FileAccess.WRITE)
		check(preview != null and preview.store_buffer(image.save_webp_to_buffer(true, .77)), path)
	var root_dir := OS.get_cmdline_user_args()[0]
	cache = root_dir + "/mesh_cache/"
	# Keep the raw cache private when Python publishes compact archives.
	output = cache + "raw/" if "--compact" in OS.get_cmdline_user_args() else root_dir + "/web/packs/"
	DirAccess.make_dir_recursive_absolute(output)
	DirAccess.make_dir_recursive_absolute(cache)
	var signature := (
		str(Engine.get_version_info()) + FileAccess.get_sha256(get_script().resource_path)
	)
	var sources := [ORIGINS, HALLS, SUNWASH, HERITAGE, SALVAGE]
	for group in GUARDIANS.values():
		for id: String in group:
			sources.append("res://assets/%s.glb" % id)
	for path: String in sources:
		signature += FileAccess.get_sha256(path) + FileAccess.get_sha256(path + ".import")
	var marker := cache + "build.json"
	var previous: Dictionary = {}
	if FileAccess.file_exists(marker):
		var state = JSON.parse_string(FileAccess.get_file_as_string(marker))
		if state is Dictionary and state.get("signature", "") == signature:
			previous = state.get("index", {})
	if not valid(previous):
		previous = build()
		if failed:
			quit(1)
			return
		FileAccess.open(marker, FileAccess.WRITE).store_string(
			JSON.stringify({"signature": signature, "index": previous})
		)
	check(
		(
			DirAccess.copy_absolute(cache + "origin_base.scn", ProjectSettings.globalize_path(BASE))
			== OK
		),
		BASE
	)
	# JSON.parse_string decodes sizes as floats. A cache hit must generate
	# the same index bytes as a fresh export or the entire PCK hash changes.
	for entry in previous.values():
		entry.bytes = int(entry.bytes)
	var index_file := FileAccess.open("res://world_index.json", FileAccess.WRITE)
	previous.score = _score()
	index_file.store_string(JSON.stringify(previous))
	quit(int(failed))

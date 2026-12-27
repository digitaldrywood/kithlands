extends SceneTree
## Load a release PCK with --main-pack. Optionally pass the web packs
## directory after -- to include all nine streamed character rigs.

const ENEMIES := [
	"archivist", "bat", "boss", "goblin", "kiln_newt", "menagerie",
	"reef_mantis", "river_crowns", "sentinels", "slime", "sovereigns", "wolf"
]
const TAILORS := ["brin", "fenn", "kest", "mira", "oren", "rook", "sol", "vara"]

var failures := 0


func _check(ok: bool, detail: String) -> void:
	if not ok:
		push_error(detail)
		failures += 1


func _initialize() -> void:
	var deferred := PackedStringArray(["assets/mill.glb", "assets/camp.glb", "assets/herbs.glb"])
	for tile_name in ["oak", "cleft", "moraine", "millrace", "swell", "sward", "pelt"]:
		deferred.append("surfaces/" + tile_name + ".png")
	for track in ["river", "grove", "reef", "cavern", "caldera", "drizzle", "wind", "night"]:
		deferred.append("audio/" + track + ".ogg")
	var args := OS.get_cmdline_user_args()
	var split := FileAccess.file_exists("res://assets/tailor_body.scn")
	if FileAccess.file_exists("res://hero_index.json"):
		if args.is_empty():
			push_error("Supply the matching browser packs directory")
			quit(1)
			return
		var index: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://hero_index.json"))
		_check(index.has("alden"), "Missing Vale hero archive")
		for finish in ["cloth", "leather", "steel", "locks", "skin"]:
			_check(ResourceLoader.exists("res://assets/hero_Handworked %s.png" % finish), "Missing shared finish " + finish)
		if split:
			for source in ["wardrobe", "career_mantles", "civic"]:
				_check(not ResourceLoader.exists("res://assets/%s.glb" % source), "Still in core " + source)
			_check(not FileAccess.file_exists("res://assets/tailor_civic.scn"), "Shared civic fittings in core")
			for id in TAILORS:
				_check(index.has(id), "Missing hero " + id)
				_check(not FileAccess.file_exists("res://assets/tailor_%s.scn" % id), "Fittings in core " + id)
				_check(not FileAccess.file_exists("res://assets/tailor_civic_%s.scn" % id), "Civic fittings in core " + id)
		_check(index.has("region") and index.has("vale"), "Missing common or Vale archive")
		if index.has("region"):
			var entry := load("res://expedition.gd") as Script
			_check(entry != null and entry.can_instantiate(), "Cannot start before loading the region")
			_check(not ResourceLoader.has_cached("res://region_residents.gd"), "Residents loaded before region pack")
			for file in deferred:
				_check(not ResourceLoader.exists("res://" + file), "Still in core " + file)
			for enemy in ENEMIES:
				_check(not ResourceLoader.exists("res://assets/" + enemy + ".glb"), "Still in core " + enemy)
			for file in [
				"assets/region.glb.import", "assets/valley_tiles.scn",
				"surfaces/sward.png.import", "surfaces/strandline.png.import"
			]:
				_check(not FileAccess.file_exists("res://" + file), "Still in core " + file)
		for sheet in ["talents", "talent_icons"]:
			var file := "res://gallery/%s.webp" % sheet
			_check(not FileAccess.file_exists(file) and FileAccess.file_exists(file + ".preview"), "Expected preview only for " + sheet)
		var packs := index.keys()
		if packs.has("alden"):
			packs.erase("alden")
			packs.append("alden")
		if packs.has("vale"):
			packs.erase("vale")
			packs.append("vale")
		for id in packs:
			if id.begins_with("mount_"):
				_check(not FileAccess.file_exists("res://assets/%s.glb.import" % id), "Still in core " + id)
			var archive := args[0].path_join(str(index[id].hash) + ".zip")
			_check(FileAccess.get_sha256(archive) == index[id].hash, archive)
			if id == "alden":
				_check(not ResourceLoader.exists("res://assets/hero.glb"), "Vale rig mounted early")
				for origin in ["fenn", "rook"]:
					_check(load("res://assets/%s.glb" % origin) is PackedScene, "Requires Vale rig " + origin)
			if id == "vale":
				var vale := ZIPReader.new()
				_check(vale.open(archive) == OK, archive)
				for file in vale.get_files():
					_check(not FileAccess.file_exists("res://" + file), "Vale asset already mounted " + file)
				vale.close()
				_check(ResourceLoader.exists("res://assets/region.glb"), "Common field missing before Vale")
				var region := load("res://region.gd") as Script
				_check(region != null and region.can_instantiate(), "Cannot load region before Vale")
			if split and id in TAILORS:
				_check(not FileAccess.file_exists("res://assets/tailor_civic_%s.scn" % id), "Civic fittings mounted early " + id)
			_check(ProjectSettings.load_resource_pack(archive, false), "Cannot mount " + id)
			if id == "alden":
				_check(ResourceLoader.exists("res://assets/hero.glb"), "Missing Vale rig after mount")
			if split and id in TAILORS:
				_check(FileAccess.file_exists("res://assets/tailor_%s.scn" % id), "Missing fittings for " + id)
				_check(FileAccess.file_exists("res://assets/tailor_civic_%s.scn" % id), "Missing civic fittings for " + id)
			if split and id == "region":
				_check(FileAccess.file_exists("res://assets/tailor_civic.scn"), "Missing shared civic fittings")
	for file in deferred:
		var asset := load("res://" + file)
		_check(asset != null, "Missing field asset " + file)
		if file.ends_with(".ogg"):
			_check(asset is AudioStream and asset.get_length() > 0, "Empty audio " + file)
	for tile_name in ["sward", "swell", "cleft", "pelt"]:
		var detail := load("res://surfaces/%s.png" % tile_name) as Texture2D
		var side := 384 if tile_name in ["sward", "swell"] else 320
		_check(detail != null and detail.get_size() == Vector2(side, side), "Missing detail " + tile_name)
		if detail:
			var levels := detail.get_image()
			if levels.is_compressed():
				_check(levels.decompress() == OK, "Cannot decode " + tile_name)
			_check(levels.has_mipmaps() and levels.detect_alpha() == Image.ALPHA_BLEND, "Lost detail mipmaps or masks for " + tile_name)
	for region in ["region", "frontier", "wilderness"]:
		var script := load("res://" + region + ".gd") as Script
		_check(script != null and script.can_instantiate(), "Cannot load " + region)
	var tile := load("res://surfaces/strandline.png") as Texture2D
	_check(tile != null and tile.get_size() == Vector2(512, 512), "Missing fragment tile")
	if tile:
		var pixels := tile.get_image()
		_check(pixels.has_mipmaps() and pixels.detect_alpha() == Image.ALPHA_BLEND, "Lost fragment mipmaps or coverage")
	var files := PackedStringArray(["res://assets/valley_tiles.scn"])
	for file in DirAccess.get_files_at("res://assets"):
		if file.ends_with(".glb.import"):
			files.append("res://assets/" + file.trim_suffix(".import"))
	if split:
		var wardrobe = load("res://field_costume.gd")
		wardrobe.fit_origin("hero")
		_check(wardrobe.shapes.size() == 14 and wardrobe.caps.size() == 12, "Incorrect shared wardrobe")
		for id in TAILORS:
			wardrobe.fit_origin(id)
		_check(wardrobe.shapes.size() == 26 and wardrobe.caps.size() == 21, "Incomplete wardrobe")
		for id in ["body", "caps", "civic"] + TAILORS:
			files.append("res://assets/tailor_%s.scn" % id)
		for id in TAILORS:
			files.append("res://assets/tailor_civic_%s.scn" % id)
	else:
		_check(files.has("res://assets/wardrobe.glb"), "Missing wardrobe")
	for id in ["hero", "fenn", "rook", "mill", "region"] + ENEMIES:
		_check(files.has("res://assets/" + id + ".glb"), "Missing " + id)
	var start := Time.get_ticks_msec()
	var surfaces := 0
	for file in files:
		var scene := load(file) as PackedScene
		_check(scene != null, "Cannot decode " + file)
		if not scene:
			continue
		var model := scene.instantiate()
		var parts := model.find_children("*", "MeshInstance3D", true, false)
		_check(not parts.is_empty(), "Empty model " + file)
		var triangles := 0
		var wheel_tracks := 0
		var shoulders := 0
		for part: MeshInstance3D in parts:
			if part.mesh == null:
				_check(false, "Missing mesh in " + file)
				continue
			for i in part.mesh.get_surface_count():
				_check(part.mesh.surface_get_array_len(i) > 0, "Empty surface in " + file)
				if file.ends_with("valley_tiles.scn"):
					var colors: PackedColorArray = part.mesh.surface_get_arrays(i)[Mesh.ARRAY_COLOR]
					for tint in colors:
						if tint.a >= .22 and tint.a <= .31:
							wheel_tracks += 1
						elif tint.a >= .71 and tint.a <= .92:
							shoulders += 1
				triangles += part.mesh.surface_get_array_index_len(i) / 3
				surfaces += 1
		if file.ends_with("valley_tiles.scn"):
			_check(parts.size() == 64 and triangles == 201600, "Valley geometry changed")
			_check(wheel_tracks > 500 and shoulders > 500, "Lost Vale road distances")
			print("Vale samples in ruts ", wheel_tracks, " and verges ", shoulders)
		model.free()
	print("Decoded ", files.size(), " scenes, ", surfaces, " surfaces in ",
		Time.get_ticks_msec() - start, " ms. Failures ", failures)
	quit(int(failures > 0))

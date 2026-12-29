extends CanvasLayer
## Request only the landscape reached by an authoritative expedition snapshot.
## Native builds and ordinary editor exports have all meshes on disk.
const ACTOR_RADIUS := 26.
const RELEASE_RADIUS := 35.
const ENCOUNTER_RIGS := ["archivist", "bat", "boss", "goblin", "kiln_newt", "reef_mantis", "slime", "wolf"]
const REGALIA := ["sovereigns", "sentinels", "river_crowns"]
const HIDE_KIT := preload("res://field_hide.gd")
const TERRAIN_TILE := 20
const VALE_APPROACH := 230.
const INDEX := "res://world_index.json"
const CACHE := "user://landscapes/"
var index: Dictionary = {}
var pending: Dictionary = {}
var key := ""
var request: HTTPRequest
var message: Label
var retry: Button
var bar: ProgressBar
var started := 0
var game
var heroes := preload("res://hero_packs.gd").new()
var assembling := {}
var backdrop: TextureRect
var heading: Label
var loading_land := false
var land_failed := false
var shade: ColorRect
var summon: Label
var calling := false
var populations := {}
var scouted := {}


func _ready() -> void:
	add_child(heroes)
	hide()
	set_process(false)
	if not OS.has_feature("web") or not FileAccess.file_exists(INDEX):
		return
	index = JSON.parse_string(FileAccess.get_file_as_string(INDEX))
	game = get_parent()
	request = HTTPRequest.new()
	message = Label.new()
	bar = ProgressBar.new()
	retry = Button.new()
	layer = 120  # Keep party controls and arrival overlays behind the retry button.
	add_child(request)
	request.timeout = 35
	request.download_chunk_size = 512 * 1024
	request.request_completed.connect(_downloaded)
	backdrop = TextureRect.new()
	backdrop.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	backdrop.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
	backdrop.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	add_child(backdrop)
	shade = ColorRect.new()
	shade.color = Color("07111bbd")
	shade.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	add_child(shade)
	heading = Label.new()
	heading.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	heading.add_theme_font_override("font", preload("res://type/Cinzel.ttf"))
	heading.add_theme_font_size_override("font_size", 44)
	heading.add_theme_color_override("font_color", Color("ffe6b3"))
	heading.set_anchors_and_offsets_preset(Control.PRESET_CENTER)
	heading.grow_horizontal = Control.GROW_DIRECTION_BOTH
	heading.position.y -= 127
	shade.add_child(heading)
	var center := CenterContainer.new()
	center.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	shade.add_child(center)
	var panel := VBoxContainer.new()
	panel.custom_minimum_size.x = 440
	panel.add_theme_constant_override("separation", 18)
	center.add_child(panel)
	message.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	message.add_theme_color_override("font_color", Color("f5d598"))
	message.add_theme_font_size_override("font_size", 19)
	panel.add_child(message)
	bar.show_percentage = false
	bar.custom_minimum_size.y = 12
	bar.add_theme_stylebox_override("background", _frame("0b191c", "977c51"))
	bar.add_theme_stylebox_override("fill", _frame("56b8a3", "b1edd4"))
	panel.add_child(bar)
	retry.text = "Try again"
	retry.custom_minimum_size = Vector2(230, 54)
	retry.size_flags_horizontal = Control.SIZE_SHRINK_CENTER
	retry.add_theme_font_size_override("font_size", 21)
	retry.add_theme_stylebox_override("normal", _frame("133e3e", "b69c68"))
	retry.add_theme_stylebox_override("hover", _frame("21605a", "ffe0a1"))
	retry.add_theme_stylebox_override("focus", _frame("00000000", "ffe0a1"))
	retry.pressed.connect(_retry)
	panel.add_child(retry)
	summon = Label.new()
	summon.hide()
	summon.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	summon.add_theme_color_override("font_color", Color("ffe6b3"))
	summon.add_theme_font_size_override("font_size", 18)
	var plate := _frame("0b191cf0", "977c51")
	plate.content_margin_left = 14
	plate.content_margin_right = 14
	plate.content_margin_top = 7
	plate.content_margin_bottom = 7
	summon.add_theme_stylebox_override("normal", plate)
	add_child(summon)
	summon.set_anchors_and_offsets_preset(Control.PRESET_CENTER_TOP)
	summon.grow_horizontal = Control.GROW_DIRECTION_BOTH
	summon.position.y = 70
	DirAccess.make_dir_recursive_absolute(ProjectSettings.globalize_path(CACHE))
	var current := index.values().map(func(entry): return entry.hash + ".zip")
	for file in DirAccess.get_files_at(CACHE):
		if file.ends_with(".zip") and file not in current:
			DirAccess.remove_absolute(ProjectSettings.globalize_path(CACHE + file))


func _frame(fill: String, edge: String) -> StyleBoxFlat:
	var style := StyleBoxFlat.new()
	style.bg_color = Color(fill)
	style.border_color = Color(edge)
	style.set_border_width_all(2)
	style.set_corner_radius_all(5)
	return style


# The Far Roads and Confluence share latitudes. Match the rectangles used
# by frontier.follow and wilderness.follow before selecting resident rigs.
static func inside(at: Dictionary, area: Dictionary) -> bool:
	var extent := Vector2(area.w, area.d)
	var bounds := Rect2(Vector2(area.x, area.z) - extent / 2, extent)
	return bounds.has_point(Vector2(at.x, at.z))


static func sunwash_entry(area: Dictionary) -> float:
	var edge: float = area.z - area.d * .5
	return (floorf(edge / TERRAIN_TILE) - 1) * TERRAIN_TILE


func _region(at: Dictionary, map: Dictionary) -> String:
	if at.x < -150:
		for land in map.get("origins", []):
			if absf(land.x - at.x) < 48:
				return land.id
	elif map.has("wilderness") and inside(at, map.wilderness):
		# Saves can load directly inside the delta. Mount its shared kit first.
		if (
			map.has("sunwash")
			and at.z >= sunwash_entry(map.sunwash) - 2.0
			and FileAccess.file_exists("res://homelands/frontier.scn")
		):
			return "sunwash"
		return "frontier"
	elif map.has("frontier") and inside(at, map.frontier):
		return "frontier"
	return ""


func _retry() -> void:
	assembling.clear()
	land_failed = false
	_resume(pending)


func _assemble(id: String) -> void:
	if not heroes.ensure(id, _joined):
		assembling[id] = true


func _joined(id: String, success: bool) -> void:
	if not assembling.has(id):
		return
	if success:
		assembling.erase(id)
		if id == "region" and not assembling.is_empty():
			_stage_arrival(pending)
	else:
		assembling[id] = false
	_check_ready()


# Wait for all callbacks before retry, including any siblings of a failed request.
func _check_ready() -> void:
	if loading_land or true in assembling.values():
		set_process(true)
		return
	set_process(false)
	if calling:
		if assembling.is_empty() and not land_failed:
			_resume(pending)
			return
		summon.hide()
		shade.show()
		heading.text = "Mount"
		show()
	if land_failed or not assembling.is_empty():
		bar.hide()
		message.text = (
			"Could not load your mount." if calling else
			"The landscape could not be loaded."
			if land_failed or assembling.has("region") or assembling.has("vale") else "Could not load the company."
		)
		retry.show()
		retry.grab_focus()
		# The retry control must remain reachable on a failed first load.
		game.link.reveal()
	else:
		message.text = "Preparing the landscape…"
		bar.value = bar.max_value
		var frame := pending
		await RenderingServer.frame_post_draw
		if frame.is_empty() or not is_same(frame, pending):
			return
		if _first_ferry(frame):
			await game.prepare_ferry(frame)
		if is_same(frame, pending):
			_resume(frame)


func _first_ferry(frame: Dictionary) -> bool:
	return (
		key == "frontier" and game.booted and not game.frontier
		and game.world.has("wilderness") and inside(frame.party[int(frame.leader)], game.world.wilderness)
	)


func _resume(frame: Dictionary) -> void:
	hide()
	if calling:
		calling = false
		summon.hide()
		shade.show()
	if backdrop:
		backdrop.texture = null
	game.link.set_process(true)
	pending = {}
	game.receive(frame)


static func roadside_rigs(map: Dictionary) -> Array:
	var needed := {}
	var circles: Dictionary = map.get("almanac", {}).get("circles", {})
	for site in map.get("sites", []):
		if not site.get("wild") or site.get("delta"):
			continue
		if site.get("race"):
			needed[site.race] = true
		if site.get("kind") == "rest":
			var district: String = site.id.trim_suffix("_camp")
			if circles.has(district):
				needed[circles[district].race] = true
	return needed.keys()


func town_rigs(at: Dictionary, map: Dictionary) -> Array:
	var district := "confluence"
	if map.has("wilderness") and inside(at, map.wilderness):
		district = "roads"
		if map.has("sunwash") and at.z >= sunwash_entry(map.sunwash) - 2.0:
			district = "delta"
	if not populations.has(district):
		var rigs := {}
		if district == "confluence":
			for land in map.origins:
				rigs[land.id] = true
		else:
			for id in roadside_rigs(map):
				rigs[id] = true
			if district == "delta":
				for resident in map.sunwash.residents:
					rigs[resident.race] = true
		populations[district] = rigs.keys()
	return populations[district]


func _encounter(at: Dictionary, entity: Dictionary, contract := "") -> void:
	var distance := Vector2(entity.x - at.x, entity.z - at.z).length_squared()
	if distance > 48. * 48.:
		return
	var model: String = entity.get("model", entity.kind)
	if model in ENCOUNTER_RIGS:
		_scout(model, distance, ACTOR_RADIUS)
	if model in HIDE_KIT.NATIVE_FAUNA:
		return
	var id: String = entity.get("id", "")
	var contracted := not contract.is_empty() and id.begins_with("origin_" + contract + "_")
	var identity := HIDE_KIT.coat_identity(id, entity.kind, not contracted and HIDE_KIT.homeland(id))
	var livery: String = "" if model in ["lockjaw", "tollkeeper"] else entity.get("livery", "")
	var library := HIDE_KIT.regalia(identity, livery)
	if not library.is_empty():
		_scout(library, distance, RELEASE_RADIUS)


func _scout(pack: String, distance_squared: float, radius: float) -> void:
	if not heroes.missing.has(pack):
		return
	if distance_squared <= radius * radius:
		_assemble(pack)
	elif not scouted.has(pack):
		scouted[pack] = true
		heroes.ensure(pack, _joined)


func _missing_encounters() -> bool:
	for pack in ENCOUNTER_RIGS + REGALIA:
		if heroes.missing.has(pack):
			return true
	return false


static func _vale_residents(x: float, map: Dictionary, data: Dictionary) -> bool:
	if x >= -VALE_APPROACH or map.get("vault", []).is_empty() or data.get("river_crowd", false):
		return true
	var quests = data.get("quests")
	return quests != null and quests.any(func(row): return row.id == "mine" and row.get("done", false))


func waiting(data: Dictionary, world: Dictionary) -> bool:
	if index.is_empty():
		return false
	var at: Dictionary = data.party[int(data.leader)]
	var map: Dictionary = data.get("world", world)
	key = _region(at, map)
	# A homeland uses the local hero rig for its inhabitants. Reserve
	# locker snapshots arrive only when they actually need a 3D preview.
	if not heroes.missing.is_empty():
		# The same verified archive loader handles the shared terrain and
		# the individual hero packs. The creator never needs the terrain.
		_assemble("region")
		if _missing_encounters():
			var contract: String = data.get("contract_id", "")
			for enemy in data.get("enemies", []):
				_encounter(at, enemy, contract)
			if data.get("envoy", {}):
				_encounter(at, data.envoy)
		if heroes.missing.has("alden") and _vale_residents(at.x, map, data):
			_assemble("alden")
		if absf(at.x) <= VALE_APPROACH:
			_assemble("vale")
		var ride: Dictionary = data.get("mount", {})
		if ride.get("riding", false):
			_assemble("mount_" + ride.model)
		# The Confluence and Far Roads instantiate their full town populations
		# when first entered. A cold save can have none of their rigs mounted.
		if key in ["frontier", "sunwash"]:
			for id in town_rigs(at, map):
				_assemble(id)
		else:
			_assemble(key)
		for member in data.party:
			_assemble(member.hero_id)
		for row in data.get("roster", []):
			if row.has("locker"):
				_assemble(row.id)
	# Rig and landscape archives have independent hashes. Start both before
	# yielding, then release the authoritative snapshot exactly once.
	var needs_land := index.has(key) and not FileAccess.file_exists("res://homelands/" + key + ".scn")
	if needs_land:
		started = Time.get_ticks_msec()
		if _mount():
			print("Landscape ", key, " cache ", Time.get_ticks_msec() - started, " ms")
			needs_land = false
			if key == "frontier" and assembling.is_empty():
				return waiting(data, world)
	if not needs_land and assembling.is_empty() and not _first_ferry(data):
		return false
	pending = data
	game.link.set_process(false)
	if not needs_land and assembling.size() == 1 and str(assembling.keys()[0]).begins_with("mount_") and game.booted and not game.founding:
		calling = true
		started = Time.get_ticks_msec()
		shade.hide()
		summon.text = "Calling %s…" % data.mount.name
		retry.hide()
		_check_ready()
		return true
	var total := int(index[key].bytes) if needs_land else 0
	for id in assembling:
		total += int(heroes.missing[id].bytes)
	bar.max_value = maxi(1, total)
	bar.value = 0
	bar.show()
	var portrait := "res://gallery/%s.webp" % key
	backdrop.texture = load(portrait if ResourceLoader.exists(portrait) else "res://gallery/alden.webp")
	heading.text = data.get("story", {}).get("name", "") if key in index else ""
	if key == "frontier":
		heading.text = "The Outer Lands"
	elif key == "sunwash":
		heading.text = "Sunwash"
	if heading.text.is_empty():
		heading.text = "Kithlands"
	message.text = "Preparing the trail  ·  %.1f MB" % (total / 1000000.0)
	retry.hide()
	show()
	if needs_land:
		loading_land = true
		_download()
	else:
		_check_ready()
		if not assembling.has("region"):
			_stage_arrival(data)
	return true


func _stage_arrival(frame: Dictionary) -> void:
	if key in ["frontier", "sunwash"] or game.booted or game.founding or not frame.has("world"):
		return
	if assembling.has("alden") and frame.world.get("vault", []).is_empty():
		return
	# Let HTTPRequest dispatch Fetch before synchronous scene construction.
	# A cache hit, a failed response or leaving the tree cancels this work.
	message.text = "Preparing the landscape…" if key else "Preparing the valley and company…"
	await get_tree().create_timer(0.1).timeout
	if is_same(pending, frame) and not land_failed and not assembling.is_empty() and not false in assembling.values():
		game.prepare_world(pending.world)


func _file() -> String:
	return CACHE + index[key].hash + ".zip"


func _mount() -> bool:
	var file := _file()
	if not FileAccess.file_exists(file) or FileAccess.get_sha256(file) != index[key].hash:
		return false
	if not ProjectSettings.load_resource_pack(file, false):
		return false
	return FileAccess.file_exists("res://homelands/" + key + ".scn")


func _download() -> void:
	started = Time.get_ticks_msec()
	var origin := str(JavaScriptBridge.get_interface("window").location.origin)
	request.body_size_limit = int(index[key].bytes)
	if request.request(origin + "/packs/" + index[key].hash + ".zip") != OK:
		_failed()
	else:
		set_process(true)


func _process(_delta: float) -> void:
	if calling:
		if not visible and Time.get_ticks_msec() - started >= 350:
			summon.show()
			show()
		return
	var remaining := 0
	if loading_land:
		remaining += maxi(0, int(index[key].bytes) - request.get_downloaded_bytes())
	for id in assembling:
		if heroes.requests.has(id):
			remaining += maxi(0, int(heroes.missing[id].bytes) - heroes.requests[id].get_downloaded_bytes())
		elif heroes.missing.has(id):
			remaining += int(heroes.missing[id].bytes)
	# A request can reset its byte count before the completion signal.
	# Reserve the last percent until every archive has passed verification.
	bar.value = maxf(bar.value, minf(bar.max_value * 0.99, bar.max_value - remaining))


func _downloaded(
	result: int, status: int, _headers: PackedStringArray, body: PackedByteArray
) -> void:
	set_process(false)
	if (
		result != HTTPRequest.RESULT_SUCCESS
		or status != 200
		or body.size() != int(index[key].bytes)
	):
		push_warning(
			"Landscape transfer %s HTTP %d received %d bytes" % [result, status, body.size()]
		)
		_failed()
		return
	var file := FileAccess.open(_file(), FileAccess.WRITE)
	if not file:
		push_warning("Cannot open landscape cache %d" % FileAccess.get_open_error())
		_failed()
		return
	file.store_buffer(body)
	file.close()
	if not _mount():
		push_warning(
			"Cannot mount landscape %s, received %s" % [key, FileAccess.get_sha256(_file())]
		)
		_failed()
		return
	print("Landscape ", key, " download ", Time.get_ticks_msec() - started, " ms")
	loading_land = false
	_check_ready()


func _failed() -> void:
	loading_land = false
	land_failed = true
	_check_ready()

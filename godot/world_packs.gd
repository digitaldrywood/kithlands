extends CanvasLayer
## Request only the landscape reached by an authoritative expedition snapshot.
## Native builds and ordinary editor exports have all meshes on disk.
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
var roads: Array = []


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
	layer = 80
	add_child(request)
	request.timeout = 35
	request.request_completed.connect(_downloaded)
	var shade := ColorRect.new()
	shade.color = Color("07111bf6")
	shade.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	add_child(shade)
	var center := CenterContainer.new()
	center.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	shade.add_child(center)
	var panel := VBoxContainer.new()
	panel.custom_minimum_size.x = 340
	panel.add_theme_constant_override("separation", 18)
	center.add_child(panel)
	message.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	message.add_theme_color_override("font_color", Color("f5d598"))
	message.add_theme_font_size_override("font_size", 19)
	panel.add_child(message)
	bar.show_percentage = false
	bar.custom_minimum_size.y = 6
	panel.add_child(bar)
	retry.text = "Try again"
	retry.pressed.connect(_retry)
	panel.add_child(retry)
	DirAccess.make_dir_recursive_absolute(ProjectSettings.globalize_path(CACHE))
	var current := index.values().map(func(entry): return entry.hash + ".zip")
	for file in DirAccess.get_files_at(CACHE):
		if file.ends_with(".zip") and file not in current:
			DirAccess.remove_absolute(ProjectSettings.globalize_path(CACHE + file))


func _region(at: Dictionary, map: Dictionary) -> String:
	if at.x < -150:
		for land in map.get("origins", []):
			if absf(land.x - at.x) < 48:
				return land.id
	elif map.has("wilderness") and absf(at.z - map.wilderness.z) < map.wilderness.d / 2:
		# Saves can load directly inside the delta. Mount its shared kit first.
		if (
			map.has("sunwash")
			and at.z >= map.sunwash.z - map.sunwash.d / 2 - 18
			and FileAccess.file_exists("res://homelands/frontier.scn")
		):
			return "sunwash"
		return "frontier"
	elif map.has("frontier"):
		var bounds: Dictionary = map.frontier
		if absf(at.x - bounds.x) < bounds.w / 2 and absf(at.z - bounds.z) < bounds.d / 2:
			return "frontier"
	return ""


func _retry() -> void:
	if assembling.is_empty():
		_download()
	else:
		var frame := pending
		assembling.clear()
		_resume(frame)


func _assemble(id: String) -> void:
	if not heroes.ensure(id, _joined):
		assembling[id] = true


func _joined(id: String, success: bool) -> void:
	if not assembling.has(id):
		return
	if not success:
		message.text = "Could not load the company."
		retry.show()
		return
	assembling.erase(id)
	bar.value += 1
	if assembling.is_empty():
		_resume(pending)


func _resume(frame: Dictionary) -> void:
	hide()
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


func waiting(data: Dictionary, world: Dictionary) -> bool:
	if index.is_empty():
		return false
	var at: Dictionary = data.party[int(data.leader)]
	var map: Dictionary = data.get("world", world)
	key = _region(at, map)
	# A homeland uses the local hero rig for its inhabitants. Reserve
	# locker snapshots arrive only when they actually need a 3D preview.
	if not heroes.missing.is_empty():
		# The Confluence and Far Roads instantiate their full town populations
		# when first entered. A cold save can have none of their rigs mounted.
		if (
			key == "frontier"
			and map.has("wilderness")
			and absf(at.z - map.wilderness.z) < map.wilderness.d / 2
		):
			if roads.is_empty():
				roads = roadside_rigs(map)
			for id in roads:
				_assemble(id)
		elif key in ["frontier", "sunwash"]:
			for id in heroes.missing.keys():
				_assemble(id)
		else:
			_assemble(key)
		for member in data.party:
			_assemble(member.hero_id)
		for row in data.get("roster", []):
			if row.has("locker"):
				_assemble(row.id)
		if not assembling.is_empty():
			pending = data
			game.link.set_process(false)
			retry.hide()
			message.text = "Gathering the company…"
			bar.max_value = assembling.size()
			bar.value = 0
			show()
			return true
	if not index.has(key) or FileAccess.file_exists("res://homelands/" + key + ".scn"):
		return false
	started = Time.get_ticks_msec()
	if _mount():
		print("Landscape ", key, " cache ", Time.get_ticks_msec() - started, " ms")
		return waiting(data, world) if key == "frontier" else false
	# Don't send additional movement or discard an event while awaiting a pack.
	pending = data
	game.link.set_process(false)
	show()
	_download()
	return true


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
	retry.hide()
	started = Time.get_ticks_msec()
	bar.value = 0
	bar.max_value = index[key].bytes
	var title: String = pending.get("story", {}).get("name", "")
	if key == "frontier":
		title = "Loading the outer lands"
	if key == "sunwash":
		title = "Following the river to Sunwash"
	if title.is_empty():
		title = "Opening the trail"
	message.text = "%s  ·  %d KB" % [title, ceili(bar.max_value / 1000)]
	var origin := str(JavaScriptBridge.get_interface("window").location.origin)
	request.body_size_limit = int(index[key].bytes)
	if request.request(origin + "/packs/" + index[key].hash + ".zip") != OK:
		_failed()
	else:
		set_process(true)


func _process(_delta: float) -> void:
	bar.value = request.get_downloaded_bytes()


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
	_resume(pending)


func _failed() -> void:
	message.text = "The landscape could not be loaded."
	retry.show()

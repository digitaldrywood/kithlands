extends Node
## One request per hero or shared field archive. The gallery, portraits and field all
## use the original import path so the mounted scene stays shared.
const INDEX := "res://hero_index.json"
const CACHE := "user://hero_packs/"
var missing: Dictionary = {}
var requests := {}
var listeners: Dictionary = {}


func _ready() -> void:
	if not OS.has_feature("web") or not FileAccess.file_exists(INDEX):
		return
	add_to_group("hero_packs")
	missing = JSON.parse_string(FileAccess.get_file_as_string(INDEX))
	DirAccess.make_dir_recursive_absolute(ProjectSettings.globalize_path(CACHE))
	var keep := missing.values().map(func(item): return item.hash + ".zip")
	for file in DirAccess.get_files_at(CACHE):
		if file.ends_with(".zip") and file not in keep:
			DirAccess.remove_absolute(ProjectSettings.globalize_path(CACHE + file))
	for id in missing.keys():
		if FileAccess.file_exists(_scene(id)):
			missing.erase(id)


func _scene(id: String) -> String:
	if id == "alden":
		return "res://assets/hero.glb.import"
	if id == "ambience":
		return "res://audio/river.ogg.import"
	if id == "vale":
		return "res://assets/valley_tiles.scn"
	if id == "specimen_art":
		return "res://specimens/mint.webp.import"
	if id == "talent_art":
		return "res://gallery/talent_icons.webp"
	return "res://assets/%s.glb.import" % id


func _file(id: String) -> String:
	return CACHE + missing[id].hash + ".zip"


func _mount(id: String) -> bool:
	var path := _file(id)
	if not FileAccess.file_exists(path) or FileAccess.get_sha256(path) != missing[id].hash:
		return false
	if (
		not ProjectSettings.load_resource_pack(path, false)
		or not FileAccess.file_exists(_scene(id))
	):
		return false
	missing.erase(id)
	return true


## True means available synchronously. Otherwise the caller receives
## exactly one completion, including network failure or an invalid body.
func ensure(id: String, done: Callable) -> bool:
	if not missing.has(id):
		return true
	if listeners.has(id):
		if not done in listeners[id]:
			listeners[id].append(done)
		return false
	if _mount(id):
		return true
	listeners[id] = [done]
	var request := HTTPRequest.new()
	requests[id] = request
	add_child(request)
	request.timeout = maxf(35.0, 10.0 + float(missing[id].bytes) / 250000.0)
	request.download_chunk_size = 2 * 1024 * 1024 if id == "region" else 512 * 1024
	request.body_size_limit = int(missing[id].bytes)
	request.request_completed.connect(_received.bind(id, request))
	var origin := str(JavaScriptBridge.get_interface("window").location.origin)
	if request.request(origin + "/packs/" + missing[id].hash + ".zip") != OK:
		_complete.call_deferred(id, request, false)
	return false


func _received(
	result: int,
	status: int,
	_headers: PackedStringArray,
	body: PackedByteArray,
	id: String,
	request: HTTPRequest
) -> void:
	var success := false
	if (
		result == HTTPRequest.RESULT_SUCCESS
		and status == 200
		and body.size() == int(missing[id].bytes)
	):
		var file := FileAccess.open(_file(id), FileAccess.WRITE)
		if file:
			file.store_buffer(body)
			file.close()
			success = _mount(id)
	_complete(id, request, success)


func _complete(id: String, request: HTTPRequest, success: bool) -> void:
	requests.erase(id)
	request.queue_free()
	var waiting: Array = listeners[id]
	listeners.erase(id)
	for done: Callable in waiting:
		if done.is_valid():
			done.call(id, success)

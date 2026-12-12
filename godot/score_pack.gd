extends HTTPRequest
## Optional background transfer. Keep the opening movement on failure.
const CACHE := "user://landscapes/"
var entry: Dictionary
var pending := false
var retry_at := 0
var attempts := 0


func _ready() -> void:
	timeout = 30
	body_size_limit = int(entry.bytes)
	accept_gzip = false
	request_completed.connect(_received)


func fetch() -> void:
	if pending or Time.get_ticks_msec() < retry_at:
		return
	pending = true
	if _read_cache():
		return
	var origin := str(JavaScriptBridge.get_interface("window").location.origin)
	if request(origin + "/packs/" + entry.hash + ".zip") != OK:
		_retry()


func _path() -> String:
	return CACHE + entry.hash + ".zip"


func _received(result: int, status: int, _headers: PackedStringArray, body: PackedByteArray):
	if result == RESULT_SUCCESS and status == 200 and body.size() == int(entry.bytes):
		var file := FileAccess.open(_path(), FileAccess.WRITE)
		if file:
			file.store_buffer(body)
			file.close()
			if _read_cache():
				return
	_retry()


func _retry() -> void:
	pending = false
	attempts += 1
	retry_at = Time.get_ticks_msec() + mini(60000, 3000 << mini(5, attempts - 1))
	if attempts == 1:
		push_warning("Music transfer interrupted. Continuing the opening theme.")


func _read_cache() -> bool:
	var path := _path()
	if not FileAccess.file_exists(path) or FileAccess.get_sha256(path) != entry.hash:
		return false
	var zip := ZIPReader.new()
	if zip.open(path) != OK:
		return false
	var parts := {}
	for name_id in get_parent().PARTS.slice(1):
		var part := AudioStreamOggVorbis.load_from_buffer(zip.read_file(name_id + ".ogg"))
		if not part:
			zip.close()
			return false
		parts[name_id] = part
	zip.close()
	get_parent().start_score(parts)
	print("Expedition music ready • ", parts.size() + 1, " layers")
	queue_free()
	return true

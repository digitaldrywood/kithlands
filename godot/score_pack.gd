extends HTTPRequest
## Optional background transfer. Keep the opening movement on failure.
const CACHE := "user://landscapes/"
var entry: Dictionary
var pending := false
var retry_at := 0
var attempts := 0
var started := 0


func _ready() -> void:
	timeout = 30
	download_chunk_size = 512 * 1024
	body_size_limit = int(entry.bytes)
	accept_gzip = false
	request_completed.connect(_received)


func fetch() -> void:
	if pending or Time.get_ticks_msec() < retry_at:
		return
	pending = true
	if attempts == 0:
		var path := _path()
		if FileAccess.file_exists(path) and FileAccess.get_sha256(path) == entry.hash:
			if _load_layers().is_empty():
				return
		await RenderingServer.frame_post_draw
		await RenderingServer.frame_post_draw
	var origin := str(JavaScriptBridge.get_interface("window").location.origin)
	started = Time.get_ticks_msec()
	var error := request(origin + "/packs/" + entry.hash + ".zip")
	if error != OK:
		_retry("request error %d" % error)


func _path() -> String:
	return CACHE + entry.hash + ".zip"


func _received(result: int, status: int, _headers: PackedStringArray, body: PackedByteArray):
	if result != RESULT_SUCCESS or status != 200 or body.size() != int(entry.bytes):
		var elapsed := Time.get_ticks_msec() - started
		_retry("transfer result %d, HTTP %d, %d of %d bytes in %d ms" % [result, status, body.size(), entry.bytes, elapsed])
		return
	var digest := HashingContext.new()
	digest.start(HashingContext.HASH_SHA256)
	digest.update(body)
	if digest.finish().hex_encode() != entry.hash:
		_retry("checksum mismatch")
		return
	var file := FileAccess.open(_path(), FileAccess.WRITE)
	if not file:
		_retry("cache open error %d" % FileAccess.get_open_error())
		return
	var stored := file.store_buffer(body)
	file.close()
	if not stored:
		_retry("cache write failed")
		return
	var problem := _load_layers()
	if not problem.is_empty():
		_retry(problem)


func _retry(problem: String) -> void:
	pending = false
	attempts += 1
	retry_at = Time.get_ticks_msec() + mini(60000, 3000 << mini(5, attempts - 1))
	if attempts == 1:
		push_warning("Music pack unavailable (%s). Continuing the opening theme." % problem)


func _load_layers() -> String:
	var path := _path()
	var zip := ZIPReader.new()
	if zip.open(path) != OK:
		return "cannot open archive"
	var parts := {}
	for name_id in get_parent().PARTS.slice(1):
		var part := AudioStreamOggVorbis.load_from_buffer(zip.read_file(name_id + ".ogg"))
		if not part:
			zip.close()
			return "cannot decode " + name_id
		parts[name_id] = part
	zip.close()
	get_parent().start_score(parts)
	queue_free()
	return ""

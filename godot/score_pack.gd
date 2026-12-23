extends HTTPRequest
## Optional background transfer. Keep the opening movement on failure.
const CACHE := "user://landscapes/"
var entry: Dictionary
var pending := false
var retry_at := 0
var attempts := 0
var started := 0
var archive: ZIPReader
var layers := {}


func _ready() -> void:
	timeout = 30
	download_chunk_size = 512 * 1024
	body_size_limit = int(entry.bytes)
	accept_gzip = false
	request_completed.connect(_received)


func fetch() -> void:
	if archive:
		_decode_next()
		return
	if pending or Time.get_ticks_msec() < retry_at:
		return
	pending = true
	if attempts == 0:
		var path := _path()
		if FileAccess.file_exists(path) and FileAccess.get_sha256(path) == entry.hash:
			if _open_archive():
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
	for offset in range(0, body.size(), download_chunk_size):
		digest.update(body.slice(offset, offset + download_chunk_size))
		await get_tree().process_frame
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
	if not _open_archive():
		_retry("cannot open archive")


func _retry(problem: String) -> void:
	pending = false
	attempts += 1
	retry_at = Time.get_ticks_msec() + mini(60000, 3000 << mini(5, attempts - 1))
	if attempts == 1:
		push_warning("Music pack unavailable (%s). Continuing the opening theme." % problem)


func _open_archive() -> bool:
	var zip := ZIPReader.new()
	if zip.open(_path()) != OK:
		return false
	archive = zip
	return true


func _decode_next() -> void:
	var index := layers.size() + 1
	if index < get_parent().PARTS.size():
		var name_id: String = get_parent().PARTS[index]
		var part := AudioStreamOggVorbis.load_from_buffer(archive.read_file(name_id + ".ogg"))
		if not part:
			archive.close()
			archive = null
			layers.clear()
			_retry("cannot decode " + name_id)
			return
		layers[name_id] = part
		return
	archive.close()
	archive = null
	get_parent().start_score(layers)
	queue_free()

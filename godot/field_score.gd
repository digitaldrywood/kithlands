extends AudioStreamPlayer
## Six original movements and two combat layers on one clock. All parts
## share bar lengths and harmony so even short battles retain the phrase.
const PARTS := [
	"reeds", "pursuit", "crown", "saltglass", "basalt", "lamplighter", "longland", "watchfires"
]
const MIX := [Vector3(.66, 0, 0), Vector3(.48, .54, 0), Vector3(.33, .48, .61)]
const LEADS := [0, 3, 4, 5, 6, 7]
const MEADOW := [0, 3, 4, 1, 2, 5]
const PEAKS := [2, 4, 5, 0, 3, 1]
const REEF := [1, 5, 0, 4, 2, 3]
const RIDGE := [4, 2, 0, 3, 1, 5]
const HALL := [3, 0, 1, 5, 4, 2]
const NIGHT := [5, 1, 4, 2, 0, 3]
const HOMELANDS := {
	"alden": MEADOW,
	"brin": PEAKS,
	"fenn": REEF,
	"kest": RIDGE,
	"mira": [3, 1, 5, 0, 4, 2],
	"oren": [0, 4, 1, 2, 3, 5],
	"rook": [5, 2, 1, 3, 0, 4],
	"sol": [3, 1, 4, 5, 2, 0],
	"vara": [1, 5, 3, 4, 0, 2],
}
const INDEX := "res://world_index.json"
var pack: HTTPRequest
var opening: AudioStreamPlayer
var samples: Array[AudioStreamPlayer] = []
var sample_levels := PackedFloat32Array()
var arrangement := AudioStreamSynchronized.new()
var intensity := 0
var levels := Vector3.ZERO
var hold_until := 0
var reading := false
var warning_time := 0.
var movement := 0
var balance := PackedFloat32Array([0., 0., 0., 0., 0., 0.])
var settled := -1
var _route := MEADOW
var _elapsed := 0.


func _ready() -> void:
	bus = &"Music"
	playback_type = AudioServer.PLAYBACK_TYPE_STREAM
	if OS.has_feature("web") and FileAccess.file_exists(INDEX):
		var index: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(INDEX))
		if index.has("score"):
			pack = preload("res://score_pack.gd").new()
			pack.entry = index.score
			add_child(pack)
			opening = AudioStreamPlayer.new()
			opening.bus = bus
			opening.playback_type = AudioServer.PLAYBACK_TYPE_SAMPLE
			opening.stream = load("res://audio/reeds.ogg")
			opening.stream.loop = true
			opening.volume_db = linear_to_db(.66)
			add_child(opening)
			opening.play()
			return
	start_score({})


func start_score(layers: Dictionary) -> void:
	pack = null
	if opening:
		_start_samples(layers)
		return
	arrangement.stream_count = PARTS.size()
	for i in PARTS.size():
		var part: AudioStreamOggVorbis = layers.get(PARTS[i])
		if not part:
			part = load("res://audio/" + PARTS[i] + ".ogg")
		part.loop = true
		arrangement.set_sync_stream(i, part)
		arrangement.set_sync_stream_volume(i, -80)
	stream = arrangement
	play()


func _start_samples(layers: Dictionary) -> void:
	samples.append(opening)
	sample_levels.resize(PARTS.size())
	sample_levels[0] = .66
	balance[0] = 1.
	levels.x = .66
	for i in range(1, PARTS.size()):
		await get_tree().process_frame
		if not opening.playing:
			return
		var layer: AudioStreamOggVorbis = layers[PARTS[i]]
		layer.loop = true
		AudioServer.register_stream_as_sample(layer)
		var player := AudioStreamPlayer.new()
		player.bus = bus
		player.playback_type = AudioServer.PLAYBACK_TYPE_SAMPLE
		player.stream = layer
		player.volume_linear = 0.
		add_child(player)
		player.play(fposmod(opening.get_playback_position(), layer.get_length()))
		samples.append(player)
	print("Expedition music ready • ", samples.size(), " layers")


func stop_samples() -> void:
	if opening:
		opening.stop()
	for player in samples:
		player.stop()


func _mix_layer(index: int, amplitude: float) -> void:
	if samples.is_empty():
		arrangement.set_sync_stream_volume(index, linear_to_db(maxf(.0001, amplitude)))
	else:
		sample_levels[index] = amplitude


func follow(
	data: Dictionary, _leader: Vector2, zone: String = "", weather: int = 0, sheltered := false
) -> void:
	if sheltered:
		_route = HALL
	elif weather == 2 and zone not in ["vault", "court"]:
		_route = NIGHT
	elif zone in ["vault", "court"]:
		_route = PEAKS
	else:
		_route = HOMELANDS.get(zone, MEADOW)
	# Only an engaged guardian raises the score. Selecting a distant guardian
	# during a skirmish must not change the current fight.
	var next := (2 if data.get("climax", false) else 1) if data.combat else 0
	var now := Time.get_ticks_msec()
	if next < intensity and now < hold_until:
		return
	intensity = next
	hold_until = now + 1500


func _process(delta: float) -> void:
	var bed := -4.5 if reading else 0.
	if warning_time > 0.:
		warning_time = maxf(0., warning_time - delta)
		bed = minf(bed, -3.5)
	var bed_rate := 55. if warning_time > 0. and volume_db > bed else 8.
	volume_db = move_toward(volume_db, bed, delta * bed_rate)
	if pack:
		pack.fetch()
		opening.volume_db = linear_to_db(.66) + volume_db
		return
	if not samples.is_empty():
		for i in samples.size():
			var amplitude := sample_levels[i] * volume_linear
			if not is_equal_approx(samples[i].volume_linear, amplitude):
				samples[i].volume_linear = amplitude
		if samples.size() < PARTS.size():
			return
	_elapsed += delta
	movement = _route[floori(_elapsed / 60.) % _route.size()]
	var target: Vector3 = MIX[intensity]
	if levels == target and settled == movement:
		return
	# Equal power even when shelter or weather interrupts a transition.
	var energy := 0.
	var weight := 1. - exp(-delta * .76)
	settled = movement
	for i in balance.size():
		var desired := 1. if i == movement else 0.
		balance[i] = lerpf(balance[i], desired, weight)
		if absf(balance[i] - desired) < .0001:
			balance[i] = desired
		else:
			settled = -1
		energy += balance[i] * balance[i]
	for i in 3:
		var rate := 1.65 if target[i] > levels[i] else .96
		levels[i] = lerpf(levels[i], target[i], 1.0 - exp(-rate * delta))
		if absf(levels[i] - target[i]) < .0005:
			levels[i] = target[i]
		if i > 0:
			_mix_layer(i, levels[i])
	var gain := levels.x / sqrt(maxf(energy, .000001))
	for i in balance.size():
		_mix_layer(LEADS[i], balance[i] * gain)

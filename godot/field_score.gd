extends AudioStreamPlayer
## Three original movements and two combat layers on one clock. All parts
## share bar lengths and harmony so even short battles retain the phrase.
const PARTS := ["reeds", "pursuit", "crown", "saltglass", "basalt"]
const MIX := [Vector3(.66, 0, 0), Vector3(.48, .54, 0), Vector3(.33, .48, .61)]
const LEADS := [0, 3, 4]
var arrangement := AudioStreamSynchronized.new()
var intensity := 0
var levels := Vector3.ZERO
var hold_until := 0
var reading := false
var movement := 0
var balance := Vector3.ZERO
var _route := [0, 1, 2]
var _elapsed := 0.


func _ready() -> void:
	bus = &"Music"
	playback_type = AudioServer.PLAYBACK_TYPE_STREAM
	arrangement.stream_count = PARTS.size()
	for i in PARTS.size():
		var part: AudioStreamOggVorbis = load("res://audio/" + PARTS[i] + ".ogg")
		part.loop = true
		arrangement.set_sync_stream(i, part)
		arrangement.set_sync_stream_volume(i, -80)
	stream = arrangement
	play()


func follow(data: Dictionary, leader: Vector2, zone: String = "", weather: int = 0) -> void:
	if zone in ["brin", "rook", "sol", "vault", "court"]:
		_route = [2, 1, 0]
	elif zone in ["fenn", "vara", "oren"] or weather == 2:
		_route = [1, 0, 2]
	else:
		_route = [0, 1, 2]
	var next := 0
	if data.combat:
		next = 1
		for enemy in data.enemies:
			if enemy.hp <= 0 or enemy.kind not in ["boss", "archivist", "warden_hound"]:
				continue
			var distance := leader.distance_to(Vector2(enemy.x, enemy.z))
			if enemy.id == data.target or distance < maxf(8, enemy.aggro):
				next = 2
				break
	var now := Time.get_ticks_msec()
	if next < intensity and now < hold_until:
		return
	intensity = next
	hold_until = now + 1500


func _process(delta: float) -> void:
	volume_db = move_toward(volume_db, -4.5 if reading else 0., delta * 8.)
	_elapsed += delta
	movement = _route[floori(_elapsed / 60.) % 3]
	var desired := Vector3.ZERO
	desired[movement] = 1.
	var target: Vector3 = MIX[intensity]
	if levels == target and balance == desired:
		return
	# Equal-power crossfade. Normalizing the weights preserves energy even
	# when a change of region interrupts an already sounding transition.
	if balance == Vector3.ZERO:
		balance = desired
	balance = balance.lerp(desired, 1. - exp(-delta * .76))
	if balance.distance_squared_to(desired) < .000001:
		balance = desired
	var lead := balance.normalized()
	for i in 3:
		var rate := 1.65 if target[i] > levels[i] else .96
		levels[i] = lerpf(levels[i], target[i], 1.0 - exp(-rate * delta))
		if absf(levels[i] - target[i]) < .0005:
			levels[i] = target[i]
		if i > 0:
			arrangement.set_sync_stream_volume(i, linear_to_db(maxf(.0001, levels[i])))
		arrangement.set_sync_stream_volume(LEADS[i], linear_to_db(maxf(.0001, lead[i] * levels.x)))

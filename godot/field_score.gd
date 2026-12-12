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
var arrangement := AudioStreamSynchronized.new()
var intensity := 0
var levels := Vector3.ZERO
var hold_until := 0
var reading := false
var movement := 0
var balance := PackedFloat32Array([0., 0., 0., 0., 0., 0.])
var settled := -1
var _route := MEADOW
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


func follow(
	data: Dictionary, leader: Vector2, zone: String = "", weather: int = 0, sheltered := false
) -> void:
	if sheltered:
		_route = HALL
	elif weather == 2 and zone not in ["vault", "court"]:
		_route = NIGHT
	elif zone in ["brin", "rook", "sol", "vault", "court"]:
		_route = PEAKS
	elif zone in ["fenn", "oren"]:
		_route = REEF
	elif zone in ["vara", "kest"]:
		_route = RIDGE
	else:
		_route = MEADOW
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
			arrangement.set_sync_stream_volume(i, linear_to_db(maxf(.0001, levels[i])))
	var gain := levels.x / sqrt(maxf(energy, .000001))
	for i in balance.size():
		arrangement.set_sync_stream_volume(LEADS[i], linear_to_db(maxf(.0001, balance[i] * gain)))

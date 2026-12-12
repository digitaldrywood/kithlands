extends AudioStreamPlayer
## Three continuous parts share one playback clock. Fights change only the mix,
## so even brief encounters keep the phrase, tempo and decay tails intact.
const PARTS := ["reeds", "pursuit", "crown"]
const MIX := [Vector3(.66, 0, 0), Vector3(.48, .54, 0), Vector3(.33, .48, .61)]
var arrangement := AudioStreamSynchronized.new()
var intensity := 0
var levels := Vector3.ZERO
var hold_until := 0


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


func follow(data: Dictionary, leader: Vector2) -> void:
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
	var target: Vector3 = MIX[intensity]
	if levels == target:
		return
	for i in PARTS.size():
		var rate := 1.65 if target[i] > levels[i] else .96
		levels[i] = lerpf(levels[i], target[i], 1.0 - exp(-rate * delta))
		if absf(levels[i] - target[i]) < .0005:
			levels[i] = target[i]
		arrangement.set_sync_stream_volume(i, linear_to_db(maxf(.0001, levels[i])))

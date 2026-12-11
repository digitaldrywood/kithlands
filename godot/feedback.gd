extends Node3D

var muted := false
var sounds: Dictionary = {}


# Small locally synthesized cues. No external sounds or network loading.
func cue(hz: int, sweep: int = 0) -> void:
	if muted:
		return
	var key := Vector2i(hz, sweep)
	if not sounds.has(key):
		var wav := AudioStreamWAV.new()
		wav.format = AudioStreamWAV.FORMAT_16_BITS
		wav.mix_rate = 22050
		var samples := PackedByteArray()
		samples.resize(13230)
		for i in 6615:
			var t := float(i) / wav.mix_rate
			var angle := TAU * (hz * t + 0.5 * sweep * t * t)
			var amplitude := minf(t * 150, 1) * exp(-17 * t)
			samples.encode_s16(
				i * 2, roundi(4300 * amplitude * (sin(angle) + 0.23 * sin(angle * 2.01)))
			)
		wav.data = samples
		sounds[key] = wav
	var player := AudioStreamPlayer.new()
	add_child(player)
	player.stream = sounds[key]
	player.finished.connect(player.queue_free)
	player.play()


func fanfare() -> void:
	for hz in [392, 494, 587, 784]:
		cue(hz)
		await get_tree().create_timer(0.095).timeout


func spell(origin: Vector3, target: Vector3, tint: Color) -> void:
	var material := StandardMaterial3D.new()
	material.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	material.albedo_color = tint
	var orb := SphereMesh.new()
	orb.radius = 0.106
	orb.height = 0.212
	orb.material = material
	for i in 7:
		var bead := MeshInstance3D.new()
		add_child(bead)
		bead.position = origin
		bead.mesh = orb
		bead.scale = Vector3.ONE * (1.0 - i / 8.0)
		var motion := create_tween()
		motion.tween_interval(i * 0.012)
		motion.tween_property(bead, "position", target, 0.24)
		motion.tween_callback(bead.queue_free)

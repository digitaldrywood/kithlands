extends Node3D

const Score := preload("res://field_score.gd")
const ACCENTS := {
	"alden": "warbler",
	"mira": "spring",
	"rook": "embers",
	"brin": "forge",
	"kest": "hawk",
	"fenn": "bubbles",
	"vara": "ice",
	"oren": "frog",
	"sol": "chime",
	"vault": "spring"
}
const QUIET := ["boot", "sand", "stone", "page"]
var score: Score
var muted: bool:
	get:
		return AudioServer.is_bus_mute(0)
	set(value):
		AudioServer.set_bus_mute(0, value)
var sounds: Dictionary = {}
var last_play: Dictionary = {}
var villages: Array[Vector2] = []
var leader_id := ""
var last_point := Vector2.ZERO
var stride := 0.0
var voices := 0
var scenery_at := 0
var variation := RandomNumberGenerator.new()


func observe(data: Dictionary, zone: String, weather: int) -> void:
	if not score:
		score = Score.new()
		add_child(score)
		scenery_at = Time.get_ticks_msec() + 3000
	if data.has("world"):
		villages.clear()
		for site in data.world.sites:
			if site.kind in ["merchant", "rest", "forge", "craft", "npc"]:
				villages.append(Vector2(site.x, site.z))
	var hero: Dictionary = data.party[int(data.leader)]
	var here := Vector2(hero.x, hero.z)
	score.follow(data, here)
	footfalls(hero.id, here, zone)
	var now := Time.get_ticks_msec()
	if now >= scenery_at and not data.combat:
		scenery_at = now + variation.randi_range(8000, 18000)
		var town := villages.any(func(v): return here.distance_to(v) < 8)
		if town and variation.randf() > .26:
			play_effect("forge" if variation.randf() > .49 else "chime")
		elif weather == 2 and zone in ["alden", "mira", "kest", "oren", ""]:
			play_effect("owl")
		else:
			play_effect(ACCENTS.get(zone, "warbler"))


func footfalls(id: String, here: Vector2, zone: String) -> void:
	var moved := here.distance_to(last_point)
	last_point = here
	if id != leader_id or moved > 2.0:
		leader_id = id
		stride = 0
		return
	stride += moved
	if stride < 1.12:
		return
	stride = fmod(stride, 1.12)
	if zone in ["rook", "brin", "vault", "sol"]:
		play_effect("stone")
	elif zone in ["fenn", "vara"]:
		play_effect("sand")
	else:
		play_effect("boot")


func play_effect(id: String) -> void:
	if muted or voices >= 12:
		return
	var now := Time.get_ticks_msec()
	if now - int(last_play.get(id, -500)) < 110:
		return
	last_play[id] = now
	if not sounds.has(id):
		sounds[id] = load("res://audio/sfx/" + id + ".wav")
	var player := AudioStreamPlayer.new()
	add_child(player)
	player.playback_type = AudioServer.PLAYBACK_TYPE_STREAM
	player.stream = sounds[id]
	var ambience := id == "owl" or id in ACCENTS.values()
	player.bus = &"Ambience" if ambience else &"Effects"
	player.volume_db = -19 if ambience else (-15 if id in QUIET else -8)
	if id not in ["mend", "level", "notice", "chime"]:
		player.pitch_scale = variation.randf_range(.88, 1.1)
	voices += 1
	player.finished.connect(
		func():
			voices -= 1
			player.queue_free()
	)
	player.play()


func impact(hit: Dictionary) -> void:
	if hit.amount < 0:
		play_effect("mend")
	elif hit.kind == "hit":
		play_effect("hit")
	elif hit.kind in ["guard", "ward", "barrier"]:
		play_effect("guard")
	elif hit.kind in ["attack", "cleave", "bash"]:
		play_effect("strike")
	else:
		play_effect("spark")


func gather() -> void:
	play_effect("gather")


func fanfare() -> void:
	play_effect("level")


# Original mill scene uses pitch codes.
func cue(hz: int, sweep: int = 0) -> void:
	if hz == 520:
		play_effect("mend" if sweep > 0 else "spark")
	elif hz < 200:
		play_effect("hit")
	else:
		play_effect("notice")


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

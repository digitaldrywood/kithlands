extends SceneTree
## Verify audio in isolation with Godot's headless mixer and no user save.

const Feedback := preload("res://feedback.gd")
var failed := false


func _initialize() -> void:
	call_deferred("run")


func check(ok: bool, message: String) -> void:
	if not ok:
		failed = true
		push_error(message)


func run() -> void:
	for id in ["Music", "Ambience", "Effects"]:
		var index := AudioServer.get_bus_index(id)
		check(index > 0 and is_zero_approx(AudioServer.get_bus_volume_db(index)), id)
	var fx := Feedback.new()
	root.add_child(fx)
	var snapshot := {
		"party": [{"id": "0", "x": 0, "z": 0}],
		"leader": 0,
		"combat": false,
		"target": "",
		"enemies": [{"id": "b", "kind": "boss", "hp": 8, "aggro": 5, "x": 22, "z": 4}]
	}
	fx.observe(snapshot, "alden", 0)
	var music := fx.score
	for i in music.PARTS.size():
		var layer: AudioStreamOggVorbis = music.arrangement.get_sync_stream(i)
		check(layer.loop and is_equal_approx(layer.get_length(), 60), music.PARTS[i])
	await create_timer(.6).timeout
	check(music.playing and music.levels.x > .3 and music.levels.y == 0, "exploration")
	snapshot.combat = true
	fx.observe(snapshot, "fenn", 0)
	await create_timer(.5).timeout
	check(music.intensity == 1 and music.levels.y > .2 and music.levels.z == 0, "combat")
	snapshot.target = "b"
	fx.observe(snapshot, "kest", 0)
	await create_timer(.5).timeout
	check(music.intensity == 2 and music.levels.z > .3, "boss")
	snapshot.combat = false
	fx.observe(snapshot, "kest", 0)
	check(music.intensity == 2, "hold on brief disengage")
	await create_timer(1.2).timeout
	fx.observe(snapshot, "kest", 0)
	await create_timer(.6).timeout
	check(music.intensity == 0 and music.levels.z < .4, "return to field")
	fx.play_effect("craft")
	fx.play_effect("craft")
	fx.play_effect("owl")
	check(fx.voices == 2, "throttle stacked events")
	check(fx.get_child(1).bus == &"Effects" and fx.get_child(2).bus == &"Ambience", "routing")
	fx.muted = true
	fx.play_effect("equip")
	check(fx.voices == 2 and AudioServer.is_bus_mute(0), "master mute")
	fx.muted = false
	await create_timer(3).timeout
	check(fx.voices == 0, "finished samples freed")
	for sound in Feedback.ACCENTS.values():
		check(ResourceLoader.exists("res://audio/sfx/" + sound + ".wav"), sound)
	fx.score.stop()
	fx.queue_free()
	await create_timer(.3).timeout
	if not failed:
		print("Kithlands audio transitions, bus routing, mute and voice cleanup passed.")
	quit(int(failed))

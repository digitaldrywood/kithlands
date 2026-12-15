extends SceneTree

const Feedback := preload("res://feedback.gd")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, issue: String) -> void:
	if not ok:
		failed = true
		push_error(issue)


func _run() -> void:
	var fx := Feedback.new()
	root.add_child(fx)
	var bus := AudioServer.get_bus_index(&"Effects")
	fx.muted = true
	fx.signal_station("rook", 1, 7)
	fx.muted = false
	AudioServer.set_bus_mute(bus, true)
	fx.signal_station("fenn", 3, 4)
	AudioServer.set_bus_mute(bus, false)
	fx.signal_station("rook", 0, 0)
	check(fx.voices == 0 and fx.sounds.is_empty(), "muted station")
	for id in ["shell_bell", "kiln_pipe"]:
		var start := Time.get_ticks_usec()
		var sound := fx._station_voice(id == "shell_bell")
		var cost := Time.get_ticks_usec() - start
		var samples := sound.data
		var peak := 0
		var power := 0.
		for i in samples.size() / 2:
			var sample := samples.decode_s16(i * 2)
			peak = maxi(peak, absi(sample))
			power += float(sample) * sample
		var level := linear_to_db(sqrt(power * 2. / samples.size()) / 32768.)
		print(id, " peak ", peak, " RMS ", level, " dBFS, synthesis ", cost, " us")
		check(peak < 30000 and level > -24. and level < -15., "sample level " + id)
		check(samples.decode_s16(0) == 0 and samples.decode_s16(samples.size() - 2) == 0, "nonzero edge " + id)
		if OS.has_environment("STATION_OUT"):
			sound.save_to_wav(OS.get_environment("STATION_OUT").path_join(id + ".wav"))
	for n in [3, 1, 3, 2]:
		fx.last_play.clear()
		fx.signal_station("fenn", n, 1 << (n - 1))
		var note := fx.get_child(-1) as AudioStreamPlayer
		check(note.stream == fx.sounds.shell_bell and note.bus == &"Effects", "shell routing")
		check(absf(note.pitch_scale * 440. - [587.33, 440., 293.66][n - 1]) < .1, "buoy pitch")
	fx.last_play.clear()
	fx.signal_station("fenn", 1, 0)
	check(fx.get_child(-1).stream == fx.sounds.tide, "reset cue")
	await create_timer(1.95).timeout
	check(fx.voices == 0, "bell cleanup")
	fx.signal_station("rook", 2, 7)
	check(fx.voices == 4, "vent harmony")
	for i in 3:
		var pipe := fx.get_child(i - 3) as AudioStreamPlayer
		check(pipe.stream == fx.sounds.kiln_pipe and pipe.bus == &"Effects", "pipe routing")
		check(absf(pipe.pitch_scale * 146.83 - [146.83, 174.61, 220.][i]) < .1, "vent pitch")
	fx.signal_station("rook", 1, 0)
	check(fx.get_child(-1).stream == fx.sounds.detent, "vent close")
	await create_timer(1.5).timeout
	check(fx.voices == 0, "vent cleanup")
	fx.silence()
	fx.free()
	quit(1 if failed else 0)

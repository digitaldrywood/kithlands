extends SceneTree

const Feedback := preload("res://feedback.gd")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, issue: String) -> void:
	if not ok:
		failed = true
		push_error(issue)


func wait_for_voices(fx: Feedback, label: String) -> void:
	var deadline := Time.get_ticks_msec() + 2500
	while fx.voices > 0 and Time.get_ticks_msec() < deadline:
		await process_frame
	check(fx.voices == 0, label + " cleanup")


func _run() -> void:
	var fx := Feedback.new()
	root.add_child(fx)
	var bus := AudioServer.get_bus_index(&"Effects")
	fx.muted = true
	fx.signal_station("rook", 1, 7)
	fx.pipe_knocks(3)
	fx.muted = false
	AudioServer.set_bus_mute(bus, true)
	fx.signal_station("fenn", 3, 4)
	fx.signal_station("vara", 1, 7, Vector2.ZERO)
	fx.signal_station("brin", 3, 7, Vector2.ZERO)
	AudioServer.set_bus_mute(bus, false)
	fx.signal_station("rook", 0, 0)
	check(fx.voices == 0 and fx.sounds.is_empty(), "muted station")
	for taps in range(1, 4):
		fx.pipe_knocks(taps)
		var cue: AudioStreamWAV = fx.sounds["pipe_knocks_%d" % taps]
		var pcm := cue.data
		check(pcm.size() == 26400 + (taps - 1) * 5760, "missing pipe echo")
		for beat in taps:
			var peak := 0
			for offset in range(beat * 5760, beat * 5760 + 1200, 2):
				peak = maxi(peak, absi(pcm.decode_s16(offset)))
			check(peak > 5000, "inaudible pipe knock")
	await wait_for_voices(fx, "listening pipes")
	for id in ["shell_bell", "kiln_pipe", "mirror", "ratchet"]:
		var start := Time.get_ticks_usec()
		var sound := (
			fx._apparatus_voice(id == "mirror")
			if id in ["mirror", "ratchet"] else fx._station_voice(id == "shell_bell")
		)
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
	await wait_for_voices(fx, "bell")
	fx.signal_station("rook", 2, 7)
	check(fx.voices == 4, "vent harmony")
	for i in 3:
		var pipe := fx.get_child(i - 3) as AudioStreamPlayer
		check(pipe.stream == fx.sounds.kiln_pipe and pipe.bus == &"Effects", "pipe routing")
		check(absf(pipe.pitch_scale * 146.83 - [146.83, 174.61, 220.][i]) < .1, "vent pitch")
	fx.signal_station("rook", 1, 0)
	check(fx.get_child(-1).stream == fx.sounds.detent, "vent close")
	await wait_for_voices(fx, "vent")
	fx.listener = AudioListener3D.new()
	fx.add_child(fx.listener)
	fx.listener.make_current()
	var station := Vector2(-1.5, 1.)
	fx.signal_station("vara", 3, 7, station)
	check(fx.voices == 4, "mirror lock and three reflections")
	for i in 3:
		var reflection := fx.get_child(i - 3) as AudioStreamPlayer3D
		check(reflection.bus == &"Effects" and reflection.stream == fx.sounds.mirror, "mirror routing")
		check(reflection.global_position == Vector3(-1.5, 1., 1.), "station position")
		check(absf(reflection.pitch_scale * 523.25 - [523.25, 659.25, 783.99][i]) < .1, "mirror pitch")
	fx.last_play.clear()
	fx.signal_station("vara", 1, 0, station)
	check(fx.voices == 5 and fx.get_child(-1).stream == fx.sounds.detent, "dark mirrors")
	fx.signal_station("brin", 2, 2, station)
	var brake := fx.get_child(-1) as AudioStreamPlayer3D
	check(brake.stream == fx.sounds.ratchet and brake.bus == &"Effects", "brake routing")
	fx.last_play.clear()
	fx.signal_station("brin", 1, 0, station, true)
	var reset := fx.get_child(-1) as AudioStreamPlayer3D
	check(reset.pitch_scale < brake.pitch_scale and reset.volume_db == brake.volume_db - 7., "reset and reduced motion")
	fx.last_play.clear()
	fx.signal_station("brin", 3, 7, station)
	check(fx.get_child(-1).stream == fx.sounds.rings, "lunchbox caught")
	await wait_for_voices(fx, "apparatus")
	var call := {"thrush_call": "L-H", "thrush_serial": 1}
	fx.muted = true
	fx.thrush({}, call)
	check(fx._songbird == null, "silent bird")
	fx.muted = false
	fx.thrush({}, call)
	var wave := fx._songbird.stream as AudioStreamWAV
	check(fx._songbird.bus == &"Effects" and is_equal_approx(wave.get_length(), .9), "thrush routing and rhythm")
	var samples := wave.data
	var rest := PackedByteArray()
	rest.resize(9600)
	check(samples.slice(9600, 19200) == rest, "breath between whistles")
	var low := samples.slice(0, 9600)
	var high := samples.slice(19200)
	check(low != rest and high != rest and low != high, "distinct bird notes")
	fx.thrush(call, call)
	check(fx._songbird.stream == wave, "unchanged call restarted")
	await create_timer(.12).timeout
	var replay := call.duplicate()
	replay.thrush_serial += 1
	fx.thrush(call, replay)
	check(fx._songbird.stream != wave, "requested replay ignored")
	await create_timer(.12).timeout
	fx.thrush(replay, {})
	check(not fx._songbird.playing, "leaving the perch")
	await create_timer(.12).timeout
	await fx.drain([])
	fx.free()
	quit(1 if failed else 0)

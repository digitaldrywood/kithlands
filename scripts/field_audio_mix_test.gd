extends SceneTree
## Run with --headless --audio-driver Dummy. Probe mixed samples in memory.
## This does not record system output, connect to a game or open any save.
const Feedback := preload("res://feedback.gd")
var captures := {}
var failed := false


func _initialize() -> void:
	_run.call_deferred()


func _check(ok: bool, label: String) -> void:
	if not ok:
		failed = true
		push_error(label)


func _listen(label: String, bus: String, seconds := .36) -> void:
	var capture: AudioEffectCapture = captures[bus]
	await create_timer(seconds).timeout
	var n := capture.get_frames_available()
	var frames := capture.get_buffer(n)
	var peak := 0.
	var energy := 0.
	for sample in frames:
		peak = maxf(peak, maxf(absf(sample.x), absf(sample.y)))
		energy += sample.length_squared()
	var rms := sqrt(energy / maxf(2. * n, 1.))
	print("%s %s frames %d RMS %.5f peak %.4f" % [label, bus, n, rms, peak])
	_check(n > 0 and rms > .0001 and peak < 1., label + " silent, stalled or clipped")


func _released(fx: Feedback, label: String) -> void:
	var deadline := Time.get_ticks_msec() + 350
	while fx.voices > 0 and Time.get_ticks_msec() < deadline:
		await process_frame
	_check(fx.voices == 0, label + " voice not released")


func _jumps(fx: Feedback) -> void:
	var here := Vector2(1., -2.)
	var effects := AudioServer.get_bus_index(&"Effects")
	fx.muted = true
	fx.jump(here, "alden", "alden", false, false)
	fx.muted = false
	AudioServer.set_bus_mute(effects, true)
	fx.jump(here, "alden", "alden", true, false)
	AudioServer.set_bus_mute(effects, false)
	AudioServer.set_bus_volume_linear(effects, 0.)
	fx.jump(here, "alden", "rook", false, false)
	fx.hoofbeat(false, here, "alden")
	fx.mounted_jump(false, here, "alden", "drake", false)
	fx.mounted_touchdown(false, here, "alden", "drake", false)
	AudioServer.set_bus_volume_linear(effects, 1.)
	_check(fx.voices == 0, "muted jump allocated voices")
	for pair in [false, true]:
		captures.Effects.clear_buffer()
		fx.hoofbeat(pair, here, "alden")
		var cue := "hooves" if pair else "hoof"
		var hoof := fx.get_child(-1) as AudioStreamPlayer3D
		_check(hoof and hoof.stream == fx.sounds[cue] and hoof.bus == &"Effects", cue)
		await _listen(cue, "Effects")
		await _released(fx, cue)
	for pair in [false, true]:
		captures.Effects.clear_buffer()
		fx.hoofbeat(pair, here, "alden", "nightfin")
		var cue := "pads" if pair else "pad"
		var paw := fx.get_child(-1) as AudioStreamPlayer3D
		_check(paw and paw.stream == fx.sounds[cue] and paw.bus == &"Effects", cue)
		await _listen(cue, "Effects")
		await _released(fx, cue)
	for model in ["bay", "lynx"]:
		var cue := "pad" if model == "lynx" else "hoof"
		for reduced in [false, true]:
			var label := "%s landing reduced=%s" % [model, reduced]
			captures.Effects.clear_buffer()
			fx.mounted_touchdown(true, here, "alden", model, reduced)
			await create_timer(.1).timeout
			var hind := Vector2(.4, -2.)
			fx.mounted_touchdown(false, hind, "alden", model, reduced)
			var beat := fx.get_child(-1) as AudioStreamPlayer3D
			_check(beat and beat.stream == fx.sounds[cue], label + " rear contact")
			_check(beat and beat.global_position.is_equal_approx(Vector3(hind.x, 1., hind.y)), label + " rear location")
			var trim := -21. if reduced else -14.
			_check(beat and is_equal_approx(beat.volume_db, fx._effect_db(cue) + trim), label + " rear level")
			await _listen(label, "Effects")
			await _released(fx, label)
	var accents := {"nightfin": "fin", "lynx": "glaze", "drake": "wings", "moonclaw": "lames", "groveback": "sprig"}
	for model in accents:
		for landing in [false, true]:
			var title: String = model + (" touchdown" if landing else " launch")
			var expected: String = "timber" if landing else accents[model]
			captures.Effects.clear_buffer()
			fx.mounted_jump(landing, Vector2.ZERO, "alden", model, landing)
			_check(fx.voices == 2, title + " contact and accent")
			var accent := fx.get_child(-1) as AudioStreamPlayer3D
			_check(accent and accent.stream == fx.sounds.get(expected), title + " wrong accent")
			_check(accent and accent.bus == &"Effects", title + " bus")
			_check(accent and is_equal_approx(accent.volume_db, -28. if landing else -21.), title + " trim")
			await _listen(title, "Effects", .52)
			await _released(fx, title)
	var roster := preload("field_career_data.gd").roster()
	_check(roster.size() == Feedback.JUMP_CUES.size(), "missing origin sounds")
	for hero in roster:
		for landing in [false, true]:
			var label: String = hero.id + (" landing" if landing else " takeoff")
			captures.Effects.clear_buffer()
			fx.jump(here, "mira", hero.id, landing, false)
			_check(fx.voices == 1, label + " must use a single voice")
			var voice := fx.get_child(-1) as AudioStreamPlayer3D
			_check(voice and voice.bus == &"Effects", label + " effects routing")
			if voice:
				_check(voice.global_position == Vector3(1, 1, -2), label + " position")
				_check(voice.stream != fx.sounds.get("fin"), label + " water on a dry trail")
				if landing:
					_check(voice.stream == fx.sounds.get("boot"), label + " wrong trail")
			await _listen(label, "Effects", .58)
			await _released(fx, label)
	fx.jump(here, "fenn", "kest", false, true)
	var launch := fx.get_child(-1) as AudioStreamPlayer3D
	_check(launch and launch.stream == fx.sounds.get("fin"), "submerged jump")
	_check(launch and launch.volume_db < -21., "reduced jump")
	fx.indoors = true
	fx.jump(here, "fenn", "fenn", true, true)
	var land := fx.get_child(-1) as AudioStreamPlayer3D
	_check(land and land.stream == fx.sounds.get("timber"), "sheltered landing")
	_check(land and land.volume_db < -14., "reduced landing")
	fx.indoors = false
	await create_timer(.5).timeout


func _shots(fx: Feedback) -> void:
	var capture: AudioEffectCapture = captures.Effects
	var cues := {"arrow": "bow", "stone": "strap", "acid": "splash", "tide": "breaker"}
	for kind in cues:
		for side in [-1., 1.]:
			var origin := Vector3(side * 5., 1., -1.)
			var target := Vector3(-origin.x, 1., -1.)
			var hit := {"actor": "test", "projectile": kind, "kind": "attack" if kind == "arrow" else "hit", "amount": 3}
			var contact := fx.impact.bind(hit, Vector2(target.x, target.z), Vector2(origin.x, origin.z), true)
			capture.clear_buffer()
			fx.spell(origin, target, Color.WHITE, false, false, contact, null, kind, kind != "arrow")
			var voice := fx.get_child(-2) as AudioStreamPlayer3D
			_check(voice and voice.global_position == origin and voice.stream == fx.sounds[cues[kind]], kind + " release")
			await create_timer(.27).timeout
			var energy := Vector2.ZERO
			for sample in capture.get_buffer(capture.get_frames_available()):
				energy += sample * sample
			print("%s from %d energy %s" % [kind, side, energy])
			_check((energy.x if side < 0 else energy.y) > 1.5 * maxf(.001, energy.y if side < 0 else energy.x), kind + " direction")
			await create_timer(.15).timeout
			var impact := fx.get_child(-1) as AudioStreamPlayer3D
			_check(impact and impact.global_position == target and impact.stream == fx.sounds.hit, kind + " impact")
			await _listen(kind + " landing", "Effects", .44)
			await _released(fx, kind)
	var origin := Vector3(0., 1., -2.)
	var volley := {"actor": "test", "projectile": "arrow", "kind": "spark", "amount": 5}
	for side in [-1., 1.]:
		var at := Vector2(side * 4., -2.)
		var contact := fx.impact.bind(volley, at, Vector2(0., -2.), true)
		fx.spell(origin, Vector3(at.x, 1., at.y), Color.WHITE, false, false, contact, null, "arrow")
	_check(fx.voices == 1, "ricochet doubled the bowstring")
	await create_timer(.27).timeout
	var contacts := []
	for player in fx.get_children():
		if player is AudioStreamPlayer3D and player.stream == fx.sounds.hit:
			contacts.append(player.global_position.x)
	_check(contacts.size() == 2 and -4. in contacts and 4. in contacts, "missing ricochet contact")
	await _released(fx, "ricochet")


func _signatures(fx: Feedback) -> void:
	var camera := Camera3D.new()
	root.add_child(camera)
	fx.listener = AudioListener3D.new()
	fx.add_child(fx.listener)
	fx.listener.make_current()
	await _shots(fx)
	await _jumps(fx)
	var caster := Vector3(2, 0, -3)
	fx.play_signature("spring", caster)
	fx.muted = true
	fx.play_signature("song", caster)
	fx.muted = false
	_check(fx.voices == 0, "unsupported and muted signatures must stay silent")
	for id in ["oath", "song", "anchor"]:
		captures.Effects.clear_buffer()
		fx.play_signature(id, caster)
		fx.play_signature(id, caster)
		_check(fx.voices == 1, "single signature cue " + id)
		var voice := fx.get_child(-1) as AudioStreamPlayer3D
		_check(voice and voice.bus == &"Effects", "spatial effects routing " + id)
		if voice:
			_check(voice.global_position == Vector3(2, 1, -3), "caster position " + id)
			_check(voice.stream == fx.sounds[id] and voice.pitch_scale == 1., "tuning " + id)
		await _listen(id, "Effects", 1.24)
		_check(fx.voices == 0, "signature voice cleanup " + id)
	fx.listener.free()
	camera.free()


func _check_preparation() -> void:
	var fx := Feedback.new()
	root.add_child(fx)
	var quarry := {"id": "mint_cutlet", "kind": "goblin", "hp": 20}
	var patrol := {"id": "rowan_goblin", "kind": "goblin", "variant": "regional", "hp": 20}
	var foes := {"quarry": quarry, "patrol": patrol}
	for i in 3:
		await fx._scout_combat(foes, "")
	_check(fx._portraits.size() == 2 and fx._danger_ready, "Nearby portrait sheets and warning ring")
	_check(fx.sounds.is_empty() and fx.voices == 0, "Preparation started audio")
	var expected := {}
	for cue in Feedback.WARNING_VOICES:
		expected[cue] = fx._warning_voice(cue).data
	await fx._scout_combat(foes, "")
	_check(fx._partial_cues.size() == 1 and fx.sounds.is_empty(), "First preparation slice")
	var first: String = Feedback.WARNING_VOICES[0]
	var ready := fx._warning_voice(first)
	fx.sounds["warning_" + first] = ready
	for i in 1 + 10 * (Feedback.WARNING_VOICES.size() - 1):
		await fx._scout_combat(foes, "")
	_check(fx.sounds["warning_" + first] == ready, "Immediate cue was regenerated")
	for cue in Feedback.WARNING_VOICES:
		var wave: AudioStreamWAV = fx.sounds.get("warning_" + cue)
		_check(wave and wave.data == expected[cue] and wave.mix_rate == 16000, "Changed warning " + cue)
	_check(fx._partial_cues.is_empty() and fx.voices == 0, "Preparation left a partial or audible voice")
	fx.free()
	var closing := Feedback.new()
	root.add_child(closing)
	closing._scout_combat(foes, "")
	closing.silence()
	await process_frame
	await process_frame
	await process_frame
	_check(not closing._danger_ready and not closing._preparing, "Shutdown continued preparing")
	closing.free()


func _warnings(fx: Feedback) -> void:
	var camera := Camera3D.new()
	root.add_child(camera)
	var foe := {"id":"trap", "kind":"goblin", "hp":20, "aggro":6, "x":7., "z":4.,
		"aoe_x":-1., "aoe_z":2., "radius":3., "remaining":1.4}
	var scene := {"party":[{"id":"a", "x":0., "z":0.}], "leader":0, "target":"trap",
		"combat":true, "enemies":[foe]}
	for cue in ["hoist", "rockfall", "bolt", "scatter", "briar_fire", "echo", "rigging_echo"]:
		foe.cast = cue
		foe.windup_cue = "" if cue == "echo" else cue
		foe.follow_up = cue == "echo"
		captures.Effects.clear_buffer()
		fx.observe(scene, "alden", 0)
		var player := fx.get_child(-1)
		_check(player is AudioStreamPlayer3D and player.global_position == Vector3(-1., 1., 2.), cue + " center")
		_check(player.stream == fx.sounds.get("warning_" + cue), cue + " voice")
		await _listen(cue, "Effects", .32)
		_check(fx.score.volume_db < -3., cue + " background reduction")
		fx.observe(scene, "alden", 0)
		_check(fx.voices == 1, cue + " repeated")
		await create_timer(.48).timeout
		_check(fx.voices == 0, cue + " leaked")
	foe.remaining = 0.
	fx.observe(scene, "alden", 0)
	_check(fx.windups.is_empty(), "expired warning")
	foe.remaining = 1.
	foe.aoe_x = 31.
	fx.observe(scene, "alden", 0)
	_check(fx.voices == 0, "distant warning")
	await create_timer(.25).timeout
	_check(is_zero_approx(fx.score.volume_db), "music recovery")
	for i in 13:
		fx.play_effect("boot", Vector2.ZERO, -18., 1., true)
	_check(fx.voices == 12, "ordinary voice limit")
	for x in [-4., 4., 5.]:
		fx._warn("echo", Vector2(x, 0.))
	_check(fx.voices == 14, "two simultaneous warnings over a full mix")
	await create_timer(1.).timeout
	_check(fx.voices == 0 and is_zero_approx(fx.score.volume_db), "busy mix cleanup")
	foe.follow_up = false
	foe.aoe_x = -1.
	for row in [["vent_pulse", "crackle"], ["surge", "clack"], ["vent", "hiss"]]:
		foe.model = "reef_mantis" if row[0] == "surge" else "kiln_newt"
		foe.cast = row[0]
		foe.windup_cue = row[0]
		captures.Effects.clear_buffer()
		fx.observe(scene, "fenn" if row[0] == "surge" else "rook", 0)
		var sound := fx.get_child(-1)
		var source := Vector3(7., 1., 4.) if row[0] == "surge" else Vector3(-1., 1., 2.)
		_check(sound is AudioStreamPlayer3D and sound.global_position == source, row[0] + " location")
		_check(sound.stream == fx.sounds.get(row[1]), row[0] + " warning sample")
		await _listen(row[0], "Effects", .26)
		_check(fx.score.volume_db < -3., row[0] + " music reduction")
		foe.remaining = 0.
		fx.observe(scene, "rook", 0)
		_check(fx.windups.is_empty(), "expired " + row[0])
		foe.remaining = 1.
		await create_timer(.95).timeout
		_check(fx.voices == 0 and is_zero_approx(fx.score.volume_db), row[0] + " recovery")
	for i in 12:
		fx.play_effect("boot", Vector2.ZERO, -18., 1., true)
	fx._warn("vent", Vector2.ZERO)
	fx._warn("surge", Vector2.ZERO)
	_check(fx.voices == 14, "habitat warnings lost in combat")
	await create_timer(1.2).timeout
	var effects := AudioServer.get_bus_index(&"Effects")
	AudioServer.set_bus_mute(effects, true)
	fx._warn("vent_pulse", Vector2.ZERO)
	fx._warn("echo", Vector2.ZERO)
	_check(fx.score.warning_time == 0., "silent warning changed music")
	AudioServer.set_bus_mute(effects, false)
	var gain := AudioServer.get_bus_volume_linear(effects)
	AudioServer.set_bus_volume_linear(effects, 0.)
	fx._warn("hoist", Vector2.ZERO)
	_check(fx.score.warning_time == 0., "zero effects slider changed music")
	await create_timer(.85).timeout
	AudioServer.set_bus_volume_linear(effects, gain)
	camera.free()


func _run() -> void:
	await _check_preparation()
	for bus in ["Effects", "Ambience", "Music"]:
		var capture := AudioEffectCapture.new()
		capture.buffer_length = 2.
		AudioServer.add_bus_effect(AudioServer.get_bus_index(bus), capture)
		captures[bus] = capture
	var fx := Feedback.new()
	root.add_child(fx)
	var button := Button.new()
	root.add_child(button)
	# Allow the Dummy driver to finish starting before the short UI cue.
	await create_timer(.35).timeout
	# Clear before scheduling playback so even one-buffer detents are captured.
	captures.Effects.clear_buffer()
	var tab := InputEventKey.new()
	tab.keycode = KEY_TAB
	tab.pressed = true
	fx._input(tab)
	button.grab_focus()
	await process_frame
	await process_frame
	_check(fx.get_child(-1).stream == fx.sounds.detent, "focus cue")
	await _listen("keyboard", "Effects", .42)
	fx._input(tab)
	await process_frame
	await process_frame
	_check(fx.voices == 0, "static focus")
	button.free()
	for name in ["herbs", "plant", "forge", "alchemy"]:
		captures.Effects.clear_buffer()
		if name in ["plant", "herbs"]:
			fx.gather({"kind": name, "x": 0, "z": 1})
		else:
			fx.craft(name)
		var cue: String = Feedback.TRADES[name]
		_check(fx.get_child(-1).stream == fx.sounds[cue], "trade routing " + name)
		await _listen(cue, "Effects", 1.14)
	captures.Effects.clear_buffer()
	captures.Ambience.clear_buffer()
	fx.play_effect("chime", Vector2.ZERO)
	_check(fx.get_child(-1).bus == &"Ambience", "distant Sol chime")
	fx.play_effect("chime")
	_check(fx.voices == 2 and fx.get_child(-1).bus == &"Effects", "puzzle chime")
	await _listen("puzzle", "Effects")
	await _listen("distant chime", "Ambience")
	await create_timer(1.6).timeout
	for region in ["vara", "brin"]:
		captures.Effects.clear_buffer()
		fx.signal_station(region, 3, 7, Vector2(-1., 1.))
		await _listen(region + " mechanism", "Effects", 1.4)
		await _released(fx, region + " mechanism")
	for kind in ["attack", "frost", "hit"]:
		captures.Effects.clear_buffer()
		fx.impact({"kind": kind, "actor": "a", "amount": 2})
		await _listen(kind, "Effects", .95)
	captures.Effects.clear_buffer()
	fx.play_effect("clack")
	await _listen("mantis", "Effects", .94)
	for motion in ["vent", "vent_pulse", "surge", "acid", "rockfall", "dive", "rigging_echo", "howl", "choir", "forge", "keel"]:
		captures.Effects.clear_buffer()
		fx.rupture({"label": motion, "x": 0., "z": 0.})
		await _listen(motion, "Effects", 1.3)
	await _signatures(fx)
	var climate := preload("res://field_climate.gd").new()
	root.add_child(climate)
	var sky := preload("res://atmosphere.gd").new()
	climate.setup(sky)
	for layer in climate.players.values():
		_check(not layer.stream, "unused ambience loaded on startup")
	climate._soundscape(Vector3.ZERO, "fenn", false, "Clear tide")
	var reef: AudioStreamOggVorbis = climate.players.reef.stream
	_check(reef and reef.loop, "first reef loop")
	for key in climate.players:
		_check((climate.players[key].stream != null) == (key == "reef"), "premature stream " + key)
	for zone in climate.PALETTES:
		climate._soundscape(Vector3.ZERO, zone, false, "")
		var sound: String = climate.PALETTES[zone][6]
		_check(climate.players[sound].playing, "regional loop " + zone)
	for row in [
		["alden", "Storm", "drizzle", -12.],
		["rook", "Ash", "wind", -23.],
		["vara", "Snow", "wind", -14.],
		["vara", "Mist", "wind", -29.],
		["fenn", "Swell", "river", -22.],
		["fenn", "Clear tide", "", -16.],
	]:
		captures.Ambience.clear_buffer()
		climate._soundscape(Vector3.ZERO, row[0], false, row[1])
		_check(climate.weather_sound == row[2] and climate.weather_db == row[3], row[1])
		await _listen(row[1], "Ambience", .65)
		if row[2]:
			climate.fades[row[2]].custom_step(1.7)
			var actual: float = climate.players[row[2]].volume_db
			_check(absf(actual - float(row[3])) < .05, row[1] + " playback gain")
	await create_timer(1.75).timeout
	_check(reef == climate.players.reef.stream, "reef loop was reloaded")
	for key in climate.players:
		_check(climate.players[key].playing == (key == "reef"), "stale fade " + key)
	var score := preload("res://field_score.gd").new()
	root.add_child(score)
	for stage in ["explore", "combat", "boss"]:
		captures.Music.clear_buffer()
		score.follow({"combat": stage != "explore", "climax": stage == "boss"}, Vector2.ZERO, "rook")
		await _listen(stage, "Music", .94)
	score.stop()
	score.free()
	await _warnings(fx)
	fx.free()
	climate.free()
	sky.sun.free()
	sky.mist.free()
	sky.motes.free()
	sky.free()
	for bus in captures:
		AudioServer.remove_bus_effect(AudioServer.get_bus_index(bus), 0)
	await create_timer(.15).timeout
	quit(int(failed))

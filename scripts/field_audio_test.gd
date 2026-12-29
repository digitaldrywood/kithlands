extends SceneTree
## Verify audio in isolation with Godot's headless mixer and no user save.

const Feedback := preload("res://feedback.gd")
var failed := false


class MusicCache:
	extends "res://score_pack.gd"
	var path: String

	func _path() -> String:
		return path


class Concert:
	extends Node
	const PARTS := preload("res://field_score.gd").PARTS
	var received := {}

	func start_score(parts: Dictionary) -> void:
		received = parts


class SoundWeather:
	extends Node3D
	var current := 0


class DelayedAmbience:
	extends Node
	var attempts := 0
	var complete: Callable

	func ensure(id: String, callback: Callable) -> bool:
		assert(id == "ambience")
		attempts += 1
		complete = callback
		return attempts == 2


func _check_vale_crossing() -> void:
	var sky := SoundWeather.new()
	root.add_child(sky)
	var bank := Vector3(8, 0, 0)
	for route in ["to_grove", "to_river", "reverse", "region", "stop", "native"]:
		var climate := preload("res://field_climate.gd").new()
		root.add_child(climate)
		climate.setup(sky)
		var from_grove: bool = route == "to_river"
		climate._soundscape(bank if from_grove else Vector3.ZERO, "", false, "")
		climate.fades[climate.sound].custom_step(1.7)
		var current: AudioStreamPlayer = climate.players[climate.sound]
		var incoming: AudioStreamPlayer = climate.players.river if from_grove else climate.players.grove
		var previous := current.get_stream_playback()
		if route != "native":
			incoming.playback_type = AudioServer.PLAYBACK_TYPE_SAMPLE
		climate._soundscape(Vector3.ZERO if from_grove else bank, "", false, "")
		if route == "native":
			check(incoming.playing and not climate._ambience_pending, "Stream playback must stay immediate")
			climate.free()
			continue
		check(climate._ambience_pending and not incoming.stream, "Cold sample should wait for the handoff")
		incoming.playback_type = AudioServer.PLAYBACK_TYPE_STREAM
		RenderingServer.frame_post_draw.emit()
		check(not incoming.playing and current.get_stream_playback() == previous and current.volume_db > -11., "Ambience gap during handoff")
		if route == "reverse":
			climate._soundscape(Vector3.ZERO, "", false, "")
		elif route == "region":
			climate._soundscape(bank, "fenn", false, "Clear tide")
		elif route == "stop":
			current.stop()
		AudioServer.set_bus_mute(0, true)
		RenderingServer.frame_post_draw.emit()
		await process_frame
		check(not climate._ambience_pending and AudioServer.is_bus_mute(0), "Pending mix changed mute")
		AudioServer.set_bus_mute(0, false)
		check(incoming.playing == (route in ["to_grove", "to_river"]), "Stale mix at " + route)
		check(climate.players.reef.playing == (route == "region"), "Wrong shore at " + route)
		if route != "stop":
			check(current.get_stream_playback() == previous, "Ambient loop interrupted before the new loop started")
		climate.free()
	sky.free()


func _check_ambience_retry() -> void:
	var packs := DelayedAmbience.new()
	root.add_child(packs)
	packs.add_to_group("hero_packs")
	var sky := SoundWeather.new()
	var climate := preload("res://field_climate.gd").new()
	root.add_child(sky)
	root.add_child(climate)
	climate.setup(sky)
	var theme := AudioStreamPlayer.new()
	root.add_child(theme)
	theme.stream = load("res://audio/reeds.ogg")
	theme.play()
	var playback := theme.get_stream_playback()
	climate._ambience_pending = true
	climate._soundscape(Vector3.ZERO, "fenn", false, "Swell")
	climate._request_ambience()
	packs.complete.call("ambience", false)
	climate._soundscape(Vector3.ZERO, "rook", true, "Ash")
	check(packs.attempts == 1 and climate.fades.is_empty(), "Retry must wait without starting old loops")
	await create_timer(3.1).timeout
	check(packs.attempts == 2 and not climate._ambience_pending, "Missing ambience retry")
	check(not climate.players.reef.playing and not climate.players.river.playing, "Stale sea loops on retry")
	var bed: AudioStreamPlayer = climate.players.caldera
	check(bed.playing and bed.volume_db < -18., "Missing arrival fade")
	await create_timer(1.7).timeout
	check(is_equal_approx(bed.volume_db, -18.) and is_equal_approx(climate.players.wind.volume_db, -37.), "Wrong indoor mix")
	check(theme.playing and theme.get_stream_playback() == playback, "Restarted opening music")
	playback = null
	theme.stop()
	for player in climate.players.values():
		player.stop()
	await create_timer(.2).timeout
	for node in [theme, climate, sky, packs]:
		node.free()


func _check_music_cache() -> void:
	var file := FileAccess.create_temp(FileAccess.READ_WRITE, "concert", "zip")
	if not file:
		check(false, "Could not create test archive")
		return
	var path := file.get_path_absolute()
	var zip := ZIPPacker.new()
	if zip.open(path) != OK:
		check(false, "Could not open test archive")
		return
	for part in Concert.PARTS.slice(1):
		zip.start_file(part + ".ogg")
		zip.write_file(FileAccess.get_file_as_bytes("res://audio/" + part + ".ogg"))
		zip.close_file()
	zip.close()
	var concert := Concert.new()
	root.add_child(concert)
	var score := MusicCache.new()
	score.path = path
	score.entry = {"bytes": file.get_length(), "hash": FileAccess.get_sha256(path)}
	concert.add_child(score)
	score.fetch()
	check(score.archive != null and score.layers.is_empty(), "Cache decoded on lookup")
	for i in range(1, Concert.PARTS.size()):
		score.fetch()
		check(score.layers.size() == i and score.layers.has(Concert.PARTS[i]), "Expected one layer per update")
		check(concert.received.is_empty(), "Incomplete score replaced the opening theme")
	score.fetch()
	check(concert.received.size() == Concert.PARTS.size() - 1 and score.archive == null, "Failed score handoff")
	concert.free()


func _initialize() -> void:
	call_deferred("run")


func check(ok: bool, message: String) -> void:
	if not ok:
		failed = true
		push_error(message)


func check_shutdown(fx: Feedback, snapshot: Dictionary) -> void:
	var ready := Time.get_ticks_msec() + 250
	while Time.get_ticks_msec() < ready:
		await process_frame
	var layer := AudioStreamPlayer.new()
	root.add_child(layer)
	layer.stream = load("res://audio/sfx/chime.wav")
	layer.play()
	fx.play_effect("owl", Vector2.ZERO)
	await process_frame
	await physics_frame
	var music: WeakRef = weakref(fx.score.get_stream_playback())
	var ambience: WeakRef = weakref(layer.get_stream_playback())
	check(music.get_ref() != null and ambience.get_ref() != null, "No playback to drain")
	var start := Time.get_ticks_msec()
	await fx.drain([layer])
	check(music.get_ref() == null and ambience.get_ref() == null, "Playback survived shutdown")
	check(not layer.playing and not fx.score.playing and fx.voices == 0, "Active voice after drain")
	fx.observe(snapshot, "alden", 0)
	check(not fx.score.playing, "Late snapshot restarted music")
	print("Audio drain elapsed ms ", Time.get_ticks_msec() - start)
	quit(int(failed))


func run() -> void:
	_check_music_cache()
	await _check_vale_crossing()
	if "--ambience-retry" in OS.get_cmdline_user_args():
		await _check_ambience_retry()
		quit(int(failed))
		return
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
	check(AudioServer.get_bus_effect(0, 0) is AudioEffectHardLimiter, "missing output limiter")
	fx.observe(snapshot, "alden", 0)
	if "--shutdown" in OS.get_cmdline_user_args():
		await check_shutdown(fx, snapshot)
		return
	var duo := snapshot.duplicate(true)
	duo.party.append({"id": "1", "class_name": "Frostblade", "x": 1, "z": 0})
	var swing := {"actor": "1", "kind": "slash", "amount": 1}
	fx.observe(duo, "alden", 0)
	fx.impact(swing)
	var ally_gain: float = fx.get_child(-1).volume_db
	fx.last_play.erase("rime")
	duo.leader = 1
	fx.observe(duo, "alden", 0)
	fx.impact(swing)
	check(is_equal_approx(fx.get_child(-1).volume_db, ally_gain + 5.), "mix follows party handoff")
	fx.observe(snapshot, "alden", 0)
	var music := fx.score
	fx.scenery_at = Time.get_ticks_msec() + 30000
	for i in music.PARTS.size():
		var layer: AudioStreamOggVorbis = music.arrangement.get_sync_stream(i)
		check(layer.loop and is_equal_approx(layer.get_length(), 60), music.PARTS[i])
	await create_timer(.6).timeout
	check(music.playing and music.levels.x > .3 and music.levels.y == 0, "exploration")
	snapshot.combat = true
	fx.observe(snapshot, "fenn", 0)
	await create_timer(.5).timeout
	check(music.movement == 1 and music.balance[1] > .2, "reef movement")
	check(music.intensity == 1 and music.levels.y > .2 and music.levels.z == 0, "combat")
	snapshot.target = "b"
	fx.observe(snapshot, "fenn", 0)
	check(music.intensity == 1, "selection alone does not trigger boss music")
	snapshot.climax = true
	fx.observe(snapshot, "kest", 0)
	await create_timer(.5).timeout
	check(music.intensity == 2 and music.levels.z > .3, "boss")
	snapshot.combat = false
	snapshot.climax = false
	fx.observe(snapshot, "kest", 0)
	check(music.intensity == 2, "hold on brief disengage")
	await create_timer(1.2).timeout
	fx.observe(snapshot, "kest", 0)
	await create_timer(.6).timeout
	check(music.intensity == 0 and music.levels.z < .4, "return to field")
	fx.observe(snapshot, "brin", 0)
	music._process(.6)
	check(music.movement == 2 and music.balance[2] > .2, "mountain movement")
	fx.observe(snapshot, "alden", 2)
	music._process(.2)
	check(music.movement == 5, "night movement")
	fx.indoors = true
	fx.observe(snapshot, "alden", 2)
	music._process(.4)
	check(music.movement == 3, "shelter movement")
	fx.indoors = false
	fx.observe(snapshot, "kest", 0)
	music._process(.4)
	check(music.movement == 4, "ridge movement")
	var routes := []
	for zone in ["alden", "brin", "fenn", "kest", "mira", "oren", "rook", "sol", "vara"]:
		fx.observe(snapshot, zone, 0)
		check(music._route not in routes, "repeated music route at " + zone)
		routes.append(music._route)
	for group in [["alden", "mira"], ["brin", "rook", "sol"], ["fenn", "oren"], ["kest", "vara"]]:
		for minute in music.LEADS.size():
			var heard := []
			for zone in group:
				var lead: int = music.HOMELANDS[zone][minute]
				check(lead not in heard, "unchanged music on arrival in " + zone)
				heard.append(lead)
	for route in routes + [music.NIGHT, music.HALL]:
		var order: Array = route.duplicate()
		order.sort()
		check(order == range(music.LEADS.size()), "incomplete music route")
	fx.craft("craft")
	fx.play_effect("craft")
	fx.play_effect("owl")
	check(fx.voices == 2, "throttle stacked events")
	check(fx.get_child(-2).bus == &"Effects" and fx.get_child(-1).bus == &"Ambience", "routing")
	var wallet := {"gold": 5}
	var spoils := {"gold": 7, "loot_receipt": ["+2 gold", "Boots"]}
	fx.pickup(wallet, {"gold": 7})
	fx.pickup(wallet, {"gold": 5, "loot_receipt": []})
	check(fx.voices == 2, "no pickup cue without a receipt")
	fx.muted = true
	fx.pickup(wallet, spoils)
	fx.pickup(spoils, {"gold": 7, "loot_receipt": ["Boots"]})
	fx.play_effect("equip")
	check(fx.voices == 2 and AudioServer.is_bus_mute(0), "master mute")
	fx.muted = false
	fx.pickup(wallet, spoils)
	check(fx.voices == 3 and fx.get_child(-1).stream == fx.sounds.coins and fx.get_child(-1).bus == &"Effects", "one coin cue for a mixed pile")
	fx.pickup(spoils, {"gold": 7, "loot_receipt": ["Boots"]})
	check(fx.voices == 4 and fx.get_child(-1).stream == fx.sounds.strap and fx.get_child(-1).bus == &"Effects", "item pickup cue")
	await create_timer(3).timeout
	check(fx.voices == 0, "finished samples freed")
	var chest := spoils.duplicate(true)
	chest.events = [{"kind": "unseal", "x": -4., "z": 2.}]
	var last_coin: int = fx.last_play["retuned:coins"]
	fx.muted = true
	fx.pickup(wallet, chest)
	fx.muted = false
	await create_timer(.45).timeout
	check(not fx.last_play.has("retuned:detent") and fx.last_play["retuned:coins"] == last_coin, "muted chest must not replay")
	var reach_start := Time.get_ticks_msec()
	fx.pickup(wallet, chest, .34)
	check(fx.voices == 0, "no sound before reaching the latch")
	await create_timer(1.6).timeout
	var latch: int = fx.last_play.get("retuned:detent", -1)
	var hinge: int = fx.last_play.get("retuned:timber", -1)
	check(latch >= reach_start + 280 and latch < hinge and hinge < fx.last_play["retuned:coins"], "latch, lid, then reward")
	check(fx.voices == 0, "chest sound cleanup")
	fx.play_effect("bark", Vector2(-4, 2))
	var voice = fx.get_child(-1)
	check(voice is AudioStreamPlayer3D and voice.global_position.x == -4, "world position")
	check(voice.bus == &"Effects" and fx.listener.is_current(), "world routing")
	fx.footfall(Vector2(1.2, 0), "alden")
	check(fx.road == "timber" and fx.voices == 2, "bridge footsteps")
	snapshot.party[0].x = 32.
	fx.observe(snapshot, "alden", 0)
	check(fx.voices == 2, "warp must not play steps")
	fx.footfall(Vector2(33.22, 0), "vara")
	check(fx.road == "snow" and fx.voices == 3, "snow footsteps")
	fx.calls["0"] = "Pine Hunter"
	fx.impact({"kind": "attack", "actor": "0", "amount": 5}, Vector2(3, 1))
	check(fx.sounds.has("bow"), "ranged cue")
	fx.last_play.erase("guard")
	fx.last_play.erase("hit")
	fx.impact({"kind": "hit", "actor": "b", "amount": 0, "absorbed": 1, "projectile": "arrow"}, Vector2(3, 1), Vector2.INF, true)
	check(fx.last_play.has("guard") and not fx.last_play.has("hit"), "fully blocked arrow")
	await create_timer(1.).timeout
	check(fx.voices == 0, "3D cleanup")
	var walker := snapshot.party[0] as Dictionary
	walker.hero_id = "rook"
	walker.role = "Tank"
	walker.armor_type = "Plate"
	walker.starter_armor = "Leather"
	walker.x = -102.
	snapshot.world = {
		"sites": [],
		"areas": [
			{"story": "rook", "id": "rook_path_1", "w": 20, "d": 5, "x": -96, "z": 0},
			{"story": "vara", "id": "vara_path_1", "w": 5, "d": 20, "x": -160, "z": 0},
		],
	}
	fx.observe(snapshot, "rook", 0)
	snapshot.erase("world")
	walker.x += 1.2
	fx.observe(snapshot, "rook", 0)
	fx.footfall(Vector2(walker.x, walker.z), "rook", walker, snapshot.get("inventory"))
	check(fx.road == "scoria" and fx.garment == "strap", "starter gear and ash")
	check(fx.voices == 2 and fx.get_child(-1).bus == &"Effects", "armour layer")
	var coat := {"role": "Tank", "slot": "body", "armor_type": "Mail", "equipped": true}
	snapshot.inventory = [coat]
	coat.owner_id = "brin"
	check(fx._clothing(walker, snapshot.inventory) == "strap", "ignore another hero's gear")
	coat.owner_id = "rook"
	walker.x += 1.2
	fx.observe(snapshot, "rook", 0)
	walker.x += 1.2
	fx.observe(snapshot, "rook", 0)
	fx.footfall(Vector2(walker.x, walker.z), "rook", walker, snapshot.get("inventory"))
	check(fx.road == "stone" and fx.garment == "rings", "slate crossing and worn mail")
	coat.armor_type = "Plate"
	check(fx._clothing(walker, snapshot.inventory) == "lames", "plate foley")
	coat.armor_type = "Cloth"
	check(fx._clothing(walker, snapshot.inventory) == "sleeve", "cloth foley")
	walker.x = -160.
	fx.observe(snapshot, "vara", 0)
	walker.z += 1.2
	fx.observe(snapshot, "vara", 0)
	fx.footfall(Vector2(walker.x, walker.z), "vara", walker, snapshot.get("inventory"))
	check(fx.road == "glaze", "ice bridge")
	fx.footfall(Vector2(walker.x, walker.z), "vara", walker, snapshot.inventory, true)
	check(fx.road == "fin", "swimming hero should not play boots over a deck")
	walker.z += 1.2
	fx.observe(snapshot, "fenn", 0)
	fx.footfall(Vector2(walker.x, walker.z), "fenn", walker, snapshot.get("inventory"))
	check(fx.road == "fin", "submerged stroke")
	for cue in Feedback.REGIONAL.values():
		fx.play_effect(cue, Vector2(-156, 2))
		check(fx.get_child(-1).bus == &"Ambience", cue + " soundscape")
	for sound in (
		Feedback.ACCENTS.values()
		+ Feedback.ROAD_SOUNDS.values()
		+ Feedback.TRADES.values()
		+ Feedback.VOICES.values()
		+ Feedback.SURFACES.values()
		+ Feedback.CLOTHING.values()
		+ Feedback.REGIONAL.values()
		+ Feedback.DECK.values()
	):
		check(ResourceLoader.exists("res://audio/sfx/" + sound + ".wav"), sound)
	var climate := preload("res://field_climate.gd").new()
	var sky := preload("res://atmosphere.gd").new()
	var camera := Camera3D.new()
	root.add_child(sky)
	root.add_child(camera)
	sky.setup(null, camera)
	root.add_child(climate)
	climate.setup(sky)
	var calls := []
	for zone in music.HOMELANDS:
		climate.update(Vector3.ZERO, zone, false)
		var bed: AudioStreamPlayer = climate.players[climate.sound]
		check(bed.playing and bed.stream.get_length() > 0., zone + " silent environment")
		var cue: String = Feedback.ACCENTS[zone]
		var accent: AudioStreamWAV = load("res://audio/sfx/" + cue + ".wav")
		check(not accent.data.is_empty() and accent.data not in calls, zone + " missing or repeated call")
		calls.append(accent.data)
		print("Arrival ", zone, " ", climate.sound, " ", cue)
	check(calls.size() == 9, "Incomplete regional sound coverage")
	climate.update(Vector3.ZERO, "alden", false, true)
	music.reading = true
	await create_timer(1.75).timeout
	check(is_equal_approx(music.volume_db, -4.5), "dialogue ducking")
	check(
		climate.players.river.volume_db < -17. and climate.players.drizzle.volume_db < -29.,
		"indoor ambience"
	)
	music.reading = false
	climate.update(Vector3.ZERO, "alden", false, false)
	await create_timer(1.75).timeout
	check(is_zero_approx(music.volume_db), "dialogue release")
	check(is_equal_approx(climate.players.river.volume_db, -10.), "outdoor ambience")
	check(fx.voices == 0, "movement and ambience cleanup")
	snapshot.combat = true
	var foe := {"id": "native", "kind": "bat", "model": "reef_mantis", "hp": 8,
		"x": walker.x + 2., "z": walker.z, "aggro": 5, "cast": "mark", "windup_cue": "surge",
		"aoe_x": walker.x, "aoe_z": walker.z, "radius": 2., "remaining": 1.}
	snapshot.enemies = [foe]
	fx.observe(snapshot, "fenn", 0)
	check(fx.sounds.has("clack") and fx.calls.native == "reef_mantis", "mantis warning")
	var first: int = fx.last_play.get("clack", -1)
	await create_timer(.21).timeout
	fx.observe(snapshot, "fenn", 0)
	check(fx.last_play.get("clack") == first, "one cue per warning")
	foe.cast = ""
	fx.observe(snapshot, "fenn", 0)
	check(fx.windups.is_empty(), "interrupted cue reset")
	foe.model = "kiln_newt"
	foe.cast = "vent"
	foe.windup_cue = "vent"
	fx.observe(snapshot, "rook", 0)
	check(fx.sounds.has("hiss"), "newt windup")
	foe.cast = "pulse"
	foe.windup_cue = "vent_pulse"
	fx.observe(snapshot, "rook", 0)
	check(fx.sounds.has("crackle"), "follow-up cue")
	# Test shared source samples in the same frame as a party action.
	fx.play_effect("rime", Vector2.ZERO)
	for row in [
		["vent", "fracture", 0.], ["surge", "breaker", 0.], ["acid", "splash", .69], ["briar_swarm", "wings", 1.58],
		["rockfall", "fracture", .79], ["choir", "rime", .5], ["forge", "anvil", .8], ["keel", "breaker", .68],
	]:
		var event := {"label": row[0], "x": -2., "z": 3.}
		var before := fx.voices
		fx.rupture(event)
		fx.rupture(event)
		check(fx.voices == before + 1, row[0] + " one voice per release")
		var release = fx.get_child(-1)
		var sound: String = row[1]
		if row[2] > 0.:
			check(is_equal_approx(release.pitch_scale, row[2]), row[0] + " pitch")
		check(release.volume_db <= -11. and release.max_db == release.volume_db, "release gain")
		check(release is AudioStreamPlayer3D and release.bus == &"Effects", "release routing")
		check(release.stream == fx.sounds.get(sound), sound)
		check(release.global_position == Vector3(-2, 1, 3), "marked ground")
	await create_timer(1.4).timeout
	check(fx.voices == 0, "native cue cleanup")
	for row in [["bolt", "clack", 1.08], ["scatter", "clack", .82], ["lantern", "rime", 1.22], ["vent_pulse", "fracture", .68], ["levy_seal", "anvil", .72], ["levy_interest", "rime", .83], ["levy_debt", "coins", .64]]:
		var before := fx.voices
		for repeat in 2:
			fx.rupture({"label":row[0], "x":246., "z":-106.})
		var stamp := fx.get_child(-1) as AudioStreamPlayer3D
		check(fx.voices == before + 1 and stamp.stream == fx.sounds[row[1]], row[0] + " voice")
		check(stamp.bus == &"Effects" and is_equal_approx(stamp.pitch_scale, row[2]), row[0] + " routing")
		check(stamp.global_position == Vector3(246., 1., -106.) and stamp.volume_db <= -11., row[0] + " position and gain")
	fx.mill_paddle(Vector2(1.2, -4.))
	var paddle := fx.get_child(-1) as AudioStreamPlayer3D
	check(paddle.global_position == Vector3(1.2, 1., -4.) and paddle.bus == &"Ambience", "mill paddle")
	check(paddle.volume_db <= -23. and paddle.pitch_scale < .75, "quiet mill paddle")
	for tone in [.5, .375]:
		var before := fx.voices
		fx.chapel_bell(Vector2(230., -47.), tone)
		check(fx.voices == before + 2, "vault bell and overtone")
		var note := fx.get_child(-2) as AudioStreamPlayer3D
		var overtone := fx.get_child(-1) as AudioStreamPlayer3D
		check(is_equal_approx(note.pitch_scale, tone), "vault bell pitch")
		check(is_equal_approx(overtone.pitch_scale, tone * 2.005), "vault bell overtone")
		check(note.global_position == Vector3(230., 1., -47.) and note.bus == &"Effects", "vault bell location")
	await create_timer(3.2).timeout
	for row in [["toll", .5], ["toll_shards", .75], ["toll_final", .334]]:
		var event := {"label": row[0], "x": 298., "z": 1.15}
		var before := fx.voices
		fx.rupture(event)
		fx.rupture(event)
		check(fx.voices == before + 1, row[0] + " duplicate toll")
		var bell := fx.get_child(-1) as AudioStreamPlayer3D
		check(bell.stream == fx.sounds.shell_bell and bell.bus == &"Effects", "bell routing")
		check(is_equal_approx(bell.pitch_scale, row[1]), row[0] + " wrong overtone")
		check(bell.max_db == bell.volume_db and bell.volume_db <= -11., "bell gain")
		check(bell.global_position == Vector3(298., 1., 1.15), "bell position")
	await create_timer(3.7).timeout
	check(fx.voices == 0, "toll cleanup")
	var longest := 0.
	for row in [
		["dive", "wings", .81], ["rigging_echo", "briar", 1.], ["howl", "bark", .76],
		["flood", "breaker", 1.16], ["drain", "mend", .86],
		["undertow", "tide", .66], ["undertow_echo", "splash", .81],
	]:
		var event := {"label": row[0], "x": 483., "z": 123.}
		var before := fx.voices
		fx.rupture(event)
		fx.rupture(event)
		check(fx.voices == before + 1, row[0] + " duplicate wave")
		var wave := fx.get_child(-1) as AudioStreamPlayer3D
		check(wave.stream == fx.sounds[row[1]] and wave.bus == &"Effects", "wave routing")
		check(is_equal_approx(wave.pitch_scale, row[2]), row[0] + " wrong pitch")
		check(wave.max_db == wave.volume_db and wave.volume_db <= -11., "wave gain")
		check(wave.global_position == Vector3(483., 1., 123.), "wave position")
		longest = maxf(longest, wave.stream.get_length() / wave.pitch_scale)
	check(longest < 1.9, "wave overlaps the aftershock")
	await create_timer(longest + .55).timeout
	check(fx.voices == 0, "wave cleanup")
	camera.queue_free()
	sky.queue_free()
	# Close during both a spatial ambience cue and a non-spatial UI sound.
	# Releasing only the score leaves an active WAV on the Dummy mixer.
	fx.play_effect("chime", Vector2.ZERO)
	fx.play_effect("owl")
	await create_timer(.12).timeout
	check(fx.voices == 2, "both exit cues still playing")
	await fx.drain(climate.players.values())
	climate.queue_free()
	check(not fx.score.playing, "score stopped")
	fx.play_effect("notice")
	check(fx.voices == 0, "ignore late cue after shutdown")
	await process_frame
	for child in fx.get_children():
		if child != fx.score:
			check(
				not (child is AudioStreamPlayer or child is AudioStreamPlayer3D),
				"release both WAV players on exit"
			)
	fx.queue_free()
	await create_timer(.3).timeout
	if not failed:
		print("Kithlands audio transitions, bus routing, mute and voice cleanup passed.")
	quit(int(failed))

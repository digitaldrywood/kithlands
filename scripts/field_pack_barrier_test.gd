extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_pack_barrier_test.gd"

class MockLink extends Node:
	func reveal() -> void:
		pass


class MockGame extends Node:
	var link := MockLink.new()
	var booted := true
	var founding := false
	var received := []
	var prepared := []
	var frontier := false
	var world := {"wilderness": {"x": 0., "z": 381., "w": 218., "d": 530.}}

	func prepare_ferry(frame: Dictionary) -> void:
		frontier = true
		prepared.append(frame)
		await RenderingServer.frame_post_draw
		await RenderingServer.frame_post_draw

	func prepare_world(map: Dictionary) -> void:
		prepared.append(map)

	func receive(frame: Dictionary) -> void:
		received.append(frame)


func _initialize() -> void:
	_run.call_deferred()


func _draw_ready_frame() -> void:
	# The dummy rendering backend has no physical frame to present.
	if DisplayServer.get_name() == "headless":
		RenderingServer.frame_post_draw.emit()
	else:
		await RenderingServer.frame_post_draw


func _run() -> void:
	var game := MockGame.new()
	root.add_child(game)
	game.add_child(game.link)
	var packs := preload("res://world_packs.gd").new()
	game.add_child(packs)
	packs.game = game
	packs.message = Label.new()
	packs.retry = Button.new()
	packs.bar = ProgressBar.new()
	for control in [packs.message, packs.retry, packs.bar]:
		packs.add_child(control)
	for pack in packs.ENCOUNTER_RIGS + packs.REGALIA:
		packs.heroes.missing = {pack: {}}
		assert(packs._missing_encounters())
	for rig in ["bat", "goblin", "kiln_newt", "reef_mantis", "slime", "wolf"]:
		packs.heroes.missing = {rig: {}}
		packs.heroes.listeners = {rig: []}
		var origin := {"x": 0., "z": 0.}
		var creature := {"x": 0., "z": 49., "kind": rig}
		packs._encounter(origin, creature)
		assert(packs.heroes.listeners[rig].is_empty() and packs.assembling.is_empty())
		creature.z = 48.
		packs._encounter(origin, creature)
		assert(packs.heroes.listeners[rig].size() == 1 and packs.assembling.is_empty())
		creature.z = packs.ACTOR_RADIUS
		packs._encounter(origin, creature)
		assert(packs.assembling.has(rig) and packs.heroes.listeners[rig].size() == 1)
		packs.assembling.clear()
	packs.heroes.missing = {"boss": {}, "archivist": {}}
	packs.heroes.listeners = {"boss": [], "archivist": []}
	var leader := {"x": 3., "z": 7.}
	var queen := {"x": 3., "z": 56., "kind": "bat", "model": "boss"}
	packs._encounter(leader, queen)
	assert(packs.heroes.listeners.boss.is_empty() and packs.assembling.is_empty())
	queen.z = 55.
	packs._encounter(leader, queen)
	assert(packs.heroes.listeners.boss.size() == 1 and packs.assembling.is_empty())
	queen.z = 7. + packs.ACTOR_RADIUS
	packs._encounter(leader, queen)
	assert(packs.heroes.listeners.boss.size() == 1 and packs.assembling.has("boss"))
	packs._encounter(leader, {"x": 3., "z": 7., "kind": "archivist"})
	assert(packs.assembling.has("archivist"))
	for library in ["sovereigns", "sentinels", "river_crowns"]:
		packs.heroes.missing[library] = {}
		packs.heroes.listeners[library] = []
	var hound := {"id":"guard", "kind":"warden_hound", "model":"wolf", "livery":"888888", "x":3., "z":56.}
	packs._encounter(leader, hound)
	assert(packs.heroes.listeners.sovereigns.is_empty())
	hound.z -= 1.
	packs._encounter(leader, hound)
	assert(packs.heroes.listeners.sovereigns.size() == 1 and not packs.assembling.has("sovereigns"))
	hound.z = leader.z + packs.RELEASE_RADIUS
	hound.id = "origin_mira_guard"
	packs._encounter(leader, hound)
	assert(not packs.assembling.has("sovereigns"))
	packs._encounter(leader, hound, "mira")
	assert(packs.assembling.has("sovereigns"))
	packs._encounter(leader, {"id":"vault_yew", "kind":"wolf", "x":3., "z":7., "hp":0})
	packs._encounter(leader, {"id":"guide", "kind":"relay_keeper", "model":"tollkeeper", "x":3., "z":7.})
	assert(packs.assembling.has("sentinels") and packs.assembling.has("river_crowns"))
	packs.heroes.listeners.clear()
	packs.bar.max_value = 1000
	packs.assembling = {"a": true, "b": true}
	packs.heroes.missing = {"a": {"bytes": 200}, "b": {"bytes": 500}}
	assert(not packs._missing_encounters())
	packs._process(0)
	assert(packs.bar.value == 300)
	packs.assembling.erase("b")
	packs._process(0)
	assert(packs.bar.value == 800)
	packs.heroes.missing.a.bytes = 400
	packs._process(0)
	assert(packs.bar.value == 800)
	packs.heroes.missing.clear()
	packs._process(0)
	assert(packs.bar.value == 990)
	for order in ["land_first", "rigs_first", "bad_land", "bad_rig"]:
		var frame := {"order": order}
		game.received.clear()
		game.link.set_process(false)
		packs.pending = frame
		packs.assembling = {"a": true, "b": true}
		packs.loading_land = true
		packs.retry.hide()
		packs.show()
		if order == "land_first":
			packs.loading_land = false
			packs._check_ready()
		elif order == "bad_land":
			packs._failed()
		packs._joined("a", order != "bad_rig")
		assert(game.received.is_empty() and not packs.retry.visible)
		assert(not game.link.is_processing())
		packs._joined("b", true)
		if packs.loading_land:
			assert(game.received.is_empty() and not packs.retry.visible)
			packs.loading_land = false
			packs._check_ready()
		if order.begins_with("bad"):
			assert(packs.retry.visible and game.received.is_empty())
			assert(not game.link.is_processing())
			packs._retry()
		if game.received.is_empty():
			assert(not game.link.is_processing())
			await _draw_ready_frame()
		assert(game.link.is_processing() and game.received == [frame])
		assert(not packs.visible and packs.pending.is_empty() and packs.assembling.is_empty())
	# Keep a pending company frozen even when core scenery finishes early.
	# A superseding frame may have identical contents but a different identity.
	for order in ["slow", "failed", "replaced", "fast", "cold", "old_map", "homeland", "lost_land", "frontier", "sunwash", "creator", "return"]:
		game.booted = order == "return"
		game.founding = order == "creator"
		packs.key = order if order in ["frontier", "sunwash"] else ""
		if order in ["homeland", "lost_land", "creator"]:
			packs.key = "rook"
		packs.loading_land = order == "lost_land"
		var frame := {"world": {"id": order, "vault": [] if order == "old_map" else [{}]}}
		game.received.clear()
		game.prepared.clear()
		game.link.set_process(false)
		packs.pending = frame
		packs.assembling = {"alden": true, "b": true}
		packs.retry.hide()
		packs.show()
		if order == "slow":
			packs._stage_arrival(frame)
		else:
			packs.assembling.region = true
			packs._joined("region", true)
		if order == "lost_land":
			packs._failed()
		elif order == "failed":
			packs._joined("alden", false)
		elif order == "replaced":
			packs.pending = frame.duplicate(true)
		elif order == "fast":
			packs._joined("alden", true)
			packs._joined("b", true)
		await create_timer(0.15).timeout
		assert(game.prepared == ([frame.world] if order in ["slow", "cold", "homeland"] else []))
		if order != "fast":
			assert(game.received.is_empty() and not game.link.is_processing())
			if order != "failed":
				packs._joined("alden", true)
			packs._joined("b", true)
			if order in ["failed", "lost_land"]:
				assert(packs.retry.visible and game.received.is_empty())
				packs._retry()
		if game.received.is_empty():
			assert(not game.link.is_processing())
			await _draw_ready_frame()
		assert(game.link.is_processing() and game.received == [frame])
	packs.shade = ColorRect.new()
	packs.summon = Label.new()
	packs.heading = Label.new()
	packs.backdrop = TextureRect.new()
	for control in [packs.shade, packs.summon, packs.heading, packs.backdrop]:
		packs.add_child(control)
	packs.summon.hide()
	var home := {"hero_id": "fenn", "x": -450., "z": 0.}
	var land := {"vault": [{}], "origins": [{"id": "fenn", "x": -450.}, {"id": "alden", "x": -300.}]}
	var solo := {"leader": 0, "party": [home], "quests": null}
	packs.heroes.missing = {"alden": {"bytes": 350}}
	packs.heroes.listeners = {"alden": []}
	assert(not packs.waiting(solo, land))
	packs.index = {"unused": {}}
	assert(not packs.waiting(solo, land))
	assert(not packs.waiting(solo.merged({"quests": [{"id": "mine", "done": false}]}, true), land))
	assert(not packs.waiting(solo.merged({"roster": [{"id": "alden"}]}), land))
	assert(packs.heroes.listeners.alden.is_empty())
	for sample in [
		{"party": [home, {"hero_id": "alden"}]},
		{"roster": [{"id": "alden", "locker": {}}]},
		{"party": [home.merged({"x": -300.}, true)]},
		{"party": [home.merged({"x": -packs.VALE_APPROACH}, true)]},
		{"party": [home.merged({"x": 310.}, true)]},
		{"quests": [{"id": "mine", "done": true}]},
		{"river_crowd": true},
		{"world": {"vault": []}},
		{"world": {}},
	]:
		game.received.clear()
		packs.heroes.missing = {"alden": {"bytes": 350}}
		packs.heroes.listeners = {"alden": []}
		var frame := solo.merged(sample, true)
		game.booted = not frame.has("world")
		game.prepared.clear()
		assert(packs.waiting(frame, land) and not game.link.is_processing())
		if not game.booted:
			await create_timer(0.15).timeout
			assert(game.prepared.is_empty() and game.received.is_empty())
			game.booted = true
		assert(packs.assembling == {"alden": true} and packs.heroes.listeners.alden.size() == 1)
		packs.heroes.missing.clear()
		packs._joined("alden", true)
		await _draw_ready_frame()
		assert(game.received == [frame] and not packs.waiting(frame, land))
	packs.index = {"frontier": {}}
	for promoted in [false, true]:
		game.received.clear()
		packs.scouted.erase("wolf")
		packs.heroes.missing = {"wolf": {"bytes": 300}}
		packs.heroes.listeners = {"wolf": []}
		var hunter := {"x": 29., "z": 7., "kind": "warden_hound", "model": "wolf"}
		var frame := {"leader": 0, "party": [{"hero_id": "alden", "x": 3., "z": 7.}], "enemies": [hunter]}
		if promoted:
			hunter.x = 42.
			assert(not packs.waiting(frame, {}) and game.link.is_processing())
			assert(packs.heroes.listeners.wolf.size() == 1)
			hunter.x = 29.
		assert(packs.waiting(frame, {}) and not game.link.is_processing())
		packs._joined("wolf", false)
		assert(packs.retry.visible and game.received.is_empty() and not game.link.is_processing())
		packs._retry()
		assert(game.link.is_processing() and game.received == [frame])
		assert(packs.waiting(frame, {}) and not game.link.is_processing())
		packs.heroes.missing.erase("wolf")
		packs._joined("wolf", true)
		await _draw_ready_frame()
		assert(game.link.is_processing() and game.received == [frame, frame])
		assert(not packs.waiting(frame, {}))
	for order in ["fast", "slow", "failed", "startup", "mixed"]:
		game.booted = order != "startup"
		game.received.clear()
		packs.heroes.missing = {"mount_bay": {"bytes": 400}}
		packs.heroes.listeners = {"mount_bay": []}
		if order == "mixed":
			packs.heroes.missing.vale = {"bytes": 500}
			packs.heroes.listeners.vale = []
		var frame := {"leader": 0, "party": [{"hero_id": "alden", "x": 3., "z": 7.}], "mount": {"model": "bay", "name": "Riverfolk Bay", "riding": true}}
		assert(packs.waiting(frame, {}) and not game.link.is_processing())
		var alone: bool = order != "startup" and order != "mixed"
		assert(packs.calling == alone and packs.visible != alone)
		if order == "slow":
			packs.started -= 400
			packs._process(0.)
			assert(packs.visible and packs.summon.visible and not packs.shade.visible)
			assert(packs.summon.text.contains(frame.mount.name))
		if order == "mixed":
			packs._joined("vale", true)
		assert(game.received.is_empty())
		packs._joined("mount_bay", order != "failed")
		if order == "failed":
			assert(packs.visible and packs.retry.visible and packs.shade.visible)
			assert(not packs.summon.visible and not game.link.is_processing())
			assert(game.received.is_empty() and packs.message.text.contains("mount"))
			packs._retry()
		elif not alone:
			await _draw_ready_frame()
		assert(not packs.calling and not packs.visible and packs.shade.visible)
		assert(game.link.is_processing() and game.received == [frame])
	game.booted = true
	packs.index = {"unrelated": {}}
	packs.heroes.missing.clear()
	for cancel in ["before", "during", "landing", "complete"]:
		game.frontier = false
		game.prepared.clear()
		game.received.clear()
		var road := {"leader": 0, "party": [{"hero_id": "brin", "x": 0., "z": 162.}]}
		assert(packs.waiting(road, game.world) and not game.link.is_processing())
		if cancel == "before":
			packs.pending = road.duplicate(true)
		await _draw_ready_frame()
		assert(game.received.is_empty() and not game.link.is_processing())
		assert(game.frontier == (cancel != "before"))
		if cancel == "during":
			packs.pending = road.duplicate(true)
		await _draw_ready_frame()
		assert(game.received.is_empty() and not game.link.is_processing() and packs.visible)
		if cancel == "landing":
			packs.pending = road.duplicate(true)
		await _draw_ready_frame()
		if cancel != "complete":
			assert(game.received.is_empty() and not game.link.is_processing())
			continue
		assert(game.link.is_processing() and not packs.visible)
		assert(game.received.size() == 1 and is_same(game.received[0], road))
		assert(game.prepared.size() == 1 and not packs.waiting(road, game.world))
	game.free()
	print("Pack completion order, camp staging, failures and retry passed")
	quit()

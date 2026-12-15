extends SceneTree
## Exercise the real snapshot receiver with one frozen party and a moving
## window over every enemy position. Only use a disposable drill server.
var failures := 0
var game
var party_size := 0


func _initialize() -> void:
	_run.call_deferred()


func check(ok: bool, label: String) -> void:
	if not ok:
		failures += 1
		if failures <= 6:
			push_error(label)


func _step(packet: Dictionary) -> void:
	game.receive(packet)
	await process_frame
	await process_frame


func _stats(label: String) -> void:
	print(label, " foes=", game.actors.size() - party_size, " nodes=", get_node_count(),
		" bytes=", OS.get_static_memory_usage(), " materials=", preload("res://field_hide.gd").cache.size(),
		" resources=", Performance.get_monitor(Performance.OBJECT_RESOURCE_COUNT), " orphans=", Performance.get_monitor(Performance.OBJECT_ORPHAN_NODE_COUNT))


func _run() -> void:
	if not OS.get_environment("FIELD_PORT").is_valid_int():
		quit(1)
		return
	create_timer(120.).timeout.connect(func(): quit(1))
	game = preload("res://expedition.tscn").instantiate()
	root.add_child(game)
	while not game.booted:
		await process_frame
	game.link.set_process(false)
	while game.link.in_flight:
		await process_frame
	game.curtain.hide()
	var base: Dictionary = game.state.duplicate(true)
	party_size = base.party.size()
	if party_size != 3 or base.enemies.size() < 100:
		push_error("Use an isolated practice trio")
		quit(1)
		return
	base.events = []
	base.target = ""
	base.combat = false
	var here: Vector3 = game.point(base.party[int(base.leader)])
	var party_ids := []
	for hero in base.party:
		party_ids.append(game.actors[hero.id].get_instance_id())
	await _step(base)
	_stats("Start")
	var packet := base.duplicate(true)
	for lap in 3:
		await _visit(base, here, packet)
		await _step(base)
		_stats("Return %d" % (lap + 1))
	await _measure(base, here, party_ids)


func _visit(base: Dictionary, here: Vector3, packet: Dictionary) -> void:
	var peak := 0
	var expected_peak := 0
	for center in base.enemies:
		var offset: Vector3 = here - game.point(center)
		var expected := 0
		for i in base.enemies.size():
			var enemy: Dictionary = packet.enemies[i]
			var at: Vector3 = game.point(base.enemies[i]) + offset
			enemy.x = at.x
			enemy.z = at.z
			if at.distance_to(here) <= 35.:
				expected += 1
		await _step(packet)
		check(game.actors.has(center.id), "Missing nearby foe " + str(center.id))
		var count: int = game.actors.size() - party_size
		peak = maxi(peak, count)
		expected_peak = maxi(expected_peak, expected)
		check(count <= expected, "Retained %d foes, only %d in range" % [count, expected])
	print("Visited ", base.enemies.size(), " positions. Peak ", peak, " within radius ", expected_peak)


func _measure(base: Dictionary, here: Vector3, party_ids: Array) -> void:
	var times := PackedInt64Array()
	for i in 80:
		var start := Time.get_ticks_usec()
		game.receive(base)
		times.append(Time.get_ticks_usec() - start)
	times.sort()
	print("Return snapshot median ", times[40], " us, p95 ", times[76], " us")
	for i in party_size:
		check(game.actors[base.party[i].id].get_instance_id() == party_ids[i], "Party rig replaced")
	await _boundaries(base, here)
	print("Residency failures ", failures)
	await game.shutdown(int(failures > 0))


func _boundaries(base: Dictionary, here: Vector3) -> void:
	var packet := base.duplicate(true)
	var enemy: Dictionary = packet.enemies[0]
	packet.enemies = [enemy]
	enemy.x = here.x + 26.
	enemy.z = here.z
	await _step(packet)
	check(game.actors.size() == party_size + 1, "Missing IDs remained in the scene")
	var original: int = game.actors[enemy.id].get_instance_id()
	check(not game.actors[enemy.id].visible, "Unselected distant patrol exposed")
	packet.target = enemy.id
	await _step(packet)
	check(game.actors[enemy.id].visible, "Lost selected patrol at the pursuit boundary")
	packet.target = ""
	await _step(packet)
	check(not game.actors[enemy.id].visible, "Cleared target remained visible")
	for distance in [29., 35., 26., 24.]:
		enemy.x = here.x + distance
		await _step(packet)
		check(game.actors.has(enemy.id) and game.actors[enemy.id].get_instance_id() == original,
			"Rebuilt inside retention band")
	enemy.x = here.x + 36.
	await _step(packet)
	check(not is_instance_id_valid(original), "Distant body still alive")
	enemy.x = here.x + 28.
	await _step(packet)
	check(not game.actors.has(enemy.id), "Created too early")
	enemy.x = here.x + 2.
	enemy.hp = 0
	enemy.loot_id = "dropped"
	await _step(packet)
	var body = game.actors[enemy.id]
	check(body.down and not body.visible and not body._falling, "Replayed an old death")
	enemy.hp = enemy.max_hp
	enemy.loot_id = ""
	await _step(packet)
	check(body.visible and not body.down, "Respawn did not restore the live model")
	enemy.hp = 0
	await _step(packet)
	check(body.down and body._falling, "Nearby death did not animate")

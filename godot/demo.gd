extends Node
# Scripted tour of the same controls and server used by the playable client.
var game
var prefix: String


func capture(label: String) -> void:
	await RenderingServer.frame_post_draw
	var error := get_viewport().get_texture().get_image().save_png(prefix + "-" + label + ".png")
	if error != OK:
		fail("Screenshot failed")


func fail(reason: String) -> void:
	push_error(reason)
	get_tree().quit(1)


func settle() -> void:
	var limit := 600
	while game.mode != game.Mode.FREE:
		await get_tree().process_frame
		limit -= 1
		if limit <= 0 or game.mode == game.Mode.OFFLINE:
			fail("No reply from adventure server")
			return
	await get_tree().create_timer(0.32).timeout


func click(id: String) -> void:
	if not game.hud.buttons.has(id):
		fail("Missing action: " + id)
		return
	game.hud.buttons[id].pressed.emit()
	await settle()
	print(id, " | ", game.state.message, " | ", game.state.objective)


func start(scene, path: String) -> void:
	game = scene
	prefix = path
	await settle()
	await capture("01-camp")
	await click("plant")
	await click("gather")
	await click("rest")
	await capture("02-flax")
	for n in range(1, 4):
		if n == 3:
			game.hud.roster.get_child(2).pressed.emit()
			game.hud.line.pressed.emit()
			await get_tree().create_timer(0.7).timeout
			await capture("07-column")
			game.hud.line.pressed.emit()
			game.hud.roster.get_child(1).pressed.emit()
			game.choose_look(2)
		game.hud.buttons.fight.pressed.emit()
		await get_tree().create_timer(1.5).timeout
		if n == 3:
			await capture("08-party")
		await settle()
		if n == 3:
			await capture("09-boss")
		for turn in range(25):
			if not game.state.enemy:
				break
			var command := "attack"
			if game.state.objective.contains("Guard") and game.hud.buttons.has("guard"):
				command = "guard"
			await click(command)
		if game.state.wins != n:
			fail("Failed encounter %d" % n)
			return
		await get_tree().create_timer(0.5).timeout
		if n == 3:
			break
		game.choose_look(1)
		await click("recruit")
		if n == 1:
			await click("harvest")
			await click("craft")
			await capture("04-weave")
		await click("rest")
		if n == 2:
			await capture("06-recruits")
	await capture("10-victory")
	print(
		"OLD MILL COMPLETE ",
		game.state.party.size(),
		" party, ",
		game.state.wins,
		" wins, ",
		game.state.gear
	)
	await get_tree().create_timer(1.3).timeout
	get_tree().quit()

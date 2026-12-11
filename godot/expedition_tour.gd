extends Node

var game
var prefix: String


func shot(label: String) -> void:
	await RenderingServer.frame_post_draw
	var image := get_viewport().get_texture().get_image()
	var code := image.save_png(prefix + "-" + label + ".png")
	print(
		"FIELD PROOF ",
		label,
		" ",
		code,
		" position ",
		game.center,
		" ",
		game.state.get("message", "")
	)


func pause(seconds: float) -> void:
	await get_tree().create_timer(seconds).timeout


func key(code: Key) -> void:
	for down in [true, false]:
		var input := InputEventKey.new()
		input.keycode = code
		input.pressed = down
		Input.parse_input_event(input)
		await get_tree().process_frame


func run(parent: Node, file: String) -> void:
	game = parent
	prefix = file
	await pause(2)
	if not game.booted:
		await shot("failed")
		get_tree().quit(1)
		return
	await shot("camp")
	if OS.get_environment("FIELD_ORIGINS"):
		await explore_origins()
		return
	await key(KEY_M)
	await pause(0.3)
	await shot("atlas")
	await key(KEY_M)
	await key(KEY_TAB)
	await pause(0.3)
	await shot("selected")
	game.navigate(Vector2(2.4, 0))
	await pause(1.55)
	await shot("bridge")
	await pause(1.2)
	await key(KEY_2)
	await pause(0.18)
	await key(KEY_1)
	await pause(0.4)
	await shot("combat")
	for i in range(8):
		await pause(1)
		if game.state.combat:
			if game.state.skills[0].remaining <= 0:
				await key(KEY_1)
		else:
			break
	await shot("reward")
	game.order("use:recruit")
	await pause(4)
	await shot("roster")
	game.bag.handle_escape()
	await key(KEY_B)
	await pause(0.25)
	await shot("bag")
	await key(KEY_ESCAPE)
	game.order("use:warden")
	await pause(6)
	await shot("journal")
	await key(KEY_ESCAPE)
	await pause(0.4)
	await shot("village")
	get_tree().quit()


func explore_origins() -> void:
	await key(KEY_R)
	await pause(0.45)
	await shot("roster")
	game.bag.handle_escape()
	for id in OS.get_environment("FIELD_ORIGINS").split(","):
		game.order("story:" + id)
		await pause(1.4)
		await shot(id + "-arrival")
		if game.state.story.id != id:
			push_error("Failed to enter " + id)
			get_tree().quit(1)
			return
		if OS.get_environment("FIELD_SHORT"):
			game.order("story:leave")
			await pause(0.8)
			continue
		await key(KEY_M)
		await pause(0.4)
		await shot(id + "-map")
		await key(KEY_M)
		var previous := ""
		var seen := {}
		for tick in range(240):
			var frame: Dictionary = game.state
			if not frame.story.id:
				break
			var task: String = frame.story.action
			if frame.combat:
				if not seen.has(task):
					await shot(id + "-battle-" + str(seen.size()))
					seen[task] = true
				await act(frame)
			elif previous != task or (not frame.path and tick % 6 == 0):
				if previous != task:
					await shot(id + "-step-" + str(task.right(1)))
				previous = task
				game.order(task)
			await pause(0.55)
		await pause(0.6)
		await shot(id + "-company")
		print(
			"CHAPTER ",
			id,
			" ",
			game.state.party.size(),
			" ",
			game.state.level,
			" ",
			game.state.message
		)
		if (
			game.state.story.id
			or not game.state.roster.any(func(h): return h.id == id and h.available)
		):
			push_error("Incomplete " + id)
			get_tree().quit(1)
			return
	get_tree().quit()


func act(frame: Dictionary) -> void:
	if frame.remaining > 0:
		return
	var windup: bool = frame.enemies.any(func(e): return e.id == frame.target and e.remaining > 0)
	var urgent: bool = frame.party.any(func(m): return m.hp > 0 and m.hp < m.max_hp * 0.45)
	for i in [4, 1, 3, 6, 0, 2, 5]:
		if i in [4, 1] and not windup:
			continue
		if i in [3, 6] and not urgent:
			continue
		var skill: Dictionary = frame.skills[i]
		if skill.locked or skill.remaining > 0:
			continue
		await key(KEY_1 + i)
		return

extends SceneTree
## Connect to a disposable TestReckoningDrillSave server on FIELD_PORT.
## Observe the first presented frame and the first impact without driving AI.
var game
var out := OS.get_environment("STUDIO_OUT")
var saved := false
var wave := false
var evade := OS.get_environment("FIELD_EVADE") == "1"
var escaped := false
var healing_loss := 0
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	if not DirAccess.dir_exists_absolute(out) or not OS.get_environment("FIELD_PORT").is_valid_int():
		push_error("Set STUDIO_OUT and FIELD_PORT to an isolated fight")
		quit(1)
		return
	game = load("res://expedition.tscn").instantiate()
	root.add_child(game)
	game.link.snapshot.connect(_frame)
	await create_timer(48.).timeout
	push_error("Missing release or incomplete capture")
	game.shutdown(1)


func _frame(data: Dictionary) -> void:
	if not saved and data.get("combat", false):
		saved = true
		var leader: Dictionary = data.party[int(data.leader)]
		var start := Vector2(leader.x, leader.z)
		if not game.frontier.visible or Vector2(game.center.x, game.center.z).distance_to(start) > 1.:
			push_error("First frame missed the arena")
			failed = true
		_shot("warning")
	if evade and escaped and not data.party[0].get("wound", 0.):
		evade = false
		await _shot("recovered")
		game.shutdown(int(failed or not saved))
		return
	for hit in data.get("events", []):
		if evade and wave and not escaped and hit.kind == "rupture":
			Input.action_release("ui_right")
			escaped = true
			var leader: Dictionary = data.party[0]
			var gap: float = Vector2(leader.x - hit.x, leader.z - hit.z).length() - hit.radius
			print("Aftershock clearance ", gap, " healing loss ", leader.get("heal_loss", 0))
			if gap <= 0. or healing_loss <= 0 or leader.get("heal_loss", 0) != healing_loss:
				failed = true
			await _shot("evaded")
			return
		if not wave and hit.kind == "rupture":
			wave = true
			print("RELEASE ", hit)
			await create_timer(.17).timeout
			await _shot("release")
			if evade:
				healing_loss = data.party[0].get("heal_loss", 0)
				Input.action_press("ui_right")
				return
			await create_timer(.65).timeout
			await _shot("after")
			game.shutdown(int(failed or not saved))


func _shot(tag: String) -> void:
	await RenderingServer.frame_post_draw
	if root.get_texture().get_image().save_png(out.path_join(tag + ".png")) != OK:
		push_error("Unable to write " + tag)
		failed = true

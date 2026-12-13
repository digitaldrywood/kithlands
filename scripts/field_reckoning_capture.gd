extends SceneTree
## Connect to a disposable TestReckoningDrillSave server on FIELD_PORT.
## Observe the first presented frame and the first impact without driving AI.
var game
var out := OS.get_environment("STUDIO_OUT")
var saved := false
var wave := false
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
	for hit in data.get("events", []):
		if not wave and hit.kind == "rupture":
			wave = true
			print("RELEASE ", hit)
			await create_timer(.17).timeout
			await _shot("release")
			await create_timer(.65).timeout
			await _shot("after")
			game.shutdown(int(failed or not saved))


func _shot(tag: String) -> void:
	await RenderingServer.frame_post_draw
	if root.get_texture().get_image().save_png(out.path_join(tag + ".png")) != OK:
		push_error("Unable to write " + tag)
		failed = true

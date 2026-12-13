extends SceneTree
## Run with the private --incoming battle setup documented in expedition-party-battle.mjs.
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _shot(label: String) -> void:
	await RenderingServer.frame_post_draw
	var image := root.get_texture().get_image()
	if image.save_png(out.path_join(label + ".png")) != OK:
		quit(1)


func _run() -> void:
	if not DirAccess.dir_exists_absolute(out) or not OS.get_environment("FIELD_PORT").is_valid_int():
		quit(1)
		return
	create_timer(45.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	await create_timer(.3).timeout
	var before := int(game.state.party[0].hp)
	await _shot("wounded")
	game.hud.use_slot(3)
	while not game.state.party[0].has("incoming_heal"):
		await process_frame
	var gain := int(game.state.party[0].incoming_heal)
	await _shot("casting")
	game.hud.select_member.emit(1)
	while game.state.leader != 1:
		await process_frame
	if int(game.state.party[0].get("incoming_heal", 0)) != gain or game.state.party[0].hp != before:
		push_error("Handoff lost pending heal")
		quit(1)
		return
	await _shot("support")
	while game.state.party[0].has("incoming_heal"):
		await process_frame
	if game.state.party[0].hp != before + gain:
		push_error("Preview and actual HP disagree")
		quit(1)
		return
	await _shot("healed")
	print("Handoff heal ", before, " + ", gain, " = ", game.state.party[0].hp)
	quit(0)

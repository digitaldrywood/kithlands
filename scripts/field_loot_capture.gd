extends SceneTree
## Use the isolated TestLootFixture camp save and a fresh STUDIO_OUT directory.
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _shot(label: String) -> void:
	await RenderingServer.frame_post_draw
	if root.get_texture().get_image().save_png(out.path_join(label + ".png")) != OK:
		push_error("Could not write " + label)
		quit(1)


func _run() -> void:
	if not DirAccess.dir_exists_absolute(out) or not OS.get_environment("FIELD_PORT").is_valid_int():
		quit(1)
		return
	create_timer(60.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted or not current_scene.spoils.prompt.is_visible_in_tree():
		await process_frame
	var game = current_scene
	var window = game.spoils
	var pile: Dictionary = game.state.loot[0]
	var item: Dictionary = pile.items[0]
	if game.state.auto_loot or not pile.near or not window.prompt.text.contains(item.name):
		push_error("Missing manual camp pickup or preview")
		quit(1)
		return
	await create_timer(.6).timeout
	await _shot("return")
	window.prompt.pressed.emit()
	await process_frame
	if not window.visible or window.selection() != pile.id:
		push_error("Wrong pouch")
		quit(1)
		return
	await _shot("opened")
	window._rows.get_child(0).pressed.emit()
	while window.visible or not game.state.loot.is_empty():
		await process_frame
	await create_timer(.3).timeout
	await _shot("taken")
	print("Camp loot preview and pickup passed")
	quit()

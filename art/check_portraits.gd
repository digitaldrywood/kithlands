extends SceneTree
const CAMEO := preload("res://cameo.gd")


func _initialize() -> void:
	call_deferred("inspect")


func inspect() -> void:
	var out := OS.get_environment("STUDIO_OUT")
	assert(out.is_absolute_path())
	DirAccess.make_dir_recursive_absolute(out)
	var studio := CAMEO.new()
	root.add_child(studio)
	for id in CAMEO.HEADS:
		for code in ["000004", "121315"]:
			studio.remember({"hero_id": id, "appearance": code})
	for tick in 200:
		await RenderingServer.frame_post_draw
		if CAMEO.gallery.size() == 18:
			break
	if CAMEO.gallery.size() != 18:
		push_error("Incomplete portrait gallery")
		quit(1)
		return
	for key in CAMEO.gallery:
		var frame: Image = CAMEO.gallery[key].get_image()
		frame.save_png(out.path_join(key.replace("/", "-") + "portrait.png"))
		assert(frame.get_pixel(72, 72).a > .9)
		assert(frame.get_pixel(1, 1).a < .1)
	quit()

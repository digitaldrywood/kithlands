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

	# Switch looks while the first portrait is still being rendered.
	var saved := CAMEO.current.duplicate()
	var creator := CAMEO.new()
	creator.drafts_only = true
	root.add_child(creator)
	creator.preview("alden", "010010", "wings")
	await RenderingServer.frame_post_draw
	creator.preview("alden", "000000", "")
	creator.preview("rook", "010010", "")
	for tick in 60:
		await RenderingServer.frame_post_draw
		if creator.work.is_empty():
			break
	assert(creator.drafts.keys() == ["rook"])
	creator.preview("alden", "010010", "wings")
	for tick in 60:
		await RenderingServer.frame_post_draw
		if creator.work.is_empty():
			break
	assert(creator.drafts.size() == 2)
	assert(CAMEO.current == saved and CAMEO.gallery.size() == 18)
	print("PASS · 18 saved portraits, isolated drafts and stale render cancellation")
	quit()

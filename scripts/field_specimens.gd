extends SceneTree
## Produce notebook plates from a real FIELD_SPECIMENS Metal tour.


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	assert(args.size() == 2, "Supply the photo prefix and output directory")
	var economy: Dictionary = JSON.parse_string(
		FileAccess.get_file_as_string(
			ProjectSettings.globalize_path("res://../shared/field_economy.json")
		)
	)
	assert(DirAccess.make_dir_recursive_absolute(args[1]) == OK)
	for id in economy.nodes:
		var photo := Image.load_from_file("%s-%s-near.png" % [args[0], id])
		if not photo or photo.is_empty():
			push_error("Missing specimen " + id)
			quit(1)
			return
		var side := roundi(photo.get_height() * .66)
		var start := (photo.get_size() - Vector2i(side, side)) / 2
		var card := photo.get_region(Rect2i(start, Vector2i(side, side)))
		card.resize(144, 144, Image.INTERPOLATE_LANCZOS)
		var out := args[1].path_join(id + ".webp")
		if card.save_webp(out, true, .84) != OK:
			push_error("Could not write " + out)
			quit(1)
			return
	print("Verified and rendered ", economy.nodes.size(), " harvest plates.")
	quit()

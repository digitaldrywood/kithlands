extends SceneTree
## Replay the three tables of a disposable /step init frame. Time cache hits
## separately from changed recipe payloads, without JSON parsing or drawing.
const Link := preload("res://field_link.gd")


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	if args.size() != 1:
		push_error("Supply a disposable field init response after --")
		quit(1)
		return
	var source: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0]))
	var link := Link.new()
	var a := "a".repeat(32)
	var b := "b".repeat(32)
	var tags := [a, a, a]
	source.section_tags = tags
	if source.get("recipes", []).is_empty() or not link._complete(source):
		push_error("Expected a complete frame with recipes, inventory and roster")
		link.free()
		quit(1)
		return
	print("Recipes ", source.recipes.size(), ", roster ", source.roster.size())
	for changed in [false, true]:
		var timings: Array[int] = []
		for i in 550:
			var frame := {"section_tags": tags}
			if changed:
				tags[1] = b if i % 2 == 0 else a
				frame.recipes = source.recipes.duplicate(true)
			var start := Time.get_ticks_usec()
			var valid := link._complete(frame)
			var elapsed := Time.get_ticks_usec() - start
			if not valid or frame.recipes.size() != source.recipes.size():
				push_error("Replay lost recipe data")
				link.free()
				quit(1)
				return
			if i >= 50:
				timings.append(elapsed)
		timings.sort()
		print("changed=", changed, " median_us=", timings[249], " p95_us=", timings[474])
	link.free()
	quit()

extends SceneTree
## Compare seeded woodland placement against a full rectangle scan.
const Region = preload("res://region.gd")


class FullScan extends Region:
	func _column(rects: Array[Rect2], _center: float) -> Array[Rect2]:
		return rects


func _initialize() -> void:
	call_deferred("_compare")


func _compare() -> void:
	var source := OS.get_cmdline_user_args()[0]
	var world: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(source)).world
	var original := FullScan.new()
	var current := Region.new()
	for region in [original, current]:
		var sky := preload("res://atmosphere.gd").new()
		var camera := Camera3D.new()
		root.add_child(sky)
		sky.add_child(camera)
		root.add_child(region)
		sky.setup(region, camera, true)
		region.setup(world, sky)
	var times := [[], []]
	for sample in range(7):
		for i in [sample % 2, 1 - sample % 2]:
			var region: Region = [original, current][i]
			region.batches.clear()
			region.rng.seed = 507 + sample
			var start := Time.get_ticks_usec()
			region.woods()
			times[i].append(Time.get_ticks_usec() - start)
		if original.rng.state != current.rng.state or var_to_bytes(original.batches) != var_to_bytes(current.batches):
			push_error("Seeded woodland changed on sample %d" % sample)
			quit(1)
			return
	for series in times:
		series.sort()
	print("Matched seven seeds including RNG and ordered transforms. Median us ", times[0][3], " -> ", times[1][3])
	quit()

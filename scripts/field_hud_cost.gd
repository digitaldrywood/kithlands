extends SceneTree
## Feed a disposable battle init frame to the real HUD. At 60 rendered frames
## per second we expect roughly six draws between simulation updates.
var hud := preload("res://field_hud.gd").new()
var draws := {}
var elapsed := 0
var start := 0


func _initialize() -> void:
	call_deferred("_run")


func _start() -> void:
	start = Time.get_ticks_usec()


func _end(id: String) -> void:
	elapsed += Time.get_ticks_usec() - start
	draws[id] = draws.get(id, 0) + 1


func _run() -> void:
	var args := OS.get_cmdline_user_args()
	if args.size() != 2:
		push_error("Pass a battle init frame and unique capture prefix after --")
		quit(1)
		return
	var frame: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0]))
	var layers := {"sheet": hud.sheet}
	if "overlay" in hud:
		layers.overlay = hud.overlay
	if "slots" in hud:
		layers.rail = hud.rail
		layers.purse = hud.purse
		for i in hud.slots.size():
			layers["slot%d" % i] = hud.slots[i]
	for layer in layers.values():
		layer.draw.connect(_start)
	root.add_child(hud)
	hud.set_process(false)
	hud.reticle.set_process(false)
	hud.reticle.hide()
	for key in layers:
		layers[key].draw.connect(_end.bind(key))
	for i in 132:
		if i == 12:
			elapsed = 0
			draws.clear()
		if i % 6 == 0:
			frame.skills[0].remaining = 2.5 - i / 60.
			hud.refresh(frame)
		hud._process(1. / 60.)
		await RenderingServer.frame_post_draw
		if i == 39 or i == 111:
			var image := root.get_texture().get_image()
			var path := "%s-%d.png" % [args[1], i]
			if image.save_png(path) != OK:
				quit(1)
				return
	print("HUD draws ", draws, " callback_us ", elapsed)
	if draws.has("slot0"):
		if draws.slot0 != 120 or draws.sheet > 22 or draws.rail != 20 or draws.purse != 20:
			push_error("Expected just the first skill to cool down")
			quit(1)
			return
		for i in range(1, hud.slots.size()):
			if draws["slot%d" % i] != 20:
				push_error("Unexpected idle slot redraw " + str(i))
				quit(1)
				return
	elif draws.has("overlay") and (draws.overlay != 120 or draws.sheet > 22):
		push_error("Unexpected redraw count for the single-cooldown fixture")
		quit(1)
		return
	quit()

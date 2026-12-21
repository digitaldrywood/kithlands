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
		if DisplayServer.get_name() == "headless":
			await process_frame
			continue
		await RenderingServer.frame_post_draw
		if i == 39 or i == 111:
			var image := root.get_texture().get_image()
			var path := "%s-%d.png" % [args[1], i]
			if image.save_png(path) != OK:
				quit(1)
				return
	print("HUD draws ", draws, " callback_us ", elapsed)
	if not draws.has("slot0") or not draws.has("sheet"):
		push_error("No action bar samples")
		quit(1)
		return
	if draws.slot0 != 120 or draws.sheet > 22 or draws.has("rail") or draws.has("purse"):
		push_error("Expected just the first skill to cool down")
		quit(1)
		return
	for i in range(1, hud.slots.size()):
		if draws.has("slot%d" % i):
			push_error("Unexpected idle slot redraw " + str(i))
			quit(1)
			return
	draws.clear()
	var update := frame.duplicate(true)
	update.erase("world")
	update.skills[0].remaining = 0.
	update.skills[1].locked = not update.skills[1].locked
	update.gold += 3
	hud.refresh(update)
	await process_frame
	if draws.get("slot0") != 1 or draws.get("slot1") != 1 or draws.get("purse") != 1 or draws.has("rail"):
		push_error("Missed the end of a cooldown, a lock change or a pickup")
		quit(1)
		return
	draws.clear()
	hud._process(3.)
	await process_frame
	if draws.get("purse") != 1:
		push_error("Coin receipt did not clear")
		quit(1)
		return
	draws.clear()
	hud.high_contrast = true
	hud._layout()
	await process_frame
	if draws.get("rail") != 1 or draws.get("purse") != 1 or draws.get("slot1") != 1:
		push_error("Missed the contrast change")
		quit(1)
		return
	draws.clear()
	hud.high_contrast = false
	hud._redraw()
	await process_frame
	draws.clear()
	hud.high_contrast = true
	hud._layout()
	await process_frame
	if draws.get("rail") != 1 or draws.get("purse") != 1 or draws.get("slot1") != 1:
		push_error("Restored contrast retained a temporary style")
		quit(1)
		return
	draws.clear()
	update.skills[0].remaining = 1.
	hud.refresh(update)
	await process_frame
	draws.clear()
	update.skills[0].learned = false
	hud.refresh(update)
	await process_frame
	if draws.get("slot0") != 1 or draws.get("rail") != 1 or draws.get("purse") != 1:
		push_error("Stale cooling slot after a layout change")
		quit(1)
		return
	print("Cooldown, lock, gold, contrast and layout changes passed")
	quit()

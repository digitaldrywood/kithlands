extends SceneTree

const ART := preload("res://quarry_portrait.gd")
var samples: Array[Dictionary] = []
var sheet := Control.new()
var rare_hunts := {}


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var path := ProjectSettings.globalize_path("res://../shared/field_wilderness.json")
	var world: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(path))
	var hunts := ProjectSettings.globalize_path("res://../shared/field_hunts.json")
	var book: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(hunts))
	for hunt in book.targets:
		for patrol in world.patrols:
			if patrol.id == hunt.id:
				rare_hunts[patrol.kind] = {
					"id": hunt.id, "kind": patrol.kind, "livery": hunt.livery
				}
	assert(not rare_hunts.is_empty())
	var slots := {}
	for region in world.regions:
		for target in region.hunt.targets:
			for patrol in world.patrols:
				if patrol.id not in region.hunt.patrols or patrol.kind != target.kind:
					continue
				var foe := {
					"id": patrol.id, "kind": patrol.kind,
					"variant": "regional", "livery": target.livery
				}
				var slot := ART.patrol_slot(foe)
				assert(slot >= 0)
				if not slots.has(slot):
					slots[slot] = target.creature
					samples.append(foe)
				assert(slots[slot] == target.creature)
				assert(ART.patrol_slot(patrol) == -1)
	assert(slots.size() == ART.PATROLS.size())
	for id in ART.QUARRY_GUARDS:
		var guard := {"id": id, "kind": "goblin", "variant": "quarry"}
		if id == "drowned":
			guard.erase("variant")
		assert(ART.patrol_slot(guard) == samples.size())
		samples.append(guard)
	assert(ART.patrol_sheet.get_size() == Vector2(480, 288))
	assert(ART.quarry_sheet.get_size() == Vector2(480, 192))
	var stage := SubViewport.new()
	stage.size = Vector2i(samples.size() * 64, 192)
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	stage.add_child(sheet)
	sheet.size = stage.size
	sheet.draw.connect(_medallions)
	sheet.queue_redraw()
	await process_frame
	if DisplayServer.get_name() != "headless":
		await RenderingServer.frame_post_draw
		var image := stage.get_texture().get_image()
		var out := OS.get_environment("STUDIO_OUT")
		if out:
			var err := image.save_png(out.path_join("patrol_portraits.png"))
			assert(err == OK)
		for i in samples.size():
			var pos := Vector2i(64 * i + 12, 12)
			var size := Vector2i(40, 40)
			var patrol := image.get_region(Rect2i(pos, size)).get_data()
			var rare := image.get_region(Rect2i(pos + Vector2i(0, 64), size)).get_data()
			var normal := image.get_region(Rect2i(pos + Vector2i(0, 128), size)).get_data()
			assert(patrol != normal)
			assert(rare == normal)
	print("Checked %d patrol portraits and rare hunt fallbacks" % samples.size())
	quit()


func _medallions() -> void:
	for i in samples.size():
		var point := Vector2(i * 64 + 32, 32)
		var foe := samples[i]
		var rare: Dictionary = rare_hunts.get(foe.kind, {"id": "rare_" + foe.id, "kind": foe.kind})
		assert(ART.patrol_slot(rare) == -1)
		ART.medallion(sheet, point, foe, false)
		ART.medallion(sheet, point + Vector2(0, 64), rare, false)
		ART.medallion(sheet, point + Vector2(0, 128), {"kind": foe.kind}, false)

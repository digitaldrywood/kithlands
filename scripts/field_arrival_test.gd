extends SceneTree
## Check the mobile loading panel without starting a field or opening a save.


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var panel := preload("res://android_arrival.gd").new()
	root.add_child(panel)
	var valid := panel.visible and not panel.backdrop.texture and not panel.caption.text.contains("Kingfisher")
	for hero in ["fenn", "rook"]:
		panel.enter({"story": {"id": hero, "name": hero.capitalize()}})
		valid = valid and panel.backdrop.texture == load("res://gallery/%s.webp" % hero)
		valid = valid and panel.caption.text.contains(hero.capitalize())
	panel.enter({"story": {"id": "unknown"}})
	valid = valid and not panel.backdrop.texture and not panel.caption.text.contains("Kingfisher")
	panel.free()
	if not valid:
		push_error("Arrival displayed an unrelated landscape")
	else:
		print("Neutral startup, two homeland cards and unknown destination passed")
	quit(int(not valid))

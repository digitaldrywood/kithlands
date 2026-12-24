extends SceneTree
## Run against a native release pack. Measure only scene construction.
## Exit before the first network tick so no save or server is required.


func _initialize() -> void:
	call_deferred("_study")


func _study() -> void:
	var start := Time.get_ticks_usec()
	var scene: PackedScene = load("res://expedition.tscn")
	var game = scene.instantiate()
	game.link.set_process(false)
	root.add_child(game)
	game.link.set_process(false)
	var elapsed := Time.get_ticks_usec() - start
	var memory := int(Performance.get_monitor(Performance.MEMORY_STATIC))
	var eager := PackedStringArray()
	for key in game.climate.players:
		if game.climate.players[key].stream:
			eager.append(key)
	for prop in ["mill", "camp", "wheel", "herbs"]:
		if game.get(prop) != null:
			eager.append(prop)
	for path in [
		"assets/mill.glb", "assets/camp.glb", "assets/herbs.glb",
		"surfaces/oak.png", "surfaces/cleft.png", "surfaces/moraine.png",
		"surfaces/millrace.png", "surfaces/swell.png",
		"assets/menagerie.glb", "assets/sovereigns.glb", "assets/sentinels.glb", "assets/river_crowns.glb", "expedition_tour.gd"
	]:
		if ResourceLoader.has_cached("res://" + path):
			eager.append(path)
	print("Scene entry ", elapsed, " us, ", memory, " static bytes, eager ", eager)
	var failed: bool = game.booted or game.link.in_flight or game.climate.players.size() != 8 or not eager.is_empty()
	game.free()
	if failed:
		push_error("Expected eight idle ambience players and no field-only resources at scene entry")
	quit(int(failed))

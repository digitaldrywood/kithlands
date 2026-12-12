extends Node
## Inject instead of scripts/field_profile.gd into an isolated QA stage.
## Uses normal server engagement orders, then pauses on the lethal snapshot
## so both native and browser cameras can sample the same fractions.
var game
var target := ""
var captured := false
var elapsed := 0.
var next_order := 0.


func _ready() -> void:
	process_mode = Node.PROCESS_MODE_ALWAYS
	game = get_parent()
	call_deferred("_tour")


func _tour() -> void:
	while not game.booted:
		await get_tree().process_frame
	await get_tree().create_timer(1.5).timeout
	game.link.snapshot.connect(_observe)
	for id in ["mill_bat", "reedling"]:
		target = id
		captured = false
		elapsed = 0.
		next_order = 0.
		while not captured:
			if elapsed > 58.:
				push_error("Encounter failed " + id)
				get_tree().quit(1)
				return
			if not get_tree().paused:
				elapsed += get_process_delta_time()
				if elapsed >= next_order:
					game.order("engage:" + id)
					next_order = elapsed + 2.
			await get_tree().process_frame
		await get_tree().create_timer(.35).timeout
	print("PROFILE finished")
	if not OS.has_feature("web"):
		await game.shutdown()


func _observe(_data: Dictionary) -> void:
	if target.is_empty() or not game.actors.has(target):
		return
	var actor: Node3D = game.actors[target]
	if not actor.down:
		return
	target = ""
	get_tree().paused = true
	if not actor.visible or not actor._falling:
		push_error("Missed fall")
		get_tree().quit(1)
		return
	var view: Transform3D = game.camera.transform
	var old_hud: bool = game.hud.visible
	await _shot(actor.kind + "field", actor)
	game.hud.hide()
	var center := actor.position + Vector3(0., .51, 0.)
	game.camera.position = center + Vector3(1.45, 1.81, 3.21)
	game.camera.look_at(center)
	var prior := 0
	for step in [0, 22, 39, 51, 62, 72, 84, 100]:
		if step > 0:
			actor._process(.86 * .01 * (step - prior))
		prior = step
		if step < 100 and not actor.visible:
			push_error("Released before 860 ms")
			get_tree().quit(1)
			return
		await _shot(actor.kind + str(step), actor)
	if actor.visible:
		push_error("Failed to release at 860 ms")
		get_tree().quit(1)
		return
	game.camera.transform = view
	game.hud.visible = old_hud
	get_tree().paused = false
	captured = true


func _shot(label: String, actor: Node3D) -> void:
	await RenderingServer.frame_post_draw
	print(
		"PROFILE ",
		label,
		" ",
		JSON.stringify({"fall": actor._creature._fall, "visible": actor.visible})
	)
	if OS.has_feature("web"):
		await get_tree().create_timer(.82).timeout
	else:
		var image := get_viewport().get_texture().get_image()
		image.save_png(OS.get_environment("PROFILE_OUT") + "-" + label + ".png")

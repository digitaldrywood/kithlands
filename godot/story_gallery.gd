extends RefCounted


## Inspect actual streamed props without editing game state or moving the player.
static func capture(tour, game, id: String) -> void:
	game.link.set_process(false)
	while game.link.in_flight:
		await tour.get_tree().process_frame
	game.set_process(false)
	var camera: Camera3D = game.camera
	var before := camera.transform
	var hidden := []
	for node in game.markers.values() + game.actors.values() + [game.sky, game.hud]:
		if node.visible:
			hidden.append(node)
			node.hide()
	for site in game.region.prologues[id].hollows:
		if not site.id.begins_with("byway_"):
			continue
		var prop: MeshInstance3D = game.region.harvest[site.id]
		var target := prop.global_position + Vector3.UP * .36
		camera.position = target + Vector3(-3.4, 5.6, 7.3)
		camera.look_at(target)
		await tour.pause(.28)
		await tour.shot(id + "-byway")
	for site in game.region.prologues[id].evidence:
		if site.prop == "trail":
			continue
		var gate: bool = site.prop == "gate"
		var suffix := "Hearth" if gate else "Trace" + str(site.id).get_slice("_", 2)
		if not game.region.library.has(id + suffix):
			push_error("No art for " + site.id)
			tour.get_tree().quit(1)
			return
		var mesh: Mesh = game.region.library[id + suffix]
		var center := Vector3(site.x, mesh.get_aabb().get_center().y, site.z)
		if not gate:
			center.z -= .66
		camera.position = center + Vector3(-.96, 1.96, 3.22) * (1.23 if gate else 1.)
		camera.look_at(center)
		await tour.pause(.16)
		await tour.shot(id + suffix)
	camera.transform = before
	for node in hidden:
		if is_instance_valid(node):
			node.show()
	game.set_process(true)
	game.link.set_process(true)

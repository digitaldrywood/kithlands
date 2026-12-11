extends Node
## Reproducible camera plates for the opt-in native proof tour only.
const Actor := preload("res://field_actor.gd")
var scene
var tour


func view(label: String, focus: Vector3, offset: Vector3) -> void:
	scene.camera.position = focus + offset
	scene.camera.look_at(focus)
	await tour.pause(0.8)
	await tour.shot(label)


func record(game, recorder) -> void:
	scene = game
	tour = recorder
	await tour.shot("game")
	await tour.key(KEY_Z)
	await tour.pause(0.6)
	await tour.shot("zoom")
	await tour.key(KEY_Z)
	scene.set_process(false)
	scene.hud.hide()
	scene.sky.hide()
	scene.link.set_process(false)
	scene.link.snapshot.disconnect(scene.receive)
	await tour.pause(.25)
	for a in scene.actors.values():
		a.hide()
	for label in scene.markers.values():
		label.hide()
	for i in 3:
		scene.weather.set_look(i)
		await view("mill%d" % i, Vector3(1.55, 1.23, -2.66), Vector3(-6.2, 4.25, 9.8))
	scene.weather.set_look(1)
	if scene.optics:
		scene.optics.dof_blur_far_enabled = true
	for kind in ["hero", "rook", "wolf", "bat"]:
		var enemy: bool = kind in ["wolf", "bat"]
		var info = {"id": "portrait", "x": -4.9, "z": .96}
		if enemy:
			info.kind = kind
		else:
			info.hero_id = "alden" if kind == "hero" else kind
		var model := Actor.new()
		scene.add_child(model)
		model.spawn(info, enemy)
		model.rotation.y = -.81 if enemy else -.45
		model.badge.hide()
		model.ring.hide()
		var focus: Vector3 = (
			model.position
			+ Vector3.UP * {"hero": 1.08, "rook": 1.08, "wolf": .76, "bat": 1.2}[kind]
		)
		var eye := Vector3(-.28, .36, 4.2)
		await view(kind, focus, eye)
		if not enemy:
			var role := "Tank" if kind == "hero" else "DPS"
			var equipment := []
			for slot in ["body", "main_hand", "charm"]:
				equipment.append(
					{
						"role": role,
						"equipped": true,
						"slot": slot,
						"rarity": "epic",
						"armor_type": "Mail" if kind == "hero" else "Cloth"
					}
				)
			model.attire.refresh(equipment, role)
			await view(kind + "-kit", focus, eye)
			await view(kind + "-detail", focus + Vector3.UP * 0.49, Vector3(-0.53, 0.14, 1.86))
		model.queue_free()
		await get_tree().process_frame
	get_tree().quit()

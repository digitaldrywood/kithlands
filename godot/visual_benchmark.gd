extends Node
## Reproducible camera plates for the opt-in native proof tour only.
const Actor := preload("res://field_actor.gd")
var scene
var tour


func view(label: String, focus: Vector3, offset: Vector3) -> void:
	scene.camera.position = focus + offset
	scene.camera.look_at(focus)
	await tour.pause(0.45)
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
	var subjects := OS.get_environment("FIELD_SUBJECTS")
	if subjects.is_empty():
		for i in 3:
			scene.weather.set_look(i)
			await view("mill%d" % i, Vector3(1.55, 1.23, -2.66), Vector3(-6.2, 4.25, 9.8))
	else:
		scene.camp.hide()
	scene.weather.set_look(1)
	if scene.optics:
		scene.optics.dof_blur_far_enabled = true
	var roster := {}
	for card in scene.state.roster:
		roster[card.id] = card
	var kinds := roster.keys() + Actor.HEIGHTS.keys()
	for kind in kinds:
		if subjects and not kind in subjects.split(","):
			continue
		await subject(kind, roster.get(kind, {}))
	get_tree().quit()


func subject(kind: String, card: Dictionary) -> void:
	var enemy := card.is_empty()
	var info := {"id": "portrait", "x": -4.9, "z": .96}
	if enemy:
		info.kind = kind
	else:
		info.hero_id = kind
	var model := Actor.new()
	scene.add_child(model)
	model.spawn(info, enemy)
	model.rotation.y = -.69 if enemy else -.45
	model.badge.hide()
	model.ring.hide()
	var height: float = (
		{
			"slime": .62,
			"wolf": .76,
			"bat": 1.2,
			"boss": 1.37,
			"archivist": 1.61,
			"sol": 1.26,
			"oren": 1.24,
			"brin": .94
		}
		. get(kind, 1.08)
	)
	var focus := model.position + Vector3.UP * height
	var eye := Vector3(-.28, .36, maxf(4.2, height * 3.89))
	await view(kind, focus, eye)
	if not enemy:
		var equipment := []
		for slot in ["body", "main_hand", "charm"]:
			equipment.append(
				{
					"role": card.role,
					"equipped": true,
					"slot": slot,
					"rarity": "epic",
					"armor_type": card.armor_type
				}
			)
		model.attire.refresh(equipment, card.role, card.title)
		await view(kind + "-kit", focus, eye)
		await view(kind + "-detail", focus + Vector3.UP * height * .38, Vector3(-.53, .14, 2.16))
		model.attire.refresh([], card.role, card.title)
		assert(not model.attire.relics.hand.visible and not model.attire.relics.charm.visible)
	model.queue_free()
	await get_tree().process_frame

extends SceneTree
## Use STUDIO_OUT for an empty proof directory. The camera faces the back.
const ACTOR := preload("res://field_actor.gd")
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var data: String = get_script().resource_path.get_base_dir().get_base_dir().path_join("shared")
	var roster: Array = JSON.parse_string(FileAccess.get_file_as_string(data + "/field_roster.json"))
	var items: Array = JSON.parse_string(FileAccess.get_file_as_string(data + "/field_economy.json")).equipment
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.size = 2.05
	camera.position = Vector3(0, 1.4, -6)
	camera.look_at(Vector3(0, 1., 0))
	var env := Environment.new()
	env.background_mode = Environment.BG_COLOR
	env.background_color = Color("192534")
	env.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	env.ambient_light_color = Color("ccdeff")
	env.ambient_light_energy = .82
	camera.environment = env
	for i in 2:
		var light := DirectionalLight3D.new()
		root.add_child(light)
		light.position = Vector3(3, 3, -2) if i == 0 else Vector3(-4, 1, 1)
		light.light_color = Color("ffe6ca" if i == 0 else "91ccff")
		light.light_energy = 2.6 if i == 0 else 1.3
		light.look_at(Vector3.ZERO)
	for group in 3:
		var models := []
		for i in 3:
			var card: Dictionary = roster[group * 3 + i]
			card.starter_armor = card.get("starter_armor", card.armor_type)
			var actor := ACTOR.new()
			root.add_child(actor)
			actor.spawn({"id":str(i), "hero_id":card.id, "x":1.18*(1-i), "z":0.}, false)
			actor.set_process(false)
			actor.rotation.y = 0.
			actor.bones._time = 0.
			print(card.id, " ", actor._drape._mantle.mesh.get_aabb())
			models.append(actor)
		for mode in ["stock","cloak","turn","restored"]:
			for i in 3:
				var actor = models[i]
				var card: Dictionary = roster[group * 3 + i]
				var kit := []
				if mode == "cloak" or mode == "turn":
					var picks := items.filter(func(it): return it.slot == "cloak" and it.role == card.role)
					kit.append(picks[group % picks.size()].merged({"equipped":true,"level":10,"rarity":"epic"}))
				actor.attire.refresh(kit,card.role,card.title,card)
				var move := float(mode == "turn")
				for tick in 36:
					actor.rotation.y = move * (-1.1 + 1.75 * smoothstep(15., 36., float(tick)))
					actor.bones.animate(1./60., move, 0., false, actor.attire.casting, false)
					actor._drape.advance(1./60., move, move)
			await process_frame
			await RenderingServer.frame_post_draw
			var image := root.get_texture().get_image()
			if image.save_png(out.path_join("%d-%s.png" % [group,mode])) != OK:
				quit(1)
				return
		for actor in models:
			actor.free()
	quit()

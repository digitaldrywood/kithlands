extends SceneTree
## From the repository root after import:
## STUDIO_OUT="$PWD/client/tmp/$(date +%s)" godot --path godot --script "$PWD/art/fittings.gd"
## These are staged examples of live equipment meshes. No player data is read.
const ACTOR := preload("res://field_actor.gd")
var out := ""
var stage := SubViewport.new()
var camera := Camera3D.new()


func _initialize() -> void:
	out = OS.get_environment("STUDIO_OUT")
	if not out.is_absolute_path() or DirAccess.make_dir_recursive_absolute(out) != OK:
		push_error("Provide an absolute STUDIO_OUT for the equipment renders.")
		quit(1)
		return
	call_deferred("run")


func run() -> void:
	var shared: String = get_script().resource_path.get_base_dir().get_base_dir().path_join("shared")
	var roster: Array = JSON.parse_string(
		FileAccess.get_file_as_string(shared.path_join("field_roster.json"))
	)
	var economy: Dictionary = JSON.parse_string(
		FileAccess.get_file_as_string(shared.path_join("field_economy.json"))
	)
	_lights()
	var careers := {}
	for template in roster:
		careers[template.trait] = template
	for ancestry in roster:
		for path in ancestry.paths:
			await _fit(ancestry.id, careers[path], economy)
	quit()


func _lights() -> void:
	stage.size = Vector2i(640, 640)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	stage.msaa_3d = Viewport.MSAA_4X
	root.add_child(stage)
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	var env := Environment.new()
	env.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	env.ambient_light_color = Color("c8ddff")
	env.ambient_light_energy = .61
	env.background_mode = Environment.BG_COLOR
	env.background_color = Color("273240")
	camera.environment = env
	for i in 3:
		var lamp := DirectionalLight3D.new()
		stage.add_child(lamp)
		lamp.rotation_degrees = [Vector3(-25, -39, 0), Vector3(-34, 132, 0), Vector3(-6, 56, 0)][i]
		lamp.light_color = [Color("fff2d6"), Color("ffd798"), Color("9acaff")][i]
		lamp.light_energy = [1.54, 2.56, .65][i]
		lamp.shadow_enabled = i == 0
		lamp.directional_shadow_max_distance = 8


func _kit(card: Dictionary, economy: Dictionary) -> Array:
	# Use a real matching template for each slot, preferring the highest legal material.
	var worn := []
	for slot in economy.gear_slots:
		var best: Dictionary = {}
		var best_rank := -2
		for item in economy.equipment:
			if item.slot != slot.id or item.role != card.role:
				continue
			var rank: int = economy.armor_types.find(item.get("armor_type", ""))
			if rank > economy.armor_types.find(card.armor_type) or rank <= best_rank:
				continue
			best = item.duplicate()
			best_rank = rank
		assert(not best.is_empty(), "Missing %s equipment for %s" % [slot.id, card.title])
		best.merge(
			{
				"equipped": true,
				"rarity": economy.rarities[3],
				"level": 8,
				"upgrade": 2,
				"gem": economy.artifice.socket.forge.name,
				"enchant": economy.artifice.enchant.craft.name
			}
		)
		worn.append(best)
	return worn


func _fit(id: String, card: Dictionary, economy: Dictionary) -> void:
	var model := ACTOR.new()
	stage.add_child(model)
	model.spawn({"hero_id": id, "id": "actor", "x": 0., "z": 0., "headwear": "dawn"}, false)
	model.badge.hide()
	model.ring.hide()
	model.rotation.y = -.25
	var starter: Dictionary = card.duplicate()
	starter.hero_id = id
	starter.starter_armor = card.get("starter_armor", card.armor_type)
	var items := _kit(card, economy)
	model.attire.refresh(items, card.role, card.title, starter)
	assert(model.attire.relics._prop == card.starter_prop, "Equipped form changed career")
	var height: float = {"sol": 1.39, "brin": .94, "fenn": 1.03, "oren": 1.22}.get(id, 1.07)
	camera.size = height * 2.31
	camera.position = Vector3(0, height + .25, 5)
	camera.look_at(Vector3(0, height, 0))
	var label := id + "-" + str(card.trait)
	await _capture(label)
	var active := {}
	for pin in model.attire.relics.harness._anchors:
		if pin.node.is_visible_in_tree() and pin.node.mesh:
			active[pin.slot] = true
	for item in items:
		assert(active.has(item.slot), "%s is missing %s" % [label, item.slot])
	model.rotation.y = PI - .32
	await _capture(label + "-rear")
	model.rotation.y = .41
	model.attack = .8
	await _capture(label + "-cast")
	for item in items:
		item.owner_id = "another-hero"
	model.attire.refresh(items, card.role, card.title, starter)
	await _capture(label + "-plain")
	for pin in model.attire.relics.harness._anchors:
		assert(not pin.node.is_visible_in_tree(), "%s retained %s" % [label, pin.slot])
	model.free()


func _capture(label: String) -> void:
	for tick in 4:
		await process_frame
	await RenderingServer.frame_post_draw
	var status := stage.get_texture().get_image().save_png(out.path_join(label + ".png"))
	assert(status == OK)
	print(label)

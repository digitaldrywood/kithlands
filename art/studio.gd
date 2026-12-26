extends SceneTree
## Run after Godot import to photograph the *current* game art for the UI.
## The framed viewport and the gear renders are saved directly as PNG.
const CAMEO := preload("res://cameo.gd")
const HEADS := CAMEO.HEADS
const TRINKETS := ["Smolder", "Sunrise", "Springtide"]
var stage := SubViewport.new()
var lens := Camera3D.new()
var compositor := SubViewport.new()
var framing := TextureRect.new()
var out := ""


func _initialize() -> void:
	out = OS.get_environment("STUDIO_OUT")
	assert(out.is_absolute_path())
	DirAccess.make_dir_recursive_absolute(out)
	call_deferred("shoot")


func shoot() -> void:
	stage.size = Vector2i(384, 384)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	compositor.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	stage.msaa_3d = Viewport.MSAA_4X
	stage.transparent_bg = true
	root.add_child(stage)
	stage.add_child(lens)
	lens.projection = Camera3D.PROJECTION_ORTHOGONAL
	compositor.size = Vector2i(192, 192)
	compositor.transparent_bg = true
	root.add_child(compositor)
	compositor.add_child(framing)
	framing.texture = stage.get_texture()
	framing.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	framing.size = compositor.size
	var paint := ShaderMaterial.new()
	paint.shader = preload("res://cameo.gdshader")
	framing.material = paint
	if OS.has_environment("STUDIO_REGALIA"):
		_gear_lights()
		await regalia()
		return
	preload("res://hero_stage.gd").portrait_lights(stage, lens, Color.TRANSPARENT)
	var study := OS.get_environment("STUDIO_FACES") == "1"
	for hero in HEADS:
		var filename: String = "hero" if hero == "alden" else hero
		var model: Node3D = load("res://assets/%s.glb" % filename).instantiate()
		stage.add_child(model)
		preload("res://field_finish.gd").bind_expressions(model)
		model.rotation.y = -.31 if hero != "kest" else -.55
		var options: Array = HEADS[hero]
		await photo(hero, options[0], options[1], options[2])
		if study:
			lens.size = .36 if hero == "alden" else float(options[1])
			for i in 4:
				model.rotation.y = [0., -.52, 1.21, 2.5][i]
				for frame in 5:
					await RenderingServer.frame_post_draw
				var path := out.path_join("%s-%d.png" % [hero, i])
				if stage.get_texture().get_image().save_png(path) != OK:
					push_error(path)
					quit(1)
					return
		model.free()
	if study or OS.get_environment("STUDIO_PORTRAITS") == "1":
		quit()
		return
	for light in stage.get_children():
		if light is DirectionalLight3D:
			light.free()
	_gear_lights()
	for spec in [
		["Mail", "hero", "Tank"],
		["Plate", "brin", "Tank"],
		["Leather", "vara", "DPS"],
		["Cloth", "mira", "Healer"]
	]:
		var model: Node3D = load("res://assets/%s.glb" % spec[1]).instantiate()
		stage.add_child(model)
		model.rotation.y = -.24
		var gear = load("res://field_attire.gd").new()
		model.add_child(gear)
		gear.setup(model)
		gear.refresh(
			[
				{
					"equipped": true,
					"role": spec[2],
					"slot": "body",
					"armor_type": spec[0],
					"rarity": "uncommon"
				}
			],
			spec[2]
		)
		for limb in ["Cowl", "Mantle", "WristL", "WristR", "ThighL", "ThighR"]:
			model.find_child(limb, true, false).hide()
		await photo(spec[0], 1.29, 1.18, "433e52")
		model.free()
	var relics: Node3D = load("res://assets/relics.glb").instantiate()
	stage.add_child(relics)
	var props := relics.find_children("*", "MeshInstance3D", true, false)
	for prop in props:
		prop.hide()
	for prop: MeshInstance3D in props:
		for i in prop.mesh.get_surface_count():
			prop.get_active_material(i).vertex_color_use_as_albedo = true
		var pendant := prop.name in TRINKETS
		prop.show()
		prop.rotation = Vector3(0, -.17, 0 if pendant else -.69)
		if pendant:
			await photo(prop.name, -.132, .305, "643d32")
		else:
			var bounds := prop.basis * prop.get_aabb().get_center()
			prop.position = -bounds
			var radius := .1
			for surface in prop.mesh.get_surface_count():
				for vertex: Vector3 in prop.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]:
					var p := prop.transform * vertex
					radius = maxf(radius, Vector2(p.x, p.y).length())
			await photo(prop.name, 0, radius * 2.28, "26415a")
		prop.hide()
	quit()


func _gear_lights() -> void:
	var env := Environment.new()
	env.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	env.ambient_light_color = Color("c8ddff")
	env.ambient_light_energy = .61
	lens.environment = env
	for i in 3:
		var lamp := DirectionalLight3D.new()
		stage.add_child(lamp)
		lamp.rotation_degrees = [Vector3(-25, -39, 0), Vector3(-34, 132, 0), Vector3(-6, 56, 0)][i]
		lamp.light_color = [Color("fff2d6"), Color("ffd798"), Color("9acaff")][i]
		lamp.light_energy = [1.54, 2.56, .65][i]
		lamp.shadow_enabled = i == 0
		lamp.directional_shadow_max_distance = 8


func photo(label: String, height: float, extent: float, hue: String) -> void:
	framing.material.set_shader_parameter("hue", Color(hue))
	lens.position = Vector3(0, height, 4)
	lens.size = extent
	for i in 3:
		await RenderingServer.frame_post_draw
	var path := out.path_join(label + ".png")
	var result := compositor.get_texture().get_image().save_png(path)
	if result != OK:
		push_error(path)
		quit(1)


func regalia() -> void:
	var order := preload("res://field_relics.gd").REGALIA
	var careers := preload("../scripts/field_career_data.gd")
	var cards := careers.classes(careers.roster())
	var size := 128
	var atlas := Image.create_empty(6 * size, 5 * size, false, Image.FORMAT_RGBA8)
	var model: Node3D = load("res://assets/hero.glb").instantiate()
	stage.add_child(model)
	model.position.x = -6.
	var gear := preload("res://field_attire.gd").new()
	model.add_child(gear)
	gear.setup(model)
	var seen := {}
	for id in cards:
		var card: Dictionary = cards[id]
		var form: String = card.starter_prop
		var key: String = id if id in order else form
		var index := order.find(key)
		assert(index >= 0 and not seen.has(index))
		seen[index] = true
		var kit := {"starter_armor": card.armor_type, "starter_prop": form}
		var loadout := []
		for slot in ["main_hand", "off_hand"]:
			loadout.append({"slot": slot, "role": card.role, "form": form, "level": 6, "rarity": "rare", "equipped": true})
		gear.refresh(loadout, card.role, card.title, kit)
		var hand: MeshInstance3D = gear.relics.hand
		for off in 2:
			var pieces := [gear.relics.harness._left] if off else [hand, hand.get_node("FittedMainHand")]
			var cell := Vector2i(index % 6, floori(index / 6.) + off * 2)
			await _tile(atlas, cell, pieces, key, off == 1)
	var starters := preload("res://field_relics.gd").STARTERS
	for i in starters.size():
		var sample := MeshInstance3D.new()
		sample.mesh = gear.relics.library[starters[i]]
		await _tile(atlas, Vector2i(i, 4), [sample], starters[i], false)
		sample.free()
	assert(seen.size() == order.size())
	quit(int(atlas.save_webp(out.path_join("regalia.webp"), true, .9) != OK))


func _tile(atlas: Image, cell: Vector2i, pieces: Array, key: String, off: bool) -> void:
	var size := roundi(atlas.get_width() / 6.)
	var rotation: float = -.69 if not off else {"anchor": 1.43, "Stonecut": 1.33, "Longbow": 2.85, "song": .35}.get(key, -.24)
	var mount := Node3D.new()
	stage.add_child(mount)
	mount.rotation = Vector3(.12, -.37 if off else -.17, rotation)
	var bounds := AABB()
	var vertices := PackedVector3Array()
	for source: MeshInstance3D in pieces:
		var prop := MeshInstance3D.new()
		prop.mesh = source.mesh
		prop.material_override = source.material_override
		mount.add_child(prop)
		for surface in prop.mesh.get_surface_count():
			for vertex: Vector3 in prop.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]:
				var point := mount.basis * vertex
				bounds = AABB(point, Vector3.ZERO) if vertices.is_empty() else bounds.expand(point)
				vertices.append(point)
	mount.position = -bounds.get_center()
	var radius := 0.
	for v in vertices:
		var pos := v + mount.position
		radius = maxf(radius, Vector2(pos.x, pos.y).length())
	lens.size = radius * 2.26
	lens.position = Vector3(0., 0., 4.)
	framing.material.set_shader_parameter("hue", Color("26415a"))
	for frame in 3:
		await RenderingServer.frame_post_draw
	var tile := compositor.get_texture().get_image()
	tile.resize(size, size, Image.INTERPOLATE_LANCZOS)
	atlas.blit_rect(tile, Rect2i(Vector2i.ZERO, tile.get_size()), cell * size)
	mount.free()

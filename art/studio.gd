extends SceneTree
## Run after Godot import to photograph the *current* game art for the UI.
## The framed viewport and the gear renders are saved directly as PNG.
const HEADS := {
	"alden": [1.758, .435, "385b80"],
	"rook": [1.74, .56, "9f4426"],
	"brin": [1.685, .52, "783b26"],
	"mira": [1.692, .46, "527b51"],
	"kest": [1.69, .51, "375749"],
	"fenn": [1.68, .53, "296386"],
	"vara": [1.69, .45, "554880"],
	"oren": [1.731, .67, "43604c"],
	"sol": [1.719, .585, "904935"]
}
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
	compositor.size = Vector2i(192, 192)
	compositor.transparent_bg = true
	root.add_child(compositor)
	compositor.add_child(framing)
	framing.texture = stage.get_texture()
	framing.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	framing.size = compositor.size
	var paint := ShaderMaterial.new()
	paint.shader = Shader.new()
	paint.shader.code = """
shader_type canvas_item;
uniform vec4 hue : source_color;
void fragment(){
	vec4 portrait=texture(TEXTURE,UV);
	float r=length(UV-.5);
	vec3 ground=mix(hue.rgb,vec3(.019,.03,.045),smoothstep(.12,.58,r));
	vec3 subject = mix(ground,portrait.rgb,portrait.a);
	subject*=1.-.24*smoothstep(.36,.5,r);
	subject=mix(subject,vec3(.87,.65,.32),smoothstep(.468,.475,r)*(1.-smoothstep(.478,.486,r)));
	COLOR = vec4(subject,1.-smoothstep(.492,.499,r));
}
"""
	framing.material = paint
	for hero in HEADS:
		var filename: String = "hero" if hero == "alden" else hero
		var model: Node3D = load("res://assets/%s.glb" % filename).instantiate()
		stage.add_child(model)
		model.rotation.y = -.31 if hero != "kest" else -.55
		var options: Array = HEADS[hero]
		await photo(hero, options[0], options[1], options[2])
		model.free()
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

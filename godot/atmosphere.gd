extends Node3D

const LOOKS = ["After the Rain", "Autumn in Cadott", "Enchanted Twilight"]
const LANTERNS = [Vector3(-2.05, 1.5, -1.12), Vector3(2.05, 1.5, -1.12), Vector3(3.2, 1.65, -1.86)]
var sun := DirectionalLight3D.new()
var sky := Environment.new()
var lamps: Array[OmniLight3D] = []
var surfaces: Array[ShaderMaterial] = []
var mill_shell: Array[ShaderMaterial] = []
var mill_cut := 0.
var ground_mark := Vector4.ZERO
var _mark_until := 0
var threats: Array[Vector4] = [Vector4.ZERO, Vector4.ZERO]
var sightlines: Array[Vector4] = [Vector4.ZERO, Vector4.ZERO, Vector4.ZERO, Vector4.ZERO]
var water := ShaderMaterial.new()
var noise := NoiseTexture2D.new()
var motes := CPUParticles3D.new()
var spray: CPUParticles3D
var backdrop := ShaderMaterial.new()
var shelf: MeshInstance3D
var reef := ShaderMaterial.new()
var woods := ShaderMaterial.new()
var current := 0
var mist := Node3D.new()
var quarry_mist: MultiMeshInstance3D


func quarry_banks(land: Node3D, batches: Dictionary) -> void:
	var pockets := {}
	for key in batches:
		if key[0] != "Azurite":
			continue
		for crystal: Transform3D in batches[key]:
			var point := crystal.origin
			var cell := Vector2i(floori(point.x / 3.), floori(point.z / 3.))
			if not pockets.has(cell) or crystal.basis.x.length_squared() > pockets[cell].basis.x.length_squared():
				pockets[cell] = crystal
	if pockets.is_empty():
		return
	var banks := MultiMesh.new()
	banks.transform_format = MultiMesh.TRANSFORM_3D
	banks.use_custom_data = true
	banks.mesh = QuadMesh.new()
	banks.instance_count = pockets.size() * 2
	var i := 0
	for crystal: Transform3D in pockets.values():
		var scale_factor := clampf(.7 + .37 * crystal.basis.x.length(), .8, 1.25)
		var anchor := Transform3D(Basis.IDENTITY, crystal.origin + Vector3.UP * .27 * scale_factor)
		for slice in [-.32, .32]:
			banks.set_instance_transform(i, anchor)
			banks.set_instance_custom_data(i, Color(scale_factor, slice, 0., 0.))
			i += 1
	var vapor := ShaderMaterial.new()
	vapor.shader = preload("res://quarry_mist.gdshader")
	vapor.set_shader_parameter("grain", noise)
	quarry_mist = MultiMeshInstance3D.new()
	quarry_mist.multimesh = banks
	quarry_mist.material_override = vapor
	quarry_mist.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	quarry_mist.extra_cull_margin = 4.
	quarry_mist.hide()
	land.add_child(quarry_mist)


func turn_wheel(wheel: Node3D, seconds: float, running := true) -> bool:
	if spray.emitting != running:
		spray.emitting = running
		if not running:
			water.set_shader_parameter("paddle", Vector2.ZERO)
	if not running:
		return false
	var previous := floori(-6. * atan2(wheel.basis.y.z, wheel.basis.y.y) / TAU)
	# The undershot wheel travels downstream (+Z) at its lowest point.
	wheel.rotate_x(-seconds * .48)
	# The game can stop the wheel independently of the shader clock.
	var axle := Vector2(wheel.basis.y.y, wheel.basis.y.z)
	water.set_shader_parameter("axle", axle)
	# One pressure crest per blade, including across the wrapped axle angle.
	water.set_shader_parameter("paddle", Vector2.from_angle(-24. * axle.angle()))
	return previous != floori(-6. * axle.angle() / TAU)


func setup(valley: Node3D, camera: Camera3D, extended := false) -> void:
	var source := FastNoiseLite.new()
	source.frequency = 0.024
	source.fractal_octaves = 5
	noise.seamless = true
	noise.noise = source
	# Split the long river into shared 11.5 m spans. Only the visible
	# sections need wave displacement, lighting or reflection samples.
	var spans := 16 if extended else 1
	var plane := PlaneMesh.new()
	plane.size = Vector2(3.3, 184. / spans) if extended else Vector2(3.2, 40)
	plane.subdivide_width = 32
	plane.subdivide_depth = 63 if extended else 256
	water.shader = preload("res://river.gdshader")
	water.set_shader_parameter("grain", noise)
	if valley:
		fit_valley(valley)
	plane.material = water
	for i in spans:
		var creek := MeshInstance3D.new()
		creek.mesh = plane
		creek.position = Vector3(0., -.30, (i - .5 * (spans - 1)) * plane.size.y)
		creek.extra_cull_margin = .15 if absf(creek.position.z + 4.) < 6. else .04
		creek.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		add_child(creek)
	sky.background_mode = Environment.BG_SKY
	sky.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	sky.adjustment_enabled = true
	sky.adjustment_saturation = 0.81
	sky.sky = Sky.new()
	backdrop.shader = preload("res://horizon.gdshader")
	backdrop.set_shader_parameter("grain", noise)
	sky.sky.sky_material = backdrop
	_setup_shelf(camera)
	sky.reflected_light_source = Environment.REFLECTION_SOURCE_SKY
	if RenderingServer.get_current_rendering_method() == "forward_plus":
		sky.tonemap_mode = Environment.TONE_MAPPER_ACES
		sky.tonemap_exposure = 0.94
		sky.ssao_enabled = true
		sky.ssao_radius = 0.67
		sky.ssao_intensity = 2.15
		sky.ssao_light_affect = 0.36
		sky.glow_enabled = true
		sky.glow_intensity = 0.31
		sun.light_angular_distance = 0.65
	sky.fog_enabled = true
	sky.fog_sky_affect = 0.18
	camera.environment = sky
	add_child(sun)
	sun.shadow_enabled = true
	sun.directional_shadow_max_distance = 32
	if OS.has_feature("web") or OS.has_feature("mobile"):
		sun.directional_shadow_mode = DirectionalLight3D.SHADOW_ORTHOGONAL
		sun.directional_shadow_max_distance = 24
	for point in LANTERNS:
		var lamp := OmniLight3D.new()
		add_child(lamp)
		lamp.position = point + Vector3(0, 0, 0.29)
		lamp.light_color = Color("ff983a")
		lamp.omni_range = 3.35
		lamps.append(lamp)
		var halo := MeshInstance3D.new()
		halo.mesh = QuadMesh.new()
		halo.mesh.size = Vector2(1.45, 1.45)
		var glow := ShaderMaterial.new()
		glow.shader = preload("res://halo.gdshader")
		halo.material_override = glow
		halo.position = point + Vector3(0, 0.09, 0.18)
		add_child(halo)
	water.set_shader_parameter(
		"lanterns", PackedVector3Array([lamps[0].position, lamps[1].position, lamps[2].position])
	)
	# Spray coming off the river side of the paddle wheel.
	spray = CPUParticles3D.new()
	add_child(spray)
	spray.position = Vector3(1.17, .09, -3.13)
	spray.direction = Vector3(-.19, .75, 1)
	spray.spread = 36
	spray.initial_velocity_min = .55
	spray.initial_velocity_max = 1.65
	spray.emission_shape = CPUParticles3D.EMISSION_SHAPE_BOX
	spray.emission_box_extents = Vector3(0.33, 0.12, 0.08)
	spray.amount = 84
	spray.lifetime = .48
	spray.mesh = QuadMesh.new()
	spray.mesh.size = Vector2(.035, .058)
	spray.scale_amount_min = .42
	spray.scale_amount_max = 1.14
	# A bright core and feathered edge keep the droplets round at close zoom.
	var droplet := GradientTexture2D.new()
	droplet.width = 16
	droplet.height = 16
	droplet.fill = GradientTexture2D.FILL_RADIAL
	droplet.fill_from = Vector2(.5, .5)
	droplet.fill_to = Vector2(1., .5)
	droplet.gradient = Gradient.new()
	droplet.gradient.colors = PackedColorArray([Color.WHITE, Color(1., 1., 1., 0.)])
	var bead := StandardMaterial3D.new()
	bead.billboard_mode = BaseMaterial3D.BILLBOARD_ENABLED
	bead.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	bead.albedo_texture = droplet
	bead.albedo_color = Color("cdefff")
	spray.mesh.material = bead
	add_child(mist)
	var vapor := ShaderMaterial.new()
	vapor.shader = preload("res://mist.gdshader")
	vapor.set_shader_parameter("grain", noise)
	for point in [
		Vector3(-2, 0.48, -3.5), Vector3(0, 0.7, -6), Vector3(6.2, 0.6, -1.55), Vector3(0, 0.1, 3.3)
	]:
		var patch := MeshInstance3D.new()
		patch.mesh = QuadMesh.new()
		patch.mesh.size = Vector2(6, 1.65)
		patch.material_override = vapor
		patch.position = point
		mist.add_child(patch)
	add_child(motes)
	motes.amount = 110
	motes.lifetime = 6
	motes.preprocess = 6
	motes.emission_shape = CPUParticles3D.EMISSION_SHAPE_BOX
	motes.emission_box_extents = Vector3(7, 1, 5)
	motes.position = Vector3(0, 1, -1)
	motes.gravity = Vector3(0.035, 0.12, 0)
	motes.mesh = QuadMesh.new()
	motes.mesh.size = Vector2(0.061, 0.061)
	var dust := ShaderMaterial.new()
	dust.shader = preload("res://field_motes.gdshader")
	motes.mesh.material = dust
	set_look(0)


# The creator needs the sky for shader warmup. The river maps and mill
# only arrive with the verified field pack on a streamed browser build.
func fit_valley(valley: Node3D) -> void:
	for mesh in valley.find_children("*", "MeshInstance3D", true, false):
		if mesh.name == &"Lamplight":
			var glass := ShaderMaterial.new()
			glass.shader = preload("res://glass.gdshader")
			mill_shell.append(glass)
			mesh.material_override = glass
			continue
		if mesh.name in [&"MillWorks", &"MillWheel"]:
			mesh.lod_bias = .58
		var surface := ShaderMaterial.new()
		surface.shader = preload("res://patina.gdshader")
		if mesh.name == &"MillWorks":
			mill_shell.append(surface)
		surface.set_shader_parameter("oak", load("res://surfaces/oak.png"))
		surface.set_shader_parameter("cleft", load("res://surfaces/cleft.png"))
		surface.set_shader_parameter("grain", noise)
		surface.set_shader_parameter(
			"timber", mesh.name in [&"MillWorks", &"MillWheel", &"MillValley"]
		)
		surface.set_shader_parameter("foliage", mesh.name == &"Grove")
		mesh.material_override = surface
		surfaces.append(surface)
	water.set_shader_parameter("millrace", load("res://surfaces/millrace.png"))
	water.set_shader_parameter("gravel", load("res://surfaces/moraine.png"))
	water.set_shader_parameter("swell", load("res://surfaces/swell.png"))


static func mill_blocks(eye: Vector3, subject: Vector3) -> bool:
	const HOUSE := AABB(Vector3(1.75, .44, -5.96), Vector3(4.5, 2.83, 4.18))
	const EAVES := AABB(Vector3(1.24, 2.68, -6.56), Vector3(5.52, .95, 5.03))
	const RIDGE := AABB(Vector3(2.55, 3.55, -6.56), Vector3(2.9, 2.2, 5.03))
	return HOUSE.intersects_segment(eye, subject) != null or EAVES.intersects_segment(eye, subject) != null or RIDGE.intersects_segment(eye, subject) != null


func frame_mill(eye: Vector3, dt: float, reduced: bool) -> void:
	var blocked := false
	if eye.distance_squared_to(Vector3(4., 3., -4.)) < 900.:
		for subject in sightlines:
			if subject.w > 0. and mill_blocks(eye, Vector3(subject.x, subject.y, subject.z)):
				blocked = true
				break
	var target := float(blocked)
	if target == mill_cut:
		return
	mill_cut = target if reduced or dt == 0. else move_toward(mill_cut, target, dt * (6. if blocked else 3.5))
	for material in mill_shell:
		material.set_shader_parameter("mill_cut", smoothstep(0., 1., mill_cut))


func set_lamps(power: float) -> void:
	for lamp in lamps:
		lamp.light_energy = power
	water.set_shader_parameter("lamp_power", power)


func set_look(index: int) -> void:
	current = wrapi(index, 0, LOOKS.size())
	sky.ambient_light_color = Color(["a8c4eb", "bdceed", "849fff"][current])
	sky.ambient_light_energy = [0.64, 0.71, 0.49][current]
	if RenderingServer.get_current_rendering_method() == "gl_compatibility":
		sky.ambient_light_energy *= 1.26
	sky.fog_light_color = Color(["586784", "b99a6f", "36477b"][current])
	horizon(
		sky.fog_light_color, Color(["455974", "6993ad", "192741"][current]), sky.ambient_light_color
	)
	sky.fog_density = [0.006, 0.002, 0.008][current]
	sun.rotation_degrees = [Vector3(-42, -48, 0), Vector3(-53, -24, 0), Vector3(-54, 30, 0)][current]
	sun.light_color = Color(["bbd4ff", "ffdfb2", "779fff"][current])
	sun.light_energy = [0.76, 1.64, 0.78][current]
	set_lamps([4.1, 0.72, 3.5][current])
	for surface in surfaces:
		if not surface.get_shader_parameter("indoor_finish"):
			surface.set_shader_parameter("wet", [1.0, 0.13, 0.56][current])
	water.set_shader_parameter("deep", Color(["07192d", "093037", "06173c"][current]))
	water.set_shader_parameter("crest", Color(["387187", "44746b", "419bcb"][current]))
	mist.visible = current != 1
	motes.visible = current != 0
	motes.color = Color("ffce64") if current == 1 else Color("52faff")


func _setup_shelf(camera: Camera3D) -> void:
	shelf = MeshInstance3D.new()
	var rim := CylinderMesh.new()
	rim.top_radius = 31.
	rim.bottom_radius = 31.
	rim.height = 16.
	rim.cap_top = false
	rim.cap_bottom = false
	rim.radial_segments = 48
	rim.rings = 0
	rim.flip_faces = true
	reef.shader = preload("res://reef_shelf.gdshader")
	reef.set_shader_parameter("grain", noise)
	reef.render_priority = -80
	woods.shader = preload("res://vale_woods.gdshader")
	woods.set_shader_parameter("grain", noise)
	woods.render_priority = -80
	shelf.mesh = rim
	shelf.material_override = reef
	shelf.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	shelf.hide()
	camera.add_child(shelf)


func horizon(low: Color, high: Color, mist_color: Color) -> void:
	reef.set_shader_parameter("water", low)
	woods.set_shader_parameter("air", low)
	backdrop.set_shader_parameter("horizon", low)
	backdrop.set_shader_parameter("zenith", high)
	backdrop.set_shader_parameter("haze", mist_color)


# Retain the stall's individual imported brass, oak, canvas and lamp finishes.
func fit_camp(stall: Node3D) -> void:
	for mesh: MeshInstance3D in stall.find_children("*", "MeshInstance3D", true, false):
		if mesh.tree_exiting.is_connected(_release_stall):
			continue
		var finishes: Array[ShaderMaterial] = []
		for i in mesh.mesh.get_surface_count():
			var source := mesh.mesh.surface_get_material(i) as StandardMaterial3D
			if source == null:
				continue
			var surface := ShaderMaterial.new()
			surface.shader = preload("res://camp_surface.gdshader")
			surface.set_shader_parameter("dyed", source.vertex_color_use_as_albedo)
			surface.set_shader_parameter("paint", source.albedo_color)
			surface.set_shader_parameter("metal", source.metallic)
			surface.set_shader_parameter("rough", source.roughness)
			var glow := (
				source.emission * source.emission_energy_multiplier
				if source.emission_enabled
				else Color.BLACK
			)
			surface.set_shader_parameter("glow", Vector3(glow.r, glow.g, glow.b))
			if not source.emission_enabled:
				var timber := source.resource_name == "Kiln oak"
				var canvas := source.resource_name == "Waxed canvas"
				var tile := "oak" if timber else ("twill" if canvas else "forged")
				surface.set_shader_parameter("timber", timber)
				surface.set_shader_parameter("canvas", canvas)
				surface.set_shader_parameter("relief", load("res://surfaces/%s.png" % tile))
				surface.set_shader_parameter("grain", noise)
				surface.set_shader_parameter("wet", [1., .13, .56][current])
				finishes.append(surface)
			mesh.set_surface_override_material(i, surface)
		surfaces.append_array(finishes)
		mesh.tree_exiting.connect(_release_stall.bind(finishes), CONNECT_ONE_SHOT)


func _release_stall(finishes: Array[ShaderMaterial]) -> void:
	for surface in finishes:
		surfaces.erase(surface)


# Streamed materials, one-off duplicates and MultiMeshes read the same state.
func track(state: Dictionary, actors: Dictionary, speaker := Vector4.ZERO) -> void:
	var party: Array = state.get("party", [])
	var first := int(state.get("leader", 0))
	var keys := [&"field_lead", &"field_second", &"field_third"]
	for i in keys.size():
		var actor: Node3D = (
			actors.get(party[(i + first) % party.size()].id) if i < party.size() else null
		)
		var ray := Vector4.ZERO
		if is_instance_valid(actor) and actor.visible:
			var point := actor.position
			if i == 0 and state.get("mount", {}).get("riding", false):
				var lift: float = actor.bones.leap.lift if actor.jumping else 0.
				ray = Vector4(point.x, point.y + 1.44 + lift * .82, point.z, 2.46 + lift * .24)
			else:
				var chest: float = actor.rig.position.y + 1.02 * actor.rig.scale.y
				var radius := (1.26 if i == 0 else 1.09) * maxf(1., actor.rig.scale.y)
				ray = Vector4(point.x, point.y + chest, point.z, radius)
		sightlines[i] = ray
		RenderingServer.global_shader_parameter_set(keys[i], ray)
	var target = actors.get(state.get("target", ""))
	var mark := speaker
	if mark.w == 0. and is_instance_valid(target) and target.visible and not target.down:
		mark = _enemy_ray(target)
	sightlines[3] = mark
	RenderingServer.global_shader_parameter_set(&"field_mark", mark)
	var urgent := Vector4.ZERO
	var soonest := INF
	var primary := Vector4.ZERO
	var secondary := Vector4.ZERO
	if speaker.w == 0. and sightlines[0].w > 0. and state.get("combat", false):
		var leader: Vector3 = actors[party[first % party.size()].id].position
		var best := INF
		var next := INF
		for enemy in state.get("enemies", []):
			var casting: bool = enemy.get("remaining", 0.) > 0.
			if not casting and not enemy.get("victim", ""):
				continue
			var body = actors.get(enemy.id)
			if not is_instance_valid(body) or not body.visible or body.down:
				continue
			if casting and is_instance_valid(body.warning) and body.warning.visible:
				var center: Vector3 = body.warning.global_position
				var radius: float = body.warning.scale.x
				var gap := Vector2(center.x - leader.x, center.z - leader.z).length() - radius
				var urgency: float = enemy.remaining + (0. if gap <= 0. else 10.)
				if gap <= 18. and urgency < soonest:
					urgent = Vector4(center.x, center.y, center.z, radius)
					soonest = urgency
			if body == target:
				continue
			var distance := leader.distance_squared_to(body.position)
			if distance > 18. * 18.:
				continue
			var score := distance if casting else distance + 18. * 18.
			if score < best:
				next = best
				secondary = primary
				best = score
				primary = _enemy_ray(body)
			elif score < next:
				next = score
				secondary = _enemy_ray(body)
	var now := Time.get_ticks_msec()
	if urgent.w > 0.:
		_mark_until = now + 450
	elif speaker.w == 0. and sightlines[0].w > 0. and state.get("combat", false) and now < _mark_until:
		urgent = ground_mark
	ground_mark = urgent
	RenderingServer.global_shader_parameter_set(&"field_ground_mark", ground_mark)
	threats[0] = primary
	threats[1] = secondary
	RenderingServer.global_shader_parameter_set(&"field_threat_a", primary)
	RenderingServer.global_shader_parameter_set(&"field_threat_b", secondary)


static func _enemy_ray(actor: Node3D) -> Vector4:
	var height := clampf(actor.anchor_height * .46, .55, 1.84)
	var point := actor.position
	return Vector4(point.x, point.y + height, point.z, clampf(height * 1.23, 1.12, 2.18))

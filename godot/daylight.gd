extends CPUParticles3D
## Time comes from the expedition. The override changes the view only.
const VALLEY := ["ffdfb2", "bdceed", "9eafbb", "ffce64", 1.64, .002]
# Sun bearing and elevation through the pass or forest canopy.
const LIGHT := {
	"alden": Vector2(-7, -12),
	"rook": Vector2(-5, 59),
	"mira": Vector2(5, 28),
	"brin": Vector2(-12, 41),
	"kest": Vector2(-9, -27),
	"fenn": Vector2(14, 11),
	"vara": Vector2(-10, 9),
	"oren": Vector2(9, 46),
	"sol": Vector2(-13, -39),
}
var key := []
# The clear foreground moves with the party. Width controls how rapidly
# the background is lost in mist after passing the camera focus.
const ISLAND_REACH := 40.
const HAZE_WIDTH := {"fenn": 25.5, "rook": 23., "mira": 44., "kest": 39., "vara": 26.}
var _front := ""
var moonlight: OmniLight3D
var actor_fill: OmniLight3D


func _ready() -> void:
	moonlight = OmniLight3D.new()
	moonlight.light_color = Color("d2e6ff")
	moonlight.omni_range = 13.
	moonlight.omni_attenuation = 1.1
	moonlight.light_specular = .42
	moonlight.light_bake_mode = Light3D.BAKE_DISABLED
	moonlight.hide()
	add_child(moonlight)
	actor_fill = OmniLight3D.new()
	actor_fill.light_cull_mask = preload("res://bridge_lights.gd").ACTOR_MASK
	actor_fill.light_color = Color("ffe1c4")
	actor_fill.light_specular = .62
	actor_fill.light_bake_mode = Light3D.BAKE_DISABLED
	actor_fill.omni_range = 12.
	actor_fill.omni_attenuation = 1.1
	moonlight.add_child(actor_fill)
	actor_fill.position = Vector3(-4.5, -1.7, .9)
	local_coords = false
	emission_shape = CPUParticles3D.EMISSION_SHAPE_BOX
	mesh = QuadMesh.new()
	cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var surface := StandardMaterial3D.new()
	surface.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	surface.cull_mode = BaseMaterial3D.CULL_DISABLED
	surface.billboard_mode = BaseMaterial3D.BILLBOARD_ENABLED
	var softness := GradientTexture2D.new()
	softness.width = 32
	softness.height = 32
	softness.fill = GradientTexture2D.FILL_RADIAL
	softness.fill_from = Vector2(.5, .5)
	softness.fill_to = Vector2(1., .5)
	softness.gradient = Gradient.new()
	softness.gradient.offsets = PackedFloat32Array([0., .37, 1.])
	softness.gradient.colors = PackedColorArray([Color.WHITE, Color(1, 1, 1, .82), Color(1, 1, 1, 0)])
	surface.albedo_texture = softness
	surface.distance_fade_mode = BaseMaterial3D.DISTANCE_FADE_PIXEL_ALPHA
	surface.distance_fade_min_distance = .55
	surface.distance_fade_max_distance = 1.8
	surface.vertex_color_use_as_albedo = true
	surface.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	mesh.material = surface
	emitting = false


func _precipitation(front: String) -> void:
	if _front == front:
		return
	_front = front
	emitting = false
	if front not in ["Rain", "Storm", "Snow", "Ash", "Swell"]:
		return
	var storm := front == "Storm"
	var rain := storm or front == "Rain"
	var rising := front in ["Swell", "Ash"]
	lifetime = .85 if rain else 3.8
	preprocess = lifetime
	amount = 720 if storm else 460 if rain else 196
	emission_box_extents = Vector3(8., .6 if rain else 1.5, 7.)
	mesh.size = Vector2(.021, .52) if storm else Vector2(.012, .28) if rain else Vector2.ONE * .047
	color = {
		"Storm": Color("c1d7f9ab"),
		"Rain": Color("adcbe18f"),
		"Snow": Color("e5f2ffd8"),
		"Ash": Color("ffbc6da7"),
		"Swell": Color("a0efec99")
	}[front]
	gravity = Vector3(1., -6., 0.) if rain else Vector3(.44, .13 if rising else -.16, .03)
	direction = Vector3.UP if rising else Vector3.DOWN
	spread = 4 if rain else 30
	initial_velocity_min = 7.9 if rain else 1.2
	initial_velocity_max = 10. if rain else 1.8
	scale_amount_min = .53
	if storm:
		direction = Vector3(.56, -1., .12).normalized()
		gravity = Vector3(3., -8., .6)
		mesh.material.billboard_mode = BaseMaterial3D.BILLBOARD_DISABLED
		particle_flag_align_y = true
	else:
		mesh.material.billboard_mode = BaseMaterial3D.BILLBOARD_ENABLED
		particle_flag_align_y = false
	emitting = true
	restart()


# The far seabed must disappear into the water before the camera clips
# it. Match the old clear and swell opacity at the midpoint of the depth
# interval, then let both fronts reach full density at the far end.
func reef_fog(sky: Environment, swell: bool) -> void:
	sky.fog_depth_curve = 1.21 if swell else 1.35
	sky.fog_density = 1.


func _island_haze(zone: String, density: float, incoming: String, dim: float, night: float) -> Vector2:
	if zone == "fenn":
		return Vector2(1., 1.21 if incoming == "Swell" else 1.35)
	if zone == "rook":
		return Vector2(clampf(.44 + density * 16. + dim * .57 + night * .1, .4, .95), 1.28)
	var mist := incoming == "Mist" or (zone == "brin" and incoming == "Rain")
	var rate := density + night * .002 + (.006 if mist else dim * .009)
	return Vector2(1. - exp(-ISLAND_REACH * rate), .85)


func _cloud(front: String) -> float:
	if front == "Storm":
		return .54
	return .35 if front in ["Rain", "Snow", "Mist", "Ash", "Swell"] else 0.


func render(
	env, zone: String, palette: Array, at: Vector3, report: Dictionary, sheltered: bool,
	neighbor := "", adjacent: Array = [], weight := 0., island := false
) -> void:
	var front: String = report.weather
	var hour: float = float(report.minute) / 60.
	match report.look:
		"sun":
			hour = 12.
			front = "Fair"
		"rain":
			hour = 10.
			front = "Rain"
		"moon":
			hour = 22.
			front = "Fair"
	var incoming := front
	if zone == "fenn" and front not in ["Swell", "Clear tide"]:
		front = "Clear tide"
	if zone in ["brin", "rook"] and front == "Rain":
		front = "Mist"
	if zone in ["court", "vault"]:
		front = ""
	visible = not sheltered and not front.is_empty()
	position = at + Vector3.UP * (-.96 if front in ["Ash", "Swell"] else 5.4)
	if is_instance_valid(env.quarry_mist):
		const Graphics := preload("res://graphics_profile.gd")
		env.quarry_mist.visible = (
			zone == "brin" and front == "Mist" and not sheltered
			and env.get_viewport().get_meta(Graphics.SHIMMER, not OS.has_feature("mobile"))
		)
	var nearby := incoming
	if weight > 0. and report.look in ["", "auto"] and report.has("road_fronts"):
		nearby = report.road_fronts.get(neighbor, incoming)
	var current := [zone, hour, front, neighbor, weight, incoming, nearby]
	if key == current:
		return
	var weather_changed: bool = key.is_empty() or key[0] != zone or key[1] != hour or key[2] != front
	key = current
	_precipitation(front)
	moonlight.hide()
	if front == "":
		env.backdrop.set_shader_parameter("starlight", 0.)
		return
	var night := 1. - smoothstep(3.4, 7.3, hour) + smoothstep(15.3, 20., hour)
	if front in ["Rain", "Storm"]:
		color.a = lerpf(.67, .32, night) if front == "Storm" else lerpf(.56, .36, night)
	if zone == "brin" and is_instance_valid(env.quarry_mist):
		env.quarry_mist.material_override.set_shader_parameter("daylight", 1. - night)
	var twilight := 4. * night * (1. - night)
	var base := palette if not palette.is_empty() else VALLEY
	var sunlight := Color(base[0])
	var sky := Color(base[1])
	var mist := Color(base[2])
	var power := float(base[4])
	var shaft: Vector2 = LIGHT.get(zone, Vector2.ZERO)
	var reef := float(zone == "fenn")
	if weight > 0.:
		sunlight = sunlight.lerp(Color(adjacent[0]), weight)
		sky = sky.lerp(Color(adjacent[1]), weight)
		mist = mist.lerp(Color(adjacent[2]), weight)
		power = lerpf(power, adjacent[4], weight)
		shaft = shaft.lerp(LIGHT.get(neighbor, Vector2.ZERO), weight)
		reef = lerpf(reef, float(neighbor == "fenn"), weight)
	var exposed := 1. - reef if incoming not in ["Swell", "Clear tide"] else 1.
	var local_cloud := _cloud(incoming)
	var cloud := lerpf(local_cloud, _cloud(nearby), weight)
	var dim := cloud * exposed
	var glow := sunlight.lerp(Color("ff9856"), twilight * .74).lerp(Color("98b4ff"), night)
	var ambient := sky.lerp(Color("859fe0"), night)
	var fog := mist.lerp(Color("de8872"), twilight * .56).lerp(Color("2d4171"), night)
	var haze := Color("b2c2d0").lerp(Color("485882"), night)
	var zenith := sky.darkened(.32).lerp(Color("101c38"), night)
	if reef > 0.:
		glow = glow.lerp(sunlight.lerp(Color("7da2ff"), night * .67), reef)
		fog = fog.lerp(mist.darkened(night * .5), reef)
	env.sun.light_color = glow.lerp(haze, dim)
	env.sun.light_energy = lerpf(power, .71, night) * (1. - dim)
	var rain := ["Mist", "Rain", "Storm"]
	var bounce := exposed * lerpf(float(incoming in rain), float(nearby in rain), weight)
	if bounce > 0. and night > 0.:
		env.sun.light_energy += night * (.49 + cloud * .53) * bounce
		moonlight.position = at - position + Vector3(2.1, 5., 2.2)
		moonlight.light_energy = night * (3.4 + cloud) * bounce
		actor_fill.light_energy = night * 4.1 * bounce
		moonlight.show()
	var arc := (hour - 12.) * TAU / 24.
	env.sun.rotation_degrees = Vector3(
		-39. - shaft.x - 18. * cos(arc), -24. + shaft.y + 47. * sin(arc), 0.
	)
	env.backdrop.set_shader_parameter("ridge_light", env.sun.transform.basis.z * (1. - dim) * (1. - .72 * night))
	env.sky.ambient_light_color = ambient.lerp(haze, dim)
	var fill := lerpf(.74, .56, night)
	var compatibility := RenderingServer.get_current_rendering_method() == "gl_compatibility"
	if compatibility:
		fill *= 1.22
	if zone == "kest":
		fill = lerpf(fill, 1.45 if compatibility else 1.22, night)
	env.sky.ambient_light_energy = fill
	env.sky.fog_light_color = fog.lerp(haze, dim)
	env.sky.fog_density = float(base[5]) + night * .002 + (.006 if front == "Mist" else dim * .009)
	if island:
		var profile := _island_haze(zone, base[5], incoming, dim, night)
		if weight > 0.:
			profile = profile.lerp(_island_haze(neighbor, adjacent[5], incoming, dim, night), weight)
		env.sky.fog_density = profile.x
		env.sky.fog_depth_curve = profile.y
	elif zone == "fenn":
		reef_fog(env.sky, front == "Swell")
	elif zone in HAZE_WIDTH:
		env.sky.fog_density = clampf(.44 + float(base[5]) * 16. + dim * .57 + night * .1, .4, .95)
	env.horizon(env.sky.fog_light_color, zenith.lerp(haze, dim), glow)
	env.backdrop.set_shader_parameter("starlight", night * maxf(0., 1. - dim * 2.5))
	env.mist.visible = zone == "" and front in ["Mist", "Rain", "Storm"]
	if not weather_changed:
		return
	var local_dim := 0. if front == "Clear tide" else local_cloud
	env.set_lamps(.72 + night * 3. + local_dim * 3.)
	var wind := 2.1 if front == "Storm" else 1.45 if front in ["Rain", "Swell"] else 1.
	for surface in env.surfaces:
		surface.set_shader_parameter("wind_strength", wind)
		if not surface.get_shader_parameter("indoor_finish"):
			surface.set_shader_parameter("wet", 1. if front in ["Rain", "Storm"] else .13 + .32 * night + local_dim)

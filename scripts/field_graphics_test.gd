extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_graphics_test.gd"
const Profile := preload("res://graphics_profile.gd")
const Caldera := preload("res://caldera.gd")


class Weather extends Node3D:
	var sun := DirectionalLight3D.new()
	var sky := Environment.new()
	var motes := CPUParticles3D.new()


class Field extends Node3D:
	var camera := Camera3D.new()
	var weather := Weather.new()


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	if OS.has_feature("macos") and Profile.recommended() != Profile.Level.HIGH:
		push_error("The default Mac profile should match the browser's High preset")
		quit(1)
		return
	var game := Field.new()
	root.add_child(game)
	game.add_child(game.camera)
	game.add_child(game.weather)
	game.weather.add_child(game.weather.sun)
	game.weather.add_child(game.weather.motes)
	var options := {"graphics": Profile.Level.HIGH, "resolution": 0, "shadows": 0, "motion": 0}
	Profile.apply(game, options)
	var sun := game.weather.sun
	if (
		root.msaa_3d != Viewport.MSAA_DISABLED or game.weather.sky.ssao_enabled
		or not is_equal_approx(root.scaling_3d_scale, 1.)
		or not sun.shadow_enabled or sun.directional_shadow_mode != DirectionalLight3D.SHADOW_ORTHOGONAL
		or not is_equal_approx(game.camera.far, Profile.FAR_PLANES[Profile.Level.HIGH])
	):
		push_error("High should retain native detail and a single shadow projection")
		quit(1)
		return
	options.graphics = Profile.Level.ULTRA
	Profile.apply(game, options)
	if (
		sun.directional_shadow_mode != DirectionalLight3D.SHADOW_PARALLEL_4_SPLITS
		or (RenderingServer.get_current_rendering_method() == "forward_plus"
			and (root.msaa_3d != Viewport.MSAA_2X or not game.weather.sky.ssao_enabled))
		or not is_equal_approx(game.camera.far, Profile.FAR_PLANES[Profile.Level.ULTRA])
	):
		push_error("Selecting Ultra should restore long views and all shadow splits")
		quit(1)
		return
	options.resolution = 1
	options.shadows = 1
	options.motion = 1
	Profile.apply(game, options)
	var surface := Caldera.new()
	surface._molten = ShaderMaterial.new()
	surface._mirage = ShaderMaterial.new()
	Profile.bind_caldera(surface)
	game.add_child(surface)
	var litter := MultiMeshInstance3D.new()
	Profile.bind_scatter(litter)
	game.add_child(litter)
	if surface._molten.next_pass:
		push_error("Newly streamed lava ignored reduced motion")
		quit(1)
		return
	options.motion = 0
	for level in [Profile.Level.ULTRA, Profile.Level.PERFORMANCE, Profile.Level.HIGH]:
		options.graphics = level
		Profile.apply(game, options)
		var bloom: bool = level != Profile.Level.PERFORMANCE
		var heat: bool = bloom and (level == Profile.Level.ULTRA or not OS.has_feature("mobile"))
		if (
			game.weather.sun.shadow_enabled
			or not is_equal_approx(root.scaling_3d_scale, .85)
			or game.weather.sky.glow_enabled != bloom
			or Profile.lean_surface(root) == bloom
			or (litter.cast_shadow == GeometryInstance3D.SHADOW_CASTING_SETTING_ON) != bloom
			or (surface._molten.next_pass != null) != heat
		):
			push_error("Profile or explicit overrides lost on " + Profile.LABELS[level])
			quit(1)
			return
	options.motion = 1
	Profile.apply(game, options)
	if surface._molten.next_pass or game.weather.motes.emitting:
		push_error("Reduced motion did not stop active shimmer and weather")
		quit(1)
		return
	print("All graphics tiers and late-bound caldera override passed")
	quit()

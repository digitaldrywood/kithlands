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
	var game := Field.new()
	root.add_child(game)
	game.add_child(game.camera)
	game.add_child(game.weather)
	game.weather.add_child(game.weather.sun)
	game.weather.add_child(game.weather.motes)
	var options := {"graphics": Profile.Level.ULTRA, "resolution": 1, "shadows": 1, "motion": 1}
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

extends SceneTree
## Run against the staged game. A world transition must discard the last
## climate's curve without erasing the player's separate glow preference.
const Climate := preload("res://field_climate.gd")
var failures := 0


func check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failures += 1


func _initialize() -> void:
	var climate := Climate.new()
	var sky := Environment.new()
	var compatibility := RenderingServer.get_current_rendering_method() == "gl_compatibility"
	var saved := {}
	var homes := ["alden", "rook", "mira", "brin", "kest", "fenn", "vara", "oren", "sol"]
	var returning := homes.duplicate()
	returning.reverse()
	for zone in homes + ["vault", "court", "delta"] + returning + [""]:
		climate.active = zone
		sky.glow_enabled = not sky.glow_enabled
		var glow := sky.glow_enabled
		climate._grade(sky)
		check(glow == sky.glow_enabled, "changed glow setting")
		var texture := sky.adjustment_color_correction as GradientTexture1D
		if zone not in homes:
			check(not texture and is_equal_approx(sky.adjustment_saturation, .81), "grade leaked")
			continue
		check(texture != null, "missing " + zone)
		if not texture:
			continue
		if saved.has(zone):
			check(texture == saved[zone], "rebuilt " + zone)
		saved[zone] = texture
		var previous := texture.gradient.sample(0.)
		for i in range(1, 256):
			var sample := texture.gradient.sample(i / 255.)
			check(sample.r > previous.r and sample.g > previous.g and sample.b > previous.b, "reversed slope")
			previous = sample
		check((sky.adjustment_saturation < .8) == compatibility, "wrong renderer")
	check(saved.size() == homes.size(), "missing homeland grades")
	for zone in saved:
		for other in saved:
			if other != zone:
				check(saved[zone].gradient.colors != saved[other].gradient.colors, zone + " duplicates " + other)
	climate.daylight.free()
	climate.ground_weather.free()
	climate.free()
	print("Field grade checks: ", failures, " failures")
	quit(int(failures > 0))

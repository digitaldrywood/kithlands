extends SceneTree

const LAYER := preload("res://ground_weather.gd")
var failed := false
var terrain := {}
var layer := LAYER.new()


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failed = true


func _send(zone: String, front: String, minute: int, change: int, look := "", day := 1) -> void:
	var packet := {"day": day, "minute": minute, "change": change, "look": look, "place": zone}
	layer.observe(terrain.values(), zone, front, packet)


func _run() -> void:
	root.add_child(layer)
	for id in ["vara", "mira", "rook", "alden", "fenn", "kest"]:
		var material := ShaderMaterial.new()
		material.shader = preload("res://region.gdshader")
		material.set_meta("homeland", id)
		terrain[id] = material
	_send("vara", "Snow", 660, 840)
	_check(layer._current == Vector4.ZERO, "a new front starts clear")
	_send("vara", "Snow", 661, 840)
	_check(layer.is_processing(), "interpolate a new sample")
	layer._process(.5)
	_check(is_equal_approx(layer._current.y, .5 / 72.), "halfway to a new sample")
	_send("vara", "Snow", 661, 840)
	layer._process(.5)
	_check(
		is_equal_approx(layer._current.y, 1. / 72.),
		"duplicate packet must not restart interpolation"
	)
	_check(not layer.is_processing(), "settled material must idle")
	_send("vara", "Snow", 696, 840)
	_check(is_equal_approx(layer._current.y, .5), "half cover")
	_send("vara", "Snow", 732, 840)
	_check(layer._current.y == 1., "full cover")
	_send("vara", "Fair", 732, 840, "sun")
	_send("vara", "Fair", 747, 840, "moon")
	_send("vara", "Rain", 771, 840, "rain")
	_check(layer._current == Vector4.ZERO, "override uses the existing look")
	_send("vara", "Snow", 772, 840, "auto")
	layer._process(1.)
	_check(layer._current == Vector4(0., 1., 0., 0.), "previews do not create or remove deposits")
	_send("mira", "Rain", 678, 840)
	_check(is_equal_approx(layer._current.x, .5) and layer._current.y == 0., "join existing rain")
	_send("alden", "Storm", 678, 840)
	_check(layer._current.x == 1., "faster storm film")
	_send("rook", "Ash", 724, 840)
	_check(layer._current.z == 1. and layer._current.x == 0., "dry ash")
	_send("fenn", "Swell", 724, 840)
	_check(not layer.is_processing() and not layer._layers.has("fenn"), "no reef deposits")
	_check(
		terrain.vara.get_shader_parameter("deposits") == Vector4(0., 1., 0., 0.),
		"independent districts"
	)
	_send("vara", "Fair", 884, 1020)
	_check(
		is_equal_approx(layer._current.y, .5) and is_equal_approx(layer._current.x, .7),
		"a rest across two fronts"
	)
	_send("vara", "Fair", 928, 1020)
	_check(is_zero_approx(layer._current.y) and layer._current.x > .8, "remaining meltwater")
	_send("vara", "Fair", 984, 1020)
	_check(layer._current == Vector4.ZERO, "evaporation")
	_send("kest", "Storm", 1439, 0)
	_send("kest", "Fair", 2, 120, "", 2)
	_check(layer._current.x > 0. and layer._current.x < .06, "day rollover")
	_send("rook", "Ash", 660, 840)
	_check(layer._current.z == 0., "rewinding the clock clears stale layers")
	_check(LAYER.advance(Vector3(0, 0, 1), "Breeze", 42.) == Vector3.ZERO, "ash dispersion")
	if not failed:
		print(
			"Ground weather passed for snow, melt, drying, storm, ash, clock boundaries and previews"
		)
	layer.free()
	quit(int(failed))

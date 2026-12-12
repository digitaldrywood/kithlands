extends SceneTree
## Use the same isolated init frame as field_terrain_test.gd.
const REGION := preload("res://region.gd")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failed = true


func _run() -> void:
	var args := OS.get_cmdline_user_args()
	if args.is_empty():
		push_error("Pass an expedition init frame")
		quit(1)
		return
	var world: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0])).world
	var sky := preload("res://atmosphere.gd").new()
	var weather := preload("res://ground_weather.gd").new()
	var region := REGION.new()
	var camera := Camera3D.new()
	for part in [sky, weather, region, camera]:
		root.add_child(part)
	sky.setup(region, camera, true)
	region.setup(world, sky)
	region.residents.configure(world)
	var materials := region.materials
	for kind in ["Rock", "Wood", "Deck", "Flag2", "Paving"]:
		var exposed: ShaderMaterial = materials["Exterior" + kind]
		var base: ShaderMaterial = materials[kind]
		_check(exposed != base and exposed.has_meta("exterior"), "Missing surface for " + kind)
		_check(
			exposed.get_shader_parameter("oak") == base.get_shader_parameter("oak"),
			"Duplicated texture"
		)
		_check(not base.has_meta("exterior"), "Protected surface exposed for " + kind)
	var packet := {"day": 1, "minute": 732, "change": 840, "look": ""}
	for id in ["alden", "mira", "kest", "oren", "sol", "brin", "rook", "fenn", "vara"]:
		var center: Vector2 = region.prologues[id].center
		region._stream_homeland(Vector3(center.x, 0, center.y))
		var map = materials.LitSpan.get_shader_parameter("canopy_or_bed")
		if id in ["fenn", "rook"]:
			_check(map == materials[id].get_shader_parameter("canopy_or_bed"), id + " span map")
			_check(materials.LitSpan.get_shader_parameter("ground_spill") == true, id + " spill")
			_check(map != materials.ExteriorRock.get_shader_parameter("canopy_or_bed"), id + " walls")
			var active: Node3D = region._landscape_root
			var lights := active.get_node_or_null("BridgeLights") as MultiMeshInstance3D
			_check(lights != null and lights.multimesh.instance_count > 0, id + " lamps")
			var crossing := false
			for mesh in active.find_children("*", "MultiMeshInstance3D", true, false):
				if mesh.material_override == materials.LitSpan:
					crossing = true
					break
			_check(crossing, id + " span material missing")
		elif id == "vara":
			_check(map == null, "Glasshouse map retained after departure")
		packet.place = id
		var front: String = {"fenn": "Swell", "rook": "Ash", "vara": "Snow"}.get(id, "Storm")
		weather.observe(sky.surfaces, id, front, packet)
		var expected := Vector4.ZERO if id == "fenn" else weather._current
		for house in [region._hall, region._workshop, region._heritage]:
			var roof: MeshInstance3D = house._roof if house == region._heritage else house.roof
			_check(roof.material_override.has_meta("exterior"), id + " missing roof exposure")
			_check(
				roof.material_override.get_shader_parameter("deposits") == expected,
				id + " roof state"
			)
			for item in house.find_children("*", "MeshInstance3D", true, false):
				if item == roof or roof.is_ancestor_of(item) or not item.material_override:
					continue
				_check(
					not item.material_override.has_meta("exterior"),
					id + " exposed " + str(item.name)
				)
		for surface in weather._exteriors:
			_check(
				surface.get_shader_parameter("deposits") == expected,
				id + " spill between districts"
			)
		_check(id == "fenn" or expected != Vector4.ZERO, id + " front had no effect")
	packet.look = "sun"
	weather.observe(sky.surfaces, "vara", "Fair", packet)
	_check(materials.ExteriorRock.get_shader_parameter("deposits") == Vector4.ZERO, "Sun override")
	packet.look = ""
	weather.observe(sky.surfaces, "vara", "Snow", packet)
	weather._process(1.)
	_check(materials.ExteriorRock.get_shader_parameter("deposits").y == 1., "Restore snow")
	weather.observe(sky.surfaces, "vault", "", packet)
	_check(
		materials.ExteriorRock.get_shader_parameter("deposits") == Vector4.ZERO, "Carry into vault"
	)
	if not failed:
		print("27 roofs checked, interiors protected, district transitions and previews passed")
	quit(int(failed))

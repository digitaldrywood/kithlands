extends "res://wild_carving.gd"

const LAMP := Vector3(1.085, 1.465, .465)
const CHAR := ["252638", "3e3e51", "363348", "454b60", "676b80"]
const LARCH := ["79452f", "995838", "683724", "a06540"]
const IRON := "3d3740"
const BRASS := "dc9a4b"


func build(completed: bool) -> void:
	for side in [-1., 1.]:
		slab(Vector3(side * .92, .05, 0), Vector3(.2, .16, 1.18), "442821")
	for i in 6:
		slab(Vector3(0, .164, (i - 2.5) * .18), Vector3(2.4, .096, .174), LARCH[i % 4])
	for side in [-1., 1.]:
		_stanchion(side, -.45, 1.63)
		_stanchion(side, .45, 1.04)
		for y in [.32, .81]:
			slab(Vector3(side * 1.12, y, 0), Vector3(.09, .14, .93), LARCH[1])
		for z in [-.38, .38]:
			beam(Vector3(side * 1.175, .32, z), Vector3(side * 1.175, .81, -z), .037, IRON, .037, 4)
	for i in 4:
		slab(Vector3(0, .36 + .31 * i, -.447), Vector3(2.18, .225, .074), LARCH[i])
	beam(Vector3(-1.08, 1.44, -.447), Vector3(1.08, 1.44, -.447), .062, IRON)
	_signal()
	_lamp()
	for y in [.29, .77]:
		slab(Vector3(0, y, .46), Vector3(2.24, .083, .089), IRON)
		slab(Vector3(0, y + .017, .509), Vector3(2.22, .017, .012), "b47b49")
	for i in 5:
		var center := Vector3((i - 2) * .43, .53, .489)
		for side in [-1., 1.]:
			slab(center, Vector3(.65, .047, .039), "75584c", 0., side * .841)
		beam(center, center + Z * .054, .045, BRASS, .028, 6)
	if completed:
		_full_load()
	else:
		_last_load()


func _stanchion(side: float, z: float, height: float) -> void:
	var foot := Vector3(side * 1.106, 0, z)
	slab(foot + Y * height * .5, Vector3(.148, height, .143), "663522")
	for h in [.175, height - .22, height - .052]:
		var band: Vector3 = foot + Y * h
		slab(band, Vector3(.177, .098, .181), IRON)
		slab(band + Y * .035, Vector3(.184, .021, .187), BRASS)
		beam(band + Z * .082, band + Z * .119, .029, BRASS, .018, 5)
	var cap := foot + Y * height
	beam(cap, cap + Y * .139, .103, "b36c35", .013, 4)


func _lamp() -> void:
	beam(LAMP - Y * .48, LAMP - Y * .173, .046, IRON)
	beam(LAMP - Y * .236, LAMP - Y * .148, .07, BRASS, .147, 8)
	beam(LAMP + Y * .148, LAMP + Y * .26, .154, "236065", .048, 8)
	for i in 4:
		var post := LAMP + X.rotated(Y, PI * i * .5) * .121
		beam(post - Y * .16, post + Y * .16, .017, IRON, .016, 5)


func light_cage(model: MeshInstance3D) -> void:
	var shade := MeshInstance3D.new()
	var glass := CylinderMesh.new()
	glass.radial_segments = 8
	glass.rings = 0
	glass.top_radius = .11
	glass.bottom_radius = .11
	glass.height = .298
	var wick := StandardMaterial3D.new()
	wick.albedo_color = Color("ffab51")
	wick.emission_enabled = true
	wick.emission = Color("ffae54")
	wick.emission_energy_multiplier = 2.
	shade.mesh = glass
	shade.position = LAMP
	shade.material_override = wick
	shade.visibility_range_end = model.visibility_range_end
	shade.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	model.add_child(shade)


func _signal() -> void:
	var top := Vector3(-1.105, 1.93, -.45)
	beam(top - Y * .35, top + Y * .114, .04, IRON)
	beam(top - X * .093, top + X * .79, .036, BRASS)
	for i in 2:
		var collar := top + X * (.19 + i * .413)
		beam(collar, collar - Y * .112 + Z * .096, .023, "ffc46d")
	var cloth := top + X * .396 - Y * .264 + Z * .096
	slab(cloth, Vector3(.544, .384, .032), "ab301f")
	for side in [-1., 1.]:
		slab(cloth + X * side * .237 + Z * .019, Vector3(.023, .38, .01), BRASS)
		var corner: Vector3 = cloth + X * side * .272 - Y * .191
		var hem := cloth - Y * .191
		var tail := corner - Y * .181
		quad(corner, hem if side < 0 else tail, tail if side < 0 else hem, corner, "c7451d")
		var mark: Vector3 = cloth + X * side * .055 + Z * .023
		slab(mark, Vector3(.081, .178, .014), "ffca76", 0., side * .48)
	slab(cloth + Y * .058 + Z * .033, Vector3(.108, .108, .014), "fff0ac", 0., PI / 4)


func _last_load() -> void:
	for i in 14:
		var p := Vector3(-.71 + (i % 5) * .199, .203, -.246 + (i / 5) * .234)
		crag(p, Vector3(.137, rng.randf_range(.155, .29), .147), CHAR, 5)
	for i in 5:
		var p := Vector3(-.64 + (i % 3) * .21, .318, -.127 + (i / 3) * .18)
		crag(p, Vector3(.143, rng.randf_range(.18, .27), .143), CHAR, 5)
	for i in 21:
		var p := Vector3(rng.randf_range(.19, .94), .21, rng.randf_range(-.31, .31))
		crag(p, Vector3(.052, rng.randf_range(.03, .08), .052), CHAR, 4)


func _full_load() -> void:
	for i in 5:
		var h := .316 + i * .153
		slab(Vector3(0, h, 0), Vector3(1.99, .168, .65), CHAR[i % 3])
		for j in 7:
			var end := Vector3((j - 3) * .281, h, .313)
			beam(end, end + Z * rng.randf_range(.054, .106), .117, CHAR[(i + j) % 4], .099, 5)
	for i in 24:
		var p := Vector3((i % 8 - 3.5) * .246, .934, (i / 8 - 1) * .245)
		crag(p, Vector3(.153, rng.randf_range(.215, .317), .149), CHAR, 5)
	for i in 12:
		var p := Vector3((i % 6 - 2.5) * .245, 1.109, (i / 6 - .5) * .236)
		var height := .389 if absf(p.x) > .5 else rng.randf_range(.254, .389)
		crag(p, Vector3(.151, height, .151), CHAR, 5)
	for side in [-1., 1.]:
		var x: float = .577 * side
		var crown := Vector3(x, 1.487, 0)
		beam(Vector3(x, .75, .446), crown + Z * .202, .025, "cd985b")
		beam(crown + Z * .203, crown - Z * .223, .025, "edbc72")
		beam(crown - Z * .222, Vector3(x, 1.436, -.454), .025, "bb804e")

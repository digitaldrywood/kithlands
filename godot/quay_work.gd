extends Node3D

static var models := {}
var stand := MeshInstance3D.new()
var moving: MeshInstance3D
var wheat_rows: MultiMeshInstance3D
var plume: CPUParticles3D
var hearth: OmniLight3D
var running := false
var speed := 0.
var clock := 0.


func build(site: Dictionary) -> void:
	if not stand.get_parent():
		add_child(stand)
	var key := str(site.id)
	if not models.has(key):
		var form := Workshop.new(key)
		match site.model:
			"Wheat":
				form.wheat(int(site.index) == 0)
			"Bushel":
				form.mill()
			"Kettle":
				form.oven()
			_:
				return
		var mesh := form.finish()
		var finish := StandardMaterial3D.new()
		finish.vertex_color_use_as_albedo = true
		finish.cull_mode = BaseMaterial3D.CULL_DISABLED
		finish.roughness = .83
		mesh.surface_set_material(0, finish)
		models[key] = mesh
		if site.model == "Wheat":
			var crop := Workshop.new(key)
			crop.stalks(int(site.index) == 0)
			var strip := crop.finish()
			strip.surface_set_material(0, finish)
			models[key + "_row"] = strip
		if site.model in ["Bushel", "Kettle"]:
			var detail := Workshop.new(key)
			if site.model == "Bushel":
				detail.runner()
			else:
				detail.flames()
				finish = StandardMaterial3D.new()
				finish.vertex_color_use_as_albedo = true
				finish.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
				finish.emission_enabled = true
				finish.emission = Color("ff6b0a")
				finish.emission_energy_multiplier = .91
			var part := detail.finish()
			part.surface_set_material(0, finish)
			models[key + "_moving"] = part
	stand.mesh = models[key]
	stand.visibility_range_end = 38.
	stand.rotation.y = .27 if int(site.index) % 2 == 0 else -.27
	set_process(false)
	if site.model == "Wheat" and not wheat_rows:
		var rows := MultiMesh.new()
		rows.transform_format = MultiMesh.TRANSFORM_3D
		rows.mesh = models[key + "_row"]
		rows.instance_count = Workshop.ROWS
		for i in Workshop.ROWS:
			rows.set_instance_transform(i, Workshop.row_transform(i, int(site.index) == 0))
		rows.visible_instance_count = Workshop.ROWS
		wheat_rows = MultiMeshInstance3D.new()
		wheat_rows.multimesh = rows
		wheat_rows.visibility_range_end = stand.visibility_range_end
		stand.add_child(wheat_rows)
	if models.has(key + "_moving") and not moving:
		moving = MeshInstance3D.new()
		moving.mesh = models[key + "_moving"]
		moving.visibility_range_end = stand.visibility_range_end
		stand.add_child(moving)
		if site.model == "Kettle":
			moving.position = Vector3(0., .858, .866)
			moving.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
			moving.hide()
			hearth = OmniLight3D.new()
			hearth.position = Vector3(0., 1.01, 1.04)
			hearth.omni_range = 1.42
			hearth.light_color = Color("ff9e40")
			hearth.hide()
			stand.add_child(hearth)
		_plume()


func harvest(cut: int, capacity: int) -> void:
	if not wheat_rows:
		return
	var rows := wheat_rows.multimesh
	var remaining := Workshop.ROWS
	if capacity > 0:
		remaining -= floori(Workshop.ROWS * clampi(cut, 0, capacity) / float(capacity))
	if rows.visible_instance_count != remaining:
		rows.visible_instance_count = remaining


func _plume() -> void:
	var soft := GradientTexture2D.new()
	soft.width = 32
	soft.height = 32
	soft.gradient = Gradient.new()
	soft.gradient.colors = PackedColorArray([Color.WHITE, Color.TRANSPARENT])
	soft.fill = GradientTexture2D.FILL_RADIAL
	soft.fill_from = Vector2(.5, .5)
	soft.fill_to = Vector2(.5, 0.)
	var surface := StandardMaterial3D.new()
	surface.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	surface.billboard_mode = BaseMaterial3D.BILLBOARD_ENABLED
	surface.billboard_keep_scale = true
	surface.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	surface.vertex_color_use_as_albedo = true
	surface.albedo_texture = soft
	var puff := QuadMesh.new()
	puff.size = Vector2.ONE * (.49 if hearth else .21)
	puff.material = surface
	plume = CPUParticles3D.new()
	plume.emitting = false
	plume.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	plume.mesh = puff
	plume.amount = 15
	plume.position = Vector3(.28, 1.94, -.26) if hearth else Vector3(.16, .75, .89)
	plume.direction = Vector3.UP if hearth else Vector3.DOWN
	plume.gravity = Vector3(.32, .11, 0.) if hearth else Vector3(.12, -.53, .06)
	plume.initial_velocity_min = .38
	plume.initial_velocity_max = .65
	plume.spread = 14. if hearth else 33.
	plume.lifetime = 1.55 if hearth else .41
	plume.color = Color("c9b8a5") if hearth else Color("fff6d8")
	plume.color_ramp = Gradient.new()
	plume.color_ramp.offsets = PackedFloat32Array([0., .18, 1.])
	plume.color_ramp.colors = PackedColorArray([Color(1., 1., 1., 0.), Color(1., 1., 1., .35 if hearth else .68), Color(1., 1., 1., 0.)])
	stand.add_child(plume)


func activity(working: bool, still: bool) -> void:
	if not moving:
		return
	running = working and not still
	if plume.emitting != running:
		plume.emitting = running
	plume.visible = not still
	if hearth:
		hearth.visible = working
		moving.visible = working
		if still:
			moving.scale.y = 1.
			hearth.light_energy = 1.22
	if still:
		speed = 0.
	set_process(running or speed > 0.)


func _process(delta: float) -> void:
	if hearth:
		clock = fmod(clock + delta, TAU)
		var heat := .13 * sin(17. * clock) + .09 * sin(29. * clock)
		moving.scale.y = 1. + heat
		hearth.light_energy = 1.22 + heat * 1.64
	else:
		speed = move_toward(speed, 4.1 if running else 0., delta * 14.)
		moving.rotation.y += speed * delta
		if speed <= 0.:
			set_process(false)


func hit(camera: Camera3D, mouse: Vector2, touch: bool) -> bool:
	if not stand.mesh or not stand.is_visible_in_tree() or not (stand.layers & camera.cull_mask):
		return false
	var local := stand.global_transform.affine_inverse()
	var origin := local * camera.project_ray_origin(mouse)
	var ray := local.basis * camera.project_ray_normal(mouse)
	var bounds := stand.get_aabb()
	if moving and not hearth:
		bounds = bounds.merge(moving.get_aabb())
	var padding := .16 if touch else .04
	if bounds.grow(padding).intersects_ray(origin, ray) != null:
		return true
	if wheat_rows:
		var rows := wheat_rows.multimesh
		for i in rows.visible_instance_count:
			var volume := rows.get_instance_transform(i) * rows.mesh.get_aabb()
			if volume.grow(padding).intersects_ray(origin, ray) != null:
				return true
	return false


class Workshop extends "res://errand_cargo.gd".Carrier:
	const ROWS := 5

	static func row_transform(i: int, west: bool) -> Transform3D:
		var x := (i - 2) * (.338 if west else -.338)
		var basis := Basis(Y, PI if i % 2 else 0.)
		basis.y *= 1. + .052 * sin(i * 2.4)
		return Transform3D(basis, Vector3(x, .16, .017 * cos(i * 3.)))

	static func stalk_base(i: int) -> Vector3:
		return Vector3((i % 2 - .5) * .169 + .025 * sin(i * 7.), 0., (floorf(i / 2.) - 2.5) * .19 + .03 * cos(i * 4.))

	func wheat(west: bool) -> void:
		slab(Y * .03, Vector3(1.79, .28, 1.26), "503929")
		for side: float in [-1., 1.]:
			slab(Vector3(0, .08, .65 * side), Vector3(1.85, .31, .08), "845439")
			slab(Vector3(.91 * side, .08, 0), Vector3(.08, .31, 1.31), "af7946")
			for edge in [-1., 1.]:
				var post := Vector3(.89 * edge, 0, side * .65)
				slab(post + .13 * Y, Vector3(.13, .48, .13), "61402e")
				slab(post + .28 * Y, Vector3(.14, .07, .14), "327685" if west else "ae4931")
		for row in ROWS:
			var transform := row_transform(row, west)
			for i in 12:
				var root := transform * stalk_base(i)
				var end := root + Y * rng.randf_range(.116, .205)
				beam(root, end, .022, "b08836", .016, 4)
				quad(end - X * .019, end - Z * .019, end + X * .019, end + Z * .019, "ffde8b")
				var straw := root + .023 * Y
				var bend := straw + Z * .063 + .02 * Y
				quad(straw, bend + X * .016, bend + Z * .077 - .016 * Y, bend - X * .016, "c99b47")


	func stalks(west: bool) -> void:
		for i in 12:
			var root := stalk_base(i)
			var dir := X.rotated(Y, rng.randf_range(0., TAU))
			var stem := Y + .17 * dir + (.09 if west else -.10) * X
			var ear := root + stem * rng.randf_range(.66, 1.06)
			beam(root + Y * .098, ear, .016, "b08836", .009, 3)
			for side: float in [-1., 1.]:
				var leaf := root.lerp(ear, rng.randf_range(.2, .65))
				var bend := leaf + .21 * Y + dir * side * .10
				var across := Y.cross(dir) * .039
				quad(leaf, bend - across, bend + across, leaf, "999036")
				quad(bend - across, bend + across, bend + .16 * side * dir + .05 * Y, bend - across, "d6b54b")
			var mid := ear + stem * .105
			var tip := mid + stem * .16
			beam(ear, mid, .021, "d79933", .056, 5)
			beam(mid, tip, .056, "ffcf67", .007, 5)
			for side: float in [-1., 1.]:
				var awn := mid + dir * side * .049
				quad(awn, mid + stem * .027 + dir * side * .034, tip + dir * side * .055 + Y * .043, awn, "ffdf8b")


	func mill() -> void:
		for side: float in [-1., 1.]:
			for edge in [-1., 1.]:
				slab(Vector3(side * .49, .29, edge * .39), Vector3(.15, .79, .15), "644127", 0., side * .13)
			slab(Vector3(0, .29, side * .39), Vector3(1.04, .115, .11), "955e38")
			slab(Vector3(0, .57, side * .43), Vector3(1.34, .14, .12), "366c70")
		for i in 5:
			slab(Vector3(.293 * (i-2), .706, 0), Vector3(.288, .119, 1.19), "b17a4b")
		beam(Y * .76, Y * .93, .584, "827764", .6, 24)
		beam(Y * .93, Y * .965, .55, "493931", .55, 24)
		for i in 16:
			var grain := Vector3(.16 + rng.randf_range(-.133, .133), .718, rng.randf_range(.626, .848))
			slab(grain, Vector3(.027, .011, .031), "f4d397", rng.randf_range(-.9, .9))
		slab(Vector3(.16, .683, .687), Vector3(.37, .055, .38), "986136", 0., -.05)
		for side: float in [-1., 1.]:
			slab(Vector3(.16 + .17 * side, .74, .687), Vector3(.035, .13, .38), "c59053")
		var p := Vector3(.16, -.04, .86)
		beam(p, p + .345 * Y, .224, "ab865f", .278, 11)
		beam(p + .345 * Y, p + .5 * Y, .278, "d3b78b", .202, 11)
		beam(p + .5 * Y, p + .56 * Y, .215, "f5dcb2", .23, 11)
		beam(p + .56 * Y, p + .61 * Y, .204, "ffeed8", .043, 11)


	func runner() -> void:
		beam(Y * .965, Y * 1.14, .556, "a69a88", .556, 24)
		beam(Y * 1.14, Y * 1.178, .556, "cdc3ac", .52, 24)
		for i in 24:
			var a := TAU * i / 24.
			slab(Y * 1.18 + X.rotated(Y, a) * .357, Vector3(.31, .006, .012), "85765f", a + .29)
		beam(Y * 1.175, Y * 1.21, .159, "4c3931", .16, 16)
		beam(Y * 1.21, Y * 1.24, .134, "c68e38", .105, 12)
		var grip := Vector3(-.41, 1.18, -.16)
		beam(grip, grip + .1 * Y, .087, "544032")
		beam(grip + .1 * Y, grip + .415 * Y, .051, "945732", .068)
		beam(grip + .415 * Y, grip + .45 * Y, .078, "cf983e")


	func flames() -> void:
		for i in 7:
			var root := Vector3((i - 3) * .075, 0., 0.)
			var top := root + Vector3(.036, .14 + rng.randf_range(.01, .11) - absf(root.x) * .3, 0.)
			beam(root, top, .057, "ff6f18", .002, 6)
			beam(root + Z * .036, top.lerp(root, .39) + Z * .036, .035, "ffe285", .002, 6)


	func oven() -> void:
		for side: float in [-1., 1.]:
			slab(Vector3(.56 * side, .26, 0), Vector3(.36, .7, 1.31), "69594f")
			for i in 4:
				slab(Vector3(.56 * side, .078 + .152 * i, .66), Vector3(.346, .14, .075), "a87550" if i % 2 else "99624b")
		for i in 7:
			var log_end := Vector3((i % 3 - 1) * .224 + (.08 if i > 5 else 0.), .099 + (i / 3) * .207, rng.randf_range(.54, .74))
			beam(log_end - Z * 1.1, log_end, .108, "68442b")
			beam(log_end, log_end + Z * .01, .089, "cb9156")
		slab(Y * .645, Vector3(1.65, .17, 1.54), "8f8272")
		slab(Vector3(0, .76, .135), Vector3(1.71, .106, 1.86), "c5ad88")
		var widths: Array[float] = [.74, .737, .697, .624, .49, .28]
		for i in 5:
			beam(Y * (.811 + .143 * i), Y * (.952 + .143 * i), widths[i], "b45131" if i % 2 else "c9653c", widths[i+1], 22)
			for j in 17:
				var angle := TAU * (j + .5 * (i % 2)) / 17.
				var edge := X.rotated(Y, angle)
				var span := Z.rotated(Y, angle) * .167
				var lower := Y * (.817 + .143 * i) + edge * (widths[i] + .009)
				var upper := Y * (.944 + .143 * i) + edge * (widths[i + 1] + .009)
				var brick: String = ["be5731", "b34d2e", "c8653a", "cf733d"][rng.randi_range(0, 3)]
				quad(lower - span * widths[i], lower + span * widths[i], upper + span * widths[i + 1], upper - span * widths[i + 1], brick)
		var flue := Vector3(.28, 1.46, -.26)
		slab(flue, Vector3(.365, .837, .37), "8b412f")
		for i in 3:
			slab(flue + Y * (.005 + i * .115), Vector3(.381, .105, .389), "b15537" if i % 2 else "c46543")
		slab(flue + Y * .377, Vector3(.46, .115, .46), "c89064")
		slab(flue + Y * .437, Vector3(.276, .01, .274), "281b19")
		var arch := Vector3(0, .86, .779)
		for i in 11:
			var a := PI * (i + .5) / 11.
			var radial := X.rotated(Z, a)
			slab(arch + .431 * radial - .111 * Z, Vector3(.226 if i == 5 else .18, .119, .386), "f2cd8d" if i == 5 else "d09c6d", 0., a)
			quad(arch, arch + .365 * X.rotated(Z, PI * i / 11.), arch + .365 * X.rotated(Z, PI * (i+1) / 11.), arch, "321814")
		slab(arch - Y * .028, Vector3(.706, .06, .013), "321814")
		for i in 13:
			var coal := arch + Vector3(.045 * (i - 6), -.012, .079)
			beam(coal, coal + Y * rng.randf_range(.042, .138), .041, "ff811c" if i % 2 else "d93a0d", .008, 5)
		loaf(Vector3(-.583, .916, .909), .233, .104, .025)

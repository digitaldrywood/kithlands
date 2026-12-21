extends Node3D

const Carving := preload("res://wild_carving.gd")
const X := Vector3.RIGHT
const Y := Vector3.UP
const Z := Vector3.BACK
const OAK := ["734330", "8c5737", "a46a43", "935438", "76442a"]
const CLOTH := ["465880", "d99435", "e6a644", "46588a", "536394", "e7a341", "d79231", "405787"]
const LAMP := Vector3(.68, 1.2, -1.18)
var _boat := MeshInstance3D.new()
var _glow := OmniLight3D.new()
var _glass := StandardMaterial3D.new()
var _rigged := false


func setup(open: bool) -> void:
	if not _boat.get_parent():
		var wood := StandardMaterial3D.new()
		wood.vertex_color_use_as_albedo = true
		wood.cull_mode = BaseMaterial3D.CULL_DISABLED
		wood.roughness = .76
		_boat.material_override = wood
		add_child(_boat)
		var light := MeshInstance3D.new()
		var globe := CylinderMesh.new()
		globe.top_radius = .084
		globe.bottom_radius = .084
		globe.height = .2
		globe.radial_segments = 8
		globe.rings = 1
		light.mesh = globe
		light.material_override = _glass
		light.position = LAMP
		light.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		add_child(light)
		_glass.albedo_color = Color("824317")
		_glass.emission = Color("ffb344")
		_glass.emission_energy_multiplier = 3.
		_glow.position = LAMP + X * .13
		_glow.light_color = Color("ffad47")
		_glow.omni_range = 2.8
		_glow.light_energy = 1.5
		add_child(_glow)
	set_open(open)


func set_open(open: bool, patched := false) -> void:
	var rigged := open or patched
	if _boat.mesh and open == _glow.visible and rigged == _rigged:
		return
	_rigged = rigged
	var c := Carving.new("Vale ferry")
	_hull(c)
	_landing(c)
	_rig(c, open)
	_boat.mesh = c.finish()
	_glow.visible = open
	_glass.emission_enabled = open


func hit(camera: Camera3D, mouse: Vector2) -> bool:
	if not is_visible_in_tree():
		return false
	var origin := to_local(camera.project_ray_origin(mouse))
	var ray := global_basis.inverse() * camera.project_ray_normal(mouse)
	var hull := AABB(Vector3(-.85, -.3, -2.), Vector3(1.7, .8, 4.))
	var roof := AABB(Vector3(-.9, .5, -1.), Vector3(1.8, 1.6, 2.))
	return hull.intersects_ray(origin, ray) != null or (
		_rigged and roof.intersects_ray(origin, ray) != null
	)


func _chine(side: int, t: float, h: float) -> Vector3:
	var rise := t * t * t * t
	return Vector3(side * (.94 - .82 * rise) * (.67 + .33 * h), -.56 + .81 * h + .25 * rise, 2.1 * t)


func _hull(c: Carving) -> void:
	for side in [-1, 1]:
		for i in range(-8, 8):
			var start := i / 8.
			var end := (i + 1.) / 8.
			for k in 5:
				var a := _chine(side, start, k * .2)
				var b := _chine(side, end, k * .2)
				var d := _chine(side, start, (k + 1) * .2)
				var e := _chine(side, end, (k + 1) * .2)
				var tint: String = ["302929", "48352a", "83412b", "a55730", "25384c"][k]
				c.quad(a, b, e, d, tint)
				if k >= 2:
					c.beam(d, e, .045 if k == 4 else .016, "be874b" if k == 4 else "4d2b21", -1., 5)
				if k == 4:
					c.beam(a.lerp(d, .32), b.lerp(e, .32), .013, "e5ad54", -1., 4)
			if i % 2 == 0:
				c.beam(_chine(side, start, .49), _chine(side, start, 1.), .046, "5a3624")
		var tip: Vector3 = Z * 2.1 * side
		c.slab(tip + Y * .18, Vector3(.24, .87, .1), "66331e")
		c.slab(tip + Y * .6, Vector3(.27, .06, .13), "cb883e")
		c.beam(tip + Y * .48, tip * 1.05 + Y * .77, .086, "402a20", .042)
		var oar := Vector3(side * .76, .32, 0.)
		c.beam(oar - Z * 1.38, oar + Z, .031, "dc9c57")
		c.beam(oar + Z * .77, oar + Z * .85, .04, "493223")
		c.slab(oar + Z * 1.21, Vector3(.14, .045, .49), "b87537")
		c.slab(oar + Z * 1.36, Vector3(.146, .05, .06), "254366")
	for i in range(-10, 11):
		var edge := (absi(i) + .5) / 10.5
		var width := 1.53 - 1.34 * pow(edge, 4.)
		c.slab(Z * i * .19 + Y * .005, Vector3(width, .085, .182), OAK[c.rng.randi_range(0, 4)])
	for z in [-1.31, 1.31]:
		c.slab(Z * z + Y * .19, Vector3(1.54, .08, .28), "a4683f")


func _landing(c: Carving) -> void:
	for i in 6:
		var p := Vector3(1.06 + i * .19, .05, 0)
		c.slab(p, Vector3(.184, .106, c.rng.randf_range(1.45, 1.52)), OAK[i % 5])
		for side in [-1, 1]:
			var nail: Vector3 = p + Z * .53 * side
			c.beam(nail + Y * .05, nail + Y * .06, .018, "302727", -1., 5)
	for side in [-1, 1]:
		var post := Vector3(1.11, 0., .77 * side)
		c.slab(Vector3(1.54, -.04, .53 * side), Vector3(1.17, .16, .14), "503123")
		c.beam(post - Y * .67, post + Y * .64, .109, "593626", .095, 9)
		c.beam(post - Y * .6, post - Y * .16, .114, "312c28")
		c.beam(post + Y * .64, post + Y * .654, .085, "ba8854")
		for i in 4:
			var knot := post + Y * (.36 + i * .037)
			c.beam(knot, knot + Y * .032, .117, "ba935e" if i % 2 else "896740", -1., 9)
		c.rope(post + Y * .42, Z * 2.1 * side + Y * .55, .25, .023, "9f7948")


func _rig(c: Carving, open: bool) -> void:
	var fore := -Z * .89
	var aft := Z * .89
	c.beam(fore, fore + Y * 2.08, .08, "58301e", .06)
	c.beam(aft, aft + Y * (2.08 if _rigged else .68), .08, "643823", .06)
	c.beam(fore + Y * 1.54, LAMP + Y * .34, .041, "895131")
	c.beam(fore + Y * 1.13, fore.lerp(LAMP - Y * 1.2, .57) + Y * 1.54, .032, "653a21")
	c.beam(LAMP + Y * .34, LAMP + Y * .14, .013, "312b2e")
	c.beam(LAMP + Y * .1, LAMP + Y * .18, .14, "513825", .045, 8)
	c.beam(LAMP - Y * .14, LAMP - Y * .1, .1, "69411f", .12, 8)
	for j in 4:
		var edge := LAMP + X.rotated(Y, j * PI / 2.) * .084
		c.beam(edge - Y * .11, edge + Y * .11, .011, "4a3524", -1., 4)
	if _rigged:
		c.beam(fore + Y * 1.90, aft + Y * 1.90, .046, "673e29")
		for mast in [fore, aft]:
			c.beam(mast + Y * 2.08, mast + Y * 2.19, .082, "c18a3f", .026)
			for side in [-1, 1]:
				c.beam(mast + Y * 2., mast + X * .88 * side + Y * 1.64, .034, "815333")
				c.rope(mast + X * .88 * side + Y * 1.64, mast * 1.6 + X * .7 * side + Y * .32, .075, .014, "b8925d")
		for side in [-1, 1]:
			_awning(c, side, open)
	else:
		c.beam(aft + Y * .57, aft + Y * .83 + X * .05, .047, "c08859", .007)
		c.beam(aft + Y * .61, aft + Y * .76 - X * .06, .042, "d49b63", .012)
		c.rope(fore + Y * 2., aft + Y * .53, .5, .021, "967349")
		c.beam(Vector3(-.51,.26,-.64), Vector3(-.38,.4,1.31), .061, "825334")
		for i in 8:
			var fold := Vector3(0., .31 + .037 * (i % 2), .23 + i * .095)
			c.beam(fold - X * .61, fold + X * .61, .085, CLOTH[i], -1., 9)
		for side in [-1, 1]:
			c.slab(Vector3(side * .38, .437, .56), Vector3(.05, .02, .86), "70422a")


func _canvas(side: int, u: float, v: float) -> Vector3:
	var sag := .12 * (1. - v * v) + .055 * sin(PI * u)
	return Vector3(side * u * .91, 2.085 - .41 * u - sag, .99 * v)


func _seam(c: Carving, a: Vector3, b: Vector3) -> void:
	for n in 3:
		var p := a.lerp(b, n / 3.) + Y * .012
		var q := a.lerp(b, (n + .61) / 3.) + Y * .012
		c.beam(p, q, .011, "753825", -1., 4)


func _awning(c: Carving, side: int, open: bool) -> void:
	for i in 8:
		var v := i * .25 - 1.
		var torn := not open and i in ([1, 2] if side == 1 else [5, 6])
		for j in 5:
			var u := j * .2
			var a := _canvas(side, u, v)
			var b := _canvas(side, u + .2, v)
			var d := _canvas(side, u, v + .25)
			var e := _canvas(side, u + .2, v + .25)
			if torn and j == 2:
				var tip := b.lerp(e, .35) - Y * (.18 if i % 2 else .41)
				c.quad(a, b - Y * .11, tip, d, CLOTH[i])
				c.beam(a, b - Y * .11, .009, "f1cb79", -1., 4)
				break
			var patch := i in [3, 4] and j in [1, 2, 3]
			c.quad(a, b, e, d, "e9d4a3" if patch else CLOTH[i])
			if patch:
				_seam(c, a if i == 3 else d, b if i == 3 else e)
				if j == 1:
					_seam(c, a, d)
				elif j == 3:
					_seam(c, b, e)
			c.beam(a, b, .009, "f1cb79", -1., 4)
			if j == 4:
				var hem := b.lerp(e, .5) - Y * .21
				c.quad(b, b - Y * .11, hem, e, CLOTH[i])
				c.quad(e, hem, e - Y * .11, e, CLOTH[i])
				c.beam(b - Y * .11, hem, .012, "efc676", -1., 4)
				c.beam(e - Y * .11, hem, .012, "efc676", -1., 4)
				for k in 3:
					var stitch := b.lerp(e, .12 + .31 * k) + X * .005 * side - Y * .066
					c.beam(stitch, stitch + Z * .044, .008, "f7d08a", -1., 4)

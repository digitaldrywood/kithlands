extends Node3D

const Carving := preload("res://wild_carving.gd")
const SHELL := {"nursery_ochre": "f6ac46", "nursery_red": "e95434", "nursery_blue": "69c4d9"}
const IRON := "38343e"
const COPPER := "d57c48"
const ASH := "6a5260"
var _jets := {}
var _covers := {}
var _stands := {}
var _newt: Node3D
var _destination := ""
var _cradle: MeshInstance3D
var _knocks := false
var _motion: Tween
var _limbs := {}
var bounds := {}


func place(site: Dictionary, surface: Material) -> void:
	var id: String = site.id
	var c := Carving.new(id)
	var prop := MeshInstance3D.new()
	prop.position = Vector3(site.x, 0., site.z)
	prop.visibility_range_end = 38.
	add_child(prop)
	_stands[id] = prop
	if id in SHELL or id in ["nursery_cradle", "nursery_tray"]:
		for x in [-.4, .4]:
			for z in [-.27, .27]:
				c.beam(Vector3(x, 0, z), Vector3(x * .8, .7, z), .057, IRON)
		c.slab(Vector3.UP * .7, Vector3(1.1, .12, .82), "9c5b44")
		c.slab(Vector3.UP * .77, Vector3(1., .04, .74), "473845")
		if id == "nursery_tray":
			for i in 3:
				_shell(c, Vector3((i - 1) * .307, .78, 0.), .14, SHELL.values()[i])
			c.beam(Vector3(-.49, 0, -.35), Vector3(-.49, 1.91, -.35), .054, COPPER)
			c.slab(Vector3(-.17, 1.65, -.35), Vector3(.62, .46, .06), "a53928")
			c.slab(Vector3(-.17, 1.65, -.3), Vector3(.26, .25, .024), "ffce7a", 0., .15)
		else:
			_shell(c, Vector3.UP * .78, .38, SHELL.get(id, "ffa34c"))
			if id == "nursery_cradle":
				_cradle = prop
				for i in 5:
					c.beam(Vector3(.05 * (i%2), .86 + i*.112, .32), Vector3(.05 * ((i+1)%2), .972 + i*.112, .32), .021, "ffcb58")
	elif id in ["nursery_north", "nursery_south", "nursery_pipe"]:
		c.beam(Vector3.DOWN * .1, Vector3.UP * .89, .27, IRON, .23, 12)
		for y in [.04, .59, .85]:
			c.beam(Vector3.UP * y, Vector3.UP * (y+.086), .3, COPPER, .3, 12)
		if id == "nursery_pipe":
			c.beam(Vector3.UP * .78, Vector3(0., .78, .55), .23, IRON)
			for x in [-.1, 0., .1]:
				c.slab(Vector3(x, .78, .56), Vector3(.057, .22 - absf(x), .04), "ffae6b")
		else:
			var side := id.trim_prefix("nursery_")
			var lip := -.22 if side == "north" else .22
			c.slab(Vector3(lip, .98, 0.), Vector3(.08, .16, .47), COPPER)
			var tile := Carving.new(side)
			tile.slab(Vector3.UP * 1.03, Vector3(.73, .12, .62), "af4533")
			var lid := MeshInstance3D.new()
			lid.mesh = tile.finish()
			lid.material_override = surface
			prop.add_child(lid)
			_covers[side] = lid
			_jets[side] = steam(prop)
	elif id == "nursery_drain":
		c.slab(Vector3.UP * .06, Vector3(1.4, .14, 1.27), IRON)
		for i in 7:
			c.slab(Vector3((i-3)*.19, .16, 0.), Vector3(.084, .08, 1.28), COPPER)
	elif id == "nursery_tiles":
		for i in 6:
			c.slab(Vector3(0., .07 + i * .108, 0.), Vector3(.73, .112, .62), "af4533" if i%2 else "d05b38", .12*i)
	else:
		c.beam(Vector3.ZERO, Vector3.UP * .65, .35, IRON, .25)
		c.beam(Vector3.UP * .6, Vector3.UP * .93, .27, COPPER, .54)
		for i in 6:
			c.crag(Vector3(.24*cos(i), .87, .24*sin(i)), Vector3(.18, .32, .18), ["fc9239", "ffcb55", "e35324"])
	prop.mesh = c.finish()
	prop.material_override = surface
	bounds[id] = prop.transform * prop.get_aabb()


func _shell(c: Carving, base: Vector3, r: float, tone: String) -> void:
	for i in 13:
		var a := TAU * i / 13.
		var b := TAU * (i+1) / 13.
		var p := Vector3(cos(a), 0., sin(a)) * r
		var q := Vector3(cos(b), 0., sin(b)) * r
		var top := base + Vector3.UP * r * 1.65
		var lip := top + .73*p - Vector3.UP * r * (.35 if i%3 == 0 else .04)
		var end := top + .73*q - Vector3.UP * r * (.35 if (i+1)%13%3 == 0 else .04)
		var x := base + p + Vector3.UP * r * .78
		var y := base + q + Vector3.UP * r * .78
		c.quad(base + p*.52, x, y, base + q*.52, ASH)
		c.quad(x, lip, end, y, tone)
		c.quad(lip, lip-.13*p, end-.13*q, end, "ffe0a0")
		c.quad(lip-.13*p, base+.41*p, base+.41*q, end-.13*q, "653946")


static func steam(parent: Node3D) -> CPUParticles3D:
	var tex := GradientTexture2D.new()
	tex.gradient = Gradient.new()
	tex.gradient.colors = PackedColorArray([Color(.8, .76, .67, .24), Color(1., 1., 1., 0.)])
	tex.fill = GradientTexture2D.FILL_RADIAL
	tex.fill_from = Vector2(.5, .5)
	tex.fill_to = Vector2(.5, 0.)
	var mat := StandardMaterial3D.new()
	mat.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	mat.billboard_mode = BaseMaterial3D.BILLBOARD_ENABLED
	mat.albedo_texture = tex
	mat.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	var puff := QuadMesh.new()
	puff.size = Vector2(.73, .85)
	puff.material = mat
	var plume := CPUParticles3D.new()
	plume.emitting = false
	plume.mesh = puff
	plume.amount = 9
	plume.position.y = .98
	plume.direction = Vector3.UP
	plume.gravity = Vector3(.24, .32, 0.)
	plume.initial_velocity_min = .85
	plume.initial_velocity_max = 1.32
	plume.spread = 12.
	plume.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	parent.add_child(plume)
	return plume


func refresh(state: Dictionary, still: bool) -> void:
	for side in _jets:
		var closed := bool(state.get(side, false))
		_covers[side].visible = closed
		var live := not closed and not state.is_empty() and not still
		if _jets[side].emitting != live:
			_jets[side].emitting = live
	var answered := bool(state.get("knocks", false))
	if _cradle and answered and not _knocks and not still:
		var reply := _cradle.create_tween().set_loops(3)
		reply.tween_property(_cradle, "rotation:z", .06, .09)
		reply.tween_property(_cradle, "rotation:z", 0., .14)
	_knocks = answered
	var goal: String = state.get("newt", "")
	if goal == _destination:
		return
	_destination = goal
	if _motion and _motion.is_valid():
		_motion.kill()
	if goal in ["", "gone"]:
		if _newt:
			_newt.hide()
		return
	if not _newt:
		_newt = (load("res://assets/kiln_newt.glb") as PackedScene).instantiate()
		add_child(_newt)
		_newt.scale = Vector3.ONE * .57
		for part in ["LegL0", "LegR0", "LegL1", "LegR1", "Wake0", "Wake1", "Wake2", "Wake3"]:
			var limb := _newt.find_child(part, true, false) as Node3D
			if limb:
				_limbs[limb] = limb.rotation
		_newt.hide()
	var at: Vector3 = _stands["nursery_drain"].position + Vector3.LEFT * 1.06
	if goal != "drain":
		var north: Vector3 = _stands["nursery_north"].position
		var south: Vector3 = _stands["nursery_south"].position
		at = north.lerp(south, .5 if goal == "nest" else (.29 if goal == "north" else .71))
	if _newt.visible and not still:
		var path := at - _newt.position
		_newt.rotation.y = atan2(-path.x, -path.z)
		_motion = create_tween().set_trans(Tween.TRANS_SINE).set_ease(Tween.EASE_IN_OUT)
		var duration := .36 + path.length() * .17
		_motion.tween_property(_newt, "position", at, duration)
		_motion.parallel().tween_method(_scurry.bind(ceili(path.length() * 2.)), 0., 1., duration)
	else:
		_newt.position = at
	_newt.show()


func _scurry(t: float, cycles: int) -> void:
	var phase := TAU * cycles * t
	var weight := clampf(sin(PI * t) * 3., 0., 1.)
	for limb: Node3D in _limbs:
		var offset: Vector3 = _limbs[limb]
		if limb.name.begins_with("Wake"):
			offset.y += .19 * weight * sin(phase - .62 * int(limb.name.right(1)))
		else:
			var stride := sin(phase) * (1. if limb.name in ["LegL0", "LegR1"] else -1.)
			offset.x += .48 * weight * stride
			offset.z += .27 * weight * maxf(0., stride) * (-1. if limb.name.begins_with("LegL") else 1.)
		limb.rotation = offset

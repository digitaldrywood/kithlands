extends Node3D

const Carving := preload("res://wild_carving.gd")
const GOLD := "edb24a"
const FIR := "4e3527"
const MOSS := "5e8553"
const ROSE := "cb644f"
const HOUSE := {"apiary_reed":1, "apiary_bell":2, "apiary_thorn":4}
var bounds := {}
var _silk := {}
var _tea: MeshInstance3D
var _bees: Node3D
var _swarm := preload("res://pollinators.gd").new()
var _countdown: Label3D


func place(site: Dictionary, material: Material) -> void:
	var id: String = site.id
	var prop := MeshInstance3D.new()
	prop.position = Vector3(site.x, 0., site.z)
	add_child(prop)
	var c := Carving.new(id)
	if id in HOUSE:
		var color: String = ["478387", "df984a", "983f55"][HOUSE[id] / 2]
		for x in [-.37, .37]:
			for z in [-.29, .29]:
				c.beam(Vector3(x, 0, z), Vector3(x, .53, z), .067, FIR)
		for i in 7:
			c.slab(Vector3.UP * (.51 + i * .145), Vector3(1.05, .137, .78), color if i%2 else "bc7944")
		c.slab(Vector3(0., .79, .405), Vector3(.61, .34, .06), "241b24")
		c.slab(Vector3(0., .6, .48), Vector3(.89, .06, .43), "e2af6d")
		for i in 5:
			c.slab(Vector3.UP * (1.52 + i * .115), Vector3(1.38 - .24 * i, .117, 1.02 - i * .07), "36575b" if i%2 else "467479")
		c.beam(Vector3.UP * 2., Vector3.UP * 2.23, .1, GOLD, .02)
		var silk := Carving.new(id)
		for n in 8:
			var a := n * PI / 4.
			var mid := Vector3(0, .81, .46)
			var ray := Vector3(.47 * cos(a), .25 * sin(a), 0.)
			var other := Vector3(.47 * cos(a + PI / 4.), .25 * sin(a + PI / 4.), 0.)
			silk.beam(mid, mid + ray, .014, "f4f3e1")
			for r in [.45, .81]:
				silk.beam(mid + ray * r, mid + other * r, .013, "edeaf5")
		_silk[HOUSE[id]] = _detail(prop, silk, material)
	elif id == "apiary_bed":
		c.slab(Vector3.UP * .15, Vector3(2.14, .34, 1.), FIR)
		for i in 13:
			var root := Vector3(.154 * (i - 6), .32, .28 * cos(i * 2.4))
			var flower := root + Vector3.UP * (.38 + .19 * sin(i)) + Vector3.RIGHT * .08
			c.beam(root, flower, .018, MOSS)
			_flower(c, flower, 5, GOLD)
		_bees = Node3D.new()
		prop.add_child(_bees)
		_bees.position.z = -.91
		_swarm.mount(_bees, Color("fff1b5"))
		_bees.hide()
	elif id == "apiary_wall":
		for row in 6:
			for x in 4:
				c.slab(Vector3((x - 1.5) * .69 + .13 * (row%2), row * .267, 0), Vector3(.68, .26, .36), "7c8772" if (x + row)%2 else "818975")
		for i in 3:
			var bloom := Vector3(.77 * (i - 1), 1.25, .26)
			c.beam(bloom - Vector3.UP * .63, bloom, .04, MOSS)
			_flower(c, bloom, 6 if i == 0 else 5, [MOSS, "9536af", GOLD][i])
	elif id == "apiary_basin":
		c.beam(Vector3.ZERO, Vector3.UP * .64, .29, "777869", .2)
		c.beam(Vector3.UP * .62, Vector3.UP * .87, .21, "ad9975", .66, 16)
		c.beam(Vector3.UP * .87, Vector3.UP * .89, .58, "66b4b0", .58, 16)
	else:
		for x in [-.62, .62]:
			c.slab(Vector3(x, .42, 0.), Vector3(.13, .86, .73), FIR)
		c.slab(Vector3.UP * .86, Vector3(1.54, .12, .89), "af6c3b")
		if id == "apiary_tray":
			for i in 3:
				var base := Vector3((i-1) * .44, .93, .05)
				c.beam(base, base + Vector3.UP * .39, .157, [GOLD, "dd8139", "d29a34"][i], .117, 10)
				c.beam(base + Vector3.UP * .387, base + Vector3.UP * .45, .14, "fff3ce")
			var cup := Carving.new(id)
			cup.beam(Vector3(.57,.93,-.24), Vector3(.57,1.25,-.24), .09, "4aa6a9", .145)
			_tea = _detail(prop, cup, material)
		else:
			c.beam(Vector3.UP*.93, Vector3.UP*1.46, .24, "664739", .18)
			c.beam(Vector3.UP*1.46, Vector3.UP*1.68, .22, GOLD, .06)
			for i in 6:
				c.slab(Vector3(-.44, .97 + i*.035, 0.), Vector3(.31,.04,.32), MOSS, i*.76)
			_countdown = Label3D.new()
			prop.add_child(_countdown)
			_countdown.position.y = 2.15
			_countdown.billboard = BaseMaterial3D.BILLBOARD_ENABLED
			_countdown.font_size = 36
			_countdown.layers = preload("res://field_sign.gd").HUD_MASK
			_countdown.visibility_range_end = 18.
	prop.mesh = c.finish()
	prop.material_override = material
	prop.visibility_range_end = 43.
	bounds[id] = prop.transform * prop.get_aabb()


func _flower(c: Carving, p: Vector3, count: int, center: String) -> void:
	for i in count:
		var offset := Vector3.UP.rotated(Vector3.BACK, TAU * i/count) * .14
		c.beam(p, p + offset, .028, "fff2cb", .049, 5)
	c.beam(p, p + Vector3.BACK * .072, .061, center)


func _detail(prop: Node3D, c: Carving, material: Material) -> MeshInstance3D:
	var part := MeshInstance3D.new()
	part.mesh = c.finish()
	part.material_override = material
	part.hide()
	prop.add_child(part)
	return part


func refresh(view: Dictionary, still: bool) -> void:
	if not _tea:
		return
	var rescued := bool(view.get("bees", false))
	_tea.visible = bool(view.get("drink", false))
	_bees.visible = rescued
	set_process(rescued and not still)
	var open := int(view.get("open", 0))
	var affected := int(view.get("bland", 0))
	for bit in _silk:
		_silk[bit].visible = not rescued and bool(affected & bit) and not (open & bit)
	var seconds := int(view.get("seconds", 0))
	_countdown.text = "Silk returns in %d s" % seconds if seconds > 0 else ""


func _process(_delta: float) -> void:
	if _bees and _bees.visible and _swarm.swarm:
		_swarm.pollinate(Time.get_ticks_msec() * .001)

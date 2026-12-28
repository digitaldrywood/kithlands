extends "res://job_props.gd"

const STONE := ["655957", "7c6f68", "9e907a", "84736c"]
const PINE := "a56c39"
const OAK := "73472e"
const BARK := "593825"
const BRASS := "d89a42"
const BONE := "efe0b7"
const TIN := "828998"
const ROPE := "c49c5d"
const DYE := "314b9c"
const LEAF := "82a34c"
const RED := "b5492b"

var sites := {}
var lights := {}
var foliage := {}


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	if not (id.begins_with("utility_springhead_") or id.begins_with("utility_glasscase_") or id.begins_with("utility_seedbed_") or id.begins_with("utility_shelter_")):
		return
	var prop := _site(site)
	sites[id] = prop
	var c := Carving.new(id)
	if id.begins_with("utility_springhead_"):
		_well(c, prop, mat, id)
	elif id.begins_with("utility_glasscase_"):
		_freight(c, prop, mat, id)
	elif id.begins_with("utility_seedbed_"):
		_garden(c, prop, mat, id)
	else:
		_refuge(c, prop, mat, id)
	_commit(prop, c, mat)
	prop.visible = false


func _well(c: Carving, prop: MeshInstance3D, mat: Material, id: String) -> void:
	if id in ["utility_springhead_sun", "utility_springhead_copper", "utility_springhead_sedge", "utility_springhead_ash"]:
		for tier in 3:
			for i in 12:
				var angle := (i + .5 * (tier % 2)) * TAU / 12.
				var p := Vector3(0, .117 + tier * .231, .526).rotated(Vector3.UP, angle)
				c.slab(p, Vector3(.267, .214, .213), STONE[(tier + i) % 4], angle)
		for side in [-1., 1.]:
			c.slab(Vector3(.545 * side, 1.03, 0), Vector3(.125, 1.413, .128), OAK)
		c.beam(Vector3(-.741, 1.6, 0), Vector3(.81, 1.6, 0), .096, PINE)
		c.beam(Vector3(-.156, 1.6, 0), Vector3(.156, 1.6, 0), .125, ROPE)
		c.beam(Vector3(0, 1.6, .115), Vector3(0, .239, .115), .024, ROPE)
		var stain := Carving.new(id)
		stain.beam(Vector3.UP * .519, Vector3.UP * .561, .447, DYE, .447, 12)
		lights[id] = _part(prop, stain, mat)
		var water := Carving.new(id)
		water.beam(Vector3.UP * .48, Vector3.UP * .515, .443, "4fa9ac", .443, 12)
		foliage[id] = _part(prop, water, mat)
		return
	for i in 4:
		c.crag(Vector3(-.58 + i * .383, 0, -.24), Vector3(.264, .437, .263), STONE)
	c.beam(Vector3(0, .031, .178), Vector3(0, .416, .178), .287, OAK, .316, 12)
	c.beam(Vector3(0, .419, .178), Vector3(0, .432, .178), .275, DYE, .282, 12)
	c.slab(Vector3(0, .343, .493), Vector3(.274, .198, .026), BONE)
	c.slab(Vector3(0, .189, .493), Vector3(.274, .122, .026), DYE)


func _freight(c: Carving, prop: MeshInstance3D, mat: Material, id: String) -> void:
	c.slab(Vector3(0, .367, 0), Vector3(1.44, .676, .763), BARK)
	for i in 7:
		c.slab(Vector3(.201 * i - .602, .412, .383), Vector3(.189, .683, .042), PINE)
	for side in [-1., 1.]:
		c.slab(Vector3(.568 * side, .413, 0), Vector3(.107, .82, .85), OAK)
		c.slab(Vector3(.54 * side, .434, .427), Vector3(.084, .861, .035), TIN, 0, .045)
	for i in 4:
		var p := Vector3(.265 * i - .399, .717, 0)
		c.beam(p, p + Vector3.UP * .246, .097, "346a6d")
		c.beam(p + Vector3.UP * .246, p + Vector3.UP * .358, .084, "6baba0", .041)
		c.beam(p + Vector3.UP * .346, p + Vector3.UP * .417, .047, ROPE)
	if id == "utility_glasscase_cart":
		for side in [-1., 1.]:
			var axle := Vector3(0, .386, .49 * side)
			c.arch(axle, .318, .073, .068, [PINE, OAK], 14, TAU)
			for spoke in 8:
				c.beam(axle, axle + Vector3.RIGHT.rotated(Vector3.BACK, TAU * spoke / 8.) * .362, .028, OAK)
	var tag := Carving.new(id)
	tag.slab(Vector3(0, .518, .435), Vector3(.34, .29, .035), RED)
	tag.slab(Vector3(0, .563, .459), Vector3(.047, .113, .023), BONE)
	tag.slab(Vector3(0, .446, .459), Vector3(.05, .051, .023), BONE)
	lights[id] = _part(prop, tag, mat)


func _garden(c: Carving, prop: MeshInstance3D, mat: Material, id: String) -> void:
	if id in ["utility_seedbed_granary", "utility_seedbed_reed", "utility_seedbed_gate"]:
		c.beam(Vector3.UP * .04, Vector3.UP * .471, .24, "ad6541", .333, 12)
		c.beam(Vector3.UP * .471, Vector3.UP * .669, .333, "b96c3d", .178, 12)
		c.beam(Vector3.UP * .66, Vector3.UP * .743, .211, ROPE, .237, 12)
		c.beam(Vector3.UP * .749, Vector3.UP * .826, .179, BARK, .176, 10)
		return
	c.crag(Vector3.ZERO, Vector3(.81, .237, .636), [BARK, OAK, "5b462d"], 11, .84)
	if id == "utility_seedbed_wall":
		for i in 4:
			c.slab(Vector3(0, .224 * i + .114, -.128), Vector3(1.21 - .106 * i, .21, .381), STONE[i])
	if id in ["utility_seedbed_oak", "utility_seedbed_row"]:
		c.beam(Vector3.ZERO, Vector3(-.122, 1.13, 0), .291, BARK, .186, 10)
		for side in [-1., 1.]:
			c.beam(Vector3(-.099, .713, 0), Vector3(.453 * side, 1.762, 0), .169, OAK, .112)
	for i in 7:
		var ring := Vector3.RIGHT.rotated(Vector3.UP, i * TAU / 7.)
		c.beam(Vector3.UP * .264, ring * .92, .092, OAK, .023)
	var sprout := Carving.new(id)
	sprout.beam(Vector3.UP * .2, Vector3.UP * .973, .043, "527334", .015)
	for i in 6:
		var start := Vector3.UP * (.307 + i * .103)
		var tip := start + Vector3(.319, .174, 0).rotated(Vector3.UP, i * 2.44)
		sprout.beam(start, tip, .103, LEAF, .009)
	for i in 7:
		sprout.beam(Vector3.UP * .94, Vector3(.157, 1.048, 0).rotated(Vector3.UP, i * TAU / 7.), .067, "ffbf39", .021)
	foliage[id] = _part(prop, sprout, mat)


func _refuge(c: Carving, prop: MeshInstance3D, mat: Material, id: String) -> void:
	if id in ["utility_shelter_hill", "utility_shelter_step", "utility_shelter_quarry", "utility_shelter_levee"]:
		for side in [-1., 1.]:
			c.slab(Vector3(0, 1.54, .407 * side), Vector3(2.46, .116, 1.22), "845245", 0, .666 * side)
			for z in [-.676, .676]:
				c.beam(Vector3(.937 * side, 0, z), Vector3(.937 * side, 1.386, z), .075, OAK)
		for i in 5:
			c.slab(Vector3(0, .136 + .223 * i, -.674), Vector3(1.87, .216, .092), PINE)
		c.slab(Vector3(0, .242, -.117), Vector3(1.811, .406, .91), OAK)
		c.slab(Vector3(-.21, .491, -.103), Vector3(1.346, .127, .83), "677b88")
		var lamp := Carving.new(id)
		lamp.beam(Vector3(.92, .921, .793), Vector3(.92, 1.22, .793), .111, "ffbc55", .111)
		lamp.beam(Vector3(.92, 1.224, .793), Vector3(.92, 1.342, .793), .166, BRASS, .033)
		lights[id] = _part(prop, lamp, mat)
		return
	if id == "utility_shelter_hollow":
		for side in [-1., 1.]:
			c.beam(Vector3(-1.21, .19, .32 * side), Vector3(1.21, .19, .32 * side), .063, OAK)
		c.slab(Vector3(0, .187, 0), Vector3(1.682, .116, .674), BONE)
		return
	for x in [-.647, .647]:
		c.beam(Vector3(x, 0, 0), Vector3(x, 1.438, 0), .091, OAK)
	c.slab(Vector3(0, 1.427, 0), Vector3(1.702, .16, .182), PINE)
	if id == "utility_shelter_rail":
		for side in [-1., 1.]:
			c.rope(Vector3(side * .342, 1.43, 0), Vector3(side * .28, 1.428, 0), .269, .024, ROPE)
	else:
		c.beam(Vector3.UP * .778, Vector3.UP * 1.249, .282, BRASS, .128, 12)
		c.beam(Vector3.UP * .751, Vector3.UP * .811, .311, "f0be64", .289, 12)
		c.beam(Vector3.UP * .617, Vector3.UP * 1.45, .054, OAK)


func sync(values: Dictionary) -> void:
	for id in sites:
		sites[id].visible = id in values
		var state := int(values.get(id, 0))
		if id in lights:
			lights[id].visible = state == 11 if not String(id).begins_with("utility_glasscase_") else state in [6, 10]
		if id in foliage:
			if id == "utility_seedbed_bed":
				foliage[id].scale.y = .99 if state == 5 else clampf((state - 5) / 4., .1, .92)
			else:
				foliage[id].visible = state != 12 or id == "utility_seedbed_hollow"

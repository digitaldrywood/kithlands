extends "res://job_props.gd"

const BARK := "613826"
const OAK := "875331"
const HEMP := "efc991"
const HONEY := "f0c254"
const MOSS := "659245"
const TIP := "b2da68"
const IRON := "45585f"
const FLAG := "df583d"
const TEAL := "319ea0"
const THATCH := ["946134", "ba8348", "ad7342"]
const HOMES := {"grovewalk_nest": 0, "grovewalk_bell": 1, "grovewalk_sail": 2, "grovewalk_sedge": 3, "grovewalk_fern": 4}
const HEIGHTS := [1.72, 2.24, 1.46, 1.99, 1.72]
const ELDERS := {"grovewalk_iris": 1, "grovewalk_elm": 2}
const ROPES := {"grovewalk_west": 1, "grovewalk_east": 2}

var roofs := {}
var porches := {}
var ribbons := {}
var knots := {}
var handles := {}
var trail_ends := {}
var path: MeshInstance3D
var pin: MeshInstance3D
var hood: MeshInstance3D


static func cue(v: Dictionary) -> String:
	if float(v.get("hold", 0.)) > 0:
		var task := "Lock the middle pin" if int(v.ropes) == 3 else "Signal the other rope"
		return "%s · %.1fs" % [task, v.hold]
	if v.get("retry", false):
		return "Roof down · Signal both ropes again"
	if int(v.get("ropes", 0)) == 3 and not v.get("locked", false):
		return "Lock the pin at Sail House"
	if v.get("open", false):
		return "Willow footpath open"
	if int(v.get("design", 0)) > 0:
		return "Guide the grove · %d / 3" % int(v.guided)
	return ""


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var c := Carving.new(id)
	var prop := _site(site)
	if id in HOMES:
		_house(c, prop, mat, HOMES[id])
	elif id in ELDERS:
		_elder(c, prop, mat, ELDERS[id])
	elif id in ROPES:
		_hoist(c, prop, mat, ROPES[id])
	elif id == "grovewalk_pin":
		c.slab(Vector3.UP * .37, Vector3(.66, .74, .6), BARK)
		c.slab(Vector3.UP * .76, Vector3(.8, .17, .72), IRON)
		c.beam(Vector3.UP * .8, Vector3.UP * .9, .21, HEMP)
		var wedge := Carving.new("locking_pin")
		wedge.beam(Vector3.UP * .82, Vector3.UP * 1.5, .08, HONEY, .13)
		wedge.beam(Vector3.UP * 1.5, Vector3.UP * 1.59, .23, OAK)
		pin = _part(prop, wedge, mat)
	elif id == "grovewalk_rule":
		c.beam(Vector3.ZERO, Vector3.UP * 2.58, .075, BARK, .05)
		for i in 9:
			var start := Vector3.UP * (.25 + i * .25)
			c.beam(start, start + Vector3.UP * .074, .095, HONEY if i == 7 else HEMP)
		c.beam(Vector3.UP * 2.02, Vector3(.61, 2.02, 0), .043, HONEY)
		_leaves(c, Vector3.UP * 2.56)
	elif id == "grovewalk_board":
		c.slab(Vector3.UP * .83, Vector3(1.4, .13, .86), OAK)
		c.slab(Vector3(-.2, .91, 0), Vector3(.78, .027, .6), HEMP, .17)
		for x in [-.56, .56]:
			c.slab(Vector3(x, .39, 0), Vector3(.15, .78, .65), BARK)
		c.beam(Vector3(.49, .83, 0), Vector3(.49, 1.33, 0), .06, BARK)
		var leaf_hood := Carving.new("leaf_hood")
		leaf_hood.beam(Vector3(.49, 1.05, 0), Vector3(.49, 1.54, 0), .28, MOSS, .12, 10)
		leaf_hood.beam(Vector3(.49, 1.22, .17), Vector3(.49, 1.22, .24), .13, BARK)
		_leaves(leaf_hood, Vector3(.49, 1.45, 0))
		hood = _part(prop, leaf_hood, mat)
	elif id == "grovewalk_near" or id == "grovewalk_far":
		c.beam(Vector3.ZERO, Vector3.UP * 1.65, .113, BARK, .085)
		c.slab(Vector3.UP * 1.28, Vector3(.93, .28, .1), OAK)
		c.slab(Vector3(0, 1.28, .066), Vector3(.55, .08, .05), TIP)
		_leaves(c, Vector3.UP * 1.54)
		trail_ends[id] = prop.position
		if trail_ends.size() == 2 and not path:
			_path(mat)
	else:
		prop.queue_free()
		return
	_commit(prop, c, mat)


func _leaves(c: Carving, at: Vector3) -> void:
	for i in 6:
		var end := at + Vector3(.34, .16 + .04 * (i % 3), 0).rotated(Vector3.UP, TAU * i / 6.)
		c.beam(at, end, .1, TIP if i % 2 else MOSS, .01, 5)


func _house(c: Carving, prop: MeshInstance3D, mat: Material, i: int) -> void:
	var h: float = HEIGHTS[i]
	var span := .95
	c.slab(Vector3(0, .24, -.16), Vector3(2.12, .18, 1.38), BARK)
	for x in [-span, span]:
		for z in [-.72, .38]:
			c.beam(Vector3(x, 0, z), Vector3(x, h + .08, z), .106, OAK, .073)
			c.beam(Vector3(x, h - .26, z), Vector3(x, h - .1, z), .107, HEMP)
		c.beam(Vector3(x, h, -.72), Vector3(x, h + .61, -.12), .072, BARK)
		c.beam(Vector3(x, h + .61, -.12), Vector3(x, h, .55), .072, BARK)
		c.slab(Vector3(x * .71, .62, -.68), Vector3(.4, .58, .12), OAK)
	var wing := Carving.new("hinged_eave")
	for j in 5:
		var run := .17 * j
		var tint: String = THATCH[(i + j) % 3]
		wing.slab(Vector3(0, -.16 * j, run), Vector3(2.52, .17, .28), tint)
		c.slab(Vector3(0, h + .61 - .16 * j, -.12 - run), Vector3(2.52, .17, .28), tint)
	c.beam(Vector3(-1.31, h + .7, -.12), Vector3(1.31, h + .7, -.12), .09, BARK)
	var roof := _part(prop, wing, mat)
	roof.position = Vector3(0, h + .61, -.12)
	roofs[i] = roof
	var landing := Carving.new("porch")
	for j in 5:
		landing.slab(Vector3(.18 + j * .35, 0, .37), Vector3(.337, .12, .83), OAK if j % 2 else BARK)
	landing.beam(Vector3.ZERO, Vector3.UP * .36, .099, IRON)
	var porch := _part(prop, landing, mat)
	porch.position = Vector3(-.91, .22, .36)
	porches[i] = porch
	var tag := Carving.new("low_roof")
	tag.slab(Vector3(-.95, h - .36, .475), Vector3(.22, .46, .047), FLAG)
	tag.slab(Vector3(-.95, h - .27, .51), Vector3(.17, .055, .04), HEMP)
	ribbons[i] = _part(prop, tag, mat)
	if i == 0:
		c.beam(Vector3(.54, h, -.69), Vector3(.54, h + .21, -.69), .14, HEMP, .32)
	elif i == 1:
		c.beam(Vector3(0, h + .42, .29), Vector3(0, h, .29), .028, HEMP)
		c.beam(Vector3(0, h, .29), Vector3(0, h - .28, .29), .094, HONEY, .25)
	elif i == 2:
		c.slab(Vector3(0, .83, -.67), Vector3(.8, .87, .06), TEAL)
	else:
		_leaves(c, Vector3(.79, h, .41))


func _elder(c: Carving, prop: MeshInstance3D, mat: Material, bit: int) -> void:
	c.beam(Vector3.ZERO, Vector3.UP * 1.56, .53, BARK, .31, 10)
	c.beam(Vector3.UP * 1.1, Vector3.UP * 2.04, .31, OAK, .48, 9)
	for i in 6:
		var root := Vector3(.79, .05, 0).rotated(Vector3.UP, TAU * i / 6.)
		c.beam(Vector3.UP * .58, root, .19, BARK, .034, 6)
	for side in [-1., 1.]:
		var hand := Vector3(.86 * side, 1.87, .06)
		var bough := Vector3(.56 * side, 2.61, -.17)
		c.beam(Vector3(0, .67, 0), hand, .19, OAK, .082)
		c.beam(Vector3.UP * 1.81, bough, .22, BARK, .071)
		_leaves(c, hand)
		_leaves(c, bough)
		c.beam(Vector3(side * .17, 1.6, .31), Vector3(side * .17, 1.6, .424), .093, HONEY if bit == 1 else TIP, .051)
		c.beam(Vector3(side * .03, 1.7, .4), Vector3(side * .37, 1.77, .31), .053, BARK)
	c.beam(Vector3(0, 1.65, .35), Vector3(0, 1.38, .53), .08, BARK, .13)
	var loop := Carving.new("promised_sling")
	loop.arch(Vector3(0, 1.13, .43), .25, .053, .07, [HEMP], 15, TAU)
	loop.beam(Vector3(0, .8, .43), Vector3(0, .6, .46), .107, TEAL, .028)
	knots[bit] = _part(prop, loop, mat)


func _hoist(c: Carving, prop: MeshInstance3D, mat: Material, bit: int) -> void:
	c.beam(Vector3.ZERO, Vector3.UP * 1.93, .11, OAK, .076)
	c.beam(Vector3.UP * 1.82, Vector3(0, 1.82, .48), .079, BARK)
	c.beam(Vector3(0, 1.82, .3), Vector3(0, 1.04, .3), .031, HEMP)
	var handle := Carving.new("shoulder_rope")
	handle.arch(Vector3(0, 1., .3), .19, .045, .074, [HEMP], 14, TAU)
	handle.slab(Vector3(0, .81, .3), Vector3(.38, .1, .11), TEAL)
	handles[bit] = _part(prop, handle, mat)


func _path(mat: Material) -> void:
	var start: Vector3 = trail_ends.grovewalk_near
	var finish: Vector3 = trail_ends.grovewalk_far
	var step := start.direction_to(finish)
	var wing := step.cross(Vector3.UP)
	var yaw := atan2(step.x, step.z)
	var boards := Carving.new("root_path")
	for side in [-1., 1.]:
		var edge: Vector3 = wing * .7 * side
		boards.beam(edge, finish - start + edge, .103, BARK)
	for k in 37:
		var anchor := start.lerp(finish, (k + .5) / 37.) - start
		boards.slab(anchor + Vector3.UP * .088, Vector3(1.48, .098, .407), OAK if k % 2 else BARK, yaw)
		if k % 7 == 1:
			_leaves(boards, anchor + wing * .76)
	path = _part(self, boards, mat)
	path.position = start


func refresh(v: Dictionary, _still: bool) -> void:
	visible = not v.is_empty()
	if not visible:
		return
	for i in roofs:
		var moved: bool = i % 2 == 0 and int(v.guided) > i / 2
		roofs[i].rotation.x = -1.22 if moved and int(v.design) == 2 else 0.
		porches[i].rotation.y = -1.33 if moved and int(v.design) == 1 else 0.
		ribbons[i].visible = bool(int(v.low) & (1 << i)) and not moved
	if roofs.has(2):
		var lifted := int(v.ropes) == 3 or bool(v.locked)
		roofs[2].position.y = HEIGHTS[2] + .61 + (.46 if lifted else 0.)
	for bit in knots:
		knots[bit].visible = bool(int(v.elders) & bit)
	for bit in handles:
		handles[bit].position.y = -.25 if bool(int(v.ropes) & bit) and not v.locked else 0.
	if hood:
		hood.visible = v.hood
	if pin:
		pin.position.y = -.52 if v.locked else 0.
	if path:
		path.visible = v.open

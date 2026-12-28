extends "res://job_props.gd"

const OAK := "744a32"
const SAWN := "cf985f"
const BAND := "3f4a50"
const BRASS := "ca9653"
const HEMP := "c6a46c"
const BLUE := "478ab3"
const RED := "ba4938"
const OPEN_ANGLE := -1.37
var _glass := StandardMaterial3D.new()
var _lit := false
var _plank: MeshInstance3D
var _split: MeshInstance3D
var _rigged: MeshInstance3D
var _loose: MeshInstance3D
var _lid: MeshInstance3D
var _hinge: Tween


func _init() -> void:
	_glass.albedo_color = Color("527477")
	_glass.emission_enabled = true
	_glass.emission = Color("62eed8")
	_glass.emission_energy_multiplier = 0.


func place(site: Dictionary, mat: Material) -> void:
	if site.get("prop") == "npc" or bounds.has(site.id):
		return
	var prop := _site(site)
	var c := Carving.new(site.id)
	match site.id:
		"ward_marker_pilgrim", "ward_marker_mill":
			_mooring(prop, c, site.id == "ward_marker_pilgrim")
		"order_post_deck":
			_ramp(prop, c, mat)
		"order_post_line":
			_rescue(prop, c, mat)
		"order_post_pattern":
			_chest(prop, c, mat)
		_:
			prop.free()
			return
	_commit(prop, c, mat)
	if site.id == "order_post_pattern":
		var open := Transform3D(Basis(Vector3.RIGHT, OPEN_ANGLE), _lid.position)
		var closed_box: AABB = bounds[site.id]
		bounds[site.id] = closed_box.merge(prop.transform * open * _lid.get_aabb())


func _mooring(prop: MeshInstance3D, c: Carving, cracked: bool) -> void:
	var stone := ["646865", "76756d", "918a78"]
	c.crag(Vector3(0., -.08, 0.), Vector3(.58, .35, .47), stone, 8, .84)
	c.slab(Vector3.UP * .32, Vector3(.83, .15, .67), stone[1])
	c.slab(Vector3.UP * .83, Vector3(.58, .94, .45), stone[0])
	for y in [.45, 1.22]:
		c.slab(Vector3.UP * y, Vector3(.69, .098, .55), BAND)
		c.slab(Vector3.UP * (y + .04), Vector3(.7, .022, .56), BRASS)
	for face in [-1., 1.]:
		var center := Vector3(0, .83, .23 * face)
		var last := center + Vector3.UP * .31
		for d in [Vector3(.21, 0, 0), Vector3(0, -.31, 0), Vector3(-.21, 0, 0), Vector3.UP * .31]:
			c.beam(last, center + d, .026, BRASS)
			last = center + d
		if cracked:
			c.beam(center + Vector3(-.24, .35, 0), center, .037, "262f32")
			c.beam(center, center + Vector3(.19, -.39, 0), .029, "262f32")
		else:
			c.beam(center, center + Vector3.UP * .21, .026, BRASS)
	c.slab(Vector3.UP * 1.32, Vector3(.75, .12, .6), stone[2])
	for x in [-.185, .185]:
		for z in [-.185, .185]:
			c.beam(Vector3(x, 1.37, z), Vector3(x, 1.91, z), .035, BRASS)
	for y in [1.41, 1.87]:
		c.slab(Vector3.UP * y, Vector3(.5, .07, .5), BAND)
	c.beam(Vector3.UP * 1.91, Vector3.UP * 2.13, .39, "526768", .09, 8)
	c.beam(Vector3.UP * 2.12, Vector3.UP * 2.23, .085, BRASS, .034)
	var lens := Carving.new("ward")
	lens.beam(Vector3.UP * 1.44, Vector3.UP * 1.84, .216, "ffffff", .216, 8)
	_part(prop, lens, _glass)


func _ramp(prop: MeshInstance3D, c: Carving, mat: Material) -> void:
	var walk := Carving.new("boarding")
	for i in 6:
		var board := Vector3(-2.26+i*.24,.074+i*.032,0)
		walk.slab(board,Vector3(.232,.099,1.34),SAWN if i%2 else "855637")
		for z in [-.48,.48]:
			walk.slab(board+Vector3(0,.054,z),Vector3(.038,.015,.038),BAND)
	var approach := _part(self,walk,mat)
	approach.position = prop.position
	for z in [-.48, .48]:
		c.slab(Vector3(0, .115, z), Vector3(1.94, .18, .12), OAK)
		for x in [-.84, .84]:
			c.beam(Vector3(x, -.04, z), Vector3(x, .92, z), .09, OAK)
			c.beam(Vector3(x, .73, z), Vector3(x, .86, z), .106, HEMP)
		c.rope(Vector3(-.84, .81, z), Vector3(.84, .81, z), .13, .032, HEMP)
	for i in 7:
		if i == 2:
			continue
		var x := (i - 3) * .267
		c.slab(Vector3(x, .25, 0), Vector3(.252, .1, 1.23), "98633e" if i % 2 else "855637")
		for z in [-.39, .39]:
			c.slab(Vector3(x, .301, z), Vector3(.038, .013, .038), BAND)
	var broken := Carving.new("split")
	for sign_z in [-1., 1.]:
		broken.slab(Vector3(-.267, .23, .45 * sign_z), Vector3(.25, .094, .34), OAK)
		for i in 4:
			broken.beam(Vector3(-.35 + .055 * i, .24, .315 * sign_z), Vector3(-.36 + .055 * i, .17, (.06 + .04 * (i % 2)) * sign_z), .03, SAWN, .006, 4)
	broken.slab(Vector3(-.267, .15, .01), Vector3(.08, .04, .87), "8eacb2")
	_split = _part(prop, broken, mat)
	var repair := Carving.new("repair")
	repair.slab(Vector3(-.267, .254, 0), Vector3(.25, .11, 1.23), SAWN)
	for z in [-.39, .39]:
		repair.slab(Vector3(-.267, .31, z), Vector3(.052, .015, .052), BAND)
	_plank = _part(prop, repair, mat)
	_plank.hide()


func _rescue(prop: MeshInstance3D, c: Carving, mat: Material) -> void:
	for x in [-.66, .66]:
		c.beam(Vector3(x, -.04, 0), Vector3(x, 1.28, 0), .113, OAK)
		for y in [.16, 1.04, 1.23]:
			c.beam(Vector3(x, y, 0), Vector3(x, y + .06, 0), .137, BAND)
		c.beam(Vector3(x, 1.12, -.26), Vector3(x, 1.12, .26), .083, SAWN)
		c.beam(Vector3(x, 1.12, .15), Vector3(x, 1.12, .23), .112, HEMP)
	var set_line := Carving.new("set")
	var loose := Carving.new("loose")
	for i in 3:
		var color := RED if i == 1 else BLUE
		var start := Vector3(-.66, 1.12 + (i - 1) * .06, .17)
		var end := Vector3(.66, start.y, .17)
		set_line.rope(start, end, .098, .031, color)
		loose.rope(start, start + Vector3(.13 + .09 * i, -.64 - .07 * i, .02 * i), .19, .032, color)
	set_line.rope(Vector3(-.12, 1.05, .18), Vector3(.12, 1.05, .18), .38, .039, HEMP)
	_loose = _part(prop, loose, mat)
	_rigged = _part(prop, set_line, mat)
	_rigged.hide()


func _chest(prop: MeshInstance3D, c: Carving, mat: Material) -> void:
	c.slab(Vector3.UP * .075, Vector3(1.18, .16, .78), OAK)
	for i in 3:
		for z in [-.34, .34]:
			c.slab(Vector3(0, .21 + .143 * i, z), Vector3(1.14, .136, .08), "436a60" if i % 2 else "577d70")
		for x in [-.53, .53]:
			c.slab(Vector3(x, .21 + .143 * i, 0), Vector3(.09, .136, .64), OAK)
	for x in [-.38, .38]:
		c.slab(Vector3(x, .31, .39), Vector3(.09, .55, .04), BAND)
	c.slab(Vector3(0, .48, .403), Vector3(.17, .21, .056), BRASS)
	c.slab(Vector3(0, .42, 0), Vector3(.85, .09, .45), "d2b87c", .11)
	for i in 3:
		var x := (i - 1) * .089
		c.beam(Vector3(x, .49, -.22), Vector3(x, .49, .23), .036, RED if i == 1 else BLUE)
	var lid := Carving.new("lid")
	for i in 6:
		lid.slab(Vector3(0, .061 + .012 * i * (5 - i), .065 + i * .13), Vector3(1.19, .13, .129), SAWN if i % 2 else "ae7544")
	for x in [-.38, .38]:
		for i in 6:
			lid.slab(Vector3(x, .138 + .012 * i * (5 - i), .065 + i * .13), Vector3(.094, .035, .13), BAND)
	_lid = _part(prop, lid, mat)
	_lid.position = Vector3(0, .57, -.39)


func refresh(data: Dictionary, still: bool) -> void:
	if data.get("available") is Array:
		var lit: bool = "ward_marker_pilgrim" in data.available
		if lit != _lit:
			_lit = lit
			_glass.emission_energy_multiplier = 1.65 if lit else 0.
			_glass.albedo_color = Color("abf7e7" if lit else "527477")
	if not (_plank or _rigged or _lid) or not data.get("quests") is Array:
		return
	var repaired := false
	var rigged := false
	var copied := false
	for row in data.quests:
		var id := String(row.id)
		if id.begins_with("loose_board_"):
			repaired = row.get("done", false) or row.get("ready", false)
		elif id.begins_with("mill_lifeline_"):
			rigged = row.get("done", false) or row.get("ready", false)
			copied = rigged or (not row.get("offer", false) and row.get("action", "") != "use:order_post_pattern")
	if _plank:
		_plank.visible = repaired
		_split.visible = not repaired
	if _rigged:
		_rigged.visible = rigged
		_loose.visible = not rigged
	if _lid:
		var goal := OPEN_ANGLE if copied else 0.
		if still or not is_inside_tree():
			if _hinge and _hinge.is_valid():
				_hinge.kill()
			_lid.rotation.x = goal
		elif not is_equal_approx(_lid.rotation.x, goal) and not (_hinge and _hinge.is_valid()):
			_hinge = create_tween()
			_hinge.tween_property(_lid, "rotation:x", goal, .34).set_trans(Tween.TRANS_SINE)

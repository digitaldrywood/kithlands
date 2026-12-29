extends Node3D

const Carving := preload("res://wild_carving.gd")
const SEATS := {"plumb_lamp": 1, "plumb_rope": 2, "plumb_pick": 4}
const JOINTS := ["plumb_sill", "plumb_joint", "plumb_foot"]
const SLATE := "526374"
const COPPER := "cf7946"
const BRASS := "edb864"
var bounds := {}
var cups := {}
var waves := {}
var chalk := {}
var lever: MeshInstance3D
var note: MeshInstance3D
var prompt: Label3D


static func cue(v: Dictionary) -> String:
	var t := float(v.get("window", 0))
	if v.get("hold", 0) > 0:
		return "Stay close · %.1f s" % v.hold
	if t <= 0:
		return "Wait for next stroke"
	if v.tremor:
		return "Tremor · %.1f s" % t
	if t < v.needed:
		return "Wait for next stroke"
	return "Pull now · %.1f s" % (t - v.needed)


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var prop := MeshInstance3D.new()
	add_child(prop)
	prop.position = Vector3(site.x, 0, site.z)
	var c := Carving.new(id)
	if id in SEATS:
		var bit: int = SEATS[id]
		c.beam(Vector3.ZERO, Vector3.UP*.67, .28, SLATE, .2)
		c.beam(Vector3.UP*.67, Vector3.UP*.78, .44, ["353642", "a97b48", "8c9294"][bit/2], .44, 12)
		c.beam(Vector3.UP*.78, Vector3.UP*.81, .32, BRASS, .32, 12)
		var cup := Carving.new(id)
		cup.beam(Vector3.UP*.81, Vector3.UP*1.1, .13, COPPER, .28, 14)
		cup.beam(Vector3.UP*1.1, Vector3.UP*1.11, .244, "49b1d5", .244, 14)
		cups[bit] = _part(prop, cup, mat)
		var ripple := Carving.new(id)
		for i in 12:
			var a := i*TAU/12.
			ripple.beam(Vector3(cos(a),0,sin(a)), Vector3(cos(a+PI/6),0,sin(a+PI/6)), .065, "e4fcff")
		waves[bit] = _part(prop, ripple, mat)
		waves[bit].position.y = 1.13
		waves[bit].scale = Vector3.ONE*.21
	elif id == "plumb_table":
		prop.position.z += 1.9
		for i in 3:
			var base := Vector3.RIGHT.rotated(Vector3.UP, i*TAU/3.)*.97
			c.beam(base, base+Vector3.UP*.83, .25, SLATE, .15)
		c.beam(Vector3.UP*.81, Vector3.UP*.97, 1.38, SLATE, 1.46, 24)
		c.beam(Vector3.UP*.97, Vector3.UP, 1.46, COPPER, 1.46, 24)
		c.beam(Vector3.UP, Vector3.UP*1.04, 1.39, "899aa1", 1.39, 24)
		var page := Carving.new(id)
		page.slab(Vector3(0,1.06,-.88), Vector3(.51,.028,.72), "f3dfb3")
		page.beam(Vector3(.12,1.07,-.7), Vector3(.12,1.11,-.7), .065, "a33928")
		note = _part(prop, page, mat)
	elif id in JOINTS:
		c.slab(Vector3.UP*.06, Vector3(1.45,.14,.65), SLATE)
		var marks := Carving.new(id)
		for i in 5:
			var x := float(i-2)*.27
			c.slab(Vector3(x,.14,0), Vector3(.22,.06,.54), COPPER)
			marks.slab(Vector3(x,.19,0), Vector3(.28,.03,.07), "fff4cd", .35 if i%2 else -.35)
		chalk[JOINTS.find(id)] = _part(prop, marks, mat)
	elif id == "plumb_lever":
		c.beam(Vector3.ZERO, Vector3.UP*.85, .46, SLATE, .26)
		c.beam(Vector3.LEFT*.29+Vector3.UP*.85, Vector3.RIGHT*.29+Vector3.UP*.85, .18, COPPER)
		var arm := Carving.new(id)
		arm.beam(Vector3.DOWN*.35, Vector3.UP*.76, .066, BRASS)
		arm.beam(Vector3.LEFT*.3+Vector3.UP*.76, Vector3.RIGHT*.3+Vector3.UP*.76, .093, "a93c2a")
		lever = _part(prop, arm, mat)
		lever.position.y = .85
		prompt = Label3D.new()
		prop.add_child(prompt)
		prompt.position.y = 2.07
		prompt.layers = preload("res://field_sign.gd").HUD_MASK
		prompt.billboard = BaseMaterial3D.BILLBOARD_ENABLED
		prompt.font_size = 36
		prompt.visibility_range_end = 12.
	else:
		for x in [-.61,.61]:
			c.slab(Vector3(x,1,0), Vector3(.16,2,.28), SLATE)
		c.slab(Vector3.UP*1.94, Vector3(1.56,.2,.52), COPPER)
		if id == "plumb_press":
			c.slab(Vector3.UP*.37, Vector3(1.19,.72,.83), SLATE)
			c.beam(Vector3.UP*1.34, Vector3.UP*2.46, .15, BRASS)
			c.beam(Vector3.UP*1.03, Vector3.UP*1.4, .49, "393b45", .26)
		else:
			c.slab(Vector3.UP*1.2, Vector3(1.17,1.27,.21), "63392b")
			for x in [-.33,0.,.33]:
				c.slab(Vector3(x,1.27,.12), Vector3(.3,.58,.036), "ead3a2")
	prop.mesh = c.finish()
	prop.material_override = mat
	prop.visibility_range_end = 48.
	var box := prop.get_aabb()
	for node in prop.get_children():
		if node is MeshInstance3D:
			box = box.merge(node.transform * node.get_aabb())
	bounds[id] = prop.transform * box


func _part(prop: Node3D, shape: Carving, mat: Material) -> MeshInstance3D:
	var piece := MeshInstance3D.new()
	piece.mesh = shape.finish()
	piece.material_override = mat
	piece.visibility_range_end = 35.
	prop.add_child(piece)
	return piece


func refresh(v: Dictionary, still: bool) -> void:
	if not lever:
		return
	var moving := false
	for bit in cups:
		cups[bit].visible = bool(int(v.get("cups",0)) & bit)
		waves[bit].visible = bool(int(v.get("ripple",0)) & bit) and not v.get("settled")
		moving = moving or waves[bit].visible
	set_process(moving and not still)
	for i in chalk:
		chalk[i].visible = v.get("chalk",false) or i < v.get("trace",0)
	note.visible = v.get("settled",false) and not v.get("petition")
	prompt.text = cue(v) if v.get("window",0) > 0 else ""
	lever.rotation.x = 1.31 if v.get("hold",0) > 0 or v.get("settled") else -.52
	if v.get("tremor") and not still:
		lever.rotation.x += .21*sin(Time.get_ticks_msec()*.038)


func _process(_dt: float) -> void:
	var size := .06 + .18*fmod(Time.get_ticks_msec()*.0016, 1.)
	for ring in waves.values():
		if ring.visible:
			ring.scale = Vector3.ONE*size

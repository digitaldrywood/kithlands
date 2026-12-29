extends RefCounted

const Carving := preload("res://wild_carving.gd")
const EYE := "151b21"
const SNOW := "fffce2"
const IVORY := "f6d49b"
const GILL := "284443"
const BODY := [
	Vector4(-.63,.31,.073,.086), Vector4(-.41,.30,.185,.195),
	Vector4(-.13,.335,.311,.31), Vector4(.14,.372,.36,.354),
	Vector4(.36,.373,.366,.309), Vector4(.53,.35,.31,.205),
	Vector4(.61,.335,.203,.124),
]
static var variants := {}


static func fit(rig: Node3D, id: String) -> void:
	var weirjaw := id == "basin_weirjaw"
	var sifter := id == "basin_sifter"
	var adult := weirjaw or sifter or id in ["reedway_fish_2", "basin_reaver"]
	var form := 3 if sifter else 2 if weirjaw else int(adult)
	if not variants.has(form):
		var pieces := {}
		var material := StandardMaterial3D.new()
		material.vertex_color_use_as_albedo = true
		material.roughness = .38
		material.resource_name = "Mudfish scales"
		for key in ["Beast","Fronds","PalpL","PalpR"]:
			var c := Carving.new(id + key)
			match key:
				"Beast":
					_body(c,adult)
					if weirjaw:
						_weirjaw(c)
					elif sifter:
						_sieve(c)
				"Fronds":
					_tail(c,adult)
				_:
					_fin(c,-1. if key == "PalpL" else 1.,adult)
			var mesh := c.finish()
			mesh.surface_set_material(0,material)
			pieces[key] = mesh
		variants[form] = pieces
	var size := 1. if adult else .76
	var body := rig.find_child("Beast",true,false) as MeshInstance3D
	body.mesh = variants[form].Beast
	body.scale = Vector3.ONE*size
	for key in ["Fronds","PalpL","PalpR"]:
		var limb := body.get_node(key) as MeshInstance3D
		limb.mesh = variants[form][key]
		if key == "Fronds":
			limb.position = Vector3(0,.31,-.54)
		else:
			limb.position = Vector3(-.275 if key=="PalpL" else .275,.228,.159)


static func _body(c: Carving, adult: bool) -> void:
	var back := "264f4b" if adult else "577b39"
	var flank := "3f8f86" if adult else "99b651"
	var trim := "da6f36" if adult else "d5b247"
	var last := PackedVector3Array()
	for j in BODY.size():
		var section: Vector4 = BODY[j]
		var next := PackedVector3Array()
		for i in 16:
			var a := TAU*i/16.
			next.append(Vector3(section.z*cos(a),section.y+section.w*sin(a),section.x))
		for i in 16:
			var k := (i+1)%16
			if j == 0:
				var base := Vector3(0,section.y,section.x)
				c.quad(base,next[i],next[k],base,back)
			else:
				var color := flank
				if i >= 9 and i <= 14:
					color = "c4ab74"
				elif i >= 2 and i <= 5:
					color = back
				elif i in [1,6] and j%2==0:
					color = trim
				elif i in [0,7] and j==4:
					color = GILL
				c.quad(last[i],next[i],next[k],last[k],color)
			if j == BODY.size()-1:
				var nose := Vector3(0,.34,.68)
				c.quad(nose,next[k],next[i],nose,GILL)
		last = next
	for side in [-1.,1.]:
		var eye := Vector3(.215*side,.574,.421)
		var out := Vector3(.53*side,.34,.78).normalized()
		c.beam(eye-out*.065,eye+out*.053,.129,back,.114,12)
		c.beam(eye+out*.053,eye+out*.072,.098,"ffc145",.098,12)
		c.beam(eye+out*.072,eye+out*.083,.067,EYE,.005,12)
		var glint := eye+out*.082+Vector3.UP*.027
		c.beam(glint,glint+out*.012,.019,SNOW,.002,8)
		c.beam(Vector3(.293*side,.29,.50),Vector3(.112*side,.29,.723),.043,GILL,.023)
		c.beam(Vector3(.19*side,.30,.63),Vector3(.409*side,.18,.76),.022,IVORY,.005)
		if adult:
			c.beam(Vector3(.168*side,.23,.662),Vector3(.183*side,.397,.701),.044,IVORY,.024)
			c.beam(Vector3(.183*side,.397,.701),Vector3(.157*side,.449,.65),.025,IVORY,.004)
	c.beam(Vector3(0,.31,.47),Vector3(0,.26,.671),.18,"bc894f",.116,12)
	c.slab(Vector3(0,.346,.667),Vector3(.308,.049,.049),EYE)
	for i in 5:
		var z := .226-.135*i
		var base := Vector3(0,.616-i*.037,z)
		var end := Vector3(0,.924-.069*i,z-.165)
		c.beam(base,end,.047,trim,.006)
		c.quad(base,end,end-Vector3(.0,.069,.135),base-Vector3(.0,.06,.135),flank)


static func _sieve(c: Carving) -> void:
	var center := Vector3(0., .745, .084)
	var across := Vector3(.993, .118, 0.)
	var along := Vector3(0., .18, .984)
	for i in 20:
		var start := TAU * i / 20.
		var end := TAU * (i + 1) / 20.
		var a := center + .408 * (cos(start) * across + sin(start) * along)
		var b := center + .408 * (cos(end) * across + sin(end) * along)
		c.beam(a, b, .046, "97602f")
		if i % 4 == 0:
			c.beam(a, a + .072 * Vector3.UP, .046, IVORY, .026)
	for i in range(-4, 5):
		var offset := i * .089
		var radius := sqrt(.408 * .408 - offset * offset)
		for axis in [across, along]:
			var base: Vector3 = center + axis * offset
			var arm: Vector3 = (along if axis == across else across) * radius
			c.beam(base - arm, base + arm, .011, "e8c081", .011, 4)
	for side in [-1., 1.]:
		c.rope(center + across * .388 * side, Vector3(.31 * side, .32, .42), .063, .023, "783724")


static func _weirjaw(c: Carving) -> void:
	for side in [-1., 1.]:
		for i in 4:
			var base := Vector3(.19 * side, .56 - i * .042, .34 - i * .15)
			var tip := base + Vector3(.21 * side, .26 - i * .023, -.19)
			c.beam(base, tip, .079, "aa6c32", .018)
			c.beam(tip, tip + Vector3(.017 * side, .046, -.064), .018, IVORY, .001)
		var jaw := Vector3(.191 * side, .21, .598)
		var hook := Vector3(.28 * side, .33, .84)
		c.beam(jaw, hook, .078, IVORY, .04)
		c.beam(hook, hook + Vector3(-.065 * side, .175, -.055), .041, IVORY, .003)
		var barb := Vector3(.29 * side, .231, .49)
		c.rope(barb, Vector3(.58 * side, .13, .84), .084, .021, "dea857")


static func _fin(c: Carving, side: float, adult: bool) -> void:
	var last := Vector3.ZERO
	for i in 7:
		var t := i/6.
		var end := Vector3(side*(.223+.14*sin(PI*t)), -.132+.044*cos(t*TAU), .11-.48*t)
		c.beam(Vector3.ZERO,end,.022,GILL,.008,5)
		if i>0:
			c.quad(Vector3.ZERO,last,end,Vector3.ZERO,"bf643e" if adult else "caa450")
		last=end


static func _tail(c: Carving, adult: bool) -> void:
	c.beam(Vector3.ZERO,Vector3(0,.017,-.21),.11,GILL,.055)
	var last := Vector3.ZERO
	var pivot := Vector3(0,.017,-.13)
	for i in 9:
		var t := (i-4)/4.
		var end := Vector3(.041*cos(t*PI),.267*t+.028,-.478+.138*(1.-absf(t)))
		c.beam(pivot,end,.022,GILL,.005,5)
		if i>0:
			c.quad(pivot,last,end,pivot,"d27c46" if adult else "d6b453")
		last=end

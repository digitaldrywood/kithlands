extends Node3D

const Carving = preload("res://wild_carving.gd")
const OAK := "734830"
const PINE := "b57a44"
const BRASS := "e1ae54"
const IRON := "37353a"
const HEMP := "c89961"
const TRACK := 1.8

var rings: Array[MeshInstance3D] = []
var drums: Array[MeshInstance3D] = []
var wheels: Array[MeshInstance3D] = []
var trolley := Node3D.new()
var cargo: Array[MeshInstance3D] = []
var stops: Array[Vector3] = []
var craft: Material


func _piece(c, parent: Node3D, at: Vector3) -> MeshInstance3D:
	var mesh := MeshInstance3D.new()
	mesh.mesh = c.finish()
	mesh.material_override = craft
	mesh.position = at
	parent.add_child(mesh)
	return mesh


func _wheel(radius: float, timber: String):
	var c := Carving.new(timber)
	c.beam(Vector3.FORWARD * .1, Vector3.BACK * .1, .085, BRASS, .085, 12)
	for i in 16:
		var p := Vector3.RIGHT.rotated(Vector3.BACK, TAU * i / 16.) * radius
		var q := p.rotated(Vector3.BACK, TAU / 16.)
		if i % 2 == 0:
			c.beam(Vector3.ZERO, p, .028, timber)
		c.beam(p, q, .039, IRON)
	return c


func _stop(at: Vector3, number: int, radius: float) -> void:
	var post := Carving.new("winch" + str(number))
	for side in [-1., 1.]:
		post.slab(Vector3(side * .34, .74, 0), Vector3(.16, 1.65, .23), OAK)
		post.beam(Vector3(side * .76, -.03, 0), Vector3(side * .34, .86, 0), .079, PINE)
		post.slab(Vector3(side * .34, .19, 0), Vector3(.205, .28, .27), IRON)
	post.slab(Vector3(0, 1.49, 0), Vector3(1.12, .24, .29), OAK)
	for i in number:
		post.slab(Vector3(.135 * (i - (number - 1) * .5), 1.49, .154), Vector3(.061, .18, .035), BRASS)
	var base := at + Vector3.BACK * (TRACK + .94)
	_piece(post, self, base)
	drums.append(_piece(_wheel(.36, BRASS), self, base + Vector3(0, .93, -.18)))
	var ring := MeshInstance3D.new()
	var rim := TorusMesh.new()
	rim.outer_radius = radius
	rim.inner_radius = radius - .08
	rim.rings = 48
	rim.ring_segments = 6
	ring.mesh = rim
	var surface := StandardMaterial3D.new()
	surface.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	ring.material_override = surface
	ring.position = at + Vector3.UP * .095
	add_child(ring)
	rings.append(ring)


func _wagon() -> void:
	add_child(trolley)
	var bed := Carving.new("trolley")
	for i in 6:
		bed.slab(Vector3((i - 2.5) * .26, .37, 0), Vector3(.25, .115, .87), PINE if i % 2 else OAK)
	for side in [-1., 1.]:
		for i in 2:
			bed.slab(Vector3(0, .52 + i * .175, side * .42), Vector3(1.58, .15, .065), PINE)
		for end in [-1., 1.]:
			bed.slab(Vector3(end * .72, .62, side * .455), Vector3(.08, .55, .087), IRON)
			wheels.append(_piece(_wheel(.23, OAK), trolley, Vector3(end * .5, .265, side * .54)))
		bed.slab(Vector3(.75 * side, .56, 0), Vector3(.07, .33, .81), OAK)
	_piece(bed, trolley, Vector3.ZERO)
	var net := Carving.new("river net")
	for i in 8:
		net.rope(Vector3(-.62, .83, .09 * (i - 3)), Vector3(.59, .83, .09 * (i - 3)), .14, .025, "608a85")
		net.rope(Vector3(.15 * (i - 3), .84, -.4), Vector3(.15 * (i - 3), .84, .4), .1, .018, HEMP)
	cargo.append(_piece(net, trolley, Vector3.ZERO))
	var sieve := Carving.new("sieve")
	sieve.beam(Vector3.ZERO, Vector3.UP * .16, .35, BRASS, .4, 20)
	sieve.beam(Vector3.UP * .16, Vector3.UP * .17, .35, IRON, .35, 20)
	for i in 7:
		sieve.slab(Vector3(0, .18, (i - 3) * .083), Vector3(.5, .012, .014), HEMP)
	cargo.append(_piece(sieve, trolley, Vector3(0, .63, 0)))


func configure(land, state: Dictionary) -> void:
	craft = land.materials.Craft
	var span := Carving.new("mill rope")
	for p in state.stops:
		var at := Vector3(p.x, 0, p.z)
		at.y = land.footing.height(at)
		if stops:
			var prev := stops.back() as Vector3
			var line := Vector3(0, .93, TRACK + .76)
			span.rope(prev + line, at + line, .2, .038, HEMP)
			for side in [-1., 1.]:
				var rail := Vector3(0, .038, TRACK + .54 * side)
				span.beam(prev + rail, at + rail, .048, IRON)
		stops.append(at)
		_stop(at, stops.size(), float(state.radius))
	_piece(span, self, Vector3.ZERO)
	_wagon()


func sync(state: Dictionary) -> void:
	var x := clampf(state.x, stops[0].x, stops[-1].x)
	var i := 0 if x < stops[1].x else 1
	var a := stops[i]
	var b := stops[i + 1]
	trolley.position = a.lerp(b, inverse_lerp(a.x, b.x, x)) + Vector3.BACK * TRACK
	var travel := x - stops[0].x
	for wheel in wheels:
		wheel.rotation.z = -travel / .23
	for k in cargo.size():
		cargo[k].visible = k + 1 == int(state.cargo)
	for k in stops.size():
		drums[k].rotation.z = -travel / .36
		var active := int(state.index) == k and int(state.rescued) < 9
		var preview := int(state.get("next", -1)) == k and int(state.rescued) < 9
		var color := Color("89cee7") if preview else Color("86795f")
		if active:
			color = Color("ffd34e").lerp(Color("64fbac"), clampf(state.held, 0., 1.))
		rings[k].material_override.albedo_color = color

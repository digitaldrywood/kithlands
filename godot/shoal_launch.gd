extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
const Timber := ["764b34", "996942", "815338", "a2744e"]
const Stone := ["41575c", "567074", "708786", "485d66"]
const Moor := "toll_pier_shoal_moor"

var channel := Rect2()
var boat := preload("res://reedboat.gd").new()
var foam: Array[MeshInstance3D] = []
var loads: Array[MeshInstance3D] = []
var elapsed := 0.


func snag(land, block: Dictionary) -> void:
	var c := Carving.new(str(block.x, "/", block.z))
	var radius := Vector3(block.w * .47, 1.48, block.d * .47)
	c.crag(Vector3.ZERO, radius, Stone, 9, .46)
	for i in 6:
		var offset := Vector3(cos(i * TAU / 6.), 0., sin(i * TAU / 6.)) * radius
		c.crag(offset * .76, radius * Vector3(.31, .58 + .1 * (i % 3), .33), Stone)
	Salt.add(land, c, Vector3(block.x, -.68, block.z))


static func handles(id: String) -> bool:
	return id in [Moor, "toll_pier_shoal_millboat", "toll_pier_shoal_cotboat", "toll_pier_shoal_oilskin", "toll_pier_shoal_sling"]


func station(land, site: Dictionary) -> bool:
	var id: String = site.id
	if not handles(id):
		return false
	var at := Vector3(site.x, 0., site.z)
	if id == Moor:
		var pier := Carving.new(id)
		for i in 14:
			pier.slab(Vector3(0., -.08, -i * .34), Vector3(3.2, .15, .33), Timber[i % 4])
		for x in [-1.5, 1.5]:
			for z in [-.23, -2.3, -4.3]:
				var foot := Vector3(x, -1.2, z)
				pier.beam(foot, foot + Vector3.UP * 1.98, .127, Salt.TIMBER)
				pier.beam(foot + Vector3.UP * 1.72, foot + Vector3.UP * 1.87, .144, "e2c891")
		land.station_meshes[id] = Salt.add(land, pier, at + Vector3.FORWARD * 2.8)
		boat.dock = at
		return true
	var receiving := id.ends_with("boat")
	var west: bool = site.x < 0
	var paint := "ba6135" if west else "39868b"
	var berth := at + (Vector3.RIGHT * signf(site.x) * 4.6 if receiving else Vector3.FORWARD * 4.1)
	var c := Carving.new(id)
	for i in 13:
		var z := (i - 6.) * .39
		var width := 1.27 - .128 * z * z
		c.slab(Vector3(0., -.2, z), Vector3(width * 2., .24, .4), Timber[i % 4])
		for side in [-1., 1.]:
			var rail := Vector3(side * width, .035 * z * z, z)
			c.slab(rail, Vector3(.16, .61, .46), Timber[i % 4], -.24 * z * side)
			c.slab(rail + Vector3.UP * .31, Vector3(.19, .11, .47), paint, -.24 * z * side)
	for z in [-1.3, 0., 1.3]:
		c.slab(Vector3(0., .16, z), Vector3(2.42 - .23 * z * z, .1, .36), Timber[1])
	var tall := 3.7 if receiving else 2.3
	c.beam(Vector3.ZERO, Vector3.UP * tall, .085, Timber[0], .05)
	for i in 7:
		var cloth := Vector3(.1 + .2 * i, tall - .39 - .029 * i, .1 * sin(.93 * i))
		c.slab(cloth, Vector3(.22, .64 - .063 * i, .046), "f4dda6" if i == 2 else paint)
	c.rope(Vector3.UP * (tall - .15), Vector3(0., .49, 2.2), .13, .025, "cfb480")
	var skiff := Salt.add(land, c, berth)
	land.station_meshes[id] = skiff
	skiff.rotation.y = 0. if receiving else PI * .5
	if receiving:
		skiff.scale = Vector3.ONE * 1.22
	return true


func _prepare(land) -> void:
	boat.build(land, {"snags": []})
	for cargo in 2:
		var c := Carving.new("launch_freight")
		if cargo == 0:
			for i in 3:
				var at := Vector3((i - 1) * .67, .11, 1.37)
				c.beam(at, at + Vector3.UP * .46, .29, Timber[1], .33, 10)
				c.beam(at + Vector3.UP * .46, at + Vector3.UP * .53, .34, "c67540", .29)
				c.slab(at + Vector3.UP * .54, Vector3(.07, .035, .6), "e5c48e")
		else:
			for x in [-.8, .8]:
				c.beam(Vector3(x, .28, .75), Vector3(x, .28, 1.85), .054, Timber[0])
			c.slab(Vector3(0., .26, 1.3), Vector3(1.6, .16, .78), "419398")
			c.slab(Vector3(-.51, .4, 1.3), Vector3(.48, .15, .66), "e0d5b1")
		var mesh := MeshInstance3D.new()
		mesh.mesh = c.finish()
		mesh.material_override = land.materials.Craft
		boat.hull.add_child(mesh)
		loads.append(mesh)


func _breaker(land, zone: Dictionary) -> MeshInstance3D:
	var c := Carving.new("launch_foam")
	for i in 6:
		var last := Vector3.ZERO
		var back := Vector3.ZERO
		for j in 25:
			var z := (j / 24. - .5) * float(zone.d)
			var sway := .25 * sin(z * 1.37 + i) + .09 * cos(z * 3.23 + i * 5.)
			var crest := .07 * sin(j * .83 + i * 3.)
			var edge := Vector3((i - 2.5) * float(zone.w) / 6. + sway, crest, z)
			var trough := edge + Vector3(-.47, -.18, 0.)
			if j > 0:
				c.quad(back, last, edge, trough, "478e9c")
				if crest > -.05:
					var lip := Vector3(.105, .023, 0.)
					c.quad(last, last + lip, edge + lip, edge, "cfede9")
					c.quad(last + lip, last + lip + Vector3(.12, -.15, 0.), edge + lip + Vector3(.12, -.15, 0.), edge + lip, "85c1ca")
			last = edge
			back = trough
	return Salt.add(land, c, Vector3(zone.x, -.23, zone.z))


func follow(land, state: Dictionary, leader: Node3D, dt: float) -> void:
	if not boat.hull:
		if state.is_empty():
			return
		_prepare(land)
	boat.hull.visible = not state.is_empty()
	if boat.hull.visible:
		boat.follow(state, leader, dt)
		for i in loads.size():
			loads[i].visible = not state.get("delivered", false) and state.get("cargo", 0) == i + 1
	elapsed += dt
	var spray: Array = state.get("spray", [])
	while foam.size() < spray.size():
		foam.append(_breaker(land, spray[foam.size()]))
	for i in foam.size():
		foam[i].visible = i < spray.size()
		if foam[i].visible:
			var zone: Dictionary = spray[i]
			foam[i].position = Vector3(zone.x + .18 * sin(2.4 * elapsed + i), -.23 + .045 * sin(4.8 * elapsed), zone.z)

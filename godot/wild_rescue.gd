extends RefCounted

const Carving = preload("res://wild_carving.gd")
const WOOL := ["356b79", "9f4726", "daac53", "604469"]


static func place(land, site: Dictionary) -> void:
	var at := Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var key: String = site.id.trim_prefix("toll_pier_rescue_")
	var c := Carving.new(site.id)
	if key in ["hart", "smith"]:
		for i in 5:
			c.slab(Vector3(0., .13 + .17 * i, -.5), Vector3(1.56, .16, .92), "704126" if i % 2 else "885333")
		for x in [-.62, .62]:
			c.slab(Vector3(x, .5, -.5), Vector3(.107, .95, .978), "485452")
		c.slab(Vector3(0., .69, .012), Vector3(.24, .29, .1), "d4a651")
		c.beam(Vector3(-.28, .93, -.52), Vector3(-.28, 1.32, -.52), .243, "a57636", .126)
	elif key == "tent":
		for x in [-1., 1.]:
			for z in [-1.63, .26]:
				c.beam(Vector3(x * 1.59, .01, z), Vector3(x * 1.59, 1.96, z), .07, "653e27")
			c.slab(Vector3(1.6 * x, 1.1, -.74), Vector3(.06, 1.72, 1.94), "c3ac82")
			for i in 8:
				var z := .52 - i * .34
				c.beam(Vector3(0, 2.77, z), Vector3(1.92 * x, 1.86, z), .19, "8f3324" if i == 0 else "e6d2a3", .19, 8)
		c.slab(Vector3(0, 1.15, -1.56), Vector3(3.2, 1.76, .08), "ad8b68")
		c.beam(Vector3(0., 1.67, .49), Vector3(0., 2.37, .49), .29, "ebae55", .11)
		c.beam(Vector3(0., 2.38, .49), Vector3(0., 2.76, .49), .035, "473224")
		c.slab(Vector3(0., .31, -.76), Vector3(2.97, .17, .98), "905538")
	else:
		for i in 11:
			c.slab(Vector3(.31 * i - 1.55, .063, -.42), Vector3(.29, .11, 1.8), "926645" if i % 2 else "784e38")
		for x in [-1.47, 1.47]:
			c.beam(Vector3(x, 0., -1.), Vector3(x, 1.39, -1.), .114, "69482d")
		c.rope(Vector3(-1.47, 1.2, -1.), Vector3(1.47, 1.2, -1.), .32, .035, "dbbc89")
		c.beam(Vector3(1.45, .1, -.86), Vector3(1.32, 2.59, -.86), .045, "be8544")
		var lamp := Carving.new(site.id + "_lamp")
		lamp.beam(Vector3(1.32, 2., -.86), Vector3(1.32, 2.5, -.86), .19, "ffc763")
		var holder := mount(land, lamp, at)
		var light := OmniLight3D.new()
		light.position = Vector3(1.32, 2.23, -.86)
		light.light_color = Color("ffba63")
		light.omni_range = 4.
		light.light_energy = 2.
		holder.add_child(light)
		land.rescue_props.append([holder, site.id, 0, false])
	mount(land, c, at)
	if key in ["hart", "smith"]:
		return
	for i in 4:
		var pack := Carving.new(site.id + str(i))
		var pos := Vector3(-.94 + i * .63, .59 if key == "tent" else .31, -.56)
		for j in (2 if i < 2 else 1):
			var p := pos + Vector3.UP * .294 * j
			pack.beam(p + Vector3.FORWARD * .35, p + Vector3.BACK * .35, .161, WOOL[i])
			for z in [-.22, .22]:
				pack.beam(p + Vector3.BACK * z, p + Vector3.BACK * (z + .05), .17, "deb47d")
		land.rescue_props.append([mount(land, pack, at), site.id, 1 << i, key == "tent"])


static func mount(land, c, at: Vector3) -> MeshInstance3D:
	var shape := MeshInstance3D.new()
	shape.mesh = c.finish()
	shape.position = at
	shape.material_override = land.materials.Craft
	shape.visibility_range_end = 38.
	land._scenery(shape)
	return shape


static func refresh(props: Array, state: Dictionary) -> void:
	var safe := int(state.get("safe", 0))
	var gone := safe | int(state.get("boarded", 0))
	for row in props:
		if row[3]:
			row[0].visible = (safe & row[2]) != 0
		elif row[1] != state.get("bank", ""):
			row[0].visible = false
		else:
			row[0].visible = state.get("open", false) if row[2] == 0 else (gone & row[2]) == 0

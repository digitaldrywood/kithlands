extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
const OAK := "684734"
const RUSH := "c8ab6e"
const RED := "b74c36"

var routes := {}
var wheel: MeshInstance3D
var sail: MeshInstance3D
var sluice: MeshInstance3D
var float_log: MeshInstance3D
var fry: MeshInstance3D
var vanes := {}
var lamps := {}
var diverter: MeshInstance3D
var repairs: MeshInstance3D
var prior_school := ""
var distance := 0.


func prepare(land, basin: Dictionary) -> void:
	for key in basin.channels:
		var curve := Curve3D.new()
		for p in basin.channels[key]:
			curve.add_point(Vector3(p.x, -.25, p.z))
		routes[key] = curve
	for bridge in basin.bridges:
		var c := Carving.new("basin_walk")
		var count := ceili(bridge.w / .45)
		var stride: float = bridge.w / count
		for i in count:
			c.slab(Vector3((i + .5) * stride - bridge.w * .5, -.064, 0.), Vector3(stride - .015, .16, bridge.d), ["936849", "966f52", "80614d"][i % 3])
		for side in [-1., 1.]:
			for i in 5:
				var foot := Vector3((i - 2) * bridge.w * .24, -.75, side * (bridge.d * .5 - .15))
				c.beam(foot, foot + Vector3.UP * 1.48, .135, OAK)
				c.beam(foot + Vector3.UP * 1.32, foot + Vector3.UP * 1.44, .15, RUSH)
		Salt.add(land, c, Vector3(bridge.x, 0., bridge.z))
	var rotor := Carving.new("flour_wheel")
	for i in 16:
		var a := i * TAU / 16.
		var v := Vector3(cos(a), sin(a), 0.)
		var w := Vector3(cos(a + TAU / 16.), sin(a + TAU / 16.), 0.)
		rotor.beam(v * 2.52 - Vector3.BACK, v * 2.52 + Vector3.BACK, .31, "986340", .31, 4)
		for face in [-.82, .82]:
			var hub: Vector3 = Vector3.BACK * face
			rotor.beam(hub + v * 2.28, hub + w * 2.28, .15, OAK)
			if i % 2 == 0:
				rotor.beam(hub, hub + v * 2.35, .11, OAK)
	var axle := Vector3(basin.wheel.x, 2., basin.wheel.z)
	wheel = Salt.add(land, rotor, axle)
	var frame := Carving.new("race")
	frame.beam(Vector3.FORWARD * 2., Vector3.BACK * 2., .29, "453532")
	for face in [-1.7, 1.7]:
		for foot in [-1.6, 1.6]:
			frame.beam(Vector3(foot, -3.4, face), Vector3(0., 0., face), .23, OAK)
	Salt.add(land, frame, axle)
	var fish := Carving.new("fry")
	for i in 17:
		var p := Vector3(sin(i * 2.4) * 1.1, .08 * sin(i), i * .21 - 1.7)
		fish.beam(p, p + Vector3.BACK * .38, .12, "ffd479", .025)
		fish.beam(p, p + Vector3.FORWARD * .18, .12, "fff2ce", .04)
	fry = Salt.add(land, fish, axle)
	fry.hide()


func place(land, site: Dictionary) -> void:
	var key: String = site.id.get_slice("_", 3)
	var c := Carving.new(key)
	var at := Vector3(site.x, 0., site.z - 1.1)
	match key:
		"comb":
			for side in [-1., 1.]:
				for z in [-.38, .38]:
					c.beam(Vector3(side, -.2, z), Vector3(side, .88, z), .12, OAK)
			for i in 4:
				c.slab(Vector3(0., .91, (i - 1.5) * .29), Vector3(2.72, .15, .28), "967055")
			for i in 5:
				var x := (i - 2.) * .28
				c.beam(Vector3(x, 1.05, -.33), Vector3(x, 1.05, .33), .082, "bf7640", .02, 6)
			c.slab(Vector3(.96, 1.08, .1), Vector3(.35, .2, .21), "495765")
			c.beam(Vector3(.96, 1.08, .1), Vector3(.82, 1.07, -.52), .064, OAK)
		"fork", "wicker", "mesh", "rake":
			_screen(land, c, key, at)
		"sail":
			var pivot := Vector3(0., 3.55, -2.)
			for side in [-1., 1.]:
				c.beam(Vector3(1.12 * side, -.35, -2.), pivot, .22, OAK, .14)
			c.beam(pivot - Vector3.BACK * .3, pivot + Vector3.BACK * .78, .28, RED)
			var fan := Carving.new("mill_canvas")
			for i in 4:
				var ray := Vector3(cos(i * PI * .5), sin(i * PI * .5), 0.)
				var across := Vector3(-ray.y, ray.x, 0.)
				fan.beam(Vector3.ZERO, ray * 2.94, .1, OAK, .052)
				for j in 6:
					var r := .63 + .37 * j
					var corner := ray * r + across * (.32 + .14 * r) - Vector3.BACK * .16
					var edge := ray * (r + .37) + across * (.32 + .14 * (r + .37)) - Vector3.BACK * .16
					fan.quad(ray * r, ray * (r + .37), edge, corner, "e5cf99" if j != 4 else RED)
					fan.beam(ray * r, corner, .026, OAK)
			sail = Salt.add(land, fan, at + pivot + Vector3.BACK * .5)
		"sluice":
			for side in [-1.52, 1.52]:
				c.slab(Vector3(side, .89, 0.), Vector3(.3, 3., .36), OAK)
			c.slab(Vector3(0., 2.18, 0.), Vector3(3.8, .34, .54), OAK)
			var shutter := Carving.new("sluice_gate")
			for n in 5:
				shutter.slab(Vector3(0., n * .29, 0.), Vector3(2.94, .27, .21), "804830")
			for x in [-1., 1.]:
				shutter.slab(Vector3(x, .57, .14), Vector3(.125, 1.5, .08), "465457")
			sluice = Salt.add(land, shutter, at)
		"trough", "bed":
			var tub := Carving.new("meal_trough")
			tub.slab(Vector3.ZERO, Vector3(1.84, .14, .78), OAK)
			for side in [-1., 1.]:
				tub.slab(Vector3(0., .19, side * .36), Vector3(1.84, .4, .08), RUSH)
				tub.slab(Vector3(side * .87, .19, 0.), Vector3(.12, .41, .74), OAK)
			if key == "bed":
				land.scatter.append(Rect2(at.x - 7.8, at.z - 2.8, 6.8, 6.8))
				float_log = Salt.add(land, tub, at + Vector3(-4.9, -.32, 0.))
				c.beam(Vector3(-2.5, -.75, 0.), Vector3(-2.5, .99, 0.), .092, OAK)
				c.rope(Vector3(-2.5, .7, 0.), Vector3(-4.03, .04, 0.), .19, .037, RUSH)
				for n in 19:
					var root := Vector3(cos(n * 2.4) * 1.63, -.15, sin(n * 2.4) * .87)
					c.beam(root, root + Vector3.UP * (.54 + .18 * sin(n)), .09, "698337", .047)
			else:
				c.slab(Vector3.UP * .38, Vector3(1.7, .75, .67), OAK)
				tub.slab(Vector3.UP * .19, Vector3(1.61, .23, .61), "eedca4")
				Salt.add(land, tub, at + Vector3.UP * .78)
		"weigh", "kiln":
			var stove := key == "kiln"
			c.beam(Vector3.DOWN * .2, Vector3.UP * .74, .92, "72685e" if stove else OAK, .94, 12)
			c.beam(Vector3.UP * .74, Vector3.UP * .89, 1., "3a3835" if stove else RUSH, .96, 12)
			if not stove:
				c.slab(Vector3(0., 1.55, -.65), Vector3(.8, .18, 1.85), OAK, 0., .6)
			for i in 3:
				var pos := Vector3(i * .47 - .47, .9, .15)
				c.beam(pos, pos + Vector3.UP * .17, .23, "c68038" if stove else "efe0af", .13, 9)
		"store", "hi", "mid", "low", "last":
			for i in 7:
				c.slab(Vector3(0., -.066, (i - 3.) * .36), Vector3(2.33, .16, .345), OAK if i % 2 else "865532")
			for side in [-.92, .92]:
				c.beam(Vector3(side, -.68, -.92), Vector3(side, 1.51, -.92), .11, OAK)
				c.beam(Vector3(side, 1.14, -.92), Vector3(side, 1.46, -.92), .125, "ffcf63")
			if key == "store":
				for n in 3:
					c.slab(Vector3((n - 1.) * .67, .46, -.61), Vector3(.63, .85, .91), RUSH)
					c.slab(Vector3((n - 1.) * .67, .49, -.61), Vector3(.12, .94, .94), OAK)
			else:
				c.beam(Vector3(-.26, .04, -.46), Vector3(.83, 1.18, -.91), .059, RUSH)
				c.slab(Vector3(-.28, .23, -.25), Vector3(.67, .39, .51), "be6535", 0., .21)
		"bait":
			for i in 13:
				var angle := i * TAU / 14.
				var rib := Vector3(0., .57 + .54 * sin(angle), .54 * cos(angle))
				c.beam(rib + Vector3.LEFT * .98, rib + Vector3.RIGHT * .98, .043, RUSH)
				var next := angle + TAU / 14.
				var end := Vector3(0., .57 + .54 * sin(next), .54 * cos(next))
				for x in [-.87, -.28, .28, .87]:
					c.beam(rib + Vector3.RIGHT * x, end + Vector3.RIGHT * x, .052, OAK)
			c.rope(Vector3(.83, .5, .42), Vector3(1.53, .1, .63), .28, .043, RUSH)
			c.beam(Vector3(1.45, .03, .63), Vector3(1.61, .16, .65), .16, RED)
		"trap":
			for side in [-.95, .95]:
				c.beam(Vector3(side, -.31, 0.), Vector3(side, 1.35, 0.), .17, OAK)
			c.beam(Vector3(-1.4, 1., 0.), Vector3(1.4, 1., 0.), .155, "465457")
			for n in 10:
				c.beam(Vector3(-.66 + .13 * n, 1., 0.), Vector3(-.55 + .13 * n, 1., 0.), .34, RUSH)
			c.rope(Vector3(0., 1., .27), Vector3(1.95, -.46, 1.22), .23, .064, RUSH)
		"basket", "millpool", "reedpool":
			for i in 9:
				c.beam(Vector3.UP * i * .084, Vector3.UP * (i * .084 + .081), .59 + .026 * i, RUSH if i % 3 else OAK, -1., 14)
			c.beam(Vector3.UP * .76, Vector3.UP * .78, .73, "367974", .73, 14)
			for i in 5:
				var p := Vector3(sin(i * 4.) * .39, .81, (i - 2) * .19)
				c.beam(p, p + Vector3.RIGHT * .24, .063, "ffcc71", .014)
		"linen":
			c.slab(Vector3.UP * .37, Vector3(1.84, .74, .94), OAK)
			c.slab(Vector3(0., 1.19, -.45), Vector3(1.84, .92, .11), "87604a")
			c.slab(Vector3(0., .86, .48), Vector3(.69, .62, .04), "438177")
			for side in [-.76, .76]:
				c.slab(Vector3(side, .43, .0), Vector3(.083, .88, 1.02), "bd925e")
				c.slab(Vector3(side, 1.2, -.45), Vector3(.083, .92, .14), "bd925e")
			for i in 3:
				var roll := Vector3((i - 1.) * .53, .88, .0)
				c.beam(roll + Vector3.FORWARD * .33, roll + Vector3.BACK * .33, .216, "f4ead4", .216, 14)
				c.beam(roll + Vector3.BACK * .33, roll + Vector3.BACK * .35, .07, OAK)
				c.beam(roll, roll + Vector3.BACK * .095, .22, "327275", .22, 14)
		"cache":
			c.slab(Vector3.UP * .39, Vector3(1.68, .78, .93), OAK)
			c.slab(Vector3.UP * .83, Vector3(1.76, .16, 1.), RUSH)
			for side in [-.61, .61]:
				c.slab(Vector3(side, .48, 0.), Vector3(.12, .94, 1.02), "465457")
			c.slab(Vector3(.0, .4, .48), Vector3(.43, .43, .04), "f3e4be", 0.)
			c.beam(Vector3(-.12, .26, .51), Vector3(.12, .54, .51), .065, RED)
		"west", "east", "snag", "split":
			for side in [-1.3, 1.3]:
				c.beam(Vector3(side, -.6, 0.), Vector3(side, 1.47, 0.), .13, OAK)
			for i in 6:
				var p := Vector3(0., .42 + i * .18, 0.)
				c.rope(p + Vector3.LEFT * 1.3, p + Vector3.RIGHT * 1.3, .32, .026, RUSH)
			for i in 11:
				var x := (i - 5.) * .235
				var h := .1 + .32 * pow(x / 1.3, 2.)
				c.beam(Vector3(x, h, 0.), Vector3(x, h + .9, 0.), .025, RUSH)
			if key != "snag":
				var index := ["west","east","split"].find(key)
				lamps[index] = []
				c.beam(Vector3(-1.3,1.35,0.), Vector3(-1.3,2.6,0.), .082, OAK)
				c.beam(Vector3(-1.91,2.55,0.), Vector3(-.69,2.55,0.), .061, OAK)
				for count in [1,2]:
					var panes := Carving.new("river lights")
					for i in count:
						var top := Vector3(-1.3+.72*(i-(count-1)*.5),2.55,0.)
						panes.beam(top,top+Vector3.DOWN*.18,.036,OAK)
						panes.beam(top+Vector3.DOWN*.18,top+Vector3.DOWN*.28,.081,OAK,.231)
						panes.beam(top+Vector3.DOWN*.28,top+Vector3.DOWN*.68,.189,"ffae34" if count==1 else "65dfff",.204,10)
						panes.beam(top+Vector3.DOWN*.68,top+Vector3.DOWN*.75,.213,OAK,.184)
					var light := Salt.add(land,panes,at)
					var glass := StandardMaterial3D.new()
					glass.vertex_color_use_as_albedo = true
					glass.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
					light.material_override = glass
					light.visible = false
					lamps[index].append(light)
				var flag := Carving.new("flow")
				flag.slab(Vector3(.4, 0., 0.), Vector3(.81, .32, .075), RED)
				var channel: String = {"west":"mill", "east":"marsh", "split":"bypass"}[key]
				vanes[channel] = Salt.add(land, flag, at + Vector3(1.3, 1.46, 0.))
		_:
			land.place(site.prop, site.x, site.z, 1., 0.)
			return
	Salt.add(land, c, at)


func _screen(land, c, key: String, at: Vector3) -> void:
	for side in [-1.5, 1.5]:
		c.beam(Vector3(side, -.52, 0.), Vector3(side, 2.05, 0.), .16, OAK)
		c.beam(Vector3(side, 1.61, 0.), Vector3(side, 1.84, 0.), .18, RUSH)
		c.beam(Vector3(side, -.27, -.95), Vector3(side, 1.22, 0.), .11, OAK)
	c.slab(Vector3.UP * 1.58, Vector3(3.4, .19, .27), "915237")
	if key == "fork":
		for i in 8:
			var z := (i - 4.) * .49
			c.slab(Vector3(0., .015, z), Vector3(2.76, .06, .5), "376870" if i % 2 else "426f71")
			for side in [-1.5, 1.5]:
				c.slab(Vector3(side, .05, z), Vector3(.35, .25, .47), "6a675a" if i % 2 else "777060")
		var comb := Carving.new("bronze_comb")
		var teeth := Carving.new("polished_teeth")
		comb.slab(Vector3.ZERO, Vector3(2.5, .19, .18), "467467")
		for i in 11:
			var x := (i - 5.) * .218
			var missing := i in [2, 5, 8]
			var row := teeth if missing else comb
			row.beam(Vector3.RIGHT * x, Vector3(x, -1.29, .19), .09, "ffdb89" if missing else "c08642", .021)
		diverter = Salt.add(land, comb, at + Vector3(0., 1.36, 0.))
		repairs = Salt.add(land, teeth, diverter.position)
		repairs.hide()
		return
	for i in 13:
		var x := (i - 6.) * .224
		if key == "mesh":
			c.rope(Vector3(x, 1.5, 0.), Vector3(x, -.18, .37), .17, .026, RUSH)
		elif key == "wicker":
			c.beam(Vector3(x, -.18, .08), Vector3(x, 1.53, 0.), .043, "ae7945")
		elif i % 4 != 1:
			c.beam(Vector3(x, 1.53, 0.), Vector3(x, .05 + .17 * sin(i), .32), .089, "c68242", .025)
	if key != "rake":
		for j in 7:
			var y := .12 + j * .206
			var z := .37 * (1.5 - y) / 1.68 if key == "mesh" else .09
			c.rope(Vector3(-1.5, y, z), Vector3(1.5, y, z), .09, .03, RUSH)


func update(state: Dictionary, delta: float) -> void:
	if not fry:
		return
	var signals: Array = state.get("lights",[])
	for index in lamps:
		for i in lamps[index].size():
			lamps[index][i].visible = index<signals.size() and signals[index]==i+1
	var route: Curve3D = routes.get(state.get("school", ""))
	fry.visible = route != null
	if state.is_empty():
		return
	if diverter:
		var refuge := int(state.get("refuge", 0))
		var angle := .86 if refuge == 1 else -.86 if refuge == 2 else 0.
		diverter.rotation.y = move_toward(diverter.rotation.y, angle, delta)
		repairs.visible = refuge > 0
		repairs.rotation.y = diverter.rotation.y
	var drive := int(state.get("drive", 0))
	wheel.rotate_z(delta * (.68 if drive == 1 else float(state.mill) * .12))
	if sail and drive == 1:
		sail.rotate_z(delta * .68)
	if sluice:
		var lift := .84 if drive == 2 and state.mill > 0 else .14
		sluice.position.y = move_toward(sluice.position.y, lift, delta)
	if float_log:
		float_log.position.y = move_toward(float_log.position.y, -.38 + .013 * float(state.marsh), delta)
		float_log.rotation.z = .024 * sin(Time.get_ticks_msec() * .0028)
	for key in vanes:
		vanes[key].rotation.z = (float(state[key]) / 10. - .5) * PI * .8
	if route:
		var offset := float(state.fraction) * route.get_baked_length()
		if prior_school != state.school or offset < distance or offset - distance > 4.:
			distance = offset
		else:
			distance = lerpf(distance, offset, 1. - exp(-delta * 14.))
		prior_school = state.school
		fry.position = route.sample_baked(distance)
		var heading := route.sample_baked(distance + .5) - route.sample_baked(distance - .5)
		fry.rotation.y = atan2(heading.x, heading.z)

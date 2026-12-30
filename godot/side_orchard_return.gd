extends "res://job_props.gd"

const IRON := "40383f"
const COPPER := "ac5831"
const CREAM := "f3d8ae"
var props := {}
var grates := {}
var hearths := {}
var gauges := {}
var pip := {}
var cups := {}
var hot_vents := {}
var kilns := {}


func _hatchling() -> Carving:
	var c := Carving.new("Pip")
	c.crag(Vector3(0,.031,0),Vector3(.244,.465,.261),[COPPER,"da6636"],10,.87)
	c.crag(Vector3(0,.384,.073),Vector3(.298,.364,.25),["c4512a","dc6d34"],11,.74)
	for x in [-1.,1.]:
		c.beam(Vector3(x*.149,.22,0),Vector3(x*.231,.132,.311),.079,COPPER,.051)
		c.beam(Vector3(x*.155,.128,.01),Vector3(x*.14,.06,.234),.091,IRON)
		c.beam(Vector3(x*.128,.622,0),Vector3(x*.198,.848,-.074),.078,CREAM,.008)
		c.beam(Vector3(x*.101,.563,.203),Vector3(x*.101,.563,.27),.043,IRON)
		c.beam(Vector3(x*.104,.578,.269),Vector3(x*.104,.578,.28),.016,"ffdf7c")
	c.beam(Vector3(.06,.176,-.113),Vector3(.39,.086,-.427),.111,COPPER,.021)
	return c


func _windbreak(c: Carving, p: MeshInstance3D, id: String, mat: Material) -> void:
	var copper := id in ["side_cinder_wool", "side_cinder_hood"]
	var metal := COPPER if copper else "708697"
	var tall := id in ["side_cinder_hood", "side_cinder_plate"]
	var height := 1.64 if tall else .98
	c.beam(Vector3.DOWN * .18, Vector3.UP * .23, .89, "695548", .75, 10)
	c.beam(Vector3.UP * .23, Vector3.UP * height, .6, IRON, .48, 10)
	for h in [.26, height - .1]:
		c.beam(Vector3.UP * h, Vector3.UP * (h + .1), .64, metal, .64, 10)
	for side in [-1., 1.]:
		c.slab(Vector3(side * .49, .63, .47), Vector3(.4, .67, .07), metal, -.62 * side)
		c.beam(Vector3(side * .55, .31, .33), Vector3(side * .55, .96, .33), .047, CREAM)
	var cap := Vector3.UP * height
	c.beam(cap, cap + Vector3.UP * .4, .69, metal, .23, 10)
	c.beam(cap + Vector3.UP * .4, cap + Vector3.UP * .61, .2, IRON, .25, 10)
	var coal := Carving.new("live_coal")
	coal.slab(Vector3(0., .63, .54), Vector3(.51, .43, .06), "f6591e")
	for x in [-.18, 0., .18]:
		c.slab(Vector3(x, .63, .59), Vector3(.03, .53, .055), IRON)
		coal.beam(cap + Vector3(x, .61, 0.), cap + Vector3(x * .6, .94 + x, 0.), .106, "ffba39", .01)
	hot_vents[id] = _part(p, coal, mat)
	hot_vents[id].hide()


func _stove(c: Carving, p: MeshInstance3D, id: String, mat: Material) -> void:
	for side in [-.48, .48]:
		c.beam(Vector3(side, 0., -.32), Vector3(side, .53, .29), .082, IRON)
		c.beam(Vector3(side, 0., .32), Vector3(side, .53, -.29), .082, IRON)
	c.beam(Vector3.UP * .32, Vector3.UP * .61, .41, COPPER, .65, 12)
	c.beam(Vector3.UP * .61, Vector3.UP * .66, .59, "ff6423", .59, 12)
	for i in 7:
		var pos := Vector3(cos(i * 2.4), 0., sin(i * 2.4)) * .32 + Vector3.UP * .65
		c.beam(pos, pos + Vector3(.035, .25 + .12 * cos(i), .04), .131, "ffb83f", .018)
	var stove := Carving.new("Kiln")
	for row in 5:
		for brick in 12:
			if brick in [11, 0, 1] and row in [1, 2, 3]:
				continue
			var angle := (brick + .26 * (row % 2)) * TAU / 12.
			var disc := Vector3(sin(angle), 0., cos(angle))
			stove.slab(disc * .78 + Vector3.UP * (.15 + .3 * row), Vector3(.39, .286, .279), "964936" if (row + brick) % 3 else "804333", angle)
	stove.beam(Vector3.UP * 1.5, Vector3.UP * 1.99, .94, IRON, .33, 12)
	stove.beam(Vector3.UP * 1.99, Vector3.UP * 2.46, .31, COPPER, .29, 12)
	kilns[id] = _part(p, stove, mat)


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	props[id] = p
	var c := Carving.new(id)
	if id in ["side_cinder_market", "side_cinder_baths"]:
		_stove(c, p, id, mat)
	elif id.begins_with("side_cinder_"):
		_windbreak(c, p, id, mat)
	elif id in ["side_cup_baths","side_cup_market"]:
		var i := 1 if id=="side_cup_baths" else 2
		hearths[i] = p
		c.beam(Vector3.ZERO,Vector3.UP*.464,.572,"673932",.57,12)
		c.beam(Vector3.UP*.464,Vector3.UP*.504,.639,CREAM,.639,12)
		var cup := Carving.new("Pip’s first cup")
		cup.beam(Vector3.ZERO,Vector3.UP*.234,.115,"9fd3c6",.16,10)
		cup.beam(Vector3.UP*.234,Vector3.UP*.241,.137,COPPER,.137,10)
		for x in [-.18,.18]:
			cup.beam(Vector3(x,.022,0),Vector3(x,.196,0),.037,CREAM)
		cups[i] = _part(p,cup,mat)
		cups[i].position = Vector3(0,.505,.276)
		pip[i] = _part(p,_hatchling(),mat)
		pip[i].position = Vector3(0,.508,-.116)
	elif id in ["side_shell_west","side_shell_east"]:
		var i := 1 if id=="side_shell_west" else 2
		c.slab(Vector3.UP*.085,Vector3(2.9,.151,2.9),IRON)
		var grate := Carving.new("cooling grate")
		for j in 12:
			grate.slab(Vector3((j-5.5)*.229,.172,0),Vector3(.107,.055,2.64),"6fc8d4")
		grates[i] = _part(p,grate,mat)
	elif id=="side_shell_gate":
		for z in [-1.51,1.51]:
			c.beam(Vector3(0,0,z),Vector3(0,2.8,z),.159,IRON)
		c.beam(Vector3(0,2.7,-1.7),Vector3(0,2.7,1.7),.156,COPPER)
	elif id in ["side_cup_chart","side_cup_kiln","side_cup_test"]:
		c.beam(Vector3.ZERO,Vector3.UP*1.05,.61,COPPER,.438,9)
		c.beam(Vector3.UP*1.05,Vector3.UP*1.071,.365,IRON,.365,9)
		if id=="side_cup_chart":
			c.slab(Vector3.UP*1.093,Vector3(.726,.034,.528),CREAM)
		if id=="side_cup_kiln":
			for i in 8:
				var band := Carving.new("colour band")
				band.slab(Vector3(0,.145+i*.1,.61-i*.016),Vector3(.42,.069,.082),"ffc46d")
				gauges[i] = _part(p,band,mat)
	elif id in ["side_cup_hot","side_cup_cold"]:
		c.beam(Vector3.ZERO,Vector3.UP*.692,.545,IRON,.644,12)
		c.beam(Vector3.UP*.692,Vector3.UP*.706,.575,"fe6819" if id=="side_cup_hot" else "92dfec",.575,12)
	else:
		for i in 6:
			c.crag(Vector3(cos(i)*.441,0,sin(i)*.394),Vector3(.34,.57+.218*sin(i),.311),[COPPER if id=="side_cup_shale" else CREAM],7,.63)
	_commit(p,c,mat)


func refresh(v: Dictionary) -> void:
	for id: String in props:
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	var route: Dictionary = v.get("side_cinder", {})
	for id: String in kilns:
		var home := 1 if id == "side_cinder_baths" else 2
		props[id].visible = int(route.get("cold", 0)) == home and int(route.get("fire", 0)) > 0
		kilns[id].visible = int(route.get("fire", 0)) == 2
	var carrying := int(v.get("side_eaves", {}).get("leg", 0))
	for id: String in hot_vents:
		var lane := 1 if id in ["side_cinder_wool", "side_cinder_hood"] else 2
		var bit := 1 if id in ["side_cinder_hood", "side_cinder_plate"] else 2
		props[id].visible = lane == int(route.get("cold", 0)) or (bit == 1 and lane == carrying)
		hot_vents[id].visible = int(route.get("fire", 0)) == 2 or (int(route.get("wards", 0)) & bit) != 0
	var a: Dictionary = v.get("side_cup",{})
	var h: Dictionary = v.get("side_shell",{})
	for i in grates:
		grates[i].visible = h.get("last",0)!=i
	for i in hearths:
		hearths[i].visible = a.get("route",0)==i
		cups[i].visible = a.get("poured",false)
		pip[i].visible = a.get("visitor",false)
	for i in gauges:
		gauges[i].visible = i<a.get("bands",0)
	if "side_shell_plate" in props:
		props.side_shell_plate.visible = h.get("defeated",false) and not h.get("trophy",false)

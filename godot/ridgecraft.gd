extends "res://job_props.gd"

const OAK := "834928"
const BARK := "543127"
const STEEL := "474659"
const BRASS := "d6924a"
const HEMP := "c2a06f"
const COAL := "272136"
const STONE := ["4a4855", "655e60", "716871", "625a61"]

var sites := {}
var drums := {}
var ladders := {}
var streamers := {}
var fires := {}
var timber: MeshInstance3D


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	if not (id.begins_with("utility_capstan_") or id.begins_with("utility_beacon_")):
		return
	var prop := _site(site)
	sites[id] = prop
	var c := Carving.new(id)
	if id.begins_with("utility_beacon_"):
		_basket(id, c, prop, mat)
	elif id == "utility_capstan_shed":
		_forge(c)
	elif id == "utility_capstan_skid":
		_timber(c)
	else:
		_drum(id, c, prop, mat)
		if id == "utility_capstan_saddle":
			var logs := Carving.new(id)
			_timber(logs)
			timber = _part(prop, logs, mat)
			timber.position = Vector3(0, 0, .95)
	_commit(prop, c, mat)
	prop.visible = false


func _drum(id: String, c: Carving, prop: MeshInstance3D, mat: Material) -> void:
	var ladder := Carving.new(id)
	for side in [-1., 1.]:
		var a := Vector3(.72 * side, .04, -.37)
		c.beam(a, a + Vector3.UP * 1.47, .135, OAK, .11, 8)
		c.beam(a + Vector3.BACK, a + Vector3.UP * .88, .1, BARK)
		c.slab(a + Vector3(0, .05, .49), Vector3(.38, .16, 1.47), OAK)
		c.slab(a + Vector3.UP * 1.46, Vector3(.25, .127, .29), BRASS)
		ladder.beam(Vector3(.412 * side, .11, .82), Vector3(.412 * side, 1.65, -.63), .052, STEEL)
		for i in 7:
			ladder.arch(Vector3(.412 * side, .13 + i * .23, .81 - i * .217), .064, .031, .052, [BRASS, STEEL], 9, TAU)
	for i in 7:
		ladder.slab(Vector3(0, .13 + i * .23, .81 - i * .217), Vector3(.85, .093, .098), HEMP)
	ladders[id] = _part(prop, ladder, mat)
	var shaft := Carving.new(id)
	shaft.beam(Vector3.LEFT, Vector3.RIGHT, .109, STEEL)
	shaft.beam(Vector3.LEFT * .617, Vector3.RIGHT * .617, .305, OAK, .305, 12)
	for side in [-1., 1.]:
		for i in 5:
			var start := Vector3(side * (.064 + .103 * i), 0, 0)
			shaft.beam(start, start + Vector3.RIGHT * side * .065, .326, STEEL)
		shaft.beam(Vector3.RIGHT * .54 * side, Vector3.RIGHT * .6 * side, .39, BRASS)
		shaft.beam(Vector3(.17 * side, 0, 0), Vector3(.36 * side, 0, 0), .339, "ac3c29" if side < 0 else "3c91bd")
		shaft.beam(Vector3(.92 * side, -.48, 0), Vector3(.92 * side, .48, 0), .057, HEMP)
	var roller := _part(prop, shaft, mat)
	roller.position = Vector3(0, 1.13, -.37)
	drums[id] = roller


func _timber(c: Carving) -> void:
	for side in [-1., 1.]:
		c.slab(Vector3(side * .49, .099, 0), Vector3(.21, .193, 1.37), OAK)
		c.rope(Vector3(side * .49, .13, -.63), Vector3(side * .49, .96, 0), .064, .042, HEMP)
		c.rope(Vector3(side * .49, .96, 0), Vector3(side * .49, .13, .63), .064, .042, HEMP)
	for z in [-.33, 0., .33, -.155, .155]:
		var y := .36 if absf(z) != .155 else .651
		c.beam(Vector3(-1., y, z), Vector3(.94, y, z), .168, BARK)
		c.beam(Vector3(.93, y, z), Vector3(.96, y, z), .142, HEMP)


func _forge(c: Carving) -> void:
	c.crag(Vector3(-.32, 0, -.34), Vector3(.64, 1.28, .56), STONE)
	c.slab(Vector3(0, .367, .16), Vector3(2.1, .15, .29), BARK, .32, .21)
	c.beam(Vector3(.47, 0, .38), Vector3(.47, .69, .38), .31, OAK)
	c.slab(Vector3(.47, .81, .38), Vector3(.38, .31, .28), STEEL)
	c.slab(Vector3(.47, .98, .38), Vector3(.82, .158, .34), STEEL)
	c.slab(Vector3(.47, 1.1, .38), Vector3(.39, .069, .19), BRASS)
	for i in 3:
		c.slab(Vector3(.34 + i * .13, 1.15, .38), Vector3(.073, .088, .19), BRASS)


func _basket(id: String, c: Carving, prop: MeshInstance3D, mat: Material) -> void:
	for i in 9:
		var arm := Vector3.RIGHT.rotated(Vector3.UP, i * TAU / 9.)
		c.crag(arm * .43, Vector3(.26, .31, .26), STONE)
		c.beam(arm * .21 + Vector3.UP * .88, arm * .49 + Vector3.UP * 1.33, .033, STEEL)
		if i % 3 == 0:
			c.beam(arm * .48, Vector3.UP * 1.06, .07, STEEL)
	c.beam(Vector3.UP * .82, Vector3.UP * .92, .25, STEEL, .29, 9)
	c.beam(Vector3.UP * 1.24, Vector3.UP * 1.34, .48, BRASS, .51, 9)
	c.beam(Vector3.UP * 1.34, Vector3.UP * 1.35, .45, COAL, .45, 9)
	for offset in [-.18, 0., .18]:
		c.beam(Vector3(-.241, 1.39, offset), Vector3(.253, 1.42, offset), .078, BARK)
	if id in ["utility_beacon_walk", "utility_beacon_moor", "utility_beacon_descent", "utility_beacon_west", "utility_beacon_east"]:
		c.beam(Vector3(-.62, 0, -.38), Vector3(-.62, 2.36, -.38), .052, OAK)
		var cloth := Carving.new(id)
		cloth.slab(Vector3(.33, 0, 0), Vector3(.66, .21, .037), "cd592b")
		cloth.slab(Vector3(.56, 0, 0), Vector3(.08, .217, .041), "f1c77b")
		var flag := _part(prop, cloth, mat)
		flag.position = Vector3(-.62, 2.16, -.38)
		streamers[id] = flag
	var glow := Carving.new(id)
	for side in [-1., 1.]:
		glow.beam(Vector3(.14 * side, 1.41, 0), Vector3(.26 * side, 1.82, 0), .152, "ee5921", .005)
	glow.beam(Vector3(0, 1.43, .04), Vector3(-.067, 2.03, .01), .221, "ff9434", .003)
	glow.beam(Vector3(0, 1.41, .16), Vector3(.059, 1.82, .14), .131, "ffe893", .003)
	fires[id] = _part(prop, glow, mat)


func sync(values: Dictionary) -> void:
	if timber:
		timber.visible = int(values.get("utility_capstan_saddle", 0)) == 5
	for id in sites:
		sites[id].visible = id in values
		var state := int(values.get(id, 0))
		if id in drums:
			ladders[id].visible = state == 11
			var winding := maxi(0, state - 20)
			drums[id].rotation.x = (floori(winding / 4.) + winding % 4) * PI / 6.
		if id in streamers:
			streamers[id].rotation.y = [0., PI, -PI / 2.][maxi(0, state - 1) % 3]
		if id in fires:
			fires[id].visible = state >= 4 and state != 10

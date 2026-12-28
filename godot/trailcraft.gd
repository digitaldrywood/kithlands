extends "res://job_props.gd"

const PINE := "935c37"
const TIMBER := "5e3828"
const STRAW := "cc9750"
const FUR := "844329"
const ANTLER := "e1bf89"
const HOOF := "312029"
const WOOL := "4384c9"
const ICE := ["91b8c9", "78aab5", "c4dfdb", "bfd6ea"]
const BRASS := "d99b4e"
const ROPE := "bb9862"

var sites := {}
var paths := {}
var ferries := {}
var signs := {}


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	if not (id.begins_with("utility_stag_") or id.begins_with("utility_ballad_") or id.begins_with("utility_floe_")):
		return
	var prop := _site(site)
	sites[id] = prop
	var c := Carving.new(id)
	if id.begins_with("utility_stag_"):
		_orchard(c, prop, mat, id)
	elif id.begins_with("utility_floe_"):
		_ice(c, prop, mat, id)
	else:
		_music(c, prop, mat, id)
	_commit(prop, c, mat)
	prop.visible = false


func _hart(c: Carving) -> void:
	var chest := Vector3(.397, 1.04, 0)
	var poll := Vector3(.815, 1.63, .04)
	c.beam(Vector3(-.53, 1.033, 0), chest, .269, FUR, .324, 12)
	c.beam(chest, poll, .239, FUR, .142, 10)
	c.beam(chest + Vector3(.18, -.12, 0), poll + Vector3(.075, -.07, 0), .107, "b57843", .072)
	c.beam(poll, Vector3(1.171, 1.447, .143), .158, FUR, .093, 10)
	c.beam(Vector3(1.148, 1.459, .139), Vector3(1.201, 1.437, .15), .09, HOOF, .071)
	c.beam(Vector3(-.46, 1.143, 0), Vector3(-.73, 1.064, 0), .085, ANTLER, .037)
	for side: float in [-1., 1.]:
		var eye := poll + Vector3(.118, .025, .037 + .124 * side)
		c.beam(eye, eye + Vector3(.005, .017, .013 * side), .023, HOOF)
		c.beam(poll, poll + Vector3(-.17, .12, .27 * side), .077, FUR, .01)
		var crown := poll + Vector3(-.071, .32, .24 * side)
		c.beam(poll, crown, .044, ANTLER, .025)
		c.beam(crown, crown + Vector3(-.331, .23, .044 * side), .031, ANTLER, .006)
		for i in 3:
			var fork := crown + Vector3(-i * .107, i * .074, i * .014 * side)
			c.beam(fork, fork + Vector3(.077, .171, .051 * side), .024, ANTLER, .003)
		var hock := Vector3(-.556, .49, .16 * side)
		var hoof := Vector3(-.536 + side * .106, .113, .16 * side)
		c.beam(Vector3(-.411, 1.07, .102 * side), Vector3(-.266, .72, .147 * side), .202, FUR, .125)
		c.beam(Vector3(-.266, .72, .147 * side), hock, .115, FUR, .05)
		c.beam(hock, hoof, .048, FUR, .032)
		c.beam(hoof, hoof + Vector3(.04, -.091, 0), .04, HOOF, .056)
		var knee := Vector3(.412, .51, .14 * side)
		var toe := Vector3(.366 + .152 * side, .211 if side > 0 else .1, .14 * side)
		c.beam(chest + Vector3(-.067, 0, .115 * side), knee, .131, FUR, .055)
		c.beam(knee, toe, .053, FUR, .032)
		c.beam(toe, toe + Vector3(.041, -.089, 0), .042, HOOF, .055)
		if side > 0:
			c.beam(toe, toe.lerp(knee, .32), .064, WOOL)
			c.rope(toe, Vector3(.909, .035, .56), .071, .023, WOOL)


func _orchard(c: Carving, prop: MeshInstance3D, mat: Material, id: String) -> void:
	match id:
		"utility_stag_hart":
			_hart(c)
		"utility_stag_west", "utility_stag_east":
			for i in 15:
				var stem := Vector3(i * .105 - .73, 0, 0)
				c.beam(stem, stem + Vector3(.064 * sin(i), .96 + .17 * cos(i), 0), .06, "6b6b37", .045)
			for y in [.23, .69]:
				c.slab(Vector3(0, y, .059), Vector3(1.72, .104, .084), PINE)
		"utility_stag_gate", "utility_stag_burrs":
			for side in [-1., 1.]:
				c.beam(Vector3(.731 * side, 0, 0), Vector3(.731 * side, 1.31, 0), .074, TIMBER)
			for y in [.29, .69, 1.]:
				c.slab(Vector3(0, y, 0), Vector3(1.72, .126, .071), PINE)
			c.rope(Vector3(-.72, 1.23, 0), Vector3(.66, 1.02, .11), .237, .031, WOOL)
		"utility_stag_salt":
			c.crag(Vector3(-.44, 0, -.36), Vector3(.35, .53, .27), ["eedfd6", "ae9083", "cabcac"])
			for i in 4:
				var pad := Vector3(-.19 if i % 2 else .19, .045, .61 - .315 * i)
				for offset in [-.041, .041]:
					c.slab(pad + Vector3(offset, 0, 0), Vector3(.063, .054, .139), TIMBER)
			c.slab(Vector3(.23, .08, -.051), Vector3(.14, .051, .26), WOOL, .42)
		_:
			c.beam(Vector3(-.46, 0, 0), Vector3(-.46, 1.01, 0), .065, TIMBER)
			c.beam(Vector3(-.46, .69, 0), Vector3(-.158, 1.01, 0), .052, PINE)
			var prints := Carving.new(id)
			for i in 3:
				var paw := Vector3(.116 + .124 * (i % 2), .061, .57 - .436 * i)
				prints.beam(paw, paw + Vector3.UP * .039, .119, TIMBER)
				for j in 3:
					var toe := paw + Vector3(.104 * (j - 1), 0, -.144)
					prints.beam(toe, toe + Vector3.UP * .031, .045, TIMBER)
			signs[id] = _part(prop, prints, mat)


func _ice(c: Carving, prop: MeshInstance3D, mat: Material, id: String) -> void:
	if id in ["utility_floe_east", "utility_floe_west"]:
		for i in 3:
			c.crag(Vector3(0, 0, .62 * (i - 1)), Vector3(.96, .161, .352), ICE, 8, .98)
		var stripe := Carving.new(id)
		stripe.slab(Vector3(0, .196, 0), Vector3(1.54, .039, .092), "317ae1")
		for side in [-1., 1.]:
			stripe.slab(Vector3(0, .196, .091 * side), Vector3(1.37, .033, .052), "57dbfa")
		paths[id] = _part(prop, stripe, mat)
		return
	c.crag(Vector3.ZERO, Vector3(.99, .154, .86), ICE, 9, .97)
	if id in ["utility_floe_sled", "utility_floe_shed"]:
		for side in [-1., 1.]:
			c.slab(Vector3(0, .236, .312 * side), Vector3(1.96, .178, .084), TIMBER)
			c.slab(Vector3(0, .391, .16 * side), Vector3(1.71, .143, .306), PINE)
			for i in 7:
				var ring := Vector3(.36 * side, .466 + i * .086, 0)
				c.beam(ring, ring + Vector3.UP * .078, .332 - i * i * .005, STRAW, .324 - i * i * .005, 11)
			c.slab(Vector3(.36 * side, .552, .341), Vector3(.157, .107, .046), HOOF)
			c.rope(Vector3(.92, .28, .312 * side), Vector3(1.45, .083, 0), .052, .023, ROPE)
	else:
		c.beam(Vector3(-.641, .09, 0), Vector3(-.67, 1.13, 0), .034, PINE)
		c.slab(Vector3(-.563, .98, 0), Vector3(.26, .162, .038), WOOL)
		var split := Carving.new(id)
		var start := Vector3(-.14, .187, -.58)
		for i in 4:
			var end := Vector3(.162 if i % 2 == 0 else -.084, .187, -.296 + i * .271)
			split.beam(start, end, .027, "305976")
			start = end
		signs[id] = _part(prop, split, mat)


func _music(c: Carving, prop: MeshInstance3D, mat: Material, id: String) -> void:
	for side in [-1., 1.]:
		c.beam(Vector3(side * .54, 0, -.47), Vector3(side * .54, 1.21, -.47), .099, TIMBER)
		c.beam(Vector3(side * .54, .86, -.47), Vector3(side * .54, .993, -.47), .113, ROPE)
	for i in 5:
		c.slab(Vector3(0, .139, .224 * i - .413), Vector3(1.39, .132, .207), PINE)
	if id == "utility_ballad_buoy":
		c.beam(Vector3(0, .233, 0), Vector3(0, .662, 0), .346, "bc4826", .212)
		c.beam(Vector3(0, .46, 0), Vector3(0, .551, 0), .302, ANTLER, .272)
	else:
		c.slab(Vector3(0, .483, -.261), Vector3(.84, .584, .287), TIMBER)
	for i in 3:
		var length := .986 - i * .173
		var base := Vector3((i - 1) * .205, .661, -.22)
		c.beam(base, base + Vector3.UP * length, .078, BRASS)
		c.beam(base + Vector3.UP * (length - .132), base + Vector3.UP * length, .077, STRAW, .113)
		c.beam(base + Vector3.UP * length, base + Vector3.UP * (length + .008), .087, HOOF)
	if id.begins_with("utility_ballad_delta_") or id in ["utility_ballad_cove", "utility_ballad_arbour", "utility_ballad_pier"]:
		var boat := Carving.new(id)
		boat.slab(Vector3(0, .129, 1.15), Vector3(1.84, .144, .614), TIMBER)
		for side in [-1., 1.]:
			boat.slab(Vector3(0, .314, 1.15 + .331 * side), Vector3(1.89, .397, .093), PINE)
			boat.slab(Vector3(.531 * side, .362, 1.15), Vector3(.168, .079, .694), STRAW)
			for end in [-1., 1.]:
				boat.slab(Vector3(1.16 * end, .362, 1.15 + .163 * side), Vector3(.642, .457, .094), PINE, .572 * side * end)
		boat.slab(Vector3(0, .578, 1.15), Vector3(2.19, .071, .085), ROPE, .35)
		var delta := id.begins_with("utility_ballad_delta_")
		if delta:
			boat.beam(Vector3(-.61, .2, 1.15), Vector3(-.61, 1.93, 1.15), .048, TIMBER)
			boat.slab(Vector3(-.19, 1.53, 1.15), Vector3(.78, .55, .043), "c55937")
			boat.beam(Vector3(.84, .47, 1.15), Vector3(.84, .84, 1.15), .128, "ffbb56")
			boat.beam(Vector3(.84, .84, 1.15), Vector3(.84, .96, 1.15), .176, BRASS, .055)
			boat.rope(Vector3(-1.04, .49, 1.06), Vector3(-.54, prop.position.y + 1.08, -2.12), .19, .021, ROPE)
		ferries[id] = _part(prop, boat, mat)
		if delta:
			ferries[id].position = Vector3(0., -.4 - prop.position.y, 1.65)


func sync(values: Dictionary) -> void:
	for id in sites:
		sites[id].visible = id in values
		var state := int(values.get(id, 0))
		if id in paths:
			paths[id].visible = state >= 11
			paths[id].position.z = .62 * (state - 12)
		if id in signs:
			signs[id].visible = state == 3 or state > 10
		if id in ferries:
			var answering: bool = state == 9 and id.begins_with("utility_ballad_delta_")
			ferries[id].visible = state >= 11 or answering
			if id.begins_with("utility_ballad_delta_"):
				ferries[id].position.z = 2.37 if answering else 1.65

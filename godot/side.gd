extends "res://job_props.gd"

const OAK := "79482e"
const PINE := "bc8052"
const BRASS := "f0b756"
const LINE := "c3a875"
const IRON := "413b3b"
const NETS := ["side_shirts_west", "side_shirts_middle", "side_shirts_east"]
const Orchard := preload("res://side_orchard.gd")
const Garden := preload("res://side_garden.gd")
const Lodge := preload("res://side_lodge.gd")
const Pines := preload("res://side_pines.gd")
var pines := Pines.new()
const Tide := preload("res://side_tide.gd")
var tide := Tide.new()
var lodge := Lodge.new()
var garden := Garden.new()
var orchard := Orchard.new()
var props := {}
var shirts := {}
var sacks: Array[MeshInstance3D] = []
var wheel: MeshInstance3D
var rim: MeshInstance3D


func _init() -> void:
	visible = false
	add_child(orchard)
	add_child(garden)
	add_child(lodge)
	add_child(tide)
	add_child(pines)


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	if id.begins_with("side_spool_") or id.begins_with("side_pins_"):
		pines.ground = ground
		pines.place(site, mat)
		bounds[id] = pines.bounds[id]
		return
	if id.begins_with("side_beat_") or id.begins_with("side_pearl_"):
		tide.ground = ground
		tide.place(site, mat)
		bounds[id] = tide.bounds[id]
		return
	if id.begins_with("side_ramp_") or id.begins_with("side_tin_"):
		lodge.ground = ground
		lodge.place(site, mat)
		bounds[id] = lodge.bounds[id]
		return
	if id.begins_with("side_bowls_") or id.begins_with("side_wasps_"):
		garden.ground = ground
		garden.place(site, mat)
		bounds[id] = garden.bounds[id]
		return
	if id.begins_with("side_glass_") or id.begins_with("side_newts_"):
		orchard.ground = ground
		orchard.place(site, mat)
		bounds[id] = orchard.bounds[id]
		return
	var prop := _site(site)
	var c := Carving.new(id)
	if id in NETS:
		_net(prop, c, mat, NETS.find(id))
	elif id == "side_shirts_road":
		c.beam(Vector3.ZERO, Vector3.UP * 1.24, .095, OAK)
		c.slab(Vector3.UP * 1.05, Vector3(1.04, .31, .093), PINE)
		for i in 3:
			c.beam(Vector3((i-1)*.18, .95, .053), Vector3((i-1)*.18, 1.15, .053), .022, IRON)
	elif id == "side_sieve_grate":
		for i in 7:
			c.slab(Vector3((i-3)*.17, .31, 0), Vector3(.088, .62, .15), OAK)
		c.slab(Vector3.UP * .5, Vector3(1.46, .11, .22), IRON)
		var sieve := Carving.new("willow hoop")
		for i in 16:
			var a := Vector3.RIGHT.rotated(Vector3.UP, i*PI/8) * .4
			var b := Vector3.RIGHT.rotated(Vector3.UP, (i+1)*PI/8) * .4
			sieve.beam(a, b, .049, BRASS)
			if i < 8:
				sieve.beam(a, -a, .015, LINE)
		sieve.beam(Vector3.RIGHT*.36, Vector3.RIGHT*.86, .047, OAK)
		rim = _part(prop, sieve, mat)
		rim.position.y = .68
	elif id == "side_sieve_wheel":
		_wheel(prop, c, mat)
	elif id == "side_sieve_bench":
		for x in [-.84, .84]:
			c.slab(Vector3(x, .39, 0), Vector3(.13, .78, .66), OAK)
		c.slab(Vector3.UP * .8, Vector3(2.1, .09, .8), PINE)
		for i in 3:
			var sack := Carving.new("meal")
			sack.beam(Vector3.ZERO, Vector3.UP*.47, .23, ["dfb54c","a75d4e","dacdaf"][i], .16, 10)
			sack.beam(Vector3.UP*.47, Vector3.UP*.52, .18, LINE, .18, 10)
			sack.beam(Vector3.UP*.52, Vector3.UP*.55, .155, "fff1b6", .155, 10)
			var bag := _part(prop, sack, mat)
			bag.position = Vector3((i-1)*.59, .85, 0)
			sacks.append(bag)
	else:
		prop.queue_free()
		return
	_commit(prop, c, mat)
	props[id] = prop


func _net(prop: Node3D, c: Carving, mat: Material, index: int) -> void:
	for x in [-1., 1.]:
		c.beam(Vector3(x, 0, 0), Vector3(x, 2.24, 0), .072, OAK)
		for i in 3:
			var knot := Vector3(x, 1.32 + .4*i, 0)
			c.beam(knot, knot+Vector3.UP*.06, .09, BRASS)
	for i in 9:
		var d := i*.25
		c.rope(Vector3(d-1, 2.12, 0), Vector3(d-1, .52, .12), .02, .012, LINE)
		c.rope(Vector3(-1, .52+i*.2, .12), Vector3(1, .52+i*.2, .12), .11, .012, LINE)
	var cloth := Carving.new("linen")
	var dye: String = ["a6c7ce", "de9c70", "ebdbaf"][index]
	cloth.beam(Vector3(-1, 0, 0), Vector3(1, 0, 0), .024, LINE)
	cloth.slab(Vector3(0, -.39, .19), Vector3(.52, .78, .12), dye)
	cloth.slab(Vector3(0, -.06, .19), Vector3(.24, .106, .16), OAK)
	for signum in [-1., 1.]:
		cloth.slab(Vector3(.41*signum, -.22, .19), Vector3(.18, .52, .116), dye, 0, .76*signum)
		cloth.slab(Vector3(.16*signum, -.41, .19), Vector3(.027, .7, .14), LINE)
	var shirt := _part(prop, cloth, mat)
	shirt.position.y = 2.12
	shirts[index] = shirt


func _wheel(prop: Node3D, c: Carving, mat: Material) -> void:
	for z in [-.42, .42]:
		c.slab(Vector3(0, .55, z), Vector3(.16, 1.1, .15), OAK)
	c.beam(Vector3(0, 1.1, -.56), Vector3(0, 1.1, .56), .135, IRON)
	var paddles := Carving.new("sluice paddles")
	for i in 12:
		var angle := TAU*i/12.
		var a := Vector3.UP.rotated(Vector3.BACK, angle)
		var b := Vector3.UP.rotated(Vector3.BACK, angle+TAU/12.)
		paddles.beam(Vector3.ZERO, a*.93, .05, OAK)
		paddles.slab(a*.91, Vector3(.31,.087,.64), PINE, 0, angle)
		for z in [-.23, .23]:
			var offset: Vector3 = Vector3.BACK*z
			paddles.beam(a*.79+offset, b*.79+offset, .06, IRON)
	wheel = _part(prop, paddles, mat)
	wheel.position.y = 1.1


func refresh(v: Dictionary, still: bool) -> void:
	visible = not v.is_empty()
	if not visible:
		return
	pines.refresh(v)
	tide.refresh(v,still)
	lodge.refresh(v)
	orchard.refresh(v)
	garden.refresh(v,still)
	for id: String in props:
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	var net: Dictionary = v.get("side_shirts", {})
	var heights: Array = net.get("heights", [])
	for i in shirts:
		var height := int(heights[i]) if i < heights.size() else 0
		shirts[i].visible = height > 0
		shirts[i].position.y = 1.32 + .4 * (height-1)
	var mill: Dictionary = v.get("side_sieve", {})
	for i in sacks.size():
		sacks[i].visible = i >= int(mill.get("sorted", 0))
	if wheel:
		wheel.rotation.z = 0. if still else Time.get_ticks_msec()*.00047
	if rim:
		rim.visible = not mill.get("caught", false)
		var travel := float(mill.get("travel", 0)) if mill.get("left", 0.) > 0 else 0.
		var grate: Node3D = props.side_sieve_grate
		var end: Node3D = props.get("side_sieve_wheel", grate)
		rim.position = (end.position-grate.position)*travel + Vector3.UP*.68

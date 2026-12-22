extends Node3D

const Ewe := preload("res://pasture_ewe.gd")
const Carving := preload("res://wild_carving.gd")
const LANES := [-.47, .31, 1.08, -1.19]
const START_DELAY := [.86, .1, .65, 1.18]
const FIRST_DRINK := 2.86
var _stage := 0
var _clock := 0.
var _approach_start: Array[float] = [0., 0.]
var _flock: Array[Node3D] = []
var _water: MeshInstance3D
var _wool: MeshInstance3D
var _material: Material


func refresh(quests: Array) -> void:
	var stage := 0
	for row in quests:
		if row.get("done", false):
			match row.id:
				"waterline":
					stage = maxi(stage, 1)
				"drovers":
					stage = maxi(stage, 2)
				"levy":
					stage = 3
	if stage == _stage:
		return
	for pair in _approach_start.size():
		var arrival := pair + 1
		if stage == arrival:
			_approach_start[pair] = _clock
		elif stage > arrival and _stage < arrival:
			_approach_start[pair] = _clock - FIRST_DRINK - START_DELAY.max()
	_stage = stage
	if _water:
		_update_flock()


func approach(at: Vector3, material: Material) -> void:
	visible = position.distance_squared_to(at) < 32. * 32.
	set_process(visible)
	if visible and not _water:
		_material = material
		_build()
		_update_flock()


func _piece(shape: RefCounted) -> MeshInstance3D:
	var part := MeshInstance3D.new()
	part.mesh = shape.finish()
	part.material_override = _material
	add_child(part)
	return part


func _build() -> void:
	var bed := Carving.new("Sunspool sluice")
	var water := Carving.new("Spring water")
	var wool := Carving.new("Fleece for market")
	for i in 16:
		var z := -.125 * 15 + i * .25
		bed.slab(Vector3(0., .007, z), Vector3(.69, .016, .254), "5f4934")
		water.slab(Vector3(0., .034, z), Vector3(.67, .04, .252), ["348887", "317979", "398887"][i % 3])
		water.slab(Vector3(.16 * sin(i * 2.), .056, z), Vector3(.14, .003, .017), "a1daca", .14 * cos(i))
		for side: float in [-1., 1.]:
			bed.crag(Vector3(side * .38, -.018, z), Vector3(.115, .12, .16), ["685f4c", "958570", "7f7764"])
	for side: float in [-1., 1.]:
		var end := Vector3(0., .09, side * 2.)
		bed.slab(end, Vector3(.93, .18, .095), "704332")
		for x: float in [-.45, .45]:
			var post := end + Vector3.RIGHT * x
			bed.beam(post - Vector3.UP * .12, post + Vector3.UP * .25, .065, "583521")
			bed.beam(post + Vector3.UP * .15, post + Vector3.UP * .2, .071, "b38548")
	for i in 3:
		var bale := Vector3(1.12 + .64 * (i % 2) + .32 * floori(i / 2.), .27 + .49 * floori(i / 2.), -2.25)
		wool.slab(bale, Vector3(.60, .49, .82), "c8ad77")
		for s: float in [-.25, .25]:
			wool.slab(bale + Vector3.BACK * s, Vector3(.62, .51, .046), "644631")
		wool.slab(bale + Vector3.BACK * .42, Vector3(.19, .24, .025), "ebdaaa", 0., .13)
		wool.beam(bale + Vector3.BACK * .435, bale + Vector3.BACK * .46, .061, "a43723", .052, 9)
	_piece(bed)
	_water = _piece(water)
	_wool = _piece(wool)


func _update_flock() -> void:
	_water.visible = _stage > 0
	_wool.visible = _stage == 3
	var count := 4 if _stage >= 2 else 2
	while _flock.size() < count:
		var sheep := Ewe.new()
		add_child(sheep)
		var lamb := _flock.size() % 2 == 1
		sheep.build(preload("res://field_mount.gd")._coat("Cragborn fleece"), lamb, _flock.size())
		sheep.rotation.y = PI * .5 if lamb else -PI * .5
		_flock.append(sheep)
	for i in _flock.size():
		_flock[i].visible = i < count
	_process(0.)


func _process(dt: float) -> void:
	if not _water:
		return
	_clock += dt
	for i in _flock.size():
		var sheep := _flock[i]
		if not sheep.visible:
			continue
		var lamb := i % 2 == 1
		var elapsed := _clock - _approach_start[0 if i < 2 else 1]
		var t: float = elapsed - START_DELAY[i] if _stage else -1.
		var stride := .64 if lamb else 1.18
		var travel := smoothstep(0., 2., t)
		var speed := 1.5 * stride * maxf(0., t * (1. - .5 * t))
		var pause := fposmod(t + i * 1.87, 7.)
		var sip := smoothstep(2., FIRST_DRINK, t) * (1. - smoothstep(4.4, 5.2, pause) + smoothstep(6., 7., pause))
		var gap := (.54 if lamb else .84) + stride * (1. - travel)
		sheep.position = Vector3(-gap if lamb else gap, 0., LANES[i])
		sheep.pose(_clock, stride * travel, speed, sip)

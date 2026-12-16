extends Node3D

const Bird := preload("res://roost_bird.gd")
const Perch := preload("res://roost_perch.gd")
const CIRCUIT := 5.4
var sites := {}
var bird: Bird
var bed := Vector3.ZERO
var coast := false
var side := 1.
var station := ""
var elapsed := 0.
var flight := 0.
var wary := false


func prepare(land: Dictionary, footing, coastal: bool) -> void:
	coast = coastal
	for site in land.outposts:
		if int(site.index) == 0:
			continue
		var flank := 1. if int(site.index) == 1 else -1.
		var at := Vector3(site.x + flank * 2.15, 0., site.z + .35)
		at.y = footing.height(at)
		sites[site.id] = {"at": at, "side": flank}
	set_process(false)
	hide()


func refresh(id: String, party: Array, still: bool) -> void:
	if not sites.has(id):
		station = ""
		hide()
		set_process(false)
		return
	if not bird:
		var perch := Perch.new()
		add_child(perch)
		bed = perch.build(coast)
		bird = Bird.new()
		add_child(bird)
		bird.build(coast)
	if station != id:
		station = id
		position = sites[id].at
		side = sites[id].side
		flight = 0.
		wary = false
		_pose(still)
	var nearest := INF
	for member in party:
		var offset := Vector2(member.x - position.x, member.z - position.z)
		nearest = minf(nearest, offset.length_squared())
	visible = nearest < 32. * 32.
	if still or not visible:
		flight = 0.
		if is_processing():
			_pose(true)
		set_process(false)
		return
	if nearest > 4.5 * 4.5:
		wary = false
	elif nearest < 2.4 * 2.4 and not wary:
		wary = true
		if flight <= 0.:
			flight = CIRCUIT
	set_process(true)


func _process(delta: float) -> void:
	elapsed += delta
	flight = maxf(0., flight - delta)
	_pose(false)


func _pose(still: bool) -> void:
	var t := 1. - flight / CIRCUIT
	var air := smoothstep(0., .065, t) * smoothstep(0., .105, 1. - t)
	var u := t * t * (3. - 2. * t)
	var angle := TAU * u
	var rise := 3.2 * sin(PI * t) * smoothstep(0., .09, t) * smoothstep(0., .11, 1. - t)
	var arc := Vector3(side * 3. * (1. - cos(angle)), rise, 3. * sin(angle))
	bird.position = bed + arc
	bird.rotation = Vector3(.28 * cos(PI * t) * air, PI + side * angle, side * .54 * air * sin(PI * t))
	bird.pose(elapsed, air, still)

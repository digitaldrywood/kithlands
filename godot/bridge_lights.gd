extends MultiMeshInstance3D
## Fixed glows share one batch. A few nearby fittings also light moving
## characters. Keep the light origins on the posts as the camera pans.
const ACTOR_LAYER := 19
const LIMIT := 3
const REACH := 4.1
var sources := PackedVector3Array()
var lamps: Array[OmniLight3D] = []
var door_normals := {}
var _desired: Array[int] = []
var _assigned: Array[int] = []
var _last := Vector3.INF
var _power := 0.


func configure(anchors: Array[Transform3D], pearl: bool) -> void:
	_power = 2.5 if pearl else 1.95
	for anchor in anchors:
		sources.append(anchor.origin)
	for i in mini(LIMIT, sources.size()):
		var lamp := OmniLight3D.new()
		lamp.light_color = Color("6beaff" if pearl else "ff9845")
		lamp.light_cull_mask = 1 << (ACTOR_LAYER - 1)
		lamp.light_bake_mode = Light3D.BAKE_DISABLED
		lamp.light_volumetric_fog_energy = 0.
		lamp.light_specular = .62
		lamp.omni_range = REACH
		lamp.omni_attenuation = 1.35
		lamp.light_energy = 0.
		lamp.hide()
		add_child(lamp)
		lamps.append(lamp)
		_assigned.append(-1)


func add_doorways(batches: Dictionary) -> void:
	for key in batches:
		var kind: String = key[0]
		if kind not in ["Glasshouse", "Dispensary", "Kiln"]:
			continue
		for house: Transform3D in batches[key]:
			for side: float in ([0.] if kind == "Kiln" else [-1., 1.]):
				var bulb := Vector3(0., .96, 2.26) if kind == "Kiln" else Vector3(side * .998, 1.685, 2.39)
				door_normals[sources.size()] = house.basis.z.normalized()
				sources.append(house * bulb)


func _nearest(at: Vector3) -> void:
	_last = at
	_desired.clear()
	for i in sources.size():
		var d := at.distance_squared_to(sources[i])
		if i in door_normals and (at - sources[i]).dot(door_normals[i]) <= -.12:
			continue
		if d >= REACH * REACH:
			continue
		var rank := 0
		while rank < _desired.size() and at.distance_squared_to(sources[_desired[rank]]) <= d:
			rank += 1
		if rank < LIMIT:
			_desired.insert(rank, i)
			if _desired.size() > LIMIT:
				_desired.pop_back()


func follow(center: Vector3, indoors: bool, dt: float) -> void:
	var at := center + Vector3.UP * .9
	if indoors:
		_last = Vector3.INF
		_desired.clear()
	elif at.distance_squared_to(_last) > .01:
		_nearest(at)
	for i in lamps.size():
		var lamp := lamps[i]
		var id := _assigned[i]
		# Fade a distant fitting out before reusing it on another post.
		# Swapping the order of two nearby posts never swaps their lights.
		if id >= 0 and id not in _desired:
			lamp.light_energy = 0. if indoors else move_toward(lamp.light_energy, 0., dt * _power * 8.)
			if lamp.light_energy > 0.:
				continue
			lamp.hide()
			id = -1
			_assigned[i] = -1
		if id < 0:
			for candidate in _desired:
				if candidate not in _assigned:
					id = candidate
					_assigned[i] = id
					lamp.position = sources[id]
					lamp.show()
					break
		if id >= 0:
			var weight := 1. - smoothstep(2.3, REACH, at.distance_to(sources[id]))
			if id in door_normals:
				weight *= smoothstep(-.12, .43, (at - sources[id]).dot(door_normals[id]))
			lamp.light_energy = move_toward(lamp.light_energy, weight * _power, dt * _power * 6.)

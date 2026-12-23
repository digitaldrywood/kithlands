extends MultiMeshInstance3D
## Fixed glows share one batch. A few nearby fittings also light moving
## characters. Keep the light origins on the posts as the camera pans.
const ACTOR_LAYER := 19
const ACTOR_MASK := 1 << (ACTOR_LAYER - 1)
const LIMIT := 3
const REACH := 4.1
var sources := PackedVector3Array()
var lamps: Array[OmniLight3D] = []
var door_normals := {}
var deposits := {}
var _nearby := {}
var _desired: Array[int] = []
var _assigned: Array[int] = []
var _last := Vector3.INF
var _power := 0.


static func portrait_light() -> OmniLight3D:
	var fill := OmniLight3D.new()
	fill.light_cull_mask = ACTOR_MASK
	fill.light_bake_mode = Light3D.BAKE_DISABLED
	fill.light_volumetric_fog_energy = 0.
	fill.omni_range = 3.25
	fill.light_color = Color("dfecff")
	fill.light_specular = .25
	fill.hide()
	return fill


static func expose_portrait(fill: OmniLight3D, close: float, bounce: float) -> void:
	var energy := maxf(bounce, close * 1.38)
	var lift := 1.
	if RenderingServer.get_current_rendering_method() == "gl_compatibility":
		lift += .8 * smoothstep(.1, 1., close)
	fill.light_energy = energy * lift
	fill.light_specular = .25 / lift


func _cell(point: Vector3) -> Vector2i:
	return Vector2i(floori(point.x / REACH), floori(point.z / REACH))


func _add_source(point: Vector3) -> void:
	var cell := _cell(point)
	for x in range(-1, 2):
		for z in range(-1, 2):
			var key := cell + Vector2i(x, z)
			if not _nearby.has(key):
				_nearby[key] = []
			_nearby[key].append(sources.size())
	sources.append(point)


func configure(anchors: Array[Transform3D], pearl: bool, stones: Array[Transform3D] = []) -> void:
	_power = 2.5 if pearl else 1.95
	for anchor in anchors:
		_add_source(anchor.origin)
	for stone in stones:
		deposits[sources.size()] = clampf(stone.basis.x.length(), 1.6, 3.45)
		_add_source(stone.origin)
	for i in mini(LIMIT, sources.size()):
		var lamp := OmniLight3D.new()
		lamp.light_color = Color("6beaff" if pearl else "ff9845")
		lamp.light_cull_mask = ACTOR_MASK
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


static func doorway_bulbs(kind: String) -> Array[Vector3]:
	if kind == "Kiln":
		return [Vector3(0., .96, 2.26)]
	return [Vector3(-.998, 1.685, 2.39), Vector3(.998, 1.685, 2.39)]


func add_doorways(batches: Dictionary) -> void:
	for key in batches:
		var kind: String = key[0]
		if kind not in ["Glasshouse", "Dispensary", "Kiln"]:
			continue
		for house: Transform3D in batches[key]:
			for bulb in doorway_bulbs(kind):
				door_normals[sources.size()] = house.basis.z.normalized()
				_add_source(house * bulb)


func _nearest(at: Vector3) -> void:
	_last = at
	_desired.clear()
	for i: int in _nearby.get(_cell(at), []):
		var d := at.distance_squared_to(sources[i])
		if i in door_normals and (at - sources[i]).dot(door_normals[i]) <= -.12:
			continue
		var radius: float = deposits.get(i, REACH)
		if d >= radius * radius:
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
					lamp.omni_range = deposits.get(id, REACH)
					lamp.show()
					break
		if id >= 0:
			var reach := lamp.omni_range
			var weight := 1. - smoothstep(reach * .56, reach, at.distance_to(sources[id]))
			if id in deposits:
				weight *= .72
			if id in door_normals:
				weight *= smoothstep(-.12, .43, (at - sources[id]).dot(door_normals[id]))
			lamp.light_energy = move_toward(lamp.light_energy, weight * _power, dt * _power * 6.)

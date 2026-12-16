extends RefCounted
## The broken thorn collar. XZ is a fraction of the expired warning radius.
## Heights are metres. UV2 identifies the wood, barbs and footprint.
const PROGRAM := preload("res://briar.gdshader")
const TYPES := {"briar": 0, "briar_fire": 1, "briar_frost": 2, "briar_swarm": 3}
const BEES := 54
static var _swarm: ArrayMesh
static var _mesh: ArrayMesh


static func _root(angle: float, t: float, height: float, bend: float) -> Vector3:
	var a := angle + bend * (.57 * t - .19 * t * t)
	var reach := .65 + .255 * sin(2.68 * t) + .025 * sin(7. * t + angle)
	return Vector3(cos(a) * reach, height * t * (1.8 - .8 * t), sin(a) * reach)


static func _stem(surface: SurfaceTool, start: int, points: Array[Vector3], width: float, kind: int, seed: float) -> int:
	const SIDES := 6
	var length := points.size() - 1
	var side := Vector3.UP
	for i in points.size():
		var t := float(i) / length
		var along := (points[mini(i + 1, length)] - points[maxi(0, i - 1)]).normalized()
		var across := along.cross(side).normalized()
		side = across.cross(along)
		var size := width * (1. - t) * (1. - .36 * t)
		for j in SIDES + 1:
			var u := float(j) / SIDES
			var a := TAU * u + t * 1.6
			var n := side * cos(a) + across * sin(a)
			var p := points[i] + n * size
			surface.set_normal(n)
			surface.set_uv(Vector2(u, t))
			surface.set_uv2(Vector2(kind, seed))
			surface.add_vertex(p)
			if i and j:
				var k := start + i * (SIDES + 1) + j
				for index in [k - SIDES - 2, k - 1, k, k, k - SIDES - 1, k - SIDES - 2]:
					surface.add_index(index)
	return start + points.size() * (SIDES + 1)


static func collar() -> ArrayMesh:
	if _mesh:
		return _mesh
	var surface := SurfaceTool.new()
	surface.begin(Mesh.PRIMITIVE_TRIANGLES)
	var start := 0
	for i in 14:
		var angle := TAU * i / 14.
		var seed := .5 + .5 * sin(11. * angle + .6)
		var height := .46 + .83 * seed
		var bend := (.83 + .26 * sin(5. * angle)) * (1. if i % 2 else -.78)
		var points: Array[Vector3] = []
		for step in 13:
			points.append(_root(angle, step / 12., height, bend))
		start = _stem(surface, start, points, .069, 0, seed)
		for step in [3, 6, 9]:
			var joint := points[step]
			var spur := Vector3(-sin(angle), 0., cos(angle)) * bend * -.15
			if step == 6:
				spur = -joint * Vector3(.14, 0., .14)
			var barb: Array[Vector3] = [
				joint, joint + spur * .68 + Vector3.UP * .08,
				joint + spur + Vector3.UP * (.24 + .21 * seed)
			]
			start = _stem(surface, start, barb, .036, 1, seed)
	_ring(surface, start)
	_mesh = surface.commit()
	return _mesh


static func swarm() -> ArrayMesh:
	if _swarm:
		return _swarm
	var surface := SurfaceTool.new()
	surface.begin(Mesh.PRIMITIVE_TRIANGLES)
	var start := 0
	for i in BEES:
		var seed := (i + .5) / BEES
		for part in [0, -1, 1]:
			var wing: bool = part != 0
			var extents := Vector2(.12, .057) if not wing else Vector2(.104, .07)
			for corner in 4:
				var uv := Vector2(corner & 1, corner >> 1)
				var p := (uv * 2. - Vector2.ONE) * extents
				surface.set_normal(Vector3.UP)
				surface.set_uv(uv)
				surface.set_uv2(Vector2(4 if wing else 3, seed))
				if wing:
					p.y = (p.y + .074) * part
					p.x -= .36 * absf(p.y)
				surface.add_vertex(Vector3(p.x, 0., p.y))
			for corner in [0, 1, 2, 1, 3, 2]:
				surface.add_index(start + corner)
			start += 4
	_ring(surface, start)
	_swarm = surface.commit()
	return _swarm


static func _ring(surface: SurfaceTool, start: int) -> void:
	for i in 129:
		var u := float(i) / 128.
		for edge in 2:
			surface.set_normal(Vector3.UP)
			surface.set_uv(Vector2(u, edge))
			surface.set_uv2(Vector2(2, 0))
			var r := .43 + .56 * edge
			surface.add_vertex(Vector3(r * cos(u * TAU), 0., r * sin(u * TAU)))
		if i:
			var k := start + 2 * i
			for index in [k - 2, k - 1, k, k, k - 1, k + 1]:
				surface.add_index(index)

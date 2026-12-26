extends RefCounted
## Cultural architecture follows the authoritative door and road footprints.
## All meshes are already in the active homeland's streamed pack.

const GATES := {
	"alden": "Ropewalk",
	"rook": "BlastPortal",
	"mira": "RainPorch",
	"brin": "QuarryPortal",
	"kest": "WingGate",
	"fenn": "ConchPortal",
	"vara": "Scriptorium",
	"oren": "RootPortal",
	"sol": "Vespers"
}
const SPANS := {
	"alden": "TowSpan",
	"rook": "KilnSpan",
	"mira": "GardenRun",
	"brin": "CopperRail",
	"kest": "ScoutTrail",
	"fenn": "NacreSpan",
	"vara": "RuneRoad",
	"oren": "RootSpan",
	"sol": "PilgrimSpan"
}
const BANKS := {
	"alden": "Pollard",
	"mira": "ChalkBeds",
	"brin": "CopperSeam",
	"kest": "Windfall",
	"vara": "IceFloe",
	"sol": "SunkArch"
}
const EDGES := {
	"alden": "Reeds",
	"rook": "Embers",
	"mira": "Daisy",
	"brin": "Pebbles",
	"kest": "Fern",
	"fenn": "Kelp",
	"vara": "Pebbles",
	"oren": "Reeds",
	"sol": "Reeds"
}

var _deck: Array = []
var _openings: Dictionary = {}


static func furnish(region: Node3D, id: String, houses: Array) -> void:
	# Roof visibility owns the relief too, including during the threshold transition.
	for house in houses:
		if not is_instance_valid(house) or not house.roof:
			continue
		var arch := MeshInstance3D.new()
		house.roof.add_child(arch)
		arch.mesh = region.library[GATES[id]]
		var wooden: bool = house.roof.material_override == region.materials.ExteriorWood
		arch.material_override = region.materials.PortalWood if wooden else region.materials.PortalRock
		arch.transform = house.roof.transform.affine_inverse()
		var door: MeshInstance3D = house.walls.Door
		door.material_override = (
			region.materials.DoorWood
			if door.material_override == region.materials.Wood
			else region.materials.DoorRock
		)


func _setback(region: Node3D, id: String) -> float:
	var base: String = SPANS[id]
	var mesh: Mesh = region.library[base]
	if _deck.is_empty():
		_deck = mesh.surface_get_arrays(0)
	if mesh.has_meta("rail_setback"):
		return mesh.get_meta("rail_setback")
	var vertices: PackedVector3Array = _deck[Mesh.ARRAY_VERTEX]
	var inner := INF
	for point in vertices:
		if point.y >= .18:
			inner = minf(inner, absf(point.x))
	var offset := maxf(0., 2.9 - inner)
	for i in vertices.size():
		var point := vertices[i]
		point.x += signf(point.x) * offset * smoothstep(1., 2.18, absf(point.x))
		vertices[i] = point
	_deck[Mesh.ARRAY_VERTEX] = vertices
	var span := ArrayMesh.new()
	span.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, _deck)
	span.set_meta("rail_setback", offset)
	region.library[base] = span
	return offset


func byway(region: Node3D, id: String, rect: Rect2, rooms: Array) -> void:
	var along := Vector2.RIGHT if rect.size.x > rect.size.y else Vector2.DOWN
	var cross := along.orthogonal()
	var yaw := PI / 2 if along == Vector2.RIGHT else 0.0
	var mid := rect.get_center()
	var setback := _setback(region, id)
	var length := maxf(rect.size.x, rect.size.y)
	# Roads overlap each square by seven metres. Terminate railings at the junction.
	var count := maxi(1, ceili((length - 14.0) / 3.0))
	var edges: PackedFloat32Array = region.footing.dressing.span_edges(mid, along, count)
	for i in range(1, edges.size()):
		var p := mid + along * ((edges[i] + edges[i - 1]) * .5)
		var depth := (edges[i] - edges[i - 1]) / 3.
		var name_id := _opening(region, id, _aperture(p, cross, rooms, depth), depth)
		if name_id != "":
			region.place(name_id, p.x, p.y, 1, yaw, 0., depth)
	var lamp := mid + cross * (2.6 + setback)
	region.lamp(lamp.x, lamp.y, Color(region.BIOMES[id][2]), 2.3)
	for i in ceili((length - 11) * 1.54):
		for side in [-1, 1]:
			var p: Vector2 = (
				mid
				+ along * ((i * 0.65) - (length - 11) * 0.5)
				+ cross * float(side) * (setback + region.rng.randf_range(2.94, 3.34))
			)
			if region.distance_to_floor(p, rooms) < 0.24:
				continue
			region.place(
				"Slate" if id in ["brin", "rook", "sol", "vara"] else "Stone",
				p.x,
				p.y,
				region.rng.randf_range(0.41, 0.88),
				region.rng.randf() * TAU,
				-0.27
			)
			if i % 3 == 0:
				var height := 0.
				if EDGES[id] == "Reeds":
					p += cross * float(side) * 1.94
					height = region.LAND.LEVEL
				region.place(EDGES[id], p.x, p.y, 0.71, region.rng.randf() * TAU, height)


static func clear_decks(region: Node3D, id: String) -> void:
	var vegetation: Array = []
	var reed_obstacles: Array[AABB] = []
	var paving: Array[AABB] = []
	for key in region.batches:
		if key[0] == "Reeds" or key[0] == region.VERGE[id] or key[0] == "Tuft":
			vegetation.append(key)
		elif EDGES[id] == "Reeds" and key[0] in ["Stone", "Slate"]:
			var rock: AABB = region.library[key[0]].get_aabb()
			for pose: Transform3D in region.batches[key]:
				reed_obstacles.append(pose * rock)
		elif key[0].get_slice("@", 0) == SPANS[id]:
			for span: Transform3D in region.batches[key]:
				reed_obstacles.append(span * AABB(Vector3(-2.9, .07, -1.5), Vector3(5.8, 2., 3.)))
				paving.append(span * AABB(Vector3(-2.3, -.03, -1.5), Vector3(4.6, .6, 3.)))
	if paving.is_empty():
		return
	for key in vegetation:
		var stalks: AABB = region.library[key[0]].get_aabb()
		var obstacles := reed_obstacles if key[0] == "Reeds" else paving
		var plants: Array = region.batches[key]
		for index in range(plants.size() - 1, -1, -1):
			var bounds: AABB = plants[index] * stalks
			for obstacle in obstacles:
				if obstacle.intersects(bounds):
					plants.remove_at(index)
					break
		if plants.is_empty():
			region.batches.erase(key)


static func _aperture(p: Vector2, cross: Vector2, rooms: Array, depth: float) -> int:
	var sides := 0
	var half := cross.abs() * .6 + cross.orthogonal().abs() * (1.65 * depth)
	var verge := Rect2(p - half, 2. * half).grow(.36)
	var left := Rect2(verge.position - cross * 3.5, verge.size)
	var right := Rect2(verge.position + cross * 3.5, verge.size)
	for room in rooms:
		if left.intersects(room.rect, true):
			sides |= 1
		if right.intersects(room.rect, true):
			sides |= 2
		if sides == 3:
			break
	return sides


func _opening(region: Node3D, id: String, sides: int, depth := 1.) -> String:
	var base: String = SPANS[id]
	var short_pilgrim := id == "sol" and depth < .999
	if sides == 0 and not short_pilgrim:
		return base
	var variant := base + "@" + str(sides)
	if short_pilgrim:
		variant += "@%d" % roundi(depth * 3000.)
	if region.library.has(variant):
		return variant
	var kept := _indices(sides)
	if kept.is_empty():
		return ""
	var arrays := _deck.duplicate()
	if short_pilgrim:
		var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX].duplicate()
		for i in vertices.size():
			var point := vertices[i]
			if absf(point.y - .021) < .0001:
				point.x *= depth
			elif point.y > .78:
				point.z /= depth
			vertices[i] = point
		arrays[Mesh.ARRAY_VERTEX] = vertices
	arrays[Mesh.ARRAY_INDEX] = kept
	var opened := ArrayMesh.new()
	opened.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, arrays)
	region.library[variant] = opened
	region.land_keys.append(variant)
	return variant


func _indices(sides: int) -> PackedInt32Array:
	if _openings.has(sides):
		return _openings[sides]
	# Keep the baked wearing surface and omit raised triangles on the
	# approaching side.
	var vertices: PackedVector3Array = _deck[Mesh.ARRAY_VERTEX]
	var indices: PackedInt32Array = _deck[Mesh.ARRAY_INDEX]
	var kept := PackedInt32Array()
	for i in range(0, indices.size(), 3):
		var a := vertices[indices[i]]
		var b := vertices[indices[i + 1]]
		var c := vertices[indices[i + 2]]
		var side := 1 if a.x + b.x + c.x < 0 else 2
		if sides & side and maxf(a.y, maxf(b.y, c.y)) > .072:
			continue
		kept.append(indices[i])
		kept.append(indices[i + 1])
		kept.append(indices[i + 2])
	_openings[sides] = kept
	return kept

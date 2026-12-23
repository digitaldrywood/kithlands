extends RefCounted
## Cultural architecture follows the authoritative door and road footprints.
## All meshes are already in the active homeland's streamed pack.

const GATES := {
	"alden": "Ropewalk",
	"rook": "BlastPortal",
	"mira": "RainPorch",
	"brin": "Lodge",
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


static func byway(region: Node3D, id: String, rect: Rect2, rooms: Array) -> void:
	var along := Vector2.RIGHT if rect.size.x > rect.size.y else Vector2.DOWN
	var cross := along.orthogonal()
	var yaw := PI / 2 if along == Vector2.RIGHT else 0.0
	var mid := rect.get_center()
	var length := maxf(rect.size.x, rect.size.y)
	# Roads overlap each square by seven metres. Terminate railings at the junction.
	var count := maxi(1, ceili((length - 14.0) / 3.0))
	var edges: PackedFloat32Array = region.footing.dressing.span_edges(mid, along, count)
	for i in range(1, edges.size()):
		var p := mid + along * ((edges[i] + edges[i - 1]) * .5)
		var depth := (edges[i] - edges[i - 1]) / 3.
		var name_id := _opening(region, id, _aperture(p, cross, rooms), depth)
		if name_id != "":
			region.place(name_id, p.x, p.y, 1, yaw, 0., depth)
	region.lamp(mid.x + cross.x * 2.6, mid.y + cross.y * 2.6, Color(region.BIOMES[id][2]), 2.3)
	for i in ceili((length - 11) * 1.54):
		for side in [-1, 1]:
			var p: Vector2 = (
				mid
				+ along * ((i * 0.65) - (length - 11) * 0.5)
				+ cross * float(side) * region.rng.randf_range(2.94, 3.34)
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
				region.place(EDGES[id], p.x, p.y, 0.71, region.rng.randf() * TAU)


static func _aperture(p: Vector2, cross: Vector2, rooms: Array) -> int:
	# Test either verge separately. The model's local +X follows "cross".
	var sides := 0
	for room in rooms:
		if not (room.key.begins_with("cut_") or room.key.begins_with("landing_")):
			continue
		var r: Rect2 = room.rect
		var clearance := (
			r.grow_individual(1.46, .39, 1.46, .39)
			if cross.y
			else r.grow_individual(.39, 1.46, .39, 1.46)
		)
		if clearance.has_point(p - cross * 2.62):
			sides |= 1
		if clearance.has_point(p + cross * 2.62):
			sides |= 2
	return sides


static func _opening(region: Node3D, id: String, sides: int, depth := 1.) -> String:
	var base: String = SPANS[id]
	var short_pilgrim := id == "sol" and depth < .999
	if sides == 0 and not short_pilgrim:
		return base
	var variant := base + "@" + str(sides)
	if short_pilgrim:
		variant += "@%d" % roundi(depth * 3000.)
	if region.library.has(variant):
		return variant
	# Keep the baked wearing surface and omit raised triangles on the
	# approaching side.
	var mesh: Mesh = region.library[base]
	var arrays := mesh.surface_get_arrays(0)
	var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
	var indices: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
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
	if kept.is_empty():
		return ""
	if short_pilgrim:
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

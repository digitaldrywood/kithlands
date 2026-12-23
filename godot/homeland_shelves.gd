extends RefCounted
## Use the distance field of every room, landing and road together. Cluster
## large shapes off the walking surface and replace the high-detail fringe.
const FOUNDATION_HEIGHT := .14
const PROFILE := preload("res://homeland_bluffs.gd")
const LAND := preload("res://homeland_terrain.gd")


static func _outline(mesh: Mesh) -> PackedVector2Array:
	var points := PackedVector2Array()
	for surface in mesh.get_surface_count():
		var vertices: PackedVector3Array = mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]
		for vertex in vertices:
			points.append(Vector2(vertex.x, vertex.z))
	return Geometry2D.convex_hull(points)


static func clear_displays(batches: Dictionary, displays: Array[Transform3D]) -> void:
	for key in batches.keys():
		if key[0] not in ["Scallop", "Kelp", "Coral", "Fan", "Slate"]:
			continue
		var fitted: Array[Transform3D] = []
		for prop: Transform3D in batches[key]:
			var clear := true
			for display in displays:
				if prop == display:
					continue
				var offset := prop.origin - display.origin
				if Vector2(offset.x, offset.z).length() < .86 + prop.basis.x.length() * .83:
					clear = false
					break
			if clear:
				fitted.append(prop)
		if fitted.is_empty():
			batches.erase(key)
		else:
			batches[key] = fitted


static func fit_kelp(batches: Dictionary, atoll: Mesh, kelp: Mesh, scallop: Mesh) -> void:
	var outlines := {"Atoll": _outline(atoll), "Scallop": _outline(scallop)}
	var width := 0.
	for tip in _outline(kelp):
		width = maxf(width, tip.length())
	var reefs: Array[PackedVector2Array] = []
	var bounds: Array[Rect2] = []
	for key in batches:
		if not outlines.has(key[0]):
			continue
		var outline: PackedVector2Array = outlines[key[0]]
		for obstacle: Transform3D in batches[key]:
			var shape := PackedVector2Array()
			var rect := Rect2(Vector2(obstacle.origin.x, obstacle.origin.z), Vector2.ZERO)
			for lip in outline:
				var p := obstacle * Vector3(lip.x, 0., lip.y)
				shape.append(Vector2(p.x, p.z))
				rect = rect.expand(shape[-1])
			reefs.append(shape)
			bounds.append(rect)
	var surge := Vector2(.21, .086).length()
	for key in batches.keys():
		if key[0] != "Kelp":
			continue
		var fitted: Array[Transform3D] = []
		for plant: Transform3D in batches[key]:
			var root := Vector2(plant.origin.x, plant.origin.z)
			var size := plant.basis.x.length()
			var reach := size * (width + surge * size)
			var gap := reach
			for i in reefs.size():
				if not bounds[i].grow(gap).has_point(root):
					continue
				var shelf := reefs[i]
				if Geometry2D.is_point_in_polygon(root, shelf):
					gap = 0.
					break
				for j in range(1, shelf.size()):
					var edge := Geometry2D.get_closest_point_to_segment(root, shelf[j - 1], shelf[j])
					gap = minf(gap, root.distance_to(edge))
			if gap < reach:
				var ratio := (gap - .035) / reach
				if ratio < .32:
					continue
				plant.basis = plant.basis.scaled(Vector3.ONE * ratio)
			fitted.append(plant)
		if fitted.is_empty():
			batches.erase(key)
		else:
			batches[key] = fitted


static func vent_clearance(batches: Dictionary) -> PackedVector3Array:
	var vents := PackedVector3Array()
	for key in batches:
		if key[0] == "Caldera":
			for rock: Transform3D in batches[key]:
				vents.append(Vector3(rock.origin.x, rock.origin.z, rock.basis.x.length()))
	return vents


static func temper_orchard(batches: Dictionary, vents: PackedVector3Array, center: Vector2, shore: PackedVector2Array) -> void:
	for key in batches:
		if key[0] != "Cinder":
			continue
		var trees: Array = batches[key]
		for i in trees.size():
			var tree: Transform3D = trees[i]
			var root := Vector2(tree.origin.x, tree.origin.z)
			if LAND.height_at(root - center, shore) > LAND.LEVEL + .12:
				continue
			var clearance := INF
			for vent in vents:
				clearance = minf(clearance, root.distance_to(Vector2(vent.x, vent.y)) - vent.z)
			if clearance < 3.8:
				var height := lerpf(.52, 1.32, smoothstep(1.95, 3.8, clearance))
				var factor := minf(1., height / tree.basis.y.length())
				tree.basis = tree.basis.scaled(Vector3.ONE * factor)
				trees[i] = tree


static func fits_bluff(p: Vector2, scale: float, vents: PackedVector3Array) -> bool:
	for vent in vents:
		var radius := 2.25 * scale + vent.z
		if p.distance_squared_to(Vector2(vent.x, vent.y)) < radius * radius:
			return false
	return true


static func build(
	region: Node3D,
	id: String,
	chapter: Dictionary,
	shore: PackedVector2Array,
	houses: Array[Vector2]
) -> void:
	if id in ["alden", "mira"]:
		preload("res://homeland_borders.gd").new(id).dress(region, id, chapter, shore)
	if id == "fenn":
		preload("res://reef_current.gd").new("fenn").release(region, chapter)
	var meshes: Array[Mesh] = [
		PROFILE.new(id + "-low").carve(id, false), PROFILE.new(id + "-high").carve(id, true)
	]
	var vents := vent_clearance(region.batches) if id == "rook" else PackedVector3Array()
	if not vents.is_empty():
		temper_orchard(region.batches, vents, chapter.center, shore)
	var batches := placements(region, id, chapter, shore, houses, vents, meshes)
	for key: Vector3i in batches:
		var cluster := MultiMeshInstance3D.new()
		cluster.name = "Profile"
		var pieces: Array = batches[key]
		var mm := MultiMesh.new()
		mm.transform_format = MultiMesh.TRANSFORM_3D
		mm.mesh = meshes[key.y]
		mm.instance_count = pieces.size()
		for i in pieces.size():
			mm.set_instance_transform(i, pieces[i])
		cluster.multimesh = mm
		cluster.material_override = region.materials.Shelf if id == "fenn" else region.materials.Thicket
		cluster.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		cluster.visibility_range_end = 57.
		cluster.visibility_range_end_margin = 4.
		region._scenery(cluster)


static func placements(
	region: Node3D, id: String, chapter: Dictionary, shore: PackedVector2Array,
	houses: Array[Vector2], vents: PackedVector3Array, meshes: Array[Mesh]
) -> Dictionary:
	var rng := RandomNumberGenerator.new()
	rng.seed = id.hash() + 9823
	var foundations: Array[PackedVector3Array] = []
	for mesh in meshes:
		var unique := {}
		for vertex: Vector3 in mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]:
			if vertex.y < FOUNDATION_HEIGHT:
				unique[vertex] = true
		foundations.append(PackedVector3Array(unique.keys()))
	var batches := {}
	for ix in range(-9, 10):
		for iz in range(-14, 15):
			var local := Vector2(
				ix * 6.1 + rng.randf_range(-1.34, 1.34), iz * 6.1 + rng.randf_range(-1.34, 1.34)
			)
			var p: Vector2 = chapter.center + local
			var bank: float = region.distance_to_floor(p, chapter.rooms)
			if bank < 2.73 or bank > 23.7:
				continue
			var scale := minf((bank - .36) / 2.54, rng.randf_range(.61, 1.36) + bank * .047)
			var high := rng.randf() > .5
			var rise := rng.randf_range(.73, 1.16)
			var offset := rng.randf_range(-PI, PI)
			if bank < 4.3:
				high = false
				rise *= .63
			if bank < 11.:
				var gap := 20.
				for house in houses:
					gap = minf(gap, p.distance_to(house))
				scale = minf(scale, (gap - 3.15) / 2.54)
				if scale < .56 or rng.randf() < .16:
					continue
			elif rng.randf() < .34:
				continue
			if not vents.is_empty() and not fits_bluff(p, scale, vents):
				continue
			var base := LAND.height_at(local, shore)
			var key := Vector3i(floori(local.x / 17.), int(high), floori(local.y / 17.))
			var pivot := Vector3(p.x, base - .15 * scale, p.y)
			var axes := Basis(Vector3.UP, offset).scaled(Vector3(1., rise, 1.) * scale)
			for foot in foundations[key.y]:
				var edge := axes * foot
				var floor_y := LAND.height_at(local + Vector2(edge.x, edge.z), shore)
				pivot.y = minf(pivot.y, floor_y - edge.y - .03)
			if not batches.has(key):
				batches[key] = []
			batches[key].append(Transform3D(axes, pivot))
	return batches

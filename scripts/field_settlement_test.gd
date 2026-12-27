extends SceneTree
## Check the market geometry on the unmodified visitor path. One mesh and
## one material per active homeland, with a clear three-metre central cross.
const Soil := preload("res://soil_contacts.gd")
const Market := preload("res://settlement_architecture.gd")


class Plaza:
	extends Node3D
	var materials := {"Market": StandardMaterial3D.new()}

	func _scenery(model: MeshInstance3D) -> void:
		add_child(model)


func _initialize() -> void:
	var town := Plaza.new()
	var ok := _inspect(town) and _entries(town.materials.Market)
	town.free()
	quit(0 if ok else 1)


func _entries(finish: Material) -> bool:
	const Region := preload("res://region.gd")
	for id in Region.BIOMES:
		var hall := preload("res://council_house.gd").new()
		var door := MeshInstance3D.new()
		hall.add_child(door)
		hall.walls.Door = door
		Region.council_entry(id, hall, finish)
		if id not in ["brin", "vara"]:
			assert(door.get_child_count() == 0, id)
			hall.free()
			continue
		assert(door.get_child_count() == 1, id)
		var portal: MeshInstance3D = door.get_child(0)
		assert(portal.material_override == finish and portal.mesh.get_surface_count() == 1, id)
		var geom := portal.mesh.surface_get_arrays(0)
		var indices: PackedInt32Array = geom[Mesh.ARRAY_INDEX]
		var vertices: PackedVector3Array = geom[Mesh.ARRAY_VERTEX]
		assert(indices.size() < 6600 and vertices.size() == geom[Mesh.ARRAY_TEX_UV].size(), id)
		for i in range(0, indices.size(), 3):
			var bounds := AABB(vertices[indices[i]], Vector3.ZERO)
			for j in 3:
				bounds = bounds.expand(vertices[indices[i + j]])
			assert(bounds.position.z > 3.5, id + " projects into the hall")
			if bounds.position.y < 2.4:
				assert(bounds.end.x <= -1.25 or bounds.position.x >= 1.25, id + " obstructs entrance")
			if bounds.position.y < .1:
				assert(bounds.end.z <= 4.5, id + " stands on the square")
		print(id, " entrance triangles ", indices.size() / 3)
		hall.free()
	return true


func _contacts(id: String, model: MeshInstance3D, plaza: Vector2) -> bool:
	var feet: Array = {
		"fenn": [Vector2(3.83, -6.14), Vector2(2.50, -5.52), Vector2(5.16, -5.52)],
		"rook": [Vector2(2.23, -5.38), Vector2(4.77, -5.38)],
		"alden": [Vector2(2.86, -5.65), Vector2(5.30, -5.65)],
		"mira": [Vector2(2.68, -4.86), Vector2(5.20, -4.86)],
		"brin": [Vector2(5.12, -5.08)],
		"kest": [Vector2(5.13, -5.12)],
		"oren": [Vector2(-3.69, 3.85), Vector2(3.69, -3.85)],
		"sol": [Vector2(-4.68, -6.32), Vector2(-2.54, -6.32), Vector2(2.75, -6.32), Vector2(4.89, -6.32)],
		"vara": [Vector2(5.06, -5.16)],
	}[id]
	var center := plaza + Vector2(6.5, -8.25)
	var bed := Soil.bake(center, {}, {}, model)
	assert(bed.get_format() == Image.FORMAT_R8 and bed.has_mipmaps(), id)
	var origin := (plaza - center) * Soil.DENSITY + Vector2(Soil.SIZE) * .5
	for foot: Vector2 in feet:
		var at := Vector2i((origin + foot * Soil.DENSITY).floor())
		assert(bed.get_pixelv(at).r < .5, id + " missing support " + str(foot))
		var edge := bed.get_pixelv(at + Vector2i.RIGHT * 2).r
		assert(edge > bed.get_pixelv(at).r and edge < 1., id + " missing falloff")
	for y in range(-48, 48):
		for x in range(-48, 48):
			var pixel := Vector2i(origin.floor()) + Vector2i(x, y)
			if bed.get_pixelv(pixel).r == 1.:
				continue
			var point := (Vector2(pixel) + Vector2.ONE * .5 - origin) / Soil.DENSITY
			var distance := INF
			for foot: Vector2 in feet:
				distance = minf(distance, point.distance_to(foot))
			assert(minf(absf(point.x), absf(point.y)) >= 1.5, id + " shaded aisle")
			assert(distance < (1.1 if id == "vara" else .72), id + " stray shade " + str(point))
	return true


func _inspect(town: Plaza) -> bool:
	var center := Vector2(-824., 0.)
	const F := Market.Finish
	var required := {
		"fenn": [F.NACRE, F.LAMP, F.ALLOY],
		"rook": [F.IRON, F.ALLOY, F.LAMP, F.STONE],
		"alden": [F.OAK, F.ALLOY, F.LINEN],
		"mira": [F.PETAL, F.OAK, F.ALLOY],
		"brin": [F.OAK, F.ALLOY, F.IRON],
		"kest": [F.LINEN, F.OAK, F.ALLOY, F.LAMP],
		"oren": [F.PETAL, F.OAK, F.LAMP, F.ALLOY],
		"sol": [F.STONE, F.LAMP, F.ALLOY],
		"vara": [F.ICE, F.LAMP, F.ALLOY],
	}
	var peak := 0
	for id in ["fenn", "rook", "alden", "mira", "brin", "kest", "oren", "sol", "vara"]:
		var lamp := Market.street_lamp(id)
		var bulb := Vector3.UP * Market.bulb_height(id)
		var buffers := lamp.surface_get_arrays(0)
		var points: PackedVector3Array = buffers[Mesh.ARRAY_VERTEX]
		var finishes: PackedVector2Array = buffers[Mesh.ARRAY_TEX_UV]
		var lower := INF
		var upper := -INF
		for i in points.size():
			assert(buffers[Mesh.ARRAY_NORMAL][i].is_normalized(), id)
			if finishes[i].x == F.LAMP:
				assert(is_equal_approx(finishes[i].y, 1. + points[i].y - bulb.y), id)
				lower = minf(lower, points[i].y)
				upper = maxf(upper, points[i].y)
		assert(lower < bulb.y and upper > bulb.y, id)
		assert(lamp.get_aabb().position.y < 0 and lamp.get_aabb().end.y < 3., id)
		assert(buffers[Mesh.ARRAY_INDEX].size() <= 3600, id)
		Market.build(town, id, center)
		assert(town.get_child_count() == 1, id)
		var model: MeshInstance3D = town.get_child(0)
		assert(model.material_override == town.materials.Market, id)
		assert(model.position == Vector3(center.x, 0., center.y), id)
		var geom := model.mesh.surface_get_arrays(0)
		assert(model.mesh.get_surface_count() == 1, id)
		var tags: PackedVector2Array = geom[Mesh.ARRAY_TEX_UV]
		assert(tags.size() == geom[Mesh.ARRAY_VERTEX].size(), id)
		var found := {}
		var tips := 0
		var indices: PackedInt32Array = geom[Mesh.ARRAY_INDEX]
		for index in range(0, indices.size(), 3):
			var first := tags[indices[index]]
			found[int(first.x)] = true
			var loose := 0
			for corner in 3:
				var tag := tags[indices[index + corner]]
				assert(tag.x == first.x, id)
				if tag.y > 0.:
					assert(tag.x == F.LINEN and tag.y == 1., id)
					loose += 1
			assert(loose <= 1, id)
			tips += loose
		for kind in required[id]:
			assert(found.has(kind), id + " missing " + str(kind))
		assert(tips == {"kest": 10, "alden": 11}.get(id, 0), id)
		var triangles := int(geom[Mesh.ARRAY_INDEX].size() / 3.)
		peak = maxi(peak, triangles)
		assert(triangles > 0 and triangles < 3200, id)
		for point: Vector3 in geom[Mesh.ARRAY_VERTEX]:
			assert(point.is_finite(), id)
			assert(maxf(absf(point.x), absf(point.z)) <= 7., id)
			assert(point.y <= .04 or minf(absf(point.x), absf(point.z)) >= 1.5, id)
		for normal: Vector3 in geom[Mesh.ARRAY_NORMAL]:
			assert(normal.is_normalized(), id)
		if not _contacts(id, model, center):
			return false
		model.free()
	print("9 streamed market meshes, peak ", peak, " triangles")
	return true

extends RefCounted
## Use the distance field of every room, landing and road together. Cluster
## large shapes off the walking surface and replace the high-detail fringe.
const PROFILE := preload("res://homeland_bluffs.gd")
const LAND := preload("res://homeland_terrain.gd")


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
	var rng := RandomNumberGenerator.new()
	rng.seed = id.hash() + 9823
	var meshes: Array[Mesh] = [
		PROFILE.new(id + "-low").carve(id, false), PROFILE.new(id + "-high").carve(id, true)
	]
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
			var base := LAND.height_at(local, shore)
			var key := Vector3i(floori(local.x / 17.), int(high), floori(local.y / 17.))
			var pivot := Vector3(p.x, base - .15 * scale, p.y)
			var axes := Basis(Vector3.UP, offset).scaled(Vector3(1., rise, 1.) * scale)
			if not batches.has(key):
				batches[key] = []
			batches[key].append(Transform3D(axes, pivot))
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
		# Close sea arches and rock faces can block the whole approach,
		# exactly like an overhanging branch. Clear their near side too.
		cluster.material_override = region.materials.Thicket
		cluster.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		cluster.visibility_range_end = 57.
		cluster.visibility_range_end_margin = 4.
		region._scenery(cluster)

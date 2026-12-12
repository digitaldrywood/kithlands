extends SceneTree
## Verify the actual imported fitting IDs, including compressed Web-safe UVs.
const COSTUME := preload("res://field_costume.gd")


func _initialize() -> void:
	var source := COSTUME.OUTFITS.instantiate()
	var failures := 0
	for fabric in ["Cloth", "Leather", "Mail", "Plate"]:
		var coat: Mesh = source.find_child(fabric + "Coat", true, false).mesh
		var expected := _count(coat)
		print(fabric, " triangles per fitting ", expected)
		for key in [0, 1, 2, 4]:
			if not expected.has(key) and (key != 4 or fabric in ["Cloth", "Mail"]):
				failures += 1
		for mask in 8:
			var equipped := {}
			for index in 3:
				if mask & (1 << index):
					equipped[["body", "waist", "legs"][index]] = true
			for swimmer in [false, true]:
				var trimmed := COSTUME._pattern(fabric, coat, swimmer, COSTUME.coverage(equipped))
				var kept := _count(trimmed)
				for key in expected:
					if kept.get(key, 0) != (0 if mask & key else expected[key]):
						failures += 1
	source.free()
	print("64 fitting masks, failures ", failures)
	quit(int(failures > 0))


func _count(mesh: Mesh) -> Dictionary:
	var counts := {}
	for i in mesh.get_surface_count():
		var arrays := mesh.surface_get_arrays(i)
		var indices: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
		var tags = arrays[Mesh.ARRAY_TEX_UV2]
		for j in range(0, indices.size(), 3):
			var key := 0 if tags == null else roundi(tags[indices[j]].x)
			counts[key] = counts.get(key, 0) + 1
	return counts

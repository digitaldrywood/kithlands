extends SceneTree

const Drive := preload("res://mine_signal.gd")


func _initialize() -> void:
	for n in range(1, 4):
		var stand := MeshInstance3D.new()
		stand.material_override = StandardMaterial3D.new()
		stand.visibility_range_end = 32.
		var drive := Drive.new()
		stand.add_child(drive)
		drive.build(n)
		var triangles := 0
		var meshes: Array[Mesh] = []
		for part in drive.get_children():
			assert(part.material_override == stand.material_override)
			assert(part.visibility_range_end == 32.)
			meshes.append(part.mesh)
			triangles += part.mesh.surface_get_array_index_len(0) / 3
		assert(triangles < 1600)
		for t in [0., .27, .64, 1., .32, 0.]:
			drive.set_state(t, false)
			for i in meshes.size():
				assert(drive.get_child(i).mesh == meshes[i])
			match n:
				1:
					var bottom := drive.cable.transform * Vector3.DOWN
					assert(is_equal_approx(bottom.y, 1.28 - 1.17 * t + 1.58))
				2:
					assert(is_equal_approx(drive.wheels[0].rotation.z, -.65 + 1.33 * t))
				3:
					assert(is_equal_approx(drive.carrier.position.x, -.63 + 1.26 * t))
					for i in 2:
						var offset := drive.wheels[i].position.x - drive.carrier.position.x
						assert(is_equal_approx(offset, -.62 if i == 0 else .62))
						var radial := drive.wheels[i].basis * Vector3.UP
						assert(radial.is_equal_approx(Vector3.UP.rotated(Vector3.BACK, -1.26 * t / .271)))
		drive.set_state(1., true)
		var frozen := drive.wheels[0].transform
		drive.set_state(.8, true)
		assert(drive.wheels[0].transform == frozen)
		print("Mine station %d passed with %d additional triangles" % [n, triangles])
		stand.free()
	quit()

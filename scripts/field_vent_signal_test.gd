extends SceneTree

const Vent := preload("res://vent_signal.gd")


func _initialize() -> void:
	for n in range(1, 4):
		var stand := MeshInstance3D.new()
		stand.material_override = StandardMaterial3D.new()
		stand.visibility_range_end = 24.
		var vent := Vent.new()
		stand.add_child(vent)
		vent.build(n)
		assert(vent.get_child_count() == 2)
		assert(vent.vapor.visibility_range_end == stand.visibility_range_end)
		assert(not vent.vapor.visible)
		var jets: ArrayMesh = vent.vapor.mesh
		var triangles := jets.surface_get_array_len(0) / 3
		assert(triangles == 120)
		for t in [.35, 1., .5, 0.]:
			vent.pose(t, 3., true)
			assert(vent.vapor.visible == (t > 0.))
			var frozen: float = vent.heat.get_shader_parameter("phase")
			vent.pose(t, 5., true)
			assert(vent.heat.get_shader_parameter("phase") == frozen)
			vent.pose(t, 5., false)
			if t > 0.:
				assert(is_equal_approx(vent.heat.get_shader_parameter("lift"), t))
				assert(vent.heat.get_shader_parameter("phase") != frozen)
			assert(vent.vapor.mesh == jets)
		stand.free()
	print("Three vents passed heat, cooling, reduced motion and mesh reuse checks")
	quit()

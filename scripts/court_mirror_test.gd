extends SceneTree

const Mirror := preload("res://court_mirror.gd")


func _initialize() -> void:
	for n in range(1, 4):
		var stand := Node3D.new()
		var pivot := MeshInstance3D.new()
		stand.add_child(pivot)
		pivot.material_override = StandardMaterial3D.new()
		pivot.visibility_range_end = 28.
		var dial := Mirror.new()
		pivot.add_child(dial)
		dial.build(n)
		assert(dial.reflected.get_parent() == stand)
		assert(not dial.reflected.visible)
		assert(dial.glass.get_shader_parameter(&"hour") == float(n - 2))
		var pane := dial.get_child(0) as MeshInstance3D
		var rim := dial.get_child(1) as MeshInstance3D
		assert(pane.material_override == dial.glass)
		assert(rim.material_override == pivot.material_override)
		assert(pane.visibility_range_end == 28. and rim.visibility_range_end == 28.)
		var geometry := pane.mesh
		for amount in [0., .5, .86, 1., 1., .5, 0., 1.]:
			dial.pose(amount)
			var sun: float = dial.glass.get_shader_parameter(&"sunlight")
			assert(is_equal_approx(sun, smoothstep(.62, 1., amount)))
			assert(dial.reflected.visible == (sun > 0.))
			assert(is_equal_approx(dial.reflected.light_energy, sun * 3.1))
			assert(pane.mesh == geometry)
		stand.free()
	print("Three mirrors passed rotation, light and mesh checks")
	quit()

extends SceneTree
## A single local draw, loaded once on entry to the den.
const Court := preload("res://amber_court.gd")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var court := Court.new()
	root.add_child(court)
	court.den = Vector3(350., 0., -44.)
	var data := {"court": "Amber Court", "party": [{"x": 350., "z": 0.}], "leader": 0}
	court.refresh(data)
	assert(not court.roots, "Built the den from a different chamber")
	data.party[0].z = -38.
	court.refresh(data)
	var roots := court.roots
	assert(roots and roots.position == court.den and roots.mesh.get_surface_count() == 1)
	assert(roots.mesh.get_faces().size() <= 13000 * 3)
	var geometry := roots.mesh.surface_get_arrays(0)
	for vertex: Vector3 in geometry[Mesh.ARRAY_VERTEX]:
		assert(vertex.is_finite())
		assert(vertex.x > 3.5 or vertex.z < -3.5, "Roots obscure the central seal")
		if vertex.y > .4:
			assert(vertex.x > 5. or vertex.z < -5., "High roots on the fighting floor")
	for normal: Vector3 in geometry[Mesh.ARRAY_NORMAL]:
		assert(normal.is_normalized())
	court.refresh(data)
	assert(court.roots == roots, "Rebuilt the mesh on the next snapshot")
	court.free()
	print("Den geometry, clearance and reuse passed")
	quit()

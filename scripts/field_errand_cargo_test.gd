extends SceneTree

const Carrier := preload("res://errand_cargo.gd")


func _initialize() -> void:
	var a := Carrier.new()
	var b := Carrier.new()
	var failed := false
	for id in ["alden", "oren"]:
		a.build(id)
		b.build(id)
		var mesh := a.parcel.mesh
		var bounds := mesh.get_aabb()
		var size := Vector3(.45, .39, .31) if id == "alden" else Vector3(.27, .30, .25)
		if mesh != b.parcel.mesh or mesh.get_surface_count() != 1 or a.get_child_count() != 1:
			failed = true
		if not is_zero_approx(bounds.position.y) or bounds.size.distance_to(size) > .01:
			failed = true
		var faces := mesh.get_faces()
		var grip := Vector3.UP * (size.y - .01)
		var nearest := INF
		for i in range(0, faces.size(), 3):
			var p := faces[i]
			nearest = minf(nearest, p.distance_to(grip))
			if not p.is_finite() or (faces[i+1] - p).cross(faces[i+2] - p).length_squared() < 1e-18:
				failed = true
				push_error("Invalid triangle in " + id)
		if nearest > .014 or faces.size() > 10500:
			failed = true
		print(id, " bounds ", bounds, " triangles ", faces.size()/3, " grip ", nearest)
	a.build("")
	failed = failed or a.parcel.mesh != null
	a.free()
	b.free()
	quit(1 if failed else 0)

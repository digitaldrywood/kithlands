extends SceneTree

const Trail := preload("res://field_trail.gd")


func _initialize() -> void:
	var trail := Trail.new()
	root.add_child(trail)
	var origin := Vector3(-300., .47, 7.)
	trail.mark(origin, "alden", 1.)
	assert(not trail.visible and not trail.multimesh)
	for i in Trail.CAPACITY + 1:
		trail.mark(origin + Vector3.RIGHT * i, "fenn", .74)
		trail.advance(.05, "fenn", false)
	var batch := trail.multimesh
	assert(trail.visible and batch.visible_instance_count == Trail.CAPACITY)
	assert(trail._age[0] < trail._age[1] and trail._marks[0].g == 1.)
	assert(batch.mesh.get_faces().size() == Trail.MOTES * 6)
	trail.mark(origin, "rook", 1.48)
	assert(batch == trail.multimesh and batch.visible_instance_count == 1)
	assert(trail._marks[0].g == 0. and is_equal_approx(trail._marks[0].b, 1.48))
	trail.advance(.73, "rook", false)
	assert(not trail.visible and batch.visible_instance_count == 0)
	trail.mark(origin, "fenn", .62)
	trail.advance(.73, "fenn", false)
	assert(trail.visible)
	trail.advance(.01, "fenn", true)
	assert(not trail.visible)
	trail.mark(origin, "rook", .62)
	trail.advance(.1, "alden", false)
	assert(not trail.visible)
	trail.free()
	print("Trail capacity, region change, lifetime and reduced motion passed")
	quit()

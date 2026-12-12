extends SceneTree
## Pass the absolute path to shared/field_almanac.json after --.
const FAUNA := preload("res://hedgerow.gd")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failed = true


func _run() -> void:
	var source := OS.get_cmdline_user_args()[0]
	var places: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(source)).places
	var group := FAUNA.new()
	root.add_child(group)
	var kinds := 0
	for id in ["alden", "rook", "brin", "kest", "mira", "fenn", "oren", "sol", "vara", "delta"]:
		for x in [0., 40.]:
			group.populate(id, Vector2(x, 0.), places[id].model)
		group.follow(Vector3.ZERO, 0., {"present": true})
		var trail: Dictionary = group.trails[0]
		var body: MeshInstance3D = trail.body
		var markers := body.find_children("FieldMark", "MeshInstance3D", true, false)
		var marked: bool = id in ["rook", "brin", "oren", "fenn", "sol"]
		_check(markers.size() == (2 if marked else 0), id + " wrong decoration count")
		_check(not group.trails[1].root.visible, id + " distant wildlife visible")
		if marked:
			kinds += 1
			_check(
				group.trails[1].body.get_node("FieldMark").mesh == body.get_node("FieldMark").mesh,
				id + " duplicate body mesh"
			)
			_check(
				body.find_children("*", "CollisionObject3D", true, false).is_empty(),
				id + " added a gameplay hitbox"
			)
			var mobile: MeshInstance3D
			var triangles := 0
			for node in markers:
				if node.get_parent() != body:
					mobile = node
				var shape: Mesh = node.mesh
				triangles += int(shape.surface_get_array_index_len(0) / 3.)
				for n: Vector3 in shape.surface_get_arrays(0)[Mesh.ARRAY_NORMAL]:
					_check(n.is_normalized(), id + " invalid face")
			_check(triangles < 800, id + " excessive geometry")
			for alert in [0., 1.]:
				trail.pace = 0.
				trail.alert = alert
				group._pose(trail, .425, false, .0)
				group._markings.display(trail, .425, false)
				var resting := mobile.global_transform
				group._pose(trail, .425, false, .0)
				group._markings.display(trail, .425, true)
				var same := resting.is_equal_approx(mobile.global_transform)
				_check(same == (alert > 0.), id + " incorrect watch response")
			var floor_y := INF
			var stretch := 0.
			for index in 48:
				var t := index * .061
				trail.alert = 0. if index < 32 else 1.
				trail.pace = 0. if index < 32 else 1.
				trail.gait = t * 10.
				group._pose(trail, t, index >= 32, .016)
				group._markings.display(trail, t, true)
				for node in markers:
					var rel: Transform3D = (
						trail.root.global_transform.affine_inverse() * node.global_transform
					)
					_check(rel.is_finite(), id + " invalid articulation")
					for p: Vector3 in node.mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]:
						var v := rel * p
						floor_y = minf(floor_y, v.y)
						stretch = maxf(stretch, v.length())
			_check(floor_y > .0 and stretch < 1., id + " left the animal's envelope")
			print(places[id].animal, " ", triangles, " added triangles, clearance ", floor_y)
		group.unload(id)
		_check(group.trails.is_empty(), id + " retained trail")
		await process_frame
	_check(kinds == 5, "missing almanac variant")
	group.free()
	quit(int(failed))

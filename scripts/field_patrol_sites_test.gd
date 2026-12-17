extends SceneTree

const Region := preload("res://region.gd")
var failed := false


func check(ok: bool, reason: String) -> void:
	if not ok:
		failed = true
		push_error(reason)


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	if args.size() != 1:
		push_error("Pass a field initialization response after --")
		quit(1)
		return
	var world: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0])).world
	var unique := {}
	var sites := {}
	var terrain := {}
	for zone in world.origins:
		terrain[zone.id] = preload("res://homeland_grade.gd").new(zone.id, Vector2(zone.x, zone.z))
	for site in world.sites:
		if site.kind == "story" and site.prop == "trail":
			sites[site.id] = site
	for patrol in world.patrols:
		if not patrol.id.begins_with("origin_"):
			continue
		check(sites.has(patrol.id), "Missing story site " + patrol.id)
		if not sites.has(patrol.id):
			continue
		var site: Dictionary = sites[patrol.id]
		var grade: RefCounted = terrain[site.story]
		var node := Region.patrol_remains(site, patrol, grade)
		if not node:
			check(false, "Missing patrol model " + site.id)
			continue
		var start := Vector2(patrol.x, patrol.z)
		check(node.position == Vector3(start.x, grade.height(start), start.y), "Wrong position " + site.id)
		var direction := start.direction_to(Vector2(patrol.to_x, patrol.to_z))
		check(direction.is_equal_approx(Vector2(node.basis.x.x, node.basis.x.z)), "Wrong heading " + site.id)
		check(node.has_node("GroundContact"), "Missing shadow " + site.id)
		var mesh := node.mesh
		var faces := mesh.get_faces()
		var bounds := mesh.get_aabb()
		var lane := INF
		for i in faces.size():
			var v := faces[i]
			var p := node.transform * v
			if not p.is_finite() or not is_equal_approx(grade.height(Vector2(p.x, p.z)), node.position.y):
				check(false, "Invalid grade under " + site.id)
				break
			if v.z * faces[i - i % 3].z <= 0.:
				check(false, "Triangle crosses patrol " + site.id)
				break
			lane = minf(lane, absf(v.z))
		var signature := hash(faces)
		print("%s %d triangles, lane %.3f, ground %.3f, height %.3f" % [site.id, faces.size()/3, lane, bounds.position.y, bounds.end.y])
		check(not unique.has(signature), "Repeated patrol mesh " + site.id)
		unique[signature] = site.id
		check(mesh.get_surface_count() == 1 and faces.size() > 0 and faces.size() <= 3600, "Mesh budget " + site.id)
		check(lane >= 1.14 and bounds.position.z < 0. and bounds.end.z > 0., "Patrol clearance " + site.id)
		check(bounds.position.y >= -.08 and bounds.position.y <= 0. and bounds.end.y < .8, "Ground contact " + site.id)
		check(bounds.position.x >= -1.7 and bounds.end.x <= 2.8 and maxf(absf(bounds.position.z),bounds.end.z) <= 2.35, "Outside clearing " + site.id)
		node.free()
	check(unique.size() == sites.size() and sites.size() == world.origins.size() * 3, "Incomplete story patrol set")
	quit(int(failed))

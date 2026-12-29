extends RefCounted
const Sign := preload("res://field_sign.gd")
const HOST_RADIUS := .39
const HOST_BASE := .12


class WingSurface:
	var points := PackedVector3Array()
	var indices := PackedInt32Array()
	var bounds: AABB

	func _init(mesh: Mesh) -> void:
		for surface in mesh.get_surface_count():
			if mesh.surface_get_primitive_type(surface) != Mesh.PRIMITIVE_TRIANGLES:
				continue
			var arrays := mesh.surface_get_arrays(surface)
			var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
			var start := points.size()
			points.append_array(vertices)
			if arrays[Mesh.ARRAY_INDEX] == null:
				for i in vertices.size():
					indices.append(start + i)
			else:
				var local: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
				for index in local:
					indices.append(start + index)
		bounds = mesh.get_aabb()
		for point in points:
			var reach := absf(point.x) - .39
			if reach <= 0.:
				continue
			var radius := Vector2(reach, point.y - .35).length() * reach * 1.37
			var extent := Vector3(radius, radius, 0.)
			bounds = bounds.expand(point - extent).expand(point + extent)

	func intersect(start: Vector3, ray: Vector3, lift: float) -> Variant:
		if bounds.intersects_ray(start, ray) == null:
			return null
		var posed := points.duplicate()
		for i in posed.size():
			var p := posed[i]
			var reach := absf(p.x) - .39
			if reach > 0.:
				var wrist := Vector2(signf(p.x) * .39, .35)
				var xy := wrist + (Vector2(p.x, p.y) - wrist).rotated(-lift * reach * 1.37)
				posed[i] = Vector3(xy.x, xy.y, p.z)
		var nearest: Variant = null
		var distance := INF
		for i in range(0, indices.size(), 3):
			var hit = Geometry3D.ray_intersects_triangle(start, ray, posed[indices[i]], posed[indices[i + 1]], posed[indices[i + 2]])
			if hit != null and start.distance_squared_to(hit) < distance:
				nearest = hit
				distance = start.distance_squared_to(hit)
		return nearest


static func bind_wing(part: MeshInstance3D) -> void:
	var mesh := part.mesh
	if not mesh.has_meta("wing_surface"):
		mesh.set_meta("wing_surface", WingSurface.new(mesh))
	part.set_meta("flexible_wing", mesh.get_meta("wing_surface"))


static func wing_depth(actor, camera: Camera3D, mouse: Vector2) -> float:
	var origin := camera.project_ray_origin(mouse)
	var direction := camera.project_ray_normal(mouse)
	var depth := INF
	for side in ["WingL", "WingR"]:
		var wing := actor.body.get_node_or_null(side) as MeshInstance3D
		depth = minf(depth, mesh_depth(wing, camera, origin, direction))
		if wing:
			for child in wing.get_children():
				if child is MeshInstance3D and child.has_meta("regalia"):
					depth = minf(depth, mesh_depth(child, camera, origin, direction))
	return depth


static func mesh_depth(part: MeshInstance3D, camera: Camera3D, origin: Vector3, direction: Vector3) -> float:
	if not is_instance_valid(part) or not part.mesh or not part.is_visible_in_tree() or not (part.layers & camera.cull_mask):
		return INF
	var local := part.global_transform.affine_inverse()
	var start := local * origin
	var ray := local.basis * direction
	if part.has_meta("flexible_wing"):
		var shape: WingSurface = part.get_meta("flexible_wing")
		var lift := clampf(part.global_basis.x.normalized().y + float(part.get_meta(&"wing_lag", 0.)), -1., 1.)
		var point = shape.intersect(start, ray, lift)
		return -camera.to_local(part.to_global(point)).z if point != null else INF
	if part.get_aabb().intersects_ray(start, ray) == null:
		return INF
	var surface := part.mesh.generate_triangle_mesh()
	if not surface:
		return INF
	var hit := surface.intersect_ray(start, ray)
	if hit:
		return -camera.to_local(part.to_global(hit.position)).z
	return INF


static func enemy(camera: Camera3D, actors: Array, mouse: Vector2, lens: float, touch: bool, loot_under_pointer := false) -> String:
	var best := INF
	var front := INF
	var chosen := ""
	for actor in actors:
		if not actor.is_visible_in_tree() or actor.down or not actor.hostile:
			continue
		var tag: Label3D = actor.badge
		if tag.is_visible_in_tree() and not tag.text.is_empty() and (tag.layers & camera.cull_mask):
			if Sign.caption_bounds(camera, tag).has_point(mouse):
				return actor.actor_id
		var feet: Vector3 = actor.global_position
		var height: Vector3 = Vector3.UP * actor.anchor_height
		var chest := feet + height * .5
		if camera.is_position_behind(chest):
			continue
		var low := camera.unproject_position(feet + height * .15)
		var high := camera.unproject_position(feet + height * .83)
		var on_body := Geometry2D.get_closest_point_to_segment(mouse, low, high)
		var gap := mouse.distance_to(on_body)
		var width := camera.unproject_position(chest).distance_to(
			camera.unproject_position(chest + camera.global_basis.x * height.y * .16)
		)
		if actor.get("kind") in ["bat", "boss"]:
			var wing := wing_depth(actor, camera, mouse)
			if wing < INF:
				if best > 0. or wing < front:
					best = 0.
					front = wing
					chosen = actor.actor_id
				continue
		# Forgive small misses on touch without capturing distant movement clicks.
		var reach := width if loot_under_pointer else maxf(width, 38. if touch else 24.) + 9. / lens
		if gap > reach:
			continue
		var score := maxf(0., gap - width * .58)
		var depth := -camera.to_local(chest).z
		if score < best or (is_equal_approx(score, best) and depth < front):
			best = score
			front = depth
			chosen = actor.actor_id
	return chosen


static func _reach(camera: Camera3D, mid: Vector3, radius: float, touch: bool) -> float:
	var width := camera.unproject_position(mid).distance_to(
		camera.unproject_position(mid + camera.global_basis.x * radius)
	)
	return width + (16. if touch else 7.)


static func host_area(camera: Camera3D, residents: Array, id: String, touch: bool) -> Rect2:
	for resident in residents:
		if resident.get("talk_site") != id:
			continue
		var eyes: MeshInstance3D = resident.eyes
		if not eyes.is_visible_in_tree() or not (eyes.layers & camera.cull_mask):
			continue
		var rig: Node3D = resident.rig
		var head := eyes.to_global(eyes.get_aabb().get_center())
		var base := rig.global_position.lerp(head, HOST_BASE)
		if camera.is_position_behind(base) or camera.is_position_behind(head):
			continue
		var reach := _reach(camera, base.lerp(head, .5), HOST_RADIUS * rig.global_basis.x.length(), touch)
		var area := Rect2(camera.unproject_position(base), Vector2.ZERO)
		return area.expand(camera.unproject_position(head)).grow(reach)
	return Rect2()


static func _gap(camera: Camera3D, mouse: Vector2, a: Vector3, b: Vector3, radius: float, touch: bool) -> float:
	if camera.is_position_behind(a) or camera.is_position_behind(b):
		return INF
	var low := camera.unproject_position(a)
	var high := camera.unproject_position(b)
	var reach := _reach(camera, a.lerp(b, .5), radius, touch)
	var nearest := Geometry2D.get_closest_point_to_segment(mouse, low, high)
	var gap := mouse.distance_to(nearest)
	return gap if gap <= reach else INF


static func shoal(camera: Camera3D, mouse: Vector2, pool: MeshInstance3D, touch: bool) -> float:
	if not pool or not pool.is_visible_in_tree():
		return INF
	var center := pool.global_position
	var depth := camera.global_position.distance_to(center)
	if camera.is_position_behind(center) or depth >= pool.visibility_range_end:
		return INF
	var extent := pool.get_aabb().size.x * .42
	var offset := camera.unproject_position(center) - mouse
	var radius := _reach(camera, center, extent, touch)
	var rise := absf(camera.global_position.y - center.y) / maxf(depth, .01)
	var padding := 16. if touch else 7.
	var vertical := (radius - padding) * rise + padding
	var gap := Vector2(offset.x / radius, offset.y / vertical)
	return offset.length() if gap.length_squared() <= 1. else INF


static func host(camera: Camera3D, residents: Array, mouse: Vector2, touch: bool) -> String:
	var chosen := ""
	var best := INF
	var front := INF
	for resident in residents:
		if not resident.has("talk_site"):
			continue
		var rig: Node3D = resident.rig
		var eyes: MeshInstance3D = resident.eyes
		if not eyes.is_visible_in_tree() or not (eyes.layers & camera.cull_mask):
			continue
		var head := eyes.to_global(eyes.get_aabb().get_center())
		var feet := rig.global_position
		var gap := _gap(camera, mouse, feet.lerp(head, HOST_BASE), head, HOST_RADIUS * rig.global_basis.x.length(), touch)
		if gap == INF:
			continue
		var depth := -camera.to_local(feet.lerp(head, .5)).z
		if gap < best or (is_equal_approx(gap, best) and depth < front):
			best = gap
			front = depth
			chosen = resident.talk_site
	return chosen


static func station(camera: Camera3D, mouse: Vector2, meshes: Dictionary, available: Array, center: Vector3) -> String:
	var front := INF
	var result := ""
	for id in meshes:
		var mesh: MeshInstance3D = meshes[id]
		if mesh.global_position.distance_to(center) > 14. or id not in available:
			continue
		var depth := mesh_depth(mesh, camera, camera.project_ray_origin(mouse), camera.project_ray_normal(mouse))
		if depth < front:
			result = id
			front = depth
	return result


static func story_object(camera: Camera3D, mouse: Vector2, bounds: AABB, touch: bool) -> bool:
	if camera.is_position_behind(bounds.get_center()):
		return false
	var hitbox := bounds.grow(.13 if touch else .035)
	return hitbox.intersects_ray(camera.project_ray_origin(mouse), camera.project_ray_normal(mouse)) != null


static func workbench(camera: Camera3D, mouse: Vector2, origin: Vector3, touch: bool) -> bool:
	var bounds := AABB(Vector3(-1., 0., -.57), Vector3(2., 2.33, 1.11))
	if touch:
		bounds = bounds.grow(.12)
	var start := camera.project_ray_origin(mouse) - origin
	return bounds.intersects_ray(start, camera.project_ray_normal(mouse)) != null


static func dial(camera: Camera3D, mouse: Vector2, origin: Vector3, tree: String, lit: bool, touch: bool) -> float:
	var prism := origin + Vector3(0., 0., -.36)
	var best := _gap(camera, mouse, prism, prism + Vector3.UP * (2.2 if lit else 1.32), .24, touch)
	for side: float in [-1., 1.]:
		var curve := preload("res://heartwood.gd").trunk(tree, side)
		var start := origin + curve[0]
		for i in range(1, 9):
			var t := i / 8.
			var end := origin + curve[0].bezier_interpolate(curve[1], curve[2], curve[3], t)
			best = minf(best, _gap(camera, mouse, start, end, .31 * (1. - .94 * t * t), touch))
			start = end
	return best

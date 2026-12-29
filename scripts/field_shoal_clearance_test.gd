extends SceneTree

const Shoals = preload("res://wild_shoals.gd")
const SOURCES := ["shoals", "shoal_rent", "shoal_bolts", "shoal_bowl", "drydock_fishing"]


class Dock:
	var materials := {"Craft": null}
	var belay_loads := {}
	var canvas_litters := {}
	var station_meshes := {}
	var sight_flags := {}
	var props: Array[MeshInstance3D] = []

	var footing:
		get:
			return self

	func height(_point: Vector3) -> float:
		return 0.

	func lamp(_x, _z, _color, _range, _height) -> void:
		pass

	func _scenery(prop: MeshInstance3D) -> void:
		props.append(prop)


func launch_radius() -> float:
	var dock := Dock.new()
	var launch := Shoals.Launch.new()
	var leader := Node3D.new()
	var radius := 0.
	for stroke in [0., PI / 2., -PI / 2.]:
		launch.boat.stroke = stroke
		launch.follow(dock, {"boating": true, "cargo": 1}, leader, .1)
		var hull: MeshInstance3D = launch.boat.hull
		for part in [hull] + hull.get_children():
			for vertex in part.mesh.get_faces():
				var point: Vector3 = part.transform * vertex
				radius = maxf(radius, Vector2(point.x, point.z).length())
	for prop in dock.props:
		prop.free()
	leader.free()
	return radius


func clearance(prop: MeshInstance3D, point: Vector3, bottom := .16) -> float:
	var faces := prop.mesh.get_faces()
	var pose := prop.transform
	var gap := INF
	for i in range(0, faces.size(), 3):
		var a := pose * faces[i] - point
		var b := pose * faces[i + 1] - point
		var c := pose * faces[i + 2] - point
		if maxf(a.y, maxf(b.y, c.y)) < bottom or minf(a.y, minf(b.y, c.y)) > 1.85:
			continue
		var p := Vector2(a.x, a.z)
		var q := Vector2(b.x, b.z)
		var r := Vector2(c.x, c.z)
		if absf((q - p).cross(r - p)) > .00001 and Geometry2D.point_is_inside_triangle(Vector2.ZERO, p, q, r):
			return 0.
		for edge in [[p, q], [q, r], [r, p]]:
			gap = minf(gap, Geometry2D.get_closest_point_to_segment(Vector2.ZERO, edge[0], edge[1]).length())
	return gap


func _initialize() -> void:
	var shared := OS.get_cmdline_user_args()[0]
	var checked := 0
	var landings := 0
	var radius := launch_radius()
	var turning_gap := INF
	var failures := 0
	var nearest := INF
	var farthest := 0.
	var sites := []
	var patrols := []
	for source in SOURCES:
		var data: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_" + source + ".json")))
		sites.append_array(data.sites)
		patrols.append_array(data.patrols)
	for site in sites:
		if not site.id.begins_with("toll_pier_shoal_"):
			continue
		var dock := Dock.new()
		var landing := Shoals.Launch.new().station(dock, site)
		if not landing:
			Shoals.place(dock, site)
		else:
			landings += 1
			if dock.station_meshes.get(site.id) not in dock.props:
				print("Missing clickable landing ", site.id)
				failures += 1
		var anchor := Vector3(site.x, 0., site.z)
		var target := Shoals.position_for(site)
		farthest = maxf(farthest, target.distance_to(anchor))
		var expected: Vector3 = anchor if landing else dock.props.back().position
		if target != expected or target.distance_to(anchor) > 1.9:
			print("Missed interaction ", site.id)
			failures += 1
		var gap := INF
		for prop in dock.props:
			if landing:
				var space := clearance(prop, anchor, -.5)
				turning_gap = minf(turning_gap, space - radius)
				if space <= radius:
					print("Launch overlap ", site.id, " gap=", space - radius)
					failures += 1
				gap = minf(gap, space)
			else:
				gap = minf(gap, clearance(prop, anchor))
			for enemy in patrols:
				var start := Vector3(enemy.x, 0., enemy.z)
				var end := Vector3(enemy.to_x, 0., enemy.to_z)
				if Geometry3D.get_closest_point_to_segment(anchor, start, end).distance_to(anchor) > 5.:
					continue
				var samples := ceili(start.distance_to(end) * 4)
				for j in samples + 1:
					gap = minf(gap, clearance(prop, start.lerp(end, float(j) / maxi(1, samples))))
			prop.free()
		checked += 1
		nearest = minf(nearest, gap)
		if gap < .42 or not is_finite(gap):
			print("Blocked ", site.id, " gap=", gap)
			failures += 1
	print("Shoal stations ", checked, " blocked ", failures, " closest ", nearest, " max reach ", farthest)
	print("Launch stops ", landings, " turn radius ", radius, " closest hull clearance ", turning_gap)
	quit(1 if failures or not checked or landings != 5 or radius <= 0. else 0)

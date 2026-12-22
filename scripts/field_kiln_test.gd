extends SceneTree
## Rebuild the nursery and the two bridge lengths independently of a save.
const Court := preload("res://caldera_plaza.gd")
var failures := 0


func _check(ok: bool, label: String) -> void:
	if not ok:
		failures += 1
		if failures <= 6:
			push_error(label)


class Landing extends Node3D:
	var lamps: Array[Vector3] = []

	func lamp(x: float, z: float, _color: Color, _energy: float, height: float) -> void:
		lamps.append(Vector3(x, height, z))

	func distance_to_floor(point: Vector2, rooms: Array) -> float:
		var gap := INF
		for room in rooms:
			var rect: Rect2 = room.rect
			var edges := (point - rect.get_center()).abs() - rect.size * .5
			gap = minf(gap, maxf(edges.x, edges.y))
		return gap


func _north_landing() -> void:
	var region := Landing.new()
	var rooms := [{"rect": Rect2(-2.5, -23., 5., 23.)}, {"rect": Rect2(-7., -30., 14., 14.)}]
	for blocked in [false, true]:
		if blocked:
			rooms.append({"rect": Rect2(2.5, -16., 3., 3.)})
		var court := Court.new("seeds-room_2")
		court.fire = preload("res://wild_carving.gd").new("embers")
		var stone_state := court.rng.state
		var heat_state: int = court.fire.rng.state
		region.lamps.clear()
		court._north_landing(region, Vector2.ZERO, rooms, 23.)
		_check(region.lamps.size() == (1 if blocked else 2), "Light without a supported lantern")
		for lamp in region.lamps:
			_check(Vector3(absf(lamp.x), lamp.y, lamp.z).is_equal_approx(Vector3(3.21, 1.29, -14.88)), "Light outside lantern")
			_check(not blocked or lamp.x < 0., "Light on closed shoulder")
		_check(court.rng.state == stone_state and court.fire.rng.state == heat_state, "Lamp changed paving seed")
		for mesh in [court, court.fire]:
			var sides := {}
			for p: Vector3 in mesh._points:
				sides[signf(p.x)] = true
				var gap := Vector2(absf(p.x) - 3.21, p.z + 14.88)
				_check(gap.length() < .29 and p.y >= .779 and p.y <= 1.681, "Lamp misses bridge cap")
				_check(region.distance_to_floor(Vector2(p.x, p.z), rooms) > .41, "Lamp blocks crossing")
			_check(sides.has(-1.) and sides.has(1.) != blocked, "Wrong lamp count")
	region.free()


func _initialize() -> void:
	_north_landing()
	for scale: float in [.64, 1.]:
		var wheel := Court.new("wheel")
		wheel.fire = preload("res://wild_carving.gd").new("embers")
		wheel._wheel(scale)
		var found := {}
		for i in range(0, wheel._indices.size(), 3):
			var a := wheel._points[wheel._indices[i]]
			var b := wheel._points[wheel._indices[i + 1]]
			var c := wheel._points[wheel._indices[i + 2]]
			_check((c - a).cross(b - a).y > 0., "Inverted or collapsed wheel face %d" % i)
			var tag := roundi(wheel._paint[wheel._indices[i]].a * 4.)
			found[tag] = true
		_check(found.size() == 4, "Missing kiln finish")
		for normal in wheel._normals:
			_check(normal.is_normalized(), "Invalid normal")
		for length: float in [6.5, 7.]:
			for u in [Vector3.RIGHT, Vector3.FORWARD, Vector3.LEFT, Vector3.BACK]:
				_apron(u, length, scale)
	var bed := Court.new("seeds-room_2")
	bed.fire = preload("res://wild_carving.gd").new("embers")
	bed._coal_bed()
	for mesh in [bed, bed.fire]:
		for p: Vector3 in mesh._points:
			_check(p.y > .011 and p.y < .06, "Planter outside walking surface")
			_check(p.length() > .26, "Planter covers the wheel hub")
		for normal: Vector3 in mesh._normals:
			_check(normal.y > 0., "Inverted planter face")
	var drift := Court.new("seeds-room_2")
	drift._leaf_drifts()
	_check(not drift._points.is_empty(), "No orchard drift")
	for p in drift._points:
		_check(p.y > .009 and p.y < .06, "Leaf outside walking surface")
		_check(p.length() > 2.5 and p.length() < 4.5, "Leaf outside wheel shoulder")
		for corner in 4:
			var axis := drift._ray(PI * (.25 + corner * .5))
			var across := axis.cross(Vector3.UP)
			_check(absf(p.dot(axis) - 3.39) > .36 or absf(p.dot(across)) > .75, "Covered grate")
	for normal in drift._normals:
		_check(normal.is_normalized() and normal.y > 0., "Inverted leaf")
	print("Two kiln sizes, 16 approaches, failures: ", failures)
	quit(int(failures > 0))


func _apron(u: Vector3, length: float, scale: float) -> void:
	var sill := Court.new("sill")
	sill._sill(u, length)
	for point in sill._points:
		_check(point.y > .006 and point.y < .022, "Sill outside walking surface")
		_check(point.dot(u) <= length and point.dot(u) > length - .84, "Loose bridge anchor")
		_check(absf(point.dot(u.cross(Vector3.UP))) <= 2.5, "Sill beyond bridge")
	for normal in sill._normals:
		_check(normal.y > .99, "Inverted sill")
	var road := Court.new("road")
	road._apron(u, length, scale)
	var rows := 5 if scale < 1. else 3
	# Each block has four bevels and a cap. The first two vertices
	# of each bevel are its outer corners, in perimeter order.
	for row in rows:
		for col in 5:
			var start := 20 * (row * 5 + col)
			var p := road._points
			if row > 0:
				_check(p[start] == p[start - 100 + 9], "Open row edge")
				_check(p[start + 1] == p[start - 100 + 8], "Open row edge")
			if col > 0:
				_check(p[start + 4] == p[start - 20 + 13], "Open column edge")
				_check(p[start + 5] == p[start - 20 + 12], "Open column edge")

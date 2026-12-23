extends SceneTree
## Compare procedural mesh faces with every Go wilderness rectangle.
## Invoke with -- /path/to/init.json as for field_terrain_test.gd.
const PASSAGES := preload("res://wild_passages.gd")
var _lanes: Array[Rect2] = []


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	if args.is_empty():
		push_error("Supply a field init frame")
		quit(1)
		return
	var frame: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0]))
	for area in frame.world.areas:
		if area.get("wild"):
			var s := Vector2(area.w, area.d)
			_lanes.append(Rect2(Vector2(area.x, area.z) - s / 2, s))
	if _lanes.is_empty():
		push_error("Missing Far Roads")
		quit(1)
		return
	var failures := 0
	var total := 0
	var elapsed := 0
	var heaviest := 0
	for kind: String in PASSAGES.ANCHORS:
		var start := Time.get_ticks_usec()
		var mesh: ArrayMesh = PASSAGES.FORMS.new(kind).compose(kind)
		var duration := Time.get_ticks_usec() - start
		elapsed += duration
		heaviest = maxi(heaviest, duration)
		if kind == "mine" and mesh.get_surface_count() != 2:
			push_error("Mine fittings need a separate timber surface")
			failures += 1
		var faces := mesh.get_faces()
		var p: Vector2 = PASSAGES.ANCHORS[kind]
		total += faces.size() / 3
		if faces.is_empty() or not _clear(faces, p, kind in PASSAGES.TUNNELS):
			push_error(kind + " missing or obstructing a road")
			failures += 1
	var gallery_count := 0
	for area in frame.world.areas:
		if not area.id.ends_with("_adit"):
			continue
		var kind: String = area.id.get_slice("_", 0)
		var pose := PASSAGES.gallery_pose(area)
		var gallery: ArrayMesh = PASSAGES.GALLERY.new(kind).compose(kind)
		var roof: ArrayMesh = PASSAGES.GALLERY.new(kind).ceiling(kind)
		var faces: PackedVector3Array = pose * gallery.get_faces()
		var total_vertices := faces.size() + roof.get_faces().size()
		if roof.get_aabb().position.y < 4. or roof.get_aabb().size.x < 28.:
			push_error("Missing or low ceiling at " + kind)
			failures += 1
		if faces.is_empty() or total_vertices > 60000 or not _clear(faces, Vector2.ZERO, false, true):
			push_error(kind + " gallery missing, too dense or obstructing a road")
			failures += 1
		gallery_count += 1
		print(kind, " gallery triangles ", total_vertices / 3)
	if gallery_count != PASSAGES.TUNNELS.size():
		push_error("Missing galleries")
		failures += 1
	print(
		(
			"Far Roads %d features, %d triangles against %d lanes, %d us build, %d us max"
			% [PASSAGES.ANCHORS.size(), total, _lanes.size(), elapsed, heaviest]
		)
	)
	quit(1 if failures else 0)


func _clear(faces: PackedVector3Array, p: Vector2, tunnel: bool, gallery := false) -> bool:
	var nearby: Array[Rect2] = []
	for area in _lanes:
		if gallery or area.grow(14).has_point(p):
			nearby.append(area)
	for i in range(0, faces.size(), 3):
		var a := faces[i]
		var b := faces[i + 1]
		var c := faces[i + 2]
		var low := minf(a.y, minf(b.y, c.y))
		var high := maxf(a.y, maxf(b.y, c.y))
		if tunnel and low < 3.4 and high >= -.08:
			if minf(a.x, minf(b.x, c.x)) < 1. and maxf(a.x, maxf(b.x, c.x)) > -1.:
				print("Low ceiling over the mounted centerline at ", p, " height ", low)
				return false
		if low > (3.4 if gallery else 2.51) or high < -.08:
			continue
		var box := Rect2(Vector2(a.x, a.z) + p, Vector2.ZERO)
		box = box.expand(Vector2(b.x, b.z) + p).expand(Vector2(c.x, c.z) + p)
		for area in nearby:
			if area.intersects(box.grow(.07)):
				print(box, " touches ", area)
				return false
	return true

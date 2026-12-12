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
		var faces := mesh.get_faces()
		var p: Vector2 = PASSAGES.ANCHORS[kind]
		total += faces.size() / 3
		if faces.is_empty() or not _clear(faces, p):
			push_error(kind + " missing or obstructing a road")
			failures += 1
	print(
		(
			"Far Roads %d features, %d triangles against %d lanes, %d us build, %d us max"
			% [PASSAGES.ANCHORS.size(), total, _lanes.size(), elapsed, heaviest]
		)
	)
	quit(1 if failures else 0)


func _clear(faces: PackedVector3Array, p: Vector2) -> bool:
	var nearby: Array[Rect2] = []
	for area in _lanes:
		if area.grow(14).has_point(p):
			nearby.append(area)
	for i in range(0, faces.size(), 3):
		var a := faces[i]
		var b := faces[i + 1]
		var c := faces[i + 2]
		if minf(a.y, minf(b.y, c.y)) > 2.51 or maxf(a.y, maxf(b.y, c.y)) < -.08:
			continue
		var box := Rect2(Vector2(a.x, a.z) + p, Vector2.ZERO)
		box = box.expand(Vector2(b.x, b.z) + p).expand(Vector2(c.x, c.z) + p)
		for area in nearby:
			if area.intersects(box.grow(.07)):
				print(box, " touches ", area)
				return false
	return true

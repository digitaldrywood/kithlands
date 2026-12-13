extends SceneTree
## Rebuild the nursery and the two bridge lengths independently of a save.
const Court := preload("res://caldera_plaza.gd")
var failures := 0


func _check(ok: bool, label: String) -> void:
	if not ok:
		failures += 1
		if failures <= 6:
			push_error(label)


func _initialize() -> void:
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
	print("Two kiln sizes, 16 approaches, failures: ", failures)
	quit(int(failures > 0))


func _apron(u: Vector3, length: float, scale: float) -> void:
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

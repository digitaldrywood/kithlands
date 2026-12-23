extends RefCounted
## Low-poly masonry, strata and beams. A landmark is committed to a single
## local mesh the first time its terrain tile streams in. Shared rough stone
## uses the world's wetness, occlusion and triplanar weathering.
const X := Vector3.RIGHT
const Y := Vector3.UP
const Z := Vector3.BACK
var rng := RandomNumberGenerator.new()
var _points := PackedVector3Array()
var _normals := PackedVector3Array()
var _paint := PackedColorArray()
var _indices := PackedInt32Array()
var _colors := {}
var _texcoords := PackedVector2Array()


func _init(key: String) -> void:
	rng.seed = key.hash()


func finish() -> ArrayMesh:
	var data := []
	data.resize(Mesh.ARRAY_MAX)
	data[Mesh.ARRAY_VERTEX] = _points
	data[Mesh.ARRAY_NORMAL] = _normals
	data[Mesh.ARRAY_COLOR] = _paint
	data[Mesh.ARRAY_INDEX] = _indices
	if not _texcoords.is_empty():
		data[Mesh.ARRAY_TEX_UV] = _texcoords
	var mesh := ArrayMesh.new()
	mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data)
	return mesh


func paint(color: String) -> Color:
	if not _colors.has(color):
		_colors[color] = Color(color).srgb_to_linear()
	return _colors[color]


func quad(a: Vector3, b: Vector3, c: Vector3, d: Vector3, color: String) -> void:
	var normal := (c - a).cross(b - a).normalized()
	var tint := paint(color)
	tint *= rng.randf_range(.89, 1.04)
	tint.a = 1.
	var start := _points.size()
	_points.append(a)
	_points.append(b)
	_points.append(c)
	for i in 3:
		_normals.append(normal)
		_paint.append(tint)
		_indices.append(start + i)
	if d != a:
		_points.append(d)
		_normals.append(normal)
		_paint.append(tint)
		_indices.append(start)
		_indices.append(start + 2)
		_indices.append(start + 3)


func beam(a: Vector3, b: Vector3, r: float, color: String, tip := -1., n := 7) -> void:
	var axis := a.direction_to(b)
	var left := axis.cross(X if absf(axis.x) < .85 else Y).normalized()
	var front := axis.cross(left)
	var end := tip if tip > 0 else r
	var u := left
	for i in n:
		var angle := TAU * (i + 1) / n
		var v := left * cos(angle) + front * sin(angle)
		quad(a + u * r, b + u * end, b + v * end, a + v * r, color)
		# Caps on posts and sawn ends. Narrow cords and roots terminate in other geometry.
		if r > .075:
			quad(a, a + u * r, a + v * r, a, color)
			quad(b, b + v * end, b + u * end, b, color)
		u = v


func slab(p: Vector3, size: Vector3, color: String, yaw := 0., pitch := 0.) -> void:
	var u := X.rotated(Z, pitch).rotated(Y, yaw) * size.x * .5
	var v := Y.rotated(Z, pitch).rotated(Y, yaw) * size.y * .5
	var w := Z.rotated(Y, yaw) * size.z * .5
	for i in 3:
		quad(p + w - u - v, p + w - u + v, p + w + u + v, p + w + u - v, color)
		quad(p - w - u - v, p - w + u - v, p - w + u + v, p - w - u + v, color)
		var temp := w
		w = u
		u = v
		v = temp


func crag(p: Vector3, size: Vector3, palette: Array, n := 7, tip := .64) -> void:
	# Broken columns with individually displaced edges, talus, a cleavage
	# seam and a weathered cap. The cap stays flatter on limestone shelves.
	var drift := Vector3(rng.randf_range(-.15, .15), 0., rng.randf_range(-.13, .13)) * size
	var dirs := PackedVector3Array()
	var offset := rng.randf_range(-.61, .61)
	for i in n:
		var a := offset + TAU * i / n
		dirs.append(Vector3(cos(a), 0, sin(a)) * size * rng.randf_range(.84, 1.04))
	var top := p + drift + Y * size.y
	var last := PackedVector3Array()
	var tint := rng.randi_range(0, palette.size() - 1)
	for j in 4:
		var center := p.lerp(top, [0., .36, .82, 1.][j])
		var scale_factor: float = [1., .96, .84, tip][j]
		var row := PackedVector3Array()
		for i in n:
			row.append(center + dirs[i] * scale_factor + Y * size.y * rng.randf_range(-.042, .018))
		if j:
			for i in n:
				var color: String = palette[(tint + i / 3 + j) % palette.size()]
				quad(last[i - 1], last[i], row[i], row[i - 1], color)
				if j == 3:
					quad(top, row[i - 1], row[i], top, palette[-1])
		last = row


func arch(
	p: Vector3, r: float, width: float, depth: float, colors: Array, count := 17, end := PI
) -> void:
	# Independent voussoirs with slightly recessed mortar joints.
	for i in count:
		var a := end * i / count + .007
		var b := end * (i + 1) / count - .007
		var u := Vector3(cos(a), sin(a), 0)
		var v := Vector3(cos(b), sin(b), 0)
		var t := r + width * rng.randf_range(.94, 1.04)
		var w := Z * depth * rng.randf_range(.47, .51)
		var c: String = colors[i % colors.size()]
		var path := [p + u * r, p + v * r, p + v * t, p + u * t]
		for k in 4:
			quad(path[k - 1] - w, path[k - 1] + w, path[k] + w, path[k] - w, c)
		quad(path[0] + w, path[1] + w, path[2] + w, path[3] + w, c)
		quad(path[3] - w, path[2] - w, path[1] - w, path[0] - w, c)


func rope(a: Vector3, b: Vector3, sag: float, r: float, color: String) -> void:
	var last := a
	for i in 9:
		var t := (i + 1.) / 9.
		var p := a.lerp(b, t) - Y * sag * 4 * t * (1 - t)
		beam(last, p, r, color, r, 4)
		last = p

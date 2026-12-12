extends RefCounted
## Each model's brow in its animated Cowl space, plus temple and forehead radii.
const FIT = {
	"hero": Vector3(.171, .119, .118),
	"rook": Vector3(.25, .128, .125),
	"mira": Vector3(.197, .117, .113),
	"vara": Vector3(.193, .12, .117),
	"brin": Vector3(.196, .138, .136),
	"sol": Vector3(.173, .14, .146),
	"kest": Vector3(.184, .135, .131),
	"fenn": Vector3(.214, .125, .123),
	"oren": Vector3(.219, .192, .19)
}
static var cache := {}
var art := SurfaceTool.new()


func wear(rig: Node3D, kind: String, style: String) -> void:
	var head := rig.find_child("Cowl", true, false)
	var piece := head.get_node_or_null("Headwear") as MeshInstance3D
	if style == "":
		if piece:
			piece.hide()
			piece.mesh = null
		return
	if not piece:
		piece = MeshInstance3D.new()
		piece.name = "Headwear"
		head.add_child(piece)
	var fit: Vector3 = FIT[kind]
	piece.position = Vector3.UP * fit.x
	piece.scale = Vector3(fit.y / .12, minf(1.28, fit.y / .12), fit.z / .12)
	if not cache.has(style):
		cache[style] = build(style)
	piece.mesh = cache[style]
	var helmet := head.get_node_or_null("FittedHead") as MeshInstance3D
	piece.visible = not helmet or not helmet.visible


func face(a: Vector3, b: Vector3, c: Vector3, color: Color) -> void:
	art.set_color(color.srgb_to_linear())
	art.set_normal((b - a).cross(c - a).normalized())
	art.add_vertex(a)
	art.add_vertex(b)
	art.add_vertex(c)


func point(a: float) -> Vector3:
	return Vector3(.12 * sin(a), .018 * absf(sin(a)), .12 * cos(a))


func leaf(start: Vector3, end: Vector3, width: Vector3, col: Color) -> void:
	var mid := start.lerp(end, .43)
	var ridge := mid + Vector3.BACK * width.length() * .52
	for s in [-1., 1.]:
		var edge: Vector3 = mid + width * s
		var color := col.lightened(.17) if s > 0 else col
		face(start, edge, ridge, color.darkened(.16))
		face(ridge, edge, end, color)


func build(style: String) -> Mesh:
	art.begin(Mesh.PRIMITIVE_TRIANGLES)
	var gold := Color("e6b456")
	var metal := Color("adcfed") if style == "wings" else gold
	var band := Vector3.UP * .009
	for i in 40:
		var a := point(TAU * i / 40.)
		var b := point(TAU * (i + 1) / 40.)
		face(a - band, b - band, b + band, metal)
		face(a - band, b + band, a + band, metal)
	for s in [-1., 1.]:
		for j in 5:
			var a := point(s * (.17 + j * .29))
			match style:
				"laurel":
					leaf(
						a,
						a + Vector3(.051 * s, .068 + .014 * (j % 2), .008),
						Vector3(.024 * s, -.013, 0),
						Color("9cc15b") if j % 2 else Color("4c9647")
					)
					leaf(a, a + Vector3(.044 * s, -.022, .008), Vector3(.01 * s, .016, 0), gold)
				"wings":
					var root := point(s * 1.02) + Vector3.BACK * .004 * j
					leaf(
						root,
						root + Vector3(s * (.058 + .017 * j), .145 - .03 * j, -.03),
						Vector3(.019 * s, -.014, 0),
						metal.darkened(j * .065)
					)
				"dawn":
					leaf(
						a, a + Vector3(.025 * s, .102 - .016 * j, 0), Vector3(.021 * s, 0, 0), gold
					)
	var gem := Vector3.BACK * .132
	leaf(gem - Vector3.UP * .021, gem + Vector3.UP * .076, Vector3.RIGHT * .033, metal)
	leaf(
		gem + Vector3.BACK * .019 - Vector3.UP * .012,
		gem + Vector3.BACK * .019 + Vector3.UP * .052,
		Vector3.RIGHT * .021,
		Color("29d3d5") if style != "dawn" else Color("e74523")
	)
	var mat := StandardMaterial3D.new()
	mat.vertex_color_use_as_albedo = true
	mat.cull_mode = BaseMaterial3D.CULL_DISABLED
	mat.metallic = .29
	mat.roughness = .38
	art.set_material(mat)
	return art.commit()

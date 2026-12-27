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
var horned := false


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
	if kind == "hero":
		# The part rises in front of the brow. Keep the band close to the
		# nape by moving its center instead of stretching both ends.
		piece.position.z = .01
		fit.z = .131
	elif kind == "mira":
		# The permanent green diadem sits below the removable band.
		piece.position += Vector3(0, .036, .012)
		fit.y += .009
		fit.z += .013
	elif kind == "vara":
		piece.position.z = .008
		fit.y += .007
		fit.z += .008
	elif kind == "sol":
		piece.position += Vector3(0, .018, .012)
		fit.y = .133
		fit.z = .142
	elif kind == "brin":
		piece.position.z = .006
		fit.z += .009
	piece.scale = Vector3(fit.y / .12, minf(1.28, fit.y / .12), fit.z / .12)
	horned = kind == "sol"
	var key := "sol/" + style if horned else style
	if not cache.has(key):
		cache[key] = build(style)
	piece.mesh = cache[key]
	var helmet := head.get_node_or_null("FittedHead") as MeshInstance3D
	piece.visible = not helmet or not helmet.visible


func face(a: Vector3, b: Vector3, c: Vector3, color: Color) -> void:
	art.set_color(color.srgb_to_linear())
	art.set_normal((b - a).cross(c - a).normalized())
	art.add_vertex(a)
	art.add_vertex(b)
	art.add_vertex(c)


func point(a: float) -> Vector3:
	var rise := .018 * absf(sin(a))
	if horned:
		rise -= .051 * smoothstep(.60, .94, absf(sin(a)))
		rise += .013 * minf(0., cos(a))
	return Vector3(.12 * sin(a), rise, .12 * cos(a))


# Roll a pair of bright rims over a recessed, darker strip of metal.
func _band(metal: Color) -> void:
	var profile := PackedVector2Array(
		[
			Vector2(-.009, -.002),
			Vector2(-.006, .002),
			Vector2(-.004, 0),
			Vector2(.004, 0),
			Vector2(.006, .002),
			Vector2(.009, -.002),
		]
	)
	var shades := [metal, metal.lightened(.24), metal.darkened(.42), metal, metal.lightened(.28)]
	var previous := PackedVector3Array()
	for i in 41:
		var angle := TAU * i / 40.
		var normal := Vector3(sin(angle), 0., cos(angle))
		var row := PackedVector3Array()
		for step in profile:
			row.append(point(angle) + Vector3.UP * step.x + normal * step.y)
		if i:
			for j in shades.size():
				face(previous[j], row[j], row[j + 1], shades[j])
				face(previous[j], row[j + 1], previous[j + 1], shades[j])
		previous = row


# A pitched leaf with tapered sides, hammered margins and a raised central vein.
func _leaf(
	start: Vector3, end: Vector3, width: Vector3, normal: Vector3, col: Color, rim: Color
) -> void:
	var ridge := normal * width.length() * .42
	var center := start.lerp(end, .43)
	var peak := center + ridge
	for side in [-1., 1.]:
		var edge: Vector3 = center + width * side
		var inset := edge.lerp(peak, .19)
		var tip := end.lerp(peak, .12)
		var shade := col if side > 0 else col.darkened(.24)
		face(start, edge, inset, rim)
		face(inset, edge, end, rim)
		face(inset, end, tip, rim.lightened(.12))
		face(start, inset, peak, shade.darkened(.26))
		face(peak, inset, tip, shade)


func _jewel(center: Vector3, size: Vector2, metal: Color, gem: Color) -> void:
	# Octagonal bezel with a recessed back. Keep a flat table so the color is visible
	# even when the smaller facets reflect the studio key light.
	var ring := PackedVector3Array()
	for i in 8:
		var a := i * TAU / 8
		var cut := 1. if i % 2 == 0 else .83
		ring.append(Vector3(size.x * sin(a), size.y * cos(a), 0.) * cut)
	var table := center + Vector3.BACK * size.x * .62
	for i in 8:
		var a := ring[i]
		var b := ring[(i + 1) % 8]
		var outer := center + Vector3.BACK * size.x * .22
		var left := outer + a * .76
		var right := outer + b * .76
		var edge := metal.lightened(.21) if i % 2 else metal
		var base := center - Vector3.BACK * size.x * .19
		face(base + a, center + a, center + b, metal.darkened(.3))
		face(base + a, center + b, base + b, metal.darkened(.3))
		face(base, base + b, base + a, metal.darkened(.24))
		face(center + a, center + b, left, edge)
		face(left, center + b, right, edge)
		face(left, right, table + a * .39, gem.darkened(.28))
		face(table + a * .39, right, table + b * .39, gem.lightened(.23))
		face(table, table + a * .39, table + b * .39, gem)


func build(style: String) -> Mesh:
	art.begin(Mesh.PRIMITIVE_TRIANGLES)
	var gold := Color("e2ae54")
	var metal := Color("bdd5e7") if style == "wings" else gold
	var stone := Color("b91f29") if style == "dawn" else Color("108c9e")
	_band(metal)
	for s: float in [-1., 1.]:
		for j in 5:
			var theta := s * (.17 + j * (.175 if horned else .29))
			var normal := Vector3(sin(theta), 0., cos(theta))
			var along := Vector3(cos(theta), 0., -sin(theta)) * s
			var a := point(theta) + normal * .002
			match style:
				"laurel":
					var reach := .03 if horned else .046
					var end := a + along * reach + Vector3.UP * (.056 + .012 * (j % 2))
					var width := along * (.015 if horned else .022) - Vector3.UP * .012
					_leaf(a, end, width, normal, Color("5c984d"), gold)
					_leaf(
						a,
						a + along * (.026 if horned else .042) - Vector3.UP * .015,
						Vector3.UP * .011,
						normal,
						gold,
						gold
					)
				"wings":
					var root: Vector3
					var end: Vector3
					var width: Vector3
					if horned:
						root = point(s * (.47 + .05 * j))
						end = root + Vector3(s * (.014 + .011 * j), .101 - .018 * j, -.016)
						width = Vector3(s * (.011 - .001 * j), -.004 - .002 * j, 0)
					else:
						root = point(s * (1.05 - .04 * j))
						end = root + Vector3(s * (.046 + .016 * j), .125 - .025 * j, -.018)
						width = Vector3(s * (.017 - .002 * j), -.006 - .003 * j, 0)
					_leaf(root, end, width, Vector3.BACK, metal.darkened(.06 * j), metal)
				"dawn":
					var end := a + normal * .011 + along * .013 + Vector3.UP * (.081 - .012 * j)
					_leaf(a, end, along * .017, normal, gold, gold.lightened(.24))
		for j in 3:
			var stud := point(s * (.32 + .275 * j))
			_jewel(stud, Vector2(.006, .008), metal, stone)
	_jewel(Vector3(0., .016, .119), Vector2(.029, .041), metal, stone)
	var mat := StandardMaterial3D.new()
	mat.vertex_color_use_as_albedo = true
	mat.cull_mode = BaseMaterial3D.CULL_DISABLED
	mat.metallic = .48
	mat.roughness = .32
	art.set_material(mat)
	return art.commit()

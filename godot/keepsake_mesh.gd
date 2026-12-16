extends RefCounted

const GOLD := Color("e6ab49")
const EDGE := Color("ffe6a2")
const BRONZE := Color("9c5028")
const IRON := Color("343245")
const PEARL := Color("fff4ce")
const JADE := Color("4ecdb8")
const BLUE := Color("337cca")
const ROSE := Color("b72e52")

static var _models := {}
var _art := SurfaceTool.new()


static func for_icon(icon: String) -> Mesh:
	if not icon.begins_with("keepsake_"):
		return null
	if _models.has(icon):
		return _models[icon]
	var model := new()
	var mesh := model._build(icon)
	if mesh:
		_models[icon] = mesh
	return mesh


func _build(icon: String) -> Mesh:
	_art.begin(Mesh.PRIMITIVE_TRIANGLES)
	match icon:
		"keepsake_alden":
			_token()
		"keepsake_rook":
			_apple()
		"keepsake_mira":
			_verse()
		"keepsake_brin":
			_bell()
		"keepsake_kest":
			_ribbon()
		"keepsake_fenn":
			_seal()
		"keepsake_vara":
			_ring()
		"keepsake_oren":
			_lantern()
		"keepsake_sol":
			_chart()
		_:
			return null
	_link(Vector3(0, 1, -6), Vector3.UP, Vector3.BACK, 40, 9, GOLD, 10)
	_link(Vector3(0, -33, 19), Vector3.RIGHT, Vector3.UP, 20, 6, BRONZE, 8)
	var finish := StandardMaterial3D.new()
	finish.vertex_color_use_as_albedo = true
	finish.vertex_color_is_srgb = true
	preload("res://field_finish.gd").detail(finish, "steel")
	finish.metallic = .54
	finish.normal_scale = .82
	_art.set_material(finish)
	_art.generate_tangents()
	_art.index()
	var mesh := _art.commit()
	mesh.resource_name = icon
	return mesh


func _tri(a: Vector3, b: Vector3, c: Vector3, color: Color) -> void:
	_art.set_color(color)
	var normal := (c - a).cross(b - a).normalized()
	_art.set_normal(normal)
	var axis := normal.abs().max_axis_index()
	for point: Vector3 in [a, b, c]:
		_art.set_uv(Vector2(point[(axis + 1) % 3], point[(axis + 2) % 3]) / 168.)
		_art.add_vertex(point * .001)


func _quad(a: Vector3, b: Vector3, c: Vector3, d: Vector3, color: Color) -> void:
	_tri(a, b, c, color)
	_tri(a, c, d, color)


func _rod(a: Vector3, b: Vector3, r: float, color: Color) -> void:
	var axis := (b - a).normalized()
	var u := axis.cross(Vector3.UP if absf(axis.y) < .9 else Vector3.RIGHT).normalized() * r
	var v := axis.cross(u)
	var prev := u
	for i in range(1, 7):
		var t := i * TAU / 6
		var p := u * cos(t) + v * sin(t)
		_quad(a + prev, b + prev, b + p, a + p, color)
		_tri(a, a + prev, a + p, color)
		_tri(b, b + p, b + prev, color)
		prev = p


func _link(center: Vector3, u: Vector3, v: Vector3, radius: float, thick: float, color: Color, sides := 16) -> void:
	var normal := u.cross(v)
	var prev := u
	for i in range(1, sides + 1):
		var t := i * TAU / sides
		var p := u * cos(t) + v * sin(t)
		for j in 6:
			var a := j * TAU / 6
			var b := (j + 1) * TAU / 6
			var r := radius + cos(a) * thick
			var s := radius + cos(b) * thick
			var first := center + normal * sin(a) * thick
			var second := center + normal * sin(b) * thick
			_quad(first + prev*r, second + prev*s, second + p*s, first + p*r, color)
		prev = p


func _turn(center: Vector3, radius: float, height: float, depth: float, color: Color, sides := 8) -> void:
	var prev := Vector3(radius, 0, 0)
	for i in range(1, sides + 1):
		var t := i * TAU / sides
		var p := Vector3(cos(t) * radius, sin(t) * height, 0)
		_tri(center + Vector3.BACK * depth, center + p, center + prev, color)
		_tri(center + Vector3.FORWARD * depth, center + prev, center + p, color)
		prev = p


func _profile(points: PackedVector2Array, z: float, depth: float, color: Color) -> void:
	if Geometry2D.is_polygon_clockwise(points):
		points.reverse()
	var indices := Geometry2D.triangulate_polygon(points)
	var face := PackedVector3Array()
	var back := Vector3.FORWARD * depth
	for p in points:
		face.append(Vector3(p.x, p.y, z))
	for i in range(0, indices.size(), 3):
		var a := face[indices[i]]
		var b := face[indices[i+1]]
		var c := face[indices[i+2]]
		_tri(a, c, b, color)
		_tri(a+back, b+back, c+back, color)
	for i in face.size():
		var a := face[i-1]
		var b := face[i]
		_quad(a, b, b+back, a+back, color.darkened(.22))


func _vessel(rings: Array[Vector2], colors: Array[Color], ratio: float, sides := 12) -> void:
	var center := Vector3(0, 0, 22)
	for j in range(1, rings.size()):
		var a := rings[j-1]
		var b := rings[j]
		var prev := Vector3.RIGHT
		for i in range(1, sides + 1):
			var t := i * TAU / sides
			var p := Vector3(cos(t), 0, sin(t)*ratio)
			var low := center + Vector3.UP*a.y
			var high := center + Vector3.UP*b.y
			_quad(low + prev*a.x, low + p*a.x, high + p*b.x, high + prev*b.x, colors[j-1])
			if j == 1:
				_tri(low, low + prev*a.x, low + p*a.x, colors[0])
			if j == rings.size()-1:
				_tri(high, high + p*b.x, high + prev*b.x, colors[-1])
			prev = p


func _token() -> void:
	var center := Vector3(0, -134, 24)
	var disc := PackedVector2Array()
	for i in 16:
		disc.append(Vector2.from_angle(i*TAU/16) * 90 + Vector2(0, -134))
	_profile(disc, 32, 24, Color("9a2334"))
	_link(center, Vector3.RIGHT, Vector3.UP, 87, 13, GOLD)
	_profile([Vector2(-57,-124), Vector2(-42,-153), Vector2(-18,-171), Vector2(-18,-178), Vector2(18,-178), Vector2(18,-171), Vector2(42,-153), Vector2(57,-124)], 47, 17, GOLD)
	_rod(Vector3(-61,-124,48), Vector3(61,-124,48), 6, EDGE)
	for x in [-26, 0, 26]:
		_rod(Vector3(x,-108,37), Vector3(x-6,-93,37), 5, PEARL)
		_rod(Vector3(x-6,-93,37), Vector3(x+4,-75,37), 5, PEARL)


func _apple() -> void:
	_vessel([Vector2(31,-218), Vector2(67,-195), Vector2(90,-127), Vector2(84,-93), Vector2(55,-75), Vector2(18,-86)], [IRON, Color("432050"), Color("5a2d68"), Color("723c74"), IRON], .50)
	_rod(Vector3(0,-90,24), Vector3(-11,-42,22), 10, BRONZE)
	_turn(Vector3(36,-58,35), 43, 19, 11, Color("77b642"), 6)
	_rod(Vector3(-7,-67,44), Vector3(66,-54,46), 3, Color("bdd778"))
	_turn(Vector3(-35,-112,62), 11, 17, 4, Color("b190cb"), 5)
	_turn(Vector3(0,-185,56), 9, 16, 6, GOLD, 4)


func _verse() -> void:
	_profile([Vector2(-72,-49),Vector2(54,-49),Vector2(48,-199),Vector2(-81,-199)], 26, 14, PEARL)
	for y in [-51,-198]:
		_rod(Vector3(-87,y,22), Vector3(65,y,22), 14, GOLD)
	for y in [-88,-113,-138]:
		_rod(Vector3(-54,y,29), Vector3(15,y,29), 4, IRON)
	_profile([Vector2(-36,-174),Vector2(-8,-94),Vector2(4,-113),Vector2(3,-83),Vector2(85,-36),Vector2(71,-103),Vector2(44,-108),Vector2(60,-120),Vector2(9,-164)], 45, 14, Color("5964a0"))
	_profile([Vector2(-36,-174),Vector2(-8,-94),Vector2(4,-113),Vector2(3,-83),Vector2(85,-36)], 49, 8, JADE)
	_rod(Vector3(-54,-209,55), Vector3(69,-57,55), 5, EDGE)
	_turn(Vector3(26,-187,41), 26, 25, 17, ROSE)


func _bell() -> void:
	_vessel([Vector2(94,-187), Vector2(94,-169), Vector2(73,-154), Vector2(56,-79), Vector2(36,-58), Vector2(15,-48)], [BRONZE, EDGE, GOLD, GOLD, EDGE], .51)
	_rod(Vector3(0,-177,19), Vector3(0,-214,19), 10, BRONZE)
	_turn(Vector3(0,-213,20), 23, 20, 19, GOLD)
	_turn(Vector3(0,-114,56), 28, 36, 14, BRONZE, 4)
	_turn(Vector3(0,-114,63), 19, 26, 11, ROSE, 4)


func _ribbon() -> void:
	for side in [-1,1]:
		var s := float(side)
		_profile([Vector2(0,-100),Vector2(45*s,-83),Vector2(70*s,-164),Vector2(65*s,-242),Vector2(41*s,-212),Vector2(15*s,-230),Vector2(28*s,-170)], 20, 12, Color("c4d9ea"))
		_profile([Vector2(0,-73),Vector2(71*s,-39),Vector2(94*s,-53),Vector2(99*s,-121),Vector2(79*s,-135),Vector2(0,-97)], 38, 25, PEARL)
		_rod(Vector3(12*s,-91,41), Vector3(74*s,-112,41), 5, GOLD)
	_rod(Vector3(0,-39,20), Vector3(0,-94,20), 8, GOLD)
	_turn(Vector3(0,-87,41), 41, 38, 22, GOLD)
	_turn(Vector3(0,-87,55), 27, 25, 17, BLUE)


func _seal() -> void:
	var center := Vector3(0,-133,26)
	_turn(center, 97, 96, 29, Color("17418e"), 10)
	_link(center, Vector3.RIGHT, Vector3.UP, 81, 13, GOLD, 10)
	_turn(center + Vector3.BACK*16, 73, 73, 24, BLUE, 10)
	_turn(Vector3(0,-132,62), 35, 50, 10, Color("71eeff"), 4)
	_turn(Vector3(0,-132,69), 19, 32, 7, Color("13539b"), 4)


func _ring() -> void:
	_link(Vector3(0,-154,21), Vector3.RIGHT, Vector3.UP, 71, 17, GOLD)
	_link(Vector3(0,-154,33), Vector3.RIGHT, Vector3.UP, 74, 5, EDGE)
	_turn(Vector3(0,-85,30), 58, 51, 27, BRONZE, 6)
	_turn(Vector3(0,-81,47), 45, 40, 22, Color("f2458c"), 6)
	for s in [-1,1]:
		_turn(Vector3(56*s,-107,38), 14, 15, 13, PEARL)


func _lantern() -> void:
	_vessel([Vector2(24,-226), Vector2(76,-199), Vector2(53,-184), Vector2(66,-86), Vector2(84,-78), Vector2(18,-44)], [BRONZE, GOLD, JADE, GOLD, IRON], .54, 8)
	for x in [-1,1]:
		_rod(Vector3(45*x,-191,44),Vector3(58*x,-81,44),8,BRONZE)
	_turn(Vector3(0,-137,54), 32, 46, 12, Color("a5ffed"), 6)
	_turn(Vector3(0,-137,63), 17, 30, 8, PEARL, 4)


func _chart() -> void:
	_profile([Vector2(-80,-53),Vector2(76,-53),Vector2(72,-205),Vector2(-80,-205)], 28, 18, Color("eac77e"))
	for y in [-53,-205]:
		_rod(Vector3(-95,y,21), Vector3(95,y,21), 14, BRONZE)
		_rod(Vector3(-74,y,21), Vector3(74,y,21), 16, EDGE)
	_profile([Vector2(-78,-73),Vector2(-48,-106),Vector2(-58,-143),Vector2(-32,-163),Vector2(7,-151),Vector2(28,-185),Vector2(-78,-185)], 34, 7, Color("3e9996"))
	for i in 4:
		_turn(Vector3(-42+15*i,-121-10*sin(i*1.25),39),5,5,4,IRON,6)
	for s in [-1,1]:
		_rod(Vector3(33-23*s,-139,41), Vector3(33+23*s,-84,41), 8, ROSE)

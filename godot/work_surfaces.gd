extends RefCounted
## Local travelling workstations. All detailing shares a single indexed
## vertex-coloured surface, built once per trade and reused across rigs.
const OAK := Color("794828")
const EDGE := Color("48291c")
const IRON := Color("383840")
const STEEL := Color("859099")
const BRASS := Color("b97c3e")
const LINEN := Color("d9b77a")
const UP := Vector3.UP
const X := Vector3.RIGHT
const Z := Vector3.BACK
var _part := SurfaceTool.new()


func make(mode: String) -> ArrayMesh:
	_part.begin(Mesh.PRIMITIVE_TRIANGLES)
	match mode:
		"mine":
			_ore()
		"forge", "craft":
			_anvil(mode == "forge")
		"cook", "alchemy":
			_pot(mode == "alchemy")
		_:
			_table(mode)
	_part.generate_normals()
	_part.index()
	var finish := StandardMaterial3D.new()
	finish.vertex_color_use_as_albedo = true
	finish.vertex_color_is_srgb = true
	finish.cull_mode = BaseMaterial3D.CULL_DISABLED
	finish.roughness = .68
	_part.set_material(finish)
	return _part.commit()


func _rod(start: Vector3, end: Vector3, r: float, tip: float, tint: Color, sides := 8) -> void:
	var axis := (end - start).normalized()
	var u := axis.cross(X if absf(axis.x) < .91 else UP).normalized()
	var x := u
	for i in sides:
		var y := u.rotated(axis, TAU * (i + 1) / sides)
		var strip := [start + x * r, start + y * r, end + y * tip, end + x * tip, start, end]
		for j in [0, 1, 2, 0, 2, 3, 4, 1, 0, 5, 3, 2]:
			_part.set_color(tint.darkened(.14) if j in [0, 1, 4] else tint)
			_part.add_vertex(strip[j])
		x = y


func _board(mid: Vector3, size: Vector3, tint: Color) -> void:
	var half := size * .5
	var points := []
	for i in 8:
		points.append(
			(
				mid
				+ Vector3(
					half.x if i & 1 else -half.x,
					half.y if i & 2 else -half.y,
					half.z if i & 4 else -half.z
				)
			)
		)
	for face in [
		[0, 1, 3, 2], [5, 4, 6, 7], [2, 3, 7, 6], [4, 5, 1, 0], [4, 0, 2, 6], [1, 5, 7, 3]
	]:
		for idx in [0, 1, 2, 0, 2, 3]:
			var key: int = face[idx]
			_part.set_color(tint if key & 2 else tint.darkened(.2))
			_part.add_vertex(points[key])


func _ore() -> void:
	_rod(-UP * .012, UP * .145, .209, .135, IRON, 7)
	_rod(UP * .145, UP * .186, .136, .055, STEEL, 7)
	for i in 7:
		var side := Z.rotated(UP, TAU * i / 7.)
		var height := .054 + .041 * sin(i * 8.)
		_rod(side * .149, side * .163 + UP * height, .084, .049, IRON.lightened(.022 * i), 5)
		_rod(side * .1 + UP * .111, side * .074 + UP * .17, .022, .009, BRASS, 5)


func _anvil(hot: bool) -> void:
	for i in 9:
		var side := Z.rotated(UP, TAU * i / 9.)
		_rod(.153 * side, .122 * side + .52 * UP, .078, .058, OAK.lightened(.052 * (i % 3)), 6)
	for h: float in [.08, .414]:
		var radius := .225 - .054 * h
		_rod(UP * h, UP * (h + .043), radius, radius, IRON, 12)
		for i in 8:
			var n := Z.rotated(UP, TAU * i / 8)
			var pin := UP * (h + .021) + radius * n
			_rod(pin - .014 * n, pin + .008 * n, .013, .009, BRASS, 6)
	_board(UP * .521, Vector3(.384, .054, .327), EDGE)
	_board(UP * .558, Vector3(.323, .036, .272), IRON)
	_rod(UP * .573, UP * .658, .121, .078, IRON)
	_board(UP * .672, Vector3(.364, .059, .169), IRON if hot else OAK)
	_board(UP * .705, Vector3(.368, .013, .173), STEEL if hot else LINEN)
	_rod(UP * .665 + X * .168, UP * .698 + X * .332, .051, .011, STEEL)
	_board(UP * .732, Vector3(.236, .04, .064), Color("e74b17") if hot else BRASS)
	_board(UP * .752, Vector3(.163, .004, .05), Color("ffbd54") if hot else LINEN)
	# Two tongs over the cool end of the work, angled to the worker's left.
	for k: float in [-1., 1.]:
		var joint := Vector3(-.151, .743, 0.)
		_rod(joint, Vector3(-.108, .74, .036 * k), .012, .008, IRON)
		_rod(joint, Vector3(-.264, .811, -.083 - .024 * k), .01, .015, IRON)


func _pot(brew: bool) -> void:
	var glaze := Color("2f706f") if brew else IRON
	for i in 3:
		var side := -Z.rotated(UP, TAU * i / 3.)
		_rod(side * .24, side * .108 + UP * .654, .039, .025, IRON)
		_rod(side * .231 + UP * .03, side * .216 + UP * .077, .045, .042, BRASS)
	_rod(UP * .218, UP * .275, .174, .208, IRON, 12)
	for i in 9:
		var ember := Z.rotated(UP, TAU * i / 9) * .126
		_rod(
			ember + UP * .271,
			ember * .8 + UP * (.329 + .035 * cos(i * 2)),
			.057,
			.027,
			Color("ca5224"),
			6
		)
	_rod(UP * .56, UP * .63, .088, .172, glaze, 14)
	_rod(UP * .63, UP * .748, .171, .219, glaze, 14)
	_rod(UP * .748, UP * .846, .219, .208, glaze, 14)
	_rod(UP * .84, UP * .876, .224, .228, BRASS, 14)
	_rod(UP * .876, UP * .878, .204, .204, Color("5eaca0") if brew else Color("a54c23"), 14)
	for side: float in [-1., 1.]:
		_rod(Vector3(.19 * side, .814, 0), Vector3(.321 * side, .814, 0), .027, .038, OAK)
		_rod(Vector3(.29 * side, .814, 0), Vector3(.308 * side, .814, 0), .041, .041, BRASS)
	for i in 8:
		var pos := Z.rotated(UP, TAU * i / 8) * (.132 + .012 * sin(i * 4))
		_rod(pos + UP * .876, pos + UP * .893, .021, .013, Color("91e7d0") if brew else LINEN, 6)


func _table(mode: String) -> void:
	for s: float in [-1., 1.]:
		var x := s * .173 * X
		_rod(x - Z * .215, x + Z * .149 + UP * .777, .027, .025, OAK, 6)
		_rod(x + Z * .215, x - Z * .149 + UP * .777, .027, .025, OAK, 6)
		var middle := x + UP * .462
		_rod(middle - X * .04, middle + X * .04, .027, .027, BRASS)
		_board(x + UP * .771, Vector3(.073, .055, .42), EDGE)
	_rod(UP * .462 - X * .192, UP * .462 + X * .192, .023, .023, EDGE)
	for i in range(-2, 3):
		_board(Vector3(0, .808, .083 * i), Vector3(.528, .039, .081), OAK.lightened(.05 * (i & 1)))
	match mode:
		"weave":
			_board(UP * .837, Vector3(.358, .02, .307), Color("b06c47"))
			for side: float in [-1., 1.]:
				var beam := UP * .854 + Z * .164 * side
				_rod(beam - .24 * X, beam + .24 * X, .024, .024, EDGE)
				_rod(beam + .212 * X, beam + .227 * X, .032, .032, BRASS)
			for i in range(-7, 8):
				var warp := Vector3(.022 * i, .851, 0)
				_rod(warp - Z * .159, warp + Z * .159, .004, .004, LINEN, 5)
			for i in range(4):
				var weft := Vector3(0, .86, -.11 + .024 * i)
				_rod(
					weft - X * .172,
					weft + X * .172,
					.01,
					.01,
					Color("226e73") if i % 2 else BRASS,
					6
				)
		"inscribe":
			_rod(UP * .828, UP * .849, .18, .18, Color("31555c"), 12)
			for i in 6:
				var pos := Vector3(.172, .848, 0).rotated(UP, TAU * i / 6.)
				_rod(pos, pos + UP * .056, .024, .002, Color("80ffe6"))
				var along := pos.cross(UP).normalized() * .057
				_rod(pos - along, pos + along, .005, .005, BRASS)
		_:
			var hide := mode == "leather"
			_board(
				UP * .837, Vector3(.392, .019, .296), Color("904020") if hide else Color("225f82")
			)
			for i in range(-4, 5):
				var pos := Vector3(.038 * i, .851, .068)
				_rod(pos, pos + X * .023, .005, .005, LINEN)
			for side: float in [-1., 1.]:
				var pos := Vector3(side * .196, .842, 0.)
				_rod(pos - .144 * Z, pos + .144 * Z, .024, .024, OAK if hide else Color("5096a7"))

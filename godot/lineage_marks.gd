extends RefCounted
## Heritage adornments follow the animated head joint. Work in brow coordinates.
const GOLD := Color("d9a25c")
const GREEN := Color("789b48")
const BARK := Color("684134")
const FORWARD := Vector3.BACK
var mesh: SurfaceTool


func _face(a: Vector3, b: Vector3, c: Vector3, tint: Color) -> void:
	mesh.set_color(tint.srgb_to_linear())
	mesh.set_normal((b - a).cross(c - a).normalized())
	mesh.add_vertex(a)
	mesh.add_vertex(b)
	mesh.add_vertex(c)


func _stem(a: Vector3, b: Vector3, width: float, tip: float, tint: Color) -> void:
	var axis := (b - a).normalized()
	var across := axis.cross(FORWARD).normalized()
	var side := axis.cross(across)
	for i in 7:
		var angle := TAU * i / 7
		var u := sin(angle) * across + cos(angle) * side
		var v := sin(angle + TAU / 7) * across + cos(angle + TAU / 7) * side
		var col := tint.lightened(.06 if i % 2 else 0.)
		_face(a + u * width, a + v * width, b + u * tip, col)
		if tip > 0.:
			_face(b + v * tip, b + u * tip, a + v * width, col)


func _leaf(root: Vector3, tip: Vector3, w: float, tint: Color) -> void:
	var center := root.lerp(tip, .47)
	var blade := (tip - root).normalized().cross(FORWARD) * w
	var ridge := center + FORWARD * w * .56
	for s: float in [-1., 1.]:
		var color := tint.lightened(.12 if s > 0 else 0.)
		_face(root, center + blade * s, ridge, color)
		_face(ridge, center + blade * s, tip, color)
	_stem(root, ridge, .0025, .0018, tint.lightened(.38))
	_stem(ridge, tip, .0018, .0004, tint.lightened(.38))


func _hoop(center: Vector3, r: float) -> void:
	for i in 16:
		var t := TAU * i / 16
		var p := Vector3(cos(t), sin(t), 0)
		var q := Vector3(cos(t + TAU / 16), sin(t + TAU / 16), 0)
		_stem(center + p * r, center + q * r, .004, .004, GOLD)


func draw(tool: SurfaceTool, kind: String, fit: Vector3, s: float, grand: bool) -> void:
	mesh = tool
	var root := Vector3(fit.y * .86 * s, fit.x - .014, fit.z * .45)
	var side := Vector3.RIGHT * s
	var up := Vector3.UP
	var count := 5 if grand else 3
	match kind:
		"oren":
			var fork := root + side * .091 + up * .091
			_stem(root, fork, .026, .014, BARK)
			for i in count:
				var tip := fork + side * (.10 - i * .027) + up * (.045 + i * .029)
				_stem(fork, tip, .009, .002, BARK)
				_leaf(tip, tip + side * .046 + up * .036, .021, Color("cc7025") if grand else GREEN)
		"fenn":
			var prev := root
			for i in count + 1:
				var point := (
					root + side * (.103 + sin(i * PI / count) * .06) + up * (.08 - i * .205 / count)
				)
				_face(root, prev, point, Color("397c94") if not grand else Color("ce573f"))
				_stem(root, point, .006, .001, Color("96e2d7"))
				prev = point
		"brin", "sol":
			var ear := root + side * .007 - up * .053 + FORWARD * .024
			var hook := ear + up * .031 - side * .012
			_stem(root - side * .052, hook, .015, .011, GOLD)
			_stem(hook, ear, .012, .008, GOLD)
			_leaf(hook, ear, .009, Color("318887"))
			_hoop(ear - up * .022, .023)
			if grand:
				if kind == "brin":
					for j in 3:
						_hoop(ear - up * (.06 + j * .023), .014)
				else:
					_hoop(ear - up * .078, .035)
					for i in 8:
						var ray := Vector3(cos(TAU * i / 8), sin(TAU * i / 8), 0)
						_leaf(ear - up * .078, ear - up * .078 + ray * .037, .01, GOLD)
		"rook", "vara":
			for i in count:
				var base := root + up * .02 + side * (i * .009 - .023)
				var tip := base + side * (.018 + i * .022) + up * (.14 - i * .016)
				var color := Color("a2ebff") if kind == "vara" else Color("e76225")
				_stem(base, base.lerp(tip, .62), .019, .014, color.darkened(.5))
				_stem(base.lerp(tip, .62), tip, .014, 0., color)
		"mira":
			for j in count:
				var center := root + side * j * .009 + up * j * .015
				for i in 5:
					var ray := Vector3(cos(TAU * i / 5), sin(TAU * i / 5), .3)
					_leaf(center, center + ray * .035, .013, Color("efae9d") if grand else GREEN)
		_:
			var hue := Color("dda749") if kind == "kest" else Color("86b3bf")
			for j in count:
				var point := (
					root + side * (.04 + j * .017) + up * (.148 - j * .026) - FORWARD * .036
				)
				_leaf(root, point, .018, hue.lightened(.45 if j % 2 else .0))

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


func _fin_point(root: Vector3, side: Vector3, fraction: float, web: float, t: float) -> Vector3:
	var angle := lerpf(.79, -.94, fraction)
	var span := (.128 + .02 * sin(PI * fraction)) * t
	var rim := span * (1. - .15 * web * t * t)
	var sweep := .018 * sin(t * PI) + .02 * t * t
	return (
		root + side * (cos(angle) * rim + .013 * sin(PI * t))
		+ Vector3.UP * (sin(angle) * rim + sweep)
		- FORWARD * (.123 * t * t + web * .011 * sin(PI * t))
	)


func _fin(root: Vector3, side: Vector3, count: int, grand: bool) -> void:
	var base := Color("9d3741") if grand else Color("19566e")
	var rim := Color("fcaa54") if grand else Color("5acab7")
	var bone := Color("ffe2ae") if grand else Color("b0eddb")
	for rib in count + 1:
		var fraction := float(rib) / count
		var start := root
		for row in range(1, 6):
			var t := row / 5.
			var end := _fin_point(root, side, fraction, 0., t)
			_stem(start, end, .0046 - .004 * (t - .2), .0046 - .004 * t, rim.lerp(bone, t))
			start = end
		if rib == count:
			break
		for column in 4:
			var u := column / 4.
			var v := u + .25
			var a := root
			var b := root
			for row in range(1, 6):
				var t := row / 5.
				var c := _fin_point(root, side, (rib + u) / count, sin(PI * u), t)
				var d := _fin_point(root, side, (rib + v) / count, sin(PI * v), t)
				var ridge := .15 * absf(u + v - 1.)
				var outer := base.lerp(rim, .65 * t * t + ridge).srgb_to_linear()
				var inner := base.lerp(rim, .65 * (t - .2) * (t - .2) + ridge).srgb_to_linear()
				mesh.set_normal((c - a).cross(d - a).normalized())
				mesh.set_color(inner)
				mesh.add_vertex(a)
				mesh.set_color(outer)
				mesh.add_vertex(c)
				mesh.add_vertex(d)
				if row > 1:
					mesh.add_vertex(d)
					mesh.set_color(inner)
					mesh.add_vertex(b)
					mesh.add_vertex(a)
				a = c
				b = d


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
			_fin(root, side, count, grand)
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

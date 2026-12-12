extends MeshInstance3D
## A single transient surface in workbench coordinates. Its clock follows
## the pose, including menu deferrals and interruption. No timers or emitters.
const UP := Vector3.UP
const X := Vector3.RIGHT
const Z := Vector3.BACK
const FLAX := Color("f8d78c")
const CYAN := Color("8dfaff")
var _detail := ImmediateMesh.new()


func _init() -> void:
	mesh = _detail
	cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var mat := StandardMaterial3D.new()
	mat.cull_mode = BaseMaterial3D.CULL_DISABLED
	mat.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	mat.vertex_color_use_as_albedo = true
	mat.vertex_color_is_srgb = true
	material_override = mat


func draw(mode: String, t: float, grip: Node3D) -> void:
	_detail.clear_surfaces()
	match mode:
		"mine", "forge", "craft":
			var rate := 1.13 if mode == "mine" else 1.68
			var age := fmod(t * rate, 1.) - .604
			if age < 0. or age > .29:
				return
			var ore := mode == "mine"
			var start := UP * (.184 if ore else .754)
			_begin()
			for i in 9:
				var v := Z.rotated(UP, 2.4 * i) * (.9 + .12 * (i % 4))
				var u := clampf(age * (3.5 + .28 * (i % 3)), 0., 1.)
				var mark := start + v * .187 * u + UP * (.13 + .022 * (i % 4)) * 4. * u * (1. - u)
				var tail := v * .031 + UP * .081 * (1. - 2. * u)
				var tint := Color("bbb2a6") if ore else Color("ff9a3a")
				_line(mark, mark - tail * (1. - u), .006 * (1. - u), tint)
		"cook", "alchemy":
			_begin()
			for i in 6:
				var f := fmod(1.6 * t + i / 6., 1.)
				var radial := Z.rotated(UP, 2.44 * i)
				var base := UP * .878 + .125 * radial
				var dot := base + UP * (.097 + .034 * (i % 3)) * f + X * .023 * sin(f * 5. + i)
				_line(
					dot,
					dot + UP * .014,
					.01 * sin(PI * f),
					CYAN if mode == "alchemy" else Color("ffe6c0")
				)
		"stitch", "weave":
			var sew := mode == "stitch"
			var anchor := (
				Vector3(-.051 + .043 * floorf(t / .52), .854, .064)
				if sew
				else Vector3(-.159, .87, -.044)
			)
			var tip := to_local(grip.to_global(Vector3(0, 0, -.235)))
			var middle := anchor.lerp(tip, .46) + Vector3(-.018, .047, -.022)
			_begin()
			_line(anchor, middle, .0037, FLAX)
			_line(middle, tip, .0037, FLAX)
		"inscribe":
			var angle := TAU * smoothstep(.11, 1.36, t)
			_begin()
			for i in 24:
				var a := angle * i / 24.
				var b := angle * (i + 1) / 24.
				var top := UP * .856
				_line(
					top + Vector3(.124 * cos(a), 0, .124 * sin(a)),
					top + Vector3(.124 * cos(b), 0, .124 * sin(b)),
					.005,
					CYAN
				)
		"leather":
			if t < .21:
				return
			_begin()
			for i in mini(3, 1 + floori((t - .21) / .46)):
				var point := Vector3(.043 * (i - 1), .851, .072)
				_line(point, point + UP * .007, .009, FLAX)
		_:
			return
	_detail.surface_end()


func _begin() -> void:
	_detail.surface_begin(Mesh.PRIMITIVE_TRIANGLES)


func _line(a: Vector3, b: Vector3, size: float, tint: Color) -> void:
	var side := (b - a).normalized()
	var width := side.cross(X if absf(side.x) < .89 else Z).normalized() * size
	var across := side.cross(width)
	for offset: Vector3 in [width, across]:
		_detail.surface_set_color(tint)
		for point: Vector3 in [
			a - offset, b - offset, b + offset, a - offset, b + offset, a + offset
		]:
			_detail.surface_add_vertex(point)

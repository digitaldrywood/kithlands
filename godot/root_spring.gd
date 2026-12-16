extends Node3D

const Carving := preload("res://wild_carving.gd")
const PETALS := [["f9ede0", "f38488"], ["b7f9ed", "5797e1"], ["ffe28a", "e76333"]]
const FLOW := """
shader_type spatial;
render_mode cull_disabled, blend_mix, depth_draw_never, unshaded;

uniform float clock;
uniform float lift;
varying vec3 local;

void vertex() {
	local = VERTEX;
}

void fragment() {
	if (UV.y < 0.) {
		vec2 p = local.xz - vec2(0., 1.58);
		float radial = length(p);
		float scallop = .05 * sin(17. * p.x + 4. * p.y) * cos(9. * p.y);
		float rim = length(p * vec2(.77, 1.41)) + scallop;
		float ripples = .5 + .5 * cos(29. * radial - clock * 8. + .32 * sin(13. * p.x));
		float foam = pow(ripples, 8.) * exp(-radial * 2.7);
		float sparkle = smoothstep(.84, 1., cos(29. * p.y + sin(clock * 2. + p.x * 9.)));
		ALBEDO = mix(vec3(.016,.095,.084), vec3(.054,.32,.27), .3 + .35 * ripples);
		ALBEDO += vec3(.52,1.,.91) * (foam + .11 * sparkle + .62 * exp(-radial * 8.));
		ALPHA = .82 * (1. - smoothstep(.57,.85,rim / max(.001, smoothstep(.89,1.,lift))));
	} else {
		float streak = .5 + .5 * cos(19. * UV.x + 2. * sin(11. * UV.y - clock * 8.));
		float edge = abs(2. * UV.x - 1.);
		float gleam = smoothstep(.8,1.,streak) + .67 * smoothstep(.72,.9,edge);
		ALBEDO = mix(vec3(.036,.43,.44), vec3(.84,1.,.95), gleam);
		ALPHA = (.61 + .33 * gleam) * smoothstep(.69 + .21 * UV.y, .79 + .21 * UV.y, lift);
	}
}
"""
var water := ShaderMaterial.new()
var bank := MeshInstance3D.new()
var _offset := 0.


func build(n: int) -> void:
	var stand := get_parent() as MeshInstance3D
	_offset = n * 2.13
	var bed := Carving.new("spring bank " + str(n))
	for side: float in [-1., 1.]:
		for i in 7:
			var a := i * .29 - .68
			var p := Vector3(side * (1.02 + .34 * cos(a)), -.025, .59 + sin(a))
			p.x += bed.rng.randf_range(-.14, .14)
			_flower(bed, p, n, i)
		for i in 6:
			var p := Vector3(side * (.34 + .15 * i), -.026, 2.08 - i * .075)
			bed.crag(p, Vector3(.118,.072 + .041 * cos(i),.096), ["445648", "3b4037", "536057"], 5)
	bank.mesh = bed.finish()
	bank.visibility_range_end = stand.visibility_range_end
	var leaf := StandardMaterial3D.new()
	leaf.vertex_color_use_as_albedo = true
	leaf.cull_mode = BaseMaterial3D.CULL_DISABLED
	leaf.roughness = .64
	bank.material_override = leaf
	add_child(bank)
	var surface := SurfaceTool.new()
	surface.begin(Mesh.PRIMITIVE_TRIANGLES)
	for uv in [Vector2.ZERO, Vector2.RIGHT, Vector2.ONE, Vector2.ZERO, Vector2.ONE, Vector2.DOWN]:
		surface.set_uv(Vector2(0., -1.))
		surface.add_vertex(Vector3(2.4 * uv.x - 1.2, .024, .91 + 1.34 * uv.y))
	for i in 12:
		for uv in [Vector2.ZERO, Vector2.RIGHT, Vector2.ONE, Vector2.ZERO, Vector2.ONE, Vector2.DOWN]:
			var t: float = (i + uv.y) / 12.
			surface.set_uv(Vector2(uv.x, t))
			surface.add_vertex(Vector3((uv.x - .5) * (.29 - .145 * t), .838 - .819 * t * t, 1.055 + .525 * t))
	var falls := MeshInstance3D.new()
	falls.mesh = surface.commit()
	water.shader = Shader.new()
	water.shader.code = FLOW
	falls.material_override = water
	falls.visibility_range_end = stand.visibility_range_end
	falls.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	add_child(falls)
	pose(0., 0., true)


func _flower(form: Carving, p: Vector3, n: int, i: int) -> void:
	var top := p + Vector3.UP * form.rng.randf_range(.29, .66) + Vector3.BACK * .08
	form.beam(p, top, .018, "496837", .009, 4)
	for j in 5:
		var ray := Vector3.RIGHT.rotated(Vector3.UP, 2.4 * j + i)
		var wing := ray.cross(Vector3.UP) * .084
		var tip := p + ray * .29 + Vector3.UP * (.18 + .04 * j)
		var mid := p.lerp(tip,.5)
		form.quad(p, mid + wing, tip, mid - wing, "75ad46" if j % 2 else "366a36")
	var count := 4 + n
	for j in count:
		var ray := Vector3.RIGHT.rotated(Vector3.UP, TAU * j / count + i)
		var wing := ray.cross(Vector3.UP) * .061
		var tip := top + ray * (.136 + n * .012) + Vector3.UP * (.11 if n == 2 else .061)
		var mid := top.lerp(tip, .65)
		form.quad(top, mid + wing, tip, mid - wing, PETALS[n - 1][j % 2])
	form.beam(top, top + Vector3.UP * .063, .048, "f8bc4e", .029, 5)


func pose(t: float, phase: float, still: bool) -> void:
	visible = t > .01
	if visible:
		bank.scale.y = maxf(.01, smoothstep(.18, 1., t))
		water.set_shader_parameter(&"clock", _offset + (0. if still else phase))
		water.set_shader_parameter(&"lift", t)

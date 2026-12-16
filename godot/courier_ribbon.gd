extends Node3D

const Carving := preload("res://wild_carving.gd")
const SILK := """
shader_type spatial;
render_mode cull_disabled;
uniform float gust;
uniform float unfurl;
void vertex() {
	float u = UV.x;
	float v = UV.y * 2.0 - 1.0;
	float x = (1.65 - .22 * (1.0 - abs(v)) * pow(u, 6.0)) * u * unfurl;
	float ripple = 6.3 * x - gust;
	float fold = 3.1 * x - gust * .62;
	float twist = .42 + .55 * sin(fold) + .18 * cos(ripple);
	float width = (.058 + .146 * smoothstep(0., .46, x)) * v;
	float y = .17 * sin(fold) + .08 * cos(ripple) - .56;
	float z = .18 * cos(fold) + .07 * sin(ripple);
	VERTEX = vec3(x, x*y + width*cos(twist), x*z + width*sin(twist));
	vec3 along = vec3(1., y + x*(.527*cos(fold)-.504*sin(ripple)), z + x*(-.558*sin(fold)+.441*cos(ripple)));
	NORMAL = normalize(cross(along, vec3(0., cos(twist), sin(twist))));
}
void fragment() {
	float edge = min(UV.y, 1.0-UV.y);
	float diamond = abs(UV.x-.45)*4. + abs(UV.y-.5);
	float seam = 1. - smoothstep(.015,.04,abs(edge-.083));
	float braid = 1. - smoothstep(.024,.052,abs(diamond-.264));
	float stripe = 1. - smoothstep(.01,.019,abs(UV.x-.87));
	vec3 silk = mix(vec3(.92,.032,.019), vec3(1.,.68,.155), max(max(seam,braid),stripe));
	ALBEDO = silk;
	EMISSION = silk * .23;
	ROUGHNESS = .81;
}
"""
var cloth := ShaderMaterial.new()
var _offset := 0.


func build(n: int) -> void:
	_offset = 1.73 * n
	position.x = .72
	var form := Carving.new("courier knot")
	for side: float in [-1., 1.]:
		var a := Vector3.RIGHT * .015 * side
		var b := Vector3.RIGHT * .081 * side
		form.beam(a, b, .299, "c72917", .296, 20)
		form.beam(b, b * 1.2, .301, "ffcd60", .301, 20)
	form.beam(Vector3.LEFT * .035, Vector3.RIGHT * .035, .305, "9e1b16", .305, 20)
	form.slab(Vector3(0., .32, 0.), Vector3(.22,.155,.19), "ec4623", .2, .45)
	form.beam(Vector3(.02,.32,.075), Vector3(.02,.32,.124), .06, "ffcc68", .048, 6)
	var knot := MeshInstance3D.new()
	knot.mesh = form.finish()
	var vane := get_parent() as MeshInstance3D
	knot.material_override = vane.material_override
	knot.visibility_range_end = vane.visibility_range_end
	add_child(knot)
	var streamer := MeshInstance3D.new()
	streamer.position = Vector3(0., .34, 0.)
	var grid := PlaneMesh.new()
	grid.subdivide_width = 31
	grid.subdivide_depth = 7
	streamer.mesh = grid
	streamer.custom_aabb = AABB(Vector3(-.1,-1.65,-.7), Vector3(1.9,2.,1.4))
	streamer.visibility_range_end = vane.visibility_range_end
	cloth.shader = Shader.new()
	cloth.shader.code = SILK
	streamer.material_override = cloth
	add_child(streamer)
	pose(0., 0., true)


func pose(t: float, phase: float, still: bool) -> void:
	visible = t > .01
	if visible:
		cloth.set_shader_parameter("unfurl", smoothstep(.01, .95, t))
		cloth.set_shader_parameter("gust", _offset + (0. if still else phase * 5.1))

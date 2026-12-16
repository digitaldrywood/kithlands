extends "res://wild_carving.gd"

const CORD := "987147"
const LINE := "d6b57b"
const SAIL := """
shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
varying vec3 world;
varying float span;
varying float lengthwise;
void vertex() {
	float t = VERTEX.y;
	float u = VERTEX.x;
	float wave = 8. * t - TIME * 3.4 + 2. * u;
	float fold = 14. * u + 2. * sin(3. * t - TIME);
	float lift = .16 * sin(wave) + .072 * sin(fold);
	vec3 north = vec3(-.37092,0.,-.92866);
	vec3 pin = mix(vec3(-.649,1.354,-.231),vec3(-1.942,1.36,-.369),u);
	float arch = .38 * sin(3.14159*t);
	VERTEX = pin + north * (1.86*t) + vec3(.09*sin(wave)*t,arch + (lift-.32)*t,0.);
	float slope = 1.19*cos(3.14159*t) + lift - .32 + 1.28*t*cos(wave);
	NORMAL = normalize(vec3(.76*t*cos(fold),1.,.58*slope));
	span = u;
	lengthwise = t;
	world = (MODEL_MATRIX * vec4(VERTEX,1.)).xyz;
}
void fragment() {
	if (cuts_view(world,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	float edge = abs(span-.5);
	float band = smoothstep(.28,.3,edge) - smoothstep(.375,.39,edge);
	float seam = smoothstep(.427,.44,edge);
	float patch = smoothstep(.11,.12,lengthwise) - smoothstep(.16,.17,lengthwise);
	vec3 linen = mix(vec3(.79,.62,.36),vec3(.45,.052,.022),max(band,patch));
	ALBEDO = mix(linen,vec3(.014,.19,.19),seam) * (.9+.08*sin(88.*span));
	ROUGHNESS = .94;
}
"""


func mount(region: Node3D, pivot: Vector3, yaw: float) -> void:
	_net()
	_wrack()
	var drift := MeshInstance3D.new()
	drift.name = "Cricket"
	drift.mesh = finish()
	drift.material_override = region.materials.Craft
	drift.position = pivot
	drift.rotation.y = yaw
	drift.visibility_range_end = 32.
	region.add_child(drift)
	var fabric := MeshInstance3D.new()
	fabric.name = "Sail"
	var shader := Shader.new()
	shader.code = SAIL
	var canvas := ShaderMaterial.new()
	canvas.shader = shader
	fabric.mesh = _sail()
	fabric.material_override = canvas
	fabric.custom_aabb = AABB(Vector3(-3.1, .25, -2.6), Vector3(2.8, 1.9, 2.6))
	fabric.visibility_range_end = 32.
	drift.add_child(fabric)


func _sail() -> ArrayMesh:
	var cloth := preload("res://wild_carving.gd").new("Cricket sail")
	var fringe := [.41, .51, .43, .6, .69, .74, .54, .33, .72, .86, .92, 1., .89, .68, .79, .58, .56, .37, .43]
	for i in fringe.size() - 1:
		var x := .055 + i * .049
		var a: float = fringe[i]
		var b: float = fringe[i + 1]
		for j in 14:
			var t := j / 14.
			var s := (j + 1) / 14.
			cloth.quad(
				Vector3(x, t * a, 0), Vector3(x, s * a, 0),
				Vector3(x + .049, s * b, 0), Vector3(x + .049, t * b, 0), LINE
			)
	return cloth.finish()


func _knot(i: int, j: int) -> Vector3:
	var u := i / 10.
	var v := j / 7.
	var lip := maxf(0., 1. - 2.5 * v)
	var x := .91 + .88 * u + .78 * v + .05 * sin(v * 8. + u * 2.) * v
	var y := .036 + (.78 + .105 * u) * lip * lip + .019 * sin(i * 1.42 + j * .78)
	var z := .74 - .18 * u + 1.13 * v - .34 * u * v + .09 * sin(4. * u + v) * v
	return Vector3(x, y, z)


func _net() -> void:
	for j in 8:
		for i in 11:
			var p := _knot(i, j)
			if i > 0:
				beam(_knot(i - 1, j), p, .015 if j in [0, 7] else .008, CORD, -1., 4)
			if j > 0 and not (i in [7, 8, 9] and j in [5, 6]):
				beam(_knot(i, j - 1), p, .009, CORD, -1., 4)
			if j == 7 and i % 2 == 0:
				var cork := p + Y * .045
				beam(cork - X * .06, cork + X * .06, .072, "bb5424", .066, 7)
				beam(cork - X * .017, cork + X * .017, .076, LINE, .074, 7)
	for i in range(0, 11, 2):
		var p := _knot(i, 0)
		beam(p, p - Z * .29 - Y * .08, .021, LINE, .017, 5)
	var post := Vector3(2.11, 1.22, .36)
	rope(post, _knot(10, 0), .12, .019, LINE)
	rope(post, Vector3(2.61, .05, 1.12), .19, .016, CORD)
	for i in 37:
		var a := i * .51
		var b := a + .51
		var center := Vector3(2.61, .043 + i * .0018, 1.12)
		var start := center + Vector3(.34 * cos(a), 0, .21 * sin(a))
		var end := center + Vector3(.34 * cos(b), .0018, .21 * sin(b))
		beam(start, end, .024, LINE, -1., 5)


func _wrack() -> void:
	for i in 35:
		var x := rng.randf_range(-2.72, 2.5)
		var z := rng.randf_range(-1.35, -.44) if i % 2 or x > .82 else rng.randf_range(.55, 1.25)
		var p := Vector3(x, -.034, z + .18 * x)
		var r := rng.randf_range(.06, .22)
		crag(p, Vector3(r, .54 * r + .04, r * .74), ["514538", "6e6252", "827360"], 5)
		if i % 3:
			continue
		for j in 4:
			var d := X.rotated(Y, j * 1.53 + i)
			var side := d.cross(Y) * .058
			var root := p + Y * .083
			var mid := root + d * .16 + Y * rng.randf_range(.055, .17)
			var end := root + d * rng.randf_range(.27, .48) - Y * .022
			quad(root, mid - side, mid + side, root, "485734")
			quad(mid + side, mid - side, end, mid + side, "798147")

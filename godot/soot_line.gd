extends "res://wild_carving.gd"

const ENAMEL := "34484b"
const BAND := "ac623d"
const GILT := "dda55a"
const PIPE := """
shader_type spatial;
#include "res://sightline.gdshaderinc"
uniform bool heated = false;
varying vec3 world;
void vertex() {
	world = (MODEL_MATRIX * vec4(VERTEX, 1.)).xyz;
}
void fragment() {
	if (cuts_view(world, CAMERA_POSITION_WORLD, FRAGCOORD.xy, PROJECTION_MATRIX)) discard;
	float stripe = smoothstep(.34, .92, abs(NORMAL.y));
	float ripple = sin(world.x * 3.6 + world.z * 1.18 + TIME * 2.48);
	float bubble = sin(world.x * 9.5 - world.y * 11. + TIME * 6.25);
	float flux = .67 + .21*ripple + .08*bubble;
	float rim = pow(1.-clamp(dot(NORMAL,VIEW),0.,1.),2.);
	vec3 shell = mix(vec3(.012,.071,.081),vec3(.076,.265,.29),stripe);
	vec3 fire = mix(vec3(.71,.048,.005),vec3(1.,.51,.063),stripe*flux);
	ALBEDO = heated ? fire * .54 : shell;
	EMISSION = heated ? fire * (1.46 * flux + .36 * rim) : vec3(.03,.15,.18) * (.28 + rim);
	ROUGHNESS = .21;
	METALLIC = .29;
}
"""

var verge: Rect2
var tube := preload("res://wild_carving.gd").new("Glass pipe")


func build(region: Node, flue: Vector3, angle: float, works: Vector3) -> ShaderMaterial:
	var port := flue + Vector3(1.22, .311, 0).rotated(Y, angle)
	var elbow := port + X.rotated(Y, angle) * .56
	var start := Vector3(elbow.x, .14, flue.z - 1.94)
	var end := Vector3(works.x + 1.88, start.y, start.z)
	var outlet := Vector3(end.x, .57, works.z + 1.84)
	_bend(port, elbow, start)
	_bend(end - X * .35, end, outlet)
	var riser := Vector3(works.x + 6.75, start.y, start.z)
	verge = Rect2(Vector2(start.x, start.z - 1.77), Vector2(riser.x - start.x, 3.54))
	_indicator(riser)
	var count := ceili(start.distance_to(riser) / 3.)
	for i in count:
		var a := start.lerp(riser, float(i) / count)
		var b := start.lerp(riser, float(i + 1) / count)
		tube.beam(a, b, .145, "ffffff", .145, 12)
		beam(a - Y * .118, b - Y * .118, .194, ENAMEL, .194, 8)
		_collar(a, X)
		var mid := a.lerp(b, .5)
		for side in [-1., 1.]:
			var rail: Vector3 = Z * .261 * side - Y * .117
			slab(mid + rail, Vector3(b.x - a.x - .025, .12, .156), "51443d")
			beam(a + rail + Y * .075, b + rail + Y * .075, .031, BAND)
		if i % 4 == 1:
			for j in range(-3, 4):
				var p := mid + X * .19 * j
				slab(p + Y * .175, Vector3(.168, .077, .684), ENAMEL)
				for side in [-1., 1.]:
					slab(
						p + Vector3(0, .015, .57 * side),
						Vector3(.168, .076, .577),
						BAND,
						PI * .5,
						-.58 * side
					)
	var frame := MeshInstance3D.new()
	frame.name = "SootscarLine"
	frame.mesh = finish()
	frame.material_override = region.materials.Craft
	frame.visibility_range_end = verge.size.x * .5 + 55.
	region.add_child(frame)
	var pipe := MeshInstance3D.new()
	var glass := ShaderMaterial.new()
	glass.shader = Shader.new()
	glass.shader.code = PIPE
	pipe.mesh = tube.finish()
	pipe.material_override = glass
	pipe.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	pipe.visibility_range_end = frame.visibility_range_end
	frame.add_child(pipe)
	return glass


func _indicator(p: Vector3) -> void:
	beam(p - Y * .15, p + Y * .29, .424, ENAMEL, .299, 12)
	beam(p + Y * .28, p + Y * .36, .33, GILT, .33, 12)
	tube.beam(p + Y * .35, p + Y * 1.58, .226, "ffffff", .226, 12)
	for i in 6:
		var edge := p + X.rotated(Y, i * TAU / 6.) * .246
		beam(edge + Y * .35, edge + Y * 1.56, .023, BAND)
	for h in [.45, 1.47]:
		beam(p + Y * h, p + Y * (h + .056), .284, ENAMEL, .284, 12)
	beam(p + Y * 1.55, p + Y * 1.635, .334, GILT, .334, 12)
	beam(p + Y * 1.63, p + Y * 1.914, .36, ENAMEL, .107, 12)
	beam(p + Y * 1.9, p + Y * 2.01, .12, GILT, .084, 10)


func _bend(a: Vector3, corner: Vector3, b: Vector3) -> void:
	beam(a, corner, .196, BAND, .196, 12)
	beam(corner, b, .195, BAND, .195, 12)
	beam(corner - Y * .206, corner + Y * .221, .24, ENAMEL, .24, 10)
	beam(corner + Y * .22, corner + Y * .265, .181, GILT, .175, 10)
	_collar(b, corner.direction_to(b))


func _collar(p: Vector3, axis: Vector3) -> void:
	beam(p - axis * .16, p + axis * .16, .189, BAND, .189, 10)
	for sign_x in [-1., 1.]:
		var q: Vector3 = p + axis * sign_x * .124
		beam(q - axis * .024, q + axis * .024, .216, GILT, .216, 10)

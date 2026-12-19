extends "res://wild_carving.gd"

const GLASS := """
shader_type spatial;
#include "res://sightline.gdshaderinc"
uniform bool returned = false;
varying vec3 world;
varying vec3 local;
void vertex() {
	local = VERTEX;
	world = (MODEL_MATRIX * vec4(VERTEX, 1.)).xyz;
}
void fragment() {
	if (cuts_view(world, CAMERA_POSITION_WORLD, FRAGCOORD.xy, PROJECTION_MATRIX)) discard;
	bool center = abs(local.x) < .23;
	float fire = center && !returned ? 0. : 1.;
	float pulse = sin(5. * TIME + 7. * local.x) + .6 * cos(13. * TIME + 4. * local.x);
	float y = center ? 1.88 : 1.43 + .135 * (3. - round(abs(local.x) / .5));
	float hot = 1. - smoothstep(.01, center ? .32 : .2, abs(local.y - y + .018 * pulse));
	vec3 flame = mix(vec3(.85,.16,.018),vec3(1.,.78,.27),hot);
	ALBEDO = mix(vec3(.012,.046,.055), flame * .46, fire);
	EMISSION = flame * fire * (.64 + .09 * pulse + (center ? .92 : 0.));
	ROUGHNESS = .22;
}
"""

var second: OmniLight3D
var glass := ShaderMaterial.new()
var panes := preload("res://wild_carving.gd").new("Lamp glass")


func mount(region: Node, at: Vector3, yaw: float) -> MeshInstance3D:
	for side in [-1., 1.]:
		var foot: Vector3 = X * side * 1.81
		beam(foot, foot + Y * 2.39, .115, "593121", .092)
		for h in [.18, .86, 2.04, 2.31]:
			var p: Vector3 = foot + h * Y
			beam(p, p + Y * .072, .131, "ac753d")
		beam(foot + Y * 1.88, foot + Y * 2.4 - side * X * .6, .053, "804524")
		var eave: Vector3 = X * side * 2.13 + Y * 2.27
		var top := Y * 2.94
		for k in 9:
			var tile := eave.lerp(top, (k + .5) / 9.)
			slab(tile, Vector3(.28,.105,.78), ["165053","216766","205759"][k % 3], 0, -.305 * side)
		for face in [-1., 1.]:
			var edge: Vector3 = Z * face * .39
			beam(eave + edge, top + edge, .047, "bb8146")
	slab(Y * .86, Vector3(3.91,.12,.43), "805133")
	slab(Y * .935, Vector3(3.83,.036,.45), "c09152")
	for i in range(-3,4):
		var p := Vector3(.5 * i, 1.88 if i == 0 else 1.43 + .135 * (3 - absi(i)), 0)
		_lamp(p, 1.46 if i == 0 else 1.)
	return _rack(region, at, yaw)


func watch(region: Node, at: Vector3) -> void:
	var base := X * .5
	beam(base - Y * .15, base + Y * 2.67, .116, "53311f", .085)
	for h in [.07, .34, 2.07, 2.55]:
		beam(base + Y * h, base + Y * (h + .075), .134, "996538")
	slab(base + Y * 2.44, Vector3(1.58,.13,.19), "835335")
	for side in [-1., 1.]:
		beam(base + Y * 2.08, base + Y * 2.44 + X * side * .36, .045, "714327")
		slab(base + Y * 2.44 + X * side * .7, Vector3(.065,.155,.21), "ba8644")
	var lamps := [Y * 1.88, X + Y * 1.565]
	_lamp(lamps[0], 1.25, 2.44)
	_lamp(lamps[1], 1.1, 2.44)
	var rack := _rack(region, at, 0.)
	for p in lamps:
		var light := OmniLight3D.new()
		light.position = p
		light.light_color = Color("ffba59")
		light.light_energy = .8
		light.omni_range = 2.8
		light.distance_fade_enabled = true
		light.distance_fade_begin = 18.
		rack.add_child(light)
		if p == lamps[0]:
			second = light
			second.visible = false


func kindle(lit: bool) -> void:
	if second.visible != lit:
		second.visible = lit
		glass.set_shader_parameter("returned", lit)


func _rack(region: Node, at: Vector3, yaw: float) -> MeshInstance3D:
	var rack := MeshInstance3D.new()
	rack.name = "LanternWindow"
	rack.mesh = finish()
	rack.material_override = region.materials.Craft
	rack.position = at
	rack.rotation.y = yaw
	rack.visibility_range_end = 36.
	region.add_child(rack)
	var glow := MeshInstance3D.new()
	var shader := Shader.new()
	shader.code = GLASS
	glass.shader = shader
	glow.mesh = panes.finish()
	glow.material_override = glass
	glow.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	glow.visibility_range_end = 36.
	rack.add_child(glow)
	return rack


func _lamp(p: Vector3, size: float, top := 0.) -> void:
	var t := Y * .189 * size
	var neck := p + Y * .32 * size
	beam(neck, Vector3(p.x, top if top > 0. else 2.936 - absf(p.x) * .315, 0), .017, "a57744")
	beam(p + t, neck, .223 * size, "26464c", .059, 8)
	beam(p - t, p - t * 1.46, .182 * size, "765036", .087, 8)
	panes.beam(p - t, p + t, .158 * size, "ffffff", .158 * size, 8)
	for sign_y in [-1., 1.]:
		var rim: Vector3 = p + t * sign_y
		beam(rim - Y * .023, rim + Y * .023, .188 * size, "c08c49", .188 * size, 8)
	for j in 8:
		var rib := p + X.rotated(Y, TAU * j / 8.) * .159 * size
		beam(rib - t, rib + t, .014 * size, "472921", .014 * size, 4)

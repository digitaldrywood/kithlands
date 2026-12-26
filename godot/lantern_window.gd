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


func landing(region: Node, at: Vector3) -> MeshInstance3D:
	for side in [-1., 1.]:
		var foot: Vector3 = X * side * 1.48
		beam(foot - Y * .85, foot + Y * 3.18, .146, "603620", .113, 9)
		beam(foot - Y * .52, foot + Y * .29, .245, "3d4650", .204, 8)
		for h in [.29, .41, 2.27, 2.64, 2.9]:
			var band: Vector3 = foot + Y * h
			beam(band, band + Y * .083, .16, "bb8a4f", .16, 9)
		beam(foot + Y * 2.09, foot * .68 + Y * 2.74, .076, "925f33")
		var peg: Vector3 = foot * 1.13 + Y * 2.75
		beam(peg - Z * .21, peg + Z * .21, .081, "bb8845", .081, 8)
		var stay: Vector3 = foot + Y * 3.13
		rope(stay, Y * 3.99, .15, .032, "d2ac71")
		for i in 3:
			var f := .19 + .23 * i
			var top := stay.lerp(Y * 3.99, f) - Y * (.6 * f * (1. - f))
			var tip: Vector3 = top + Vector3(.07 * side, -.32, .12)
			quad(top - X * .093, top + X * .093, tip, top - X * .093, "e9a64e" if i == 1 else "15838b")
	slab(Y * 2.77, Vector3(3.85, .23, .29), "744127")
	slab(Y * 2.915, Vector3(3.97, .07, .37), "bc8142")
	beam(Y * 2.88, Y * 4.14, .085, "5d301d", .062)
	beam(Y * 4.02, Y * 4.19, .116, "d79d4d", .042, 8)
	for x in [-.79, 0., .79]:
		slab(Vector3(x, 2.77, 0.), Vector3(.23, .26, .33), "3c5058")
		var pin := Vector3(x, 2.77, 0.)
		beam(pin - Z * .19, pin + Z * .19, .065, "dda64a")
	_lamp(Y * 1.88, 1.45, 2.68)
	var rack := _rack(region, at, .62)
	second = OmniLight3D.new()
	second.position = Y * 1.88
	second.light_color = Color("ffb14c")
	second.light_energy = 2.
	second.omni_range = 3.8
	second.distance_fade_enabled = true
	second.distance_fade_begin = 18.
	second.hide()
	rack.add_child(second)
	return rack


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

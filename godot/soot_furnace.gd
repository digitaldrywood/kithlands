extends "res://wild_carving.gd"

const FLUE := Vector3(.616, 2.258, 0.)
const FIRE := """
shader_type spatial;
render_mode cull_disabled, shadows_disabled;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
varying vec3 local;

void vertex() {
	local = VERTEX;
	float phase = COLOR.a;
	if (phase < .99) {
		float seed = TAU * phase;
		float age = fract(TIME * (.61 + .16 * sin(seed)) + phase);
		float flutter = TIME * 4.7 + seed * 5.0;
		float drift = age * (.32 + .14 * cos(seed));
		vec3 p = vec3(.616, 2.34, .0);
		p.x += .13 * sin(3.0 * seed) + drift + age * .09 * sin(flutter);
		p.z += .13 * cos(5.0 * seed) + age * .12 * cos(flutter * .81);
		p.y += age * (1.65 - .53 * age + .42 * sin(seed * 4.0));
		VERTEX *= smoothstep(.0, .04, age) * (1.0 - smoothstep(.52, .91, age));
		VERTEX.x += VERTEX.y * (.22 + .39 * cos(flutter));
		VERTEX += p;
		local.y = age;
	}
}

vec3 incandescence(float heat) {
	vec3 fire = mix(vec3(.018,.004,.002), vec3(1.04,.056,.004), smoothstep(.05,.55,heat));
	fire += vec3(.49,.42,.018) * smoothstep(.48,.81,heat);
	return fire + vec3(.32,.53,.38) * smoothstep(.74,1.04,heat);
}

void fragment() {
	float t = TIME;
	vec3 ember = vec3(.0);
	vec3 surface = COLOR.rgb;
	if (COLOR.a < .99) {
		surface = vec3(.0);
		ember = incandescence(1.05 - .54 * local.y + .09 * sin(t * 16.0 + COLOR.a * 23.0));
	} else if (local.y < 1.1) {
		vec2 p = (local.xy - vec2(.616, .615)) / .389;
		float h = .5 + .5 * p.y;
		vec2 flow = vec2(p.x * .22, h * .19 - t * .29);
		float curl = texture(grain, flow * .58).r - .5;
		flow.x += .087 * curl + .017 * sin(7.0 * h - 4.6 * t);
		float tongues = texture(grain, flow).r;
		float flicker = texture(grain, flow * 2.6 + vec2(.0, t * .11)).r;
		float coal = texture(grain, p * vec2(.47,.63)).r;
		float heat = .80 + .91 * (tongues - .5) + .35 * (flicker - .5);
		heat -= .61 * h * h + .21 * p.x * p.x;
		heat += .29 * smoothstep(.38,.63,tongues) + .054 * sin(6.3 * t);
		float bed = .23 + .12 * (coal - .5);
		float crust = smoothstep(.35, .58, coal);
		heat = mix(.88 - .78 * crust + .22 * curl, heat, smoothstep(bed, bed + .048, h));
		heat *= 1.0 - .62 * smoothstep(.83,1.,length(p));
		surface = vec3(.0);
		ember = incandescence(heat);
	} else if (local.y < 2.265) {
		float r = length(local.xz - vec2(.616,.0));
		ember = incandescence(.76 - 1.54 * r + .10 * sin(t * 5.0 + local.x * 15.0));
	} else {
		float inside = 1.0 - smoothstep(.205, .243, length(local.xz - vec2(.616,.0)));
		ember = vec3(.57,.066,.004) * inside * (.68 + .21 * sin(5.5 * t));
	}
	ALBEDO = OUTPUT_IS_SRGB ? sqrt(surface) : surface;
	EMISSION = OUTPUT_IS_SRGB ? sqrt(ember) : ember;
	ROUGHNESS = .79;
}
"""


func _init() -> void:
	super("Sootscar furnace")


func mount(region: Node, detail: MeshInstance3D) -> void:
	var mouth := Vector3(.616, .615, .647)
	for i in 24:
		var a := X.rotated(Z, TAU * i / 24.)
		var b := X.rotated(Z, TAU * (i + 1) / 24.)
		quad(mouth, mouth + b * .389, mouth + a * .389, mouth, "170e0b")
	_collar()
	for i in 10:
		var start := _paint.size()
		var tip := Y * rng.randf_range(.017, .039)
		for side in [X, Z]:
			var edge: Vector3 = side * rng.randf_range(.006, .012)
			quad(-tip, edge, tip, -edge, "ffae42")
		for j in range(start, _paint.size()):
			_paint[j].a = (i + .5) / 10.
	var grain: Texture2D = region.materials.Rock.get_shader_parameter("grain")
	var flame := ShaderMaterial.new()
	flame.shader = Shader.new()
	flame.shader.code = FIRE
	flame.set_shader_parameter("grain", grain)
	detail.material_override = flame
	detail.mesh = finish()
	detail.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	detail.custom_aabb = AABB(Vector3(-.2, .18, -.48), Vector3(1.94, 4.05, 1.23))
	_smoke(detail, grain)


func _collar() -> void:
	for i in 16:
		var a := X.rotated(Y, TAU * i / 16.)
		var b := X.rotated(Y, TAU * (i + 1) / 16.)
		quad(FLUE, FLUE + a * .26, FLUE + b * .26, FLUE, "271813")
		var lip := FLUE + Y * .122
		quad(FLUE + a * .26, lip + a * .25, lip + b * .25, FLUE + b * .26, "443a38")
		quad(lip + a * .25, lip + a * .20, lip + b * .20, lip + b * .25, "78604b")
		quad(lip + a * .20, FLUE + a * .20, FLUE + b * .20, lip + b * .20, "211918")
		beam(lip + a * .25, lip + b * .25, .015, "98603c", .015, 5)


func _smoke(detail: MeshInstance3D, grain: Texture2D) -> void:
	var plume := MultiMesh.new()
	plume.transform_format = MultiMesh.TRANSFORM_3D
	plume.use_custom_data = true
	plume.mesh = QuadMesh.new()
	plume.instance_count = 1
	plume.set_instance_transform(0, Transform3D.IDENTITY)
	plume.set_instance_custom_data(0, Color(.41, .24, .91, 1.))
	var haze := ShaderMaterial.new()
	haze.shader = preload("res://caldera_smoke.gdshader")
	haze.set_shader_parameter("grain", grain)
	var smoke := MultiMeshInstance3D.new()
	smoke.name = "Chimney"
	smoke.position = FLUE + Y * .04
	smoke.rotation.y = -detail.rotation.y
	smoke.multimesh = plume
	smoke.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	smoke.extra_cull_margin = 4.5
	smoke.material_override = haze
	detail.add_child(smoke)

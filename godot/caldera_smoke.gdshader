shader_type spatial;
render_mode unshaded, blend_mix, cull_disabled, depth_draw_never, shadows_disabled;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
varying flat vec4 vent;
varying float visibility;

void vertex() {
	vent = INSTANCE_CUSTOM;
	float h = 1. - UV.y;
	float t = TIME * (.47 + vent.y * .21) + vent.x * 24.;
	float lift = (2.65 + vent.y * 1.32 + vent.z * 1.17) * mix(1., .8, vent.w);
	vec3 world = MODEL_MATRIX[3].xyz;
	float distance_to_eye = distance(world, CAMERA_POSITION_WORLD);
	visibility = smoothstep(2.4, 6., distance_to_eye)
		* (1. - smoothstep(17., 25., distance_to_eye));
	// Anchor the bottom rim at the vent. The upper plume leans east,
	// retaining its vertical axis when the camera swings around the bank.
	world += INV_VIEW_MATRIX[0].xyz * (UV.x - .5) * lift * (.89 - .27 * vent.z);
	world += vec3(.46 + .31 * sin(t), lift, .17 * cos(t * .76)) * h;
	if (visibility <= .0) {
		world = MODEL_MATRIX[3].xyz;
	}
	// Instance transforms are translations, so keep the regular view-space depth.
	VERTEX = world - MODEL_MATRIX[3].xyz;
}

void fragment() {
	float h = 1. - UV.y;
	float x = UV.x - .5;
	float soot = vent.z;
	float t = TIME * (.039 + .015 * vent.y) + vent.x;
	vec2 uv = vec2(x * .17 + vent.x, h * .215 - t);
	// Turbulence travels upwards at three rates. Wisps shear off as
	// temperature falls, leaving small illuminated filaments at the sides.
	float curl = texture(grain, uv * .71 + vec2(t * .14, .0)).r - .5;
	float lobes = texture(grain, uv + vec2(curl * .074, t * .21)).r;
	float ash = texture(grain, uv * 2.77 + vec2(.12 * curl, t * .72)).r;
	float radius = .084 + h * .36 + .13 * lobes;
	float trail = abs(x + curl * (.29 + .43 * h));
	float shell = 1. - smoothstep(radius * .16, radius, trail);
	float cover = smoothstep(.245, .67, lobes * .71 + ash * .29 + shell * .14 - .15 * h);
	float falloff = smoothstep(.01, .15, h) * (1. - smoothstep(.48, 1., h));
	falloff *= 1. - smoothstep(.34, .50, abs(x));
	float rim = 4. * shell * (1. - shell) * smoothstep(.29, .54, ash);
	float coal = (1. - h) * (1. - h);
	vec3 sulfur = vec3(.76, .683, .475);
	vec3 cinder = vec3(.034, .023, .036);
	vec3 vapor = mix(sulfur, cinder, soot);
	vapor += vec3(1.54, .39, .059) * coal * (.4 + rim);
	vapor += vec3(.49, .23, .076) * rim;
	ALBEDO = OUTPUT_IS_SRGB ? sqrt(vapor) : vapor;
	ALPHA = visibility * falloff * cover * shell * (.66 + .083 * soot - .18 * vent.w);
}

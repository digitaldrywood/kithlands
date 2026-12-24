shader_type spatial;
render_mode ambient_light_disabled, specular_disabled, blend_mix, cull_disabled, depth_draw_never;
uniform sampler2D scene_depth : hint_depth_texture, repeat_disable, filter_nearest;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
varying flat vec4 vent;
varying flat vec2 across;
varying vec4 section;


void vertex() {
	vent = INSTANCE_CUSTOM;
	float t = TIME * (.47 + vent.y * .21) + vent.x * 24.;
	float lift = (2.65 + vent.y * 1.32 + vent.z * 1.17) * mix(1., .8, vent.w);
	float width = lift * (.89 - .27 * vent.z);
	vec3 axis = vec3(.46 + .31 * sin(t), lift, .17 * cos(t * .76));
	vec3 eye = CAMERA_POSITION_WORLD - MODEL_MATRIX[3].xyz;
	vec3 ray = eye - .5 * axis;
	ray /= max(.001, length(ray));
	vec3 right = cross(INV_VIEW_MATRIX[1].xyz, ray);
	right /= max(.001, length(right));
	vec3 up = cross(ray, right);

	// A side view spans the diameter normal to the projected axis. When
	// looking down the vent, resolve a round cap instead of a thin edge.
	vec2 slope = vec2(dot(axis, right), dot(axis, up)) / width;
	float span = length(slope);
	// When the tip crosses below its source, retain the camera plane for
	// noise instead of flipping its horizontal direction through zero.
	float side = smoothstep(.1, .75, span) * smoothstep(-.03, .24, slope.y);
	vec2 normal = vec2(slope.y, -slope.x) / max(span, .001);
	across = mix(vec2(1., 0.), normal, side);
	vec2 bounds = abs(slope) + mix(vec2(1.), abs(normal), side);
	vec2 point = vec2(UV.x - .5, .5 - UV.y) * bounds;
	// Project each sample back onto the plume. Bias toward the middle
	// as the ends overlap so depth and noise stay continuous at the pole.
	float h = dot(point, slope) / (dot(slope, slope) + .24 * (1. - side));
	vec2 offset = point - slope * h;
	section = vec4(offset, h + .5, .5 + mix(point.y * .74, h, side));
	VERTEX = axis * (h + .5) + width * (right * offset.x + up * offset.y);
	if (length(eye) > 25. + lift + 1.) {
		VERTEX = vec3(0.);
	}
}

void fragment() {
	// A top-down camera may brush the plume while the vent is metres away.
	// Fade the actual visible point, preserving smoke further down the bank.
	float eye = length(VERTEX);
	float visibility = smoothstep(2.4, 6., eye) * (1. - smoothstep(17., 25., eye));
	float depth = texture(scene_depth, SCREEN_UV).r;
#if CURRENT_RENDERER == RENDERER_COMPATIBILITY
	depth = depth * 2. - 1.;
#endif
	vec4 surface = INV_PROJECTION_MATRIX * vec4(SCREEN_UV * 2. - 1., depth, 1.);
	float separation = VERTEX.z - surface.z / max(surface.w, .0001);
	float h = clamp(section.z, 0., 1.);
	float fade = smoothstep(0., .24 + .32 * h, separation);
	visibility *= OUTPUT_IS_SRGB ? sqrt(fade) : fade;
	float x = dot(section.xy, across);
	float soot = vent.z;
	float t = TIME * (.039 + .015 * vent.y) + vent.x;
	vec2 uv = vec2(x * .17 + vent.x, section.w * .215 - t);
	// Turbulence travels upwards at three rates. Wisps shear off as
	// temperature falls, leaving small illuminated filaments at the sides.
	float curl = texture(grain, uv * .71 + vec2(t * .14, .0)).r - .5;
	float lobes = texture(grain, uv + vec2(curl * .074, t * .21)).r;
	float ash = texture(grain, uv * 2.77 + vec2(.12 * curl, t * .72)).r;
	float radius = .084 + h * .36 + .13 * lobes;
	float trail = length(section.xy + across * curl * (.29 + .43 * h));
	float shell = 1. - smoothstep(radius * .16, radius, trail);
	float cover = smoothstep(.245, .67, lobes * .71 + ash * .29 + shell * .14 - .15 * h);
	float falloff = smoothstep(.01, .15, h) * (1. - smoothstep(.48, 1., h));
	falloff *= 1. - smoothstep(.34, .50, length(section.xy));
	float rim = 4. * shell * (1. - shell) * smoothstep(.29, .54, ash);
	float coal = (1. - h) * (1. - h);
	vec3 sulfur = vec3(.76, .683, .475);
	vec3 cinder = vec3(.034, .023, .036);
	vec3 vapor = mix(sulfur, cinder, soot);
	vec3 scatter = vapor * vec3(.54, .5, .43);
	vapor += vec3(1.54, .39, .059) * coal * (.4 + rim);
	vapor += vec3(.49, .23, .076) * rim;
	vec3 sheltered = vapor - scatter;
	EMISSION = OUTPUT_IS_SRGB ? sqrt(sheltered) : sheltered;
	ALBEDO = OUTPUT_IS_SRGB ? sqrt(vapor) - sqrt(sheltered) : scatter;
	ALPHA = visibility * falloff * cover * shell * (.66 + .083 * soot - .18 * vent.w);
}

void light() {
	if (LIGHT_IS_DIRECTIONAL) {
		DIFFUSE_LIGHT += vec3(ATTENUATION);
	}
}

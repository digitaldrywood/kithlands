shader_type spatial;
render_mode ambient_light_disabled, specular_disabled, blend_add, cull_disabled, depth_draw_never, depth_test_disabled, fog_disabled;

// A single proxy for three shafts. The projected diameter stays open
// when the eye moves over the canopy and looks straight down the axis.
const vec3 SLOPE = vec3(-.38, 1., -.12);
const vec3 WIDTH = vec3(.49, .76, .34);
const vec3 X = vec3(-1.38, -.14, 1.19);
const vec3 Z = vec3(.53, -.68, .34);
uniform sampler2D scene_depth : hint_depth_texture, repeat_disable, filter_nearest;
varying flat vec3 eye;
varying flat float phase;
varying vec3 offset;
varying float direct;

void vertex() {
	vec3 anchor = MODEL_MATRIX[3].xyz;
	eye = CAMERA_POSITION_WORLD - anchor;
	phase = anchor.x * .847;
	vec3 view = eye / max(length(eye), .001);
	vec3 transverse = cross(SLOPE, view);
	float radius = length(transverse);
	// At the pole any diameter works. All sampling below is in world
	// coordinates so this basis change cannot rotate the scattering.
	vec3 span = radius < .001 ? INV_VIEW_MATRIX[0].xyz : transverse / radius;
	vec3 cap = cross(view, span);
	float end = 1. - smoothstep(.12, .82, radius);
	offset = span * VERTEX.x + mix(SLOPE, cap * .79, end) * VERTEX.y;
	VERTEX = offset;
}

// Shear the ray into the vertical frame of the openings. Scaling by each
// radius turns the three tapered light volumes into unit spheres. Their
// shortest distances to the ray give the integrated quadratic density.
void fragment() {
	vec3 ray = normalize(offset - eye);
	vec2 d = ray.xz - ray.y * SLOPE.xz;
	vec2 at = offset.xz - offset.y * SLOPE.xz;
	float drift = sin(TIME * .58 + phase + 1.25);
	vec3 px = at.x - X + vec3(.09, -.12, .07) * drift;
	vec3 pz = at.y - Z + vec3(.06, .04, -.09) * drift;
	vec3 scale = WIDTH / 4.1;
	vec3 axial = scale * scale;
	vec3 rate = dot(d, d) + axial * ray.y * ray.y;
	vec3 t = -(px * d.x + pz * d.y + axial * offset.y * ray.y) / rate;
	vec3 y = offset.y + ray.y * t;
	vec3 x = (px + d.x * t) / WIDTH;
	vec3 z = (pz + d.y * t) / WIDTH;
	// Suspended silt broadens the lower cones. Soften the ends over the
	// last third of the shaft so a grazing view still reaches the sand.
	vec3 spread = clamp(1.08 - .066 * y, .88, 1.29);
	vec3 height2 = y * y / (4.1 * 4.1);
	vec3 chord = max(vec3(0.), 1. - (x * x + z * z) / (spread * spread) - height2 * height2);
	float scene = texture(scene_depth, SCREEN_UV).r;
#if CURRENT_RENDERER == RENDERER_COMPATIBILITY
	scene = scene * 2. - 1.;
#endif
	vec4 surface = INV_PROJECTION_MATRIX * vec4(SCREEN_UV * 2. - 1., scene, 1.);
	float limit = length(surface.xyz) / max(surface.w, .0001) - length(offset - eye);
	vec3 half_span = max(vec3(.001), WIDTH * sqrt(chord / (dot(d, d) / (spread * spread) + axial * ray.y * ray.y)));
	vec3 visible = smoothstep(-half_span, half_span, vec3(limit) - t);
	vec3 density = chord * sqrt(chord) * visible;
	// Evaluate the ripples at the nearest lit points instead of on the
	// rotating proxy. This keeps the fine grain locked to the water.
	vec3 weights = density / max(dot(density, vec3(1.)), .001);
	float middle = dot(weights,t);
	vec2 opening = at + d * middle;
	float band = opening.x + opening.y * .7 + phase + .13 * drift;
	float ripple = sin(9.3 * band + TIME * .17 + 1.2 * sin(4.8 * band));
	float fleck = .76 + .17 * ripple + .095 * cos(19. * band);
	float light = dot(density, vec3(.78, .93, .64));
	float depth = -VERTEX.z;
	float camera = smoothstep(2.1, 9.4, depth) * (1. - smoothstep(15., 21., depth));
	vec2 edge = 1. - smoothstep(vec2(.41), vec2(.5), abs(UV - .5));
	vec3 stop = clamp((limit - t) / half_span, vec3(-1.), vec3(1.));
	vec3 remaining = 1. - stop;
	vec3 center = t - .75 * half_span * remaining * remaining / (2. - stop);
	float sample_depth = dot(weights,center);
	LIGHT_VERTEX = VERTEX + normalize(VERTEX) * sample_depth;
	float strength = min(1., light) * fleck * edge.x * edge.y * camera;
	ALBEDO = vec3(.43, .93, .92);
	if (OUTPUT_IS_SRGB) {
		vec2 peak = max(vec2(0.), strength - vec2(.48,.48));
		ALBEDO = vec3(vec2(1.,.87) / (1. + vec2(.68,.38) * peak), .535);
	}
	float extent = dot(weights,half_span);
	direct = mix(OUTPUT_IS_SRGB ? .74 : .54, .10, smoothstep(.92,2.4,extent));
	ALPHA = strength * (OUTPUT_IS_SRGB ? .328 : .139);
}

void light() {
	if (LIGHT_IS_DIRECTIONAL) {
		DIFFUSE_LIGHT += vec3(mix(1.,ATTENUATION,direct));
	}
}

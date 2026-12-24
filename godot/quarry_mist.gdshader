shader_type spatial;
render_mode ambient_light_disabled, specular_disabled, blend_mix, depth_draw_never, cull_disabled;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
uniform sampler2D scene_depth : hint_depth_texture, repeat_disable, filter_nearest;
uniform float daylight = 1.;
varying vec3 offset;
varying vec3 point;

void vertex() {
	vec3 core = MODEL_MATRIX[3].xyz;
	vec3 eye = CAMERA_POSITION_WORLD - core;
	vec3 radii = vec3(2.74, .62, 2.01) * INSTANCE_CUSTOM.x;
	vec3 sight = eye / radii;
	sight /= max(.001, length(sight));
	vec3 side = cross(INV_VIEW_MATRIX[1].xyz * radii, sight);
	side /= max(.001, length(side));
	vec3 up = cross(sight, side);
	offset = side * (UV.x * 2. - 1.) + up * (1. - UV.y * 2.) + sight * INSTANCE_CUSTOM.y;
	VERTEX = radii * offset;
	point = core + VERTEX;
	if (length(eye) > 26.) {
		VERTEX = vec3(0.);
	}
}

void fragment() {
	float depth = texture(scene_depth, SCREEN_UV).r;
#if CURRENT_RENDERER == RENDERER_COMPATIBILITY
	depth = depth * 2. - 1.;
#endif
	vec4 surface = INV_PROJECTION_MATRIX * vec4(SCREEN_UV * 2. - 1., depth, 1.);
	float separation = VERTEX.z - surface.z / max(surface.w, .0001);
	float distance_fade = smoothstep(2.4, 5.5, length(VERTEX)) * (1. - smoothstep(16., 22., length(VERTEX)));
	vec2 flow = point.xz * .068 - TIME * vec2(.009, .003);
	float swell = texture(grain, flow).r;
	float wisp = texture(grain, flow * 2.6 + vec2(swell * .12, point.y * .28 + TIME * .011)).r;
	float density = smoothstep(.24, .7, mix(swell, wisp, .44));
	float edge = 1. - smoothstep(.04, .99, dot(offset, offset));
	float glow = exp2(-7. * dot(offset.xz, offset.xz));
	vec3 vapor = mix(vec3(.072, .12, .19), vec3(.42, .54, .69), daylight);
	vec3 scatter = vapor * vec3(.68, .62, .53) * daylight;
	vec3 mineral = vec3(.02, .24, .42) * glow;
	vec3 sheltered = vapor - scatter + mineral;
	EMISSION = OUTPUT_IS_SRGB ? sqrt(sheltered) : sheltered;
	ALBEDO = OUTPUT_IS_SRGB ? sqrt(vapor + mineral) - sqrt(sheltered) : scatter;
	ALPHA = smoothstep(0., .46, separation) * distance_fade * edge * density * (OUTPUT_IS_SRGB ? .62 : .31);
}

void light() {
	if (LIGHT_IS_DIRECTIONAL) {
		DIFFUSE_LIGHT += vec3(ATTENUATION);
	}
}

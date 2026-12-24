shader_type spatial;
render_mode unshaded, skip_vertex_transform, blend_mix, depth_draw_never, fog_disabled, shadows_disabled;

uniform float reef_weight = 1.;
uniform vec3 water : source_color;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
varying vec3 shelf;

void vertex() {
	// The mesh follows the eye horizontally but remains level when the
	// camera pitches. One open cylinder, viewed from its inside.
	shelf = VERTEX + vec3(CAMERA_POSITION_WORLD.x, 8., CAMERA_POSITION_WORLD.z);
	VERTEX = (VIEW_MATRIX * vec4(shelf, 1.)).xyz;
}

void fragment() {
	// Reproject the view onto two successively deeper ridges. Horizontal
	// camera motion shifts the near reef faster than the deep pinnacles.
	vec3 ray = shelf - CAMERA_POSITION_WORLD;
	vec3 far_bank = CAMERA_POSITION_WORLD + ray * 1.72;
	vec2 deep = far_bank.xz * .008;
	vec2 close = shelf.xz * .011;
	float outcrop = texture(grain, deep).r;
	float spires = texture(grain, deep * 3.8).r;
	float ledge = texture(grain, close).r;
	float detail = texture(grain, close * 5.6).r;
	float tips = texture(grain, close * 17.).r;
	float high = 2.4 + 6.8 * smoothstep(.39, .65, outcrop) + 2.3 * spires;
	high += 3.6 * smoothstep(.54, .63, spires) + 1.3 * tips;
	float low = 1.7 + 4.9 * smoothstep(.34, .7, ledge) + 1.1 * detail;
	low += 1.34 * smoothstep(.53, .67, detail) + .87 * tips;
	float ridge = 1. - smoothstep(high * .68 - .76, high * .68 + .76, far_bank.y);
	float lip = 1. - smoothstep(low * .64 - .33, low * .64 + .33, shelf.y);
	float beam = texture(grain, deep * 1.83 + far_bank.y * vec2(.001, -.0006)).r;
	float shafts = smoothstep(.34, .72, beam) * (.47 + .53 * spires);
	float rise = smoothstep(.5, 12., shelf.y);
	vec3 blue = water * mix(vec3(.78, .81, .93), vec3(1., 1.36, 1.27), rise);
	blue += water * vec3(.14, .47, .32) * shafts;
	blue *= 1. - .24 * ridge;
	blue *= 1. - (.22 + .12 * detail) * lip;
	ALBEDO = blue;
	ALPHA = reef_weight * smoothstep(-.1, 2.7, shelf.y) * (1. - smoothstep(10., 16., shelf.y)) * .66;
}

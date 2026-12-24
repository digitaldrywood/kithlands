shader_type spatial;
render_mode cull_disabled;

uniform sampler2D grain : repeat_enable, filter_linear_mipmap_anisotropic;
uniform vec2 density;
uniform float gloss;
uniform float relief;
uniform vec3 sheen : source_color;
uniform float dapple;
uniform bool fibres;
uniform vec2 finish_mean;
instance uniform vec3 leg_bend = vec3(0.);
varying vec3 p;
varying vec3 weights;

void vertex() {
	p = VERTEX;
	if (leg_bend.z != 0.) {
		float angle = leg_bend.z * UV.x;
		float c = cos(angle);
		float s = sin(angle);
		mat2 turn = mat2(vec2(c, s), vec2(-s, c));
		VERTEX.yz = leg_bend.xy + turn * (VERTEX.yz - leg_bend.xy);
		NORMAL.yz = turn * NORMAL.yz;
	}
	vec3 axes = NORMAL * NORMAL;
	axes *= axes;
	weights = axes / max(.0001, axes.x + axes.y + axes.z);
}

void fragment() {
	vec3 coat = p;
	if (fibres) {
		coat.y += .26 * p.z + .039 * sin(11. * p.z + 4. * p.y) + .006 * sin(36. * p.z - 27. * p.y);
		coat.x += .033 * sin(13. * p.z + 9. * p.x) + .13 * p.y;
	}
	vec4 flank = texture(grain, coat.yz * density);
	vec4 back = texture(grain, coat.xz * density);
	vec4 chest = texture(grain, coat.xy * density);
	vec4 detail = flank * weights.x + back * weights.y + chest * weights.z;
	vec3 slope = vec3(0., flank.rg - .5) * weights.x
		+ vec3(back.r - .5, 0., back.g - .5) * weights.y
		+ vec3(chest.rg - .5, 0.) * weights.z;
	mat3 frame = mat3(VIEW_MATRIX) * mat3(MODEL_MATRIX);
	vec3 bend = normalize(frame[0]) * slope.x + normalize(frame[1]) * slope.y + normalize(frame[2]) * slope.z;
	vec3 n = FRONT_FACING ? NORMAL : -NORMAL;
	float edge = 1. - clamp(dot(n, VIEW), 0., 1.);
	float facing = dot(normalize(frame[2]), VIEW);
	float softness = smoothstep(.012, .038, length(fwidth(p)));
	float fur = detail.b - finish_mean.x;
	float pigment = smoothstep(.008, .14, max(COLOR.r, max(COLOR.g, COLOR.b)));
	float grain_strength = mix(.32, 1., pigment);
	float dapples = 0.;
	if (dapple != 0.) {
		vec3 spots = p * vec3(26., 37., 27.);
		float wave = sin(spots.y + 1.3 * sin(spots.z + spots.x)) + sin(spots.z * 1.46 + spots.x + 1.8 * sin(spots.y * .67));
		dapples = smoothstep(1.18, 1.84, wave + fur * .94) * dapple * (1. - softness);
	}
	float value = 1. + (1.55 * fur + dapples) * grain_strength;
	vec3 dye = OUTPUT_IS_SRGB ? pow(max(COLOR.rgb, vec3(0.)), vec3(.70)) : COLOR.rgb;
	ALBEDO = dye * value;
	ROUGHNESS = clamp(1. - gloss + detail.a - finish_mean.y, .24, .96);
	AO = detail.b;
	SPECULAR = .35 + .36 * gloss;
	NORMAL = normalize(n + (bend - n * dot(bend, n)) * relief * grain_strength);
	float nap = edge * edge * (.32 + .68 * facing * facing);
	EMISSION = sheen * nap * (.27 + .48 * grain_strength) * (1. + fur);
}

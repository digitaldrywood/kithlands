shader_type spatial;
render_mode cull_disabled;
uniform float progress = 0.0;
varying vec3 place;

void vertex() {
	place = (MODEL_MATRIX * vec4(VERTEX, 1.)).xyz;
}

float fleck(vec3 cell) {
	vec3 a = fract(cell * vec3(.1031, .1030, .0973));
	a += dot(a, a.yzx + 33.33);
	return fract((a.x + a.y) * a.z);
}

void fragment() {
	// Dissolve in contiguous ash flakes. Discard retains opaque depth on
	// overlapping shells and doesn't require a second transparent pass.
	float crystal = fleck(floor(place * 15.));
	float dust = fleck(floor(place * 52.));
	float level = .68 * crystal + .32 * dust;
	if (level < progress) {
		discard;
	}
	float burn = (1. - smoothstep(.0,.18,level-progress))*smoothstep(.0,.12,progress);
	ALBEDO = COLOR.rgb * mix(1.,.45,progress);
	ROUGHNESS = .76;
	EMISSION = vec3(1.6,.69,.22)*burn;
}

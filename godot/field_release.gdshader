shader_type spatial;
render_mode cull_disabled;
uniform float progress = 0.0;
uniform vec4 front;
varying vec3 place;
varying float sweep;

void vertex() {
	place = (MODEL_MATRIX * vec4(VERTEX, 1.)).xyz;
	sweep = dot(front, vec4(place, 1.));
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
	// The high side flakes first, leaving a readable patch at the contact.
	float level = .67 * (1. - smoothstep(.0, 1., sweep)) + .24 * crystal + .09 * dust;
	if (level < progress) {
		discard;
	}
	float burn = (1. - smoothstep(.0,.115,level-progress))*smoothstep(.0,.12,progress);
	ALBEDO = COLOR.rgb * mix(1.,.69,progress);
	ROUGHNESS = .76;
	EMISSION = vec3(1.25,.47,.13)*burn;
}

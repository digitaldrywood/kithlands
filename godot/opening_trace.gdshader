shader_type spatial;
render_mode unshaded, blend_add, depth_draw_never, cull_disabled, shadows_disabled;

uniform bool draught;
uniform bool still;
uniform float intensity = 1.;
varying float strength;

void vertex() {
	vec3 eye = MODELVIEW_MATRIX[3].xyz;
	strength = intensity * (1. - smoothstep(14., 22., length(eye)));
	POSITION = PROJECTION_MATRIX * vec4(eye + VERTEX, 1.);
}

void fragment() {
	if (strength <= 0.) discard;
	vec2 p = vec2(UV.x - .5, .76 - UV.y);
	float t = still ? 0. : TIME;
	vec3 hue = draught ? vec3(.18, .52, 1.) : vec3(1., .28, .035);
	float glow = exp2(-82. * dot(p, p));
	vec3 light = hue * glow * (.65 + .08 * sin(t * 4.));
	for (int i = 0; i < 7; i++) {
		float seed = float(i);
		float age = fract(seed * .618 + t * (draught ? .55 : .86));
		float drift = .105 * sin(seed * 17. + 4. * age) + .055 * sin(age * 8.);
		vec2 delta = p - vec2(drift, age * (.51 + .135 * cos(seed * 7.)));
		if (!draught) delta.y *= .52;
		float r = length(delta);
		float core = draught ? abs(r - .021) : r;
		float shine = 1. - smoothstep(.004, .015, core);
		light += (mix(hue, vec3(1.), .72) * shine + hue * .55 * exp2(-450. * r * r))
			* smoothstep(0., .12, age) * (1. - smoothstep(.55, 1., age));
	}
	ALBEDO = OUTPUT_IS_SRGB ? sqrt(light) : light;
	ALPHA = strength;
}

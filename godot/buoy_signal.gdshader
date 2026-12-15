shader_type spatial;
render_mode unshaded, blend_mix, cull_disabled, depth_draw_never, shadows_disabled;

uniform vec3 hue : source_color;
uniform bool wave;
uniform vec2 signal_phase;
varying vec3 local;

void vertex() {
	local = VERTEX;
}

void fragment() {
	float t = signal_phase.x;
	float phase = signal_phase.y;
	float radius = length(local.xz);
	float angle = atan(local.z, local.x + .00001);
	float pulse = .5 + .5 * cos(6.283185 * phase);
	if (wave) {
		float d = radius - .64 - phase * .76;
		float ring = exp(-abs(d) * 65.) + .44 * exp(-abs(d + .11) * 86.);
		float ridges = .58 + .42 * sin(7. * angle + 4. * radius);
		float envelope = smoothstep(.61, .79, radius) * (1. - smoothstep(1.04, 1.4, radius));
		ALBEDO = hue * 1.45;
		ALPHA = t * envelope * ridges * (.76 * ring + .17);
	} else if (radius > .55) {
		float inset = abs(local.y) - .038;
		float crest = .027 * sin(14. * angle);
		float edge = max(fwidth(local.y), .002);
		float wire = 1. - smoothstep(.006, .006 + edge, abs(local.y - crest));
		float trim = smoothstep(.012, .017, inset);
		ALBEDO = mix(vec3(.012,.068,.074), vec3(.72,.36,.08), trim);
		ALBEDO += hue * wire * (.28 + 1.6 * t);
		ALPHA = .95;
	} else {
		float y = local.y;
		float facing = max(dot(NORMAL, VIEW), 0.);
		float bands = sin(24. * y + 2. * sin(7. * angle + 4. * y));
		float milk = smoothstep(-.44, .55, y + .14 * bands);
		vec3 opal = mix(hue, vec3(.9,.97,1.), .25 * milk);
		float core = .36 + .57 * facing * facing + .18 * milk;
		float gleam = pow(1. - facing, 3.) + .12 * bands;
		ALBEDO = opal * (core * (.48 + t * (.58 + .18 * pulse)) + .44 * gleam);
		ALPHA = .63 + .33 * t;
	}
}

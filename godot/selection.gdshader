shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;
uniform bool hostile = false;
uniform vec3 friendly : source_color = vec3(.51,.91,.93);

#include "res://footprint.gdshaderinc"

void vertex() {
	VERTEX.y += bend_footprint(MODEL_MATRIX, VERTEX);
}

void fragment() {
	vec2 p = UV * 2.0 - 1.0;
	float r = length(p);
	float aa = max(fwidth(r), 0.001);
	float band = abs(r - .76);
	// Two dark borders keep the ring distinct over basalt, lava and pale sand.
	float line = hostile ? .046 : .040;
	float edge = 1. - smoothstep(line + .034, line + .034 + aa, band);
	float ink = 1. - smoothstep(line - aa * .5, line + aa * .5, band);
	vec3 pigment = hostile ? vec3(1.,.035,.012) : friendly;
	if (hostile) {
		// Four inward notches keep the target identifiable without relying on hue.
		vec2 q = abs(p);
		float tick = min(q.x,q.y) - .78 * (r - .70);
		float cut = max(tick, r - .94);
		edge = max(edge, 1. - smoothstep(.014, .014 + aa, cut));
		float tooth = 1. - smoothstep(-aa, .0, cut);
		pigment = mix(pigment, vec3(1.,.85,.54), tooth);
		ink = max(ink, tooth);
	}
	ALBEDO = mix(vec3(.019,.009,.021), pigment, ink);
	// Suppress bright paving inside a selection only. Feet and bodies
	// depth-test in front of this plane, so their colours stay intact.
	float backing = (1. - smoothstep(.61,.74,r)) * (hostile ? .39 : .28);
	ALPHA = max(edge,backing);
}

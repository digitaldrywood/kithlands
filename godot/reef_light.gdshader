shader_type spatial;
render_mode unshaded, blend_add, cull_disabled, depth_draw_never, fog_disabled, shadows_disabled;

// A bundle of parallel shafts through the canopy. Span the visible diameter
// around a fixed world axis instead of presenting the edge of a fixed plane.
const vec3 SLOPE = vec3(-.38, 1., -.12);
varying flat vec3 centers;
varying flat float phase;
varying flat float alignment;
varying float across;

void vertex() {
	vec3 anchor = MODEL_MATRIX[3].xyz;
	vec3 eye = anchor - CAMERA_POSITION_WORLD;
	vec3 transverse = cross(eye, SLOPE);
	float radius = length(transverse);
	// The end-on view has no stable lateral direction. Fade the last few
	// degrees before the basis flips, including when the camera is inside.
	vec3 span = transverse / max(radius, .001);
	alignment = smoothstep(.06, .31, radius / max(.001, length(eye)));
	phase = anchor.x * .847;
	// Project the three openings in world metres onto the viewing chord.
	// The two outer shafts exchange sides when viewed from behind.
	centers = vec3(dot(span.xz, vec2(-1.38, .53)),
		dot(span.xz, vec2(-.14, -.68)), dot(span.xz, vec2(1.19, .34)));
	across = VERTEX.x;
	VERTEX = SLOPE * VERTEX.y + span * across;
}

void fragment() {
	float depth = -VERTEX.z;
	float camera = smoothstep(2.1, 9.4, depth) * (1. - smoothstep(15., 21., depth));
	float height = smoothstep(.01, .22, UV.y) * (1. - smoothstep(.58, .94, UV.y));
	float edge = 1. - smoothstep(.34, .5, abs(UV.x - .5));
	float drift = sin(TIME * .58 + phase + UV.y * 2.5);
	// Integrate a soft radial density along each chord. The beams spread
	// toward the seabed, losing contrast as their penumbrae overlap.
	float spread = .76 + .51 * UV.y;
	vec3 delta = vec3(across) - centers + vec3(.09, -.12, .07) * drift;
	vec3 r = delta / (vec3(.49, .76, .34) * spread);
	vec3 chord = max(vec3(0.), 1. - r * r);
	vec3 density = chord * sqrt(chord);
	float band = across + phase + .13 * drift;
	// A few thin gaps break up the overlapping crowns near the surface.
	float ripple = sin(9.3 * band + TIME * .17 + 1.2 * sin(4.8 * band));
	float fleck = .76 + (.21 * ripple + .12 * cos(19. * band)) * (1. - .42 * UV.y);
	float light = dot(density, vec3(.78, .93, .64)) / spread;
	ALBEDO = vec3(.43, .93, .92);
	ALPHA = min(1., light) * fleck * edge * height * camera * alignment
		* (OUTPUT_IS_SRGB ? .175 : .139);
}

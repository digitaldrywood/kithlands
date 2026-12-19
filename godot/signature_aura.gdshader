shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;

uniform vec3 remaining;
uniform float phase;
uniform float rise = -1.0;
uniform float size_hint = 1.0;
varying vec2 band;

void vertex() {
	// Keep the open part of the shield facing the viewer, regardless
	// of the bearer's stride. The back and sides retain real depth.
	float a = UV.x * TAU;
	vec3 eye = INV_VIEW_MATRIX[3].xyz - MODEL_MATRIX[3].xyz;
	vec3 front = normalize(vec3(eye.x, 0., eye.z) + vec3(.0001, 0., 0.));
	vec3 right = vec3(front.z, 0., -front.x);
	float y = VERTEX.y + .5;
	float radius = mix(.59, .76, y);
	if (rise >= 0.) {
		radius = mix(.93, .34, y);
	} else if (remaining.z > 0.) radius = .79;
	vec3 offset = (front * cos(a) + right * sin(a)) * radius;
	offset.y = y * 1.42 + .07;
	VERTEX = transpose(mat3(MODEL_MATRIX)) * (offset * size_hint);
	band = vec2(UV.x, y);
}

float ink(float edge, float width) {
	return 1. - smoothstep(-width, width, edge);
}

void fragment() {
	vec2 p = band;
	float aa = clamp(fwidth(p.y) * .66, .004, .07);
	float x = fract(p.x + .5) - .5;
	vec3 color = vec3(0.);
	float opacity = 0.;
	if (rise >= 0.) {
		float path = p.x * 6. + .32 * p.y - phase * .14;
		float lane = abs(fract(path + .5) - .5);
		float step_y = fract(phase * .55 + floor(path + .5) * .618);
		float tip = abs(p.y - step_y) + lane * .54;
		float spark = ink(tip - .063, aa) * smoothstep(.0, .12, step_y);
		float vein = (1. - smoothstep(.0, .13, lane)) * (1. - smoothstep(.04, .87, p.y));
		float root = ink(abs(p.y - .035) - .014, aa);
		float plume = (1. - smoothstep(.0, .36, lane)) * (1. - smoothstep(.0, .63, p.y));
		float fade = 1. - smoothstep(.79, 1., p.y);
		color = mix(vec3(.11,.97,.76), vec3(1.53,1.36,.67), max(spark, root));
		opacity = clamp(spark + .64 * root + .65 * vein + .26 * plume, .0, 1.) * fade * (.64 + .36 * rise);
	} else if (remaining.z > 0.) {
		// Alternating oval and edge-on links between five low forged clasps.
		float tooth = abs(fract(p.x * 5. + .5) - .5);
		float drop = .115 * sin(tooth * PI);
		float row = p.y - .224 + drop;
		vec2 link = vec2(fract(p.x * 20.) - .5, row * 9.);
		float arc = length(link * vec2(.76, 1.07));
		float band_edge = abs(arc - .294) - .107;
		float join = max(.305 - abs(link.x), abs(link.y) - .114);
		float metal = min(band_edge, join);
		float top = .368 - tooth * 1.56;
		float edge = max(max(p.y - top, tooth - .108 + .092 * p.y), .04 - p.y);
		float slot = abs(p.y - .205) + tooth * 1.84 - .071;
		float plate = ink(edge, aa);
		float rim = ink(abs(edge) - .014, aa);
		float glint = clamp(.64 + link.y * 1.32, .0, 1.);
		float heat = .73 + .22 * cos(phase * 3.3 + tooth * 7.);
		vec3 iron = mix(vec3(.033,.07,.12), vec3(.23,.39,.43), tooth * 8.);
		vec3 bronze = mix(vec3(.18,.065,.022), vec3(1.12,.71,.24), glint);
		color = mix(bronze, iron, plate);
		color += vec3(.24,.68,.82) * rim;
		color += vec3(.72,1.46,1.72) * ink(slot, aa) * heat;
		opacity = max(ink(metal, aa * 5.), max(plate, rim)) * smoothstep(0., .34, remaining.z);
	} else {
		if (remaining.y > 0.) {
			// Two rising strokes and bright lozenge-shaped leaders.
			float t = fract(p.x * 2. - phase * .52);
			float line = p.y - .105 - .28 * t * t;
			float streak = abs(line) - .019 * t;
			float echo = abs(line + .066) - .012 * t;
			float tip = abs(t - .9) * .53 + abs(line) - .05;
			float core = ink(min(tip, min(streak, echo)), aa);
			float tail = smoothstep(.02,.66,t) * (1. - smoothstep(.92,1.,t));
			color = mix(vec3(.15,1.12,.95), vec3(1.52,1.32,.59), ink(tip, aa));
			opacity = max(core, .34 * exp(-abs(line)*21.)) * tail * smoothstep(0.,.38,remaining.y);
		}
		if (remaining.x > 0.) {
			// Curved kite escutcheon, double gilt edge and a four-ray sun.
			vec2 q = vec2(x * 3.0, p.y - .64);
			float face = smoothstep(-.04,.04,q.x);
			q.x = abs(q.x);
			float shape = max(q.x + max(-q.y, 0.) * .66 - .174, q.y + q.x * .45 - .213);
			float rim = ink(abs(shape) - .014, aa);
			float fillet = ink(abs(shape + .049) - .006, aa);
			float sun = ink(min(q.x + abs(q.y)*.29, q.x*.35 + abs(q.y)) - .040, aa);
			float glint = .88 + .12 * cos(phase * 3.8);
			vec3 gold = vec3(1.51, .95, .32) * glint;
			vec3 enamel = mix(vec3(.046,.18,.29), vec3(.016,.061,.12),face);
			enamel += vec3(.14,.18,.2) * smoothstep(.035,.18,q.y);
			vec3 shield = mix(enamel,gold,max(rim,fillet*.74));
			shield += sun * vec3(1.35,1.26,.82);
			float cover = max(rim, ink(shape, aa)*.81) * smoothstep(0., .42, remaining.x);
			if (cover > opacity) {
				color = shield;
				opacity = cover;
			}
		}
	}
	ALBEDO = color;
	ALPHA = opacity;
}

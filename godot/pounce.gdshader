shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;

uniform float age;
uniform vec4 shelf;
uniform vec4 bounds;
uniform bool reduced;
uniform bool wolf;
varying vec2 floor_pos;
varying vec2 local;
varying float life;
varying float fleck;

void vertex() {
	float t = reduced ? .43 : age;
	float a = TAU * (UV2.x > .5 ? UV2.y : UV.x);
	vec2 axis = vec2(cos(a), sin(a));
	life = t;
	fleck = fract(37.27 * UV2.y);
	if (UV2.x > .5) {
		float seed = fract(UV2.y * 61.4);
		life = clamp((t - .17 * seed) / (.49 + .32 * fleck), 0., 1.);
		vec2 travel = axis * (.16 + .69 * life) * (.67 + .32 * seed);
		if (wolf) travel.y += .28 * life;
		else travel.y *= .57;
		VERTEX = vec3(travel.x, .073 + 4. * life * (1. - life) * (.12 + .53 * seed * seed), travel.y);
		vec2 p = UV * 2. - 1.;
		float angle = a + (wolf ? 6. : 1.4) * life;
		p *= vec2(.012 + .019 * seed, .038 + .063 * fleck);
		p = mat2(vec2(cos(angle), sin(angle)), vec2(-sin(angle), cos(angle))) * p;
		vec3 offset = mat3(INV_VIEW_MATRIX) * vec3(p, 0.);
		VERTEX += offset / vec3(length(MODEL_MATRIX[0].xyz), 1., length(MODEL_MATRIX[2].xyz));
		if (reduced) VERTEX = vec3(0.);
	} else {
		VERTEX.xz = axis * UV.y;
		float rim = smoothstep(.61, .91, UV.y) * (1. - smoothstep(.91, 1., UV.y));
		VERTEX.y = .061 + (reduced ? 0. : rim * sin(PI * t) * (wolf ? .065 : .33 * abs(axis.x)));
	}
	local = VERTEX.xz;
	floor_pos = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y += clamp(dot(floor_pos, shelf.xy) + shelf.z, 0., shelf.w);
}

void fragment() {
	vec3 dark = wolf ? vec3(.18, .052, .014) : vec3(.086, .053, .21);
	vec3 light = wolf ? vec3(1., .73, .34) : vec3(.72, .84, 1.);
	float fade = 1. - smoothstep(.42, .98, age);
	if (UV2.x > .5) {
		vec2 p = UV * 2. - 1.;
		float cut = abs(p.x + .24 * p.y) + abs(p.y);
		ALBEDO = mix(dark, light, clamp(fleck + .22 * p.x, 0., 1.));
		ALPHA = (1. - smoothstep(.63, 1., cut)) * sin(PI * life) * fade;
	} else {
		float x = abs(local.x);
		float z = local.y;
		float t = life;
		float spread = 1. - pow(1. - t, 4.);
		float r = length(local);
		float edge = .21 + .75 * spread;
		float pulse = r - edge;
		float mist = exp(-47. * pulse * pulse) * (.46 + .28 * cos(8. * r - t * 6.));
		float streak;
		float glint;
		if (wolf) {
			float scratch = local.x + .24 * z - .09 * z * z;
			float lane = clamp(round(scratch / .21), -1., 1.);
			float trail = abs(scratch - lane * .21);
			float tip = .91 - .19 * abs(lane) - .08 * lane;
			float taper = max(0., 1. - pow(abs(z) / tip, 2.));
			taper *= 1. - smoothstep(-.74 + 1.5 * spread, -.46 + 1.5 * spread, z);
			streak = (1. - smoothstep(.008, .068, trail)) * taper;
			glint = (1. - smoothstep(.006, .027, abs(scratch - lane * .21 - .027))) * taper;
		} else {
			float arc = z + .37 - 1.45 * x + .73 * x * x;
			float span = smoothstep(.02, .25, x) * (1. - smoothstep(.69, .97, r));
			float gap = abs(arc - .18 * spread);
			float echo = abs(arc + .08 * spread);
			streak = span * (exp(-68. * gap * gap) + .44 * exp(-85. * echo * echo));
			glint = span * (1. - smoothstep(.006, .044, min(gap, echo)));
		}
		float wave = (1. - smoothstep(.005, .025, abs(pulse))) * (.32 + .34 * sin(UV.x * TAU * 7. + t));
		ALBEDO = mix(dark, light, clamp(.42 * mist + .73 * glint + wave, 0., 1.));
		ALPHA = fade * min(.94, .52 * mist + .85 * streak + .34 * glint + .31 * wave) * (1. - smoothstep(.93, 1., r));
	}
	if (bounds.z > bounds.x && (any(lessThan(floor_pos, bounds.xy)) || any(greaterThan(floor_pos, bounds.zw)))) ALPHA = 0.;
}

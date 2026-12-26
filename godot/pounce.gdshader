shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;

uniform float age;
uniform vec4 shelf;
uniform vec4 bounds;
uniform bool reduced;
uniform bool wolf;
uniform bool resounding;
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
		else if (!resounding) travel.y *= .57;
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
	vec3 light = wolf ? vec3(1.54, .86, .29) : vec3(.83, 1.09, 1.42);
	float fade = 1. - smoothstep(.42, .98, age);
	if (UV2.x > .5) {
		vec2 p = UV * 2. - 1.;
		float cut = abs(p.x + .24 * p.y) + abs(p.y);
		ALBEDO = mix(dark, light, clamp(fleck + .22 * p.x, 0., 1.));
		ALPHA = (1. - smoothstep(.63, 1., cut)) * sin(PI * life) * fade;
	} else if (resounding) {
		float r = length(local);
		float lead = .19 + 1.32 * (1. - (1. - life) * (1. - life));
		float band = clamp(round((lead - r) / .23), 0., 2.);
		float gap = abs(r - lead + .23 * band);
		float aa = clamp(fwidth(r), .004, .03);
		float core = 1. - smoothstep(.013, .024 + aa, gap);
		float glow = exp(-374. * gap * gap);
		float gleam = .5 + .5 * cos(34. * local.x + 16. * local.y - 5. * life);
		ALBEDO = mix(vec3(.54, .18, 1.2), vec3(1.48, 1.14, .72), core * (.69 + .31 * gleam));
		ALPHA = fade * (.55 * glow + .43 * core) * smoothstep(.03, .19, r) * (1. - smoothstep(.93, 1., r));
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
			float scratch = local.x + .17 * z - .19 * z * z;
			float spacing = .29 + .045 * z;
			float lane = clamp(round(scratch / spacing), -1., 1.);
			float trail = scratch - lane * spacing;
			float tip = .94 - .11 * abs(lane) - .045 * lane;
			float taper = max(0., 1. - pow(abs(z) / tip, 4.));
			taper *= 1. - smoothstep(-.72 + 1.56 * spread, -.44 + 1.56 * spread, z);
			float width = .011 + .061 * taper;
			streak = (1. - smoothstep(width, width + .052, abs(trail))) * taper;
			glint = (1. - smoothstep(.009, .045, abs(trail - .45 * width))) * taper;
		} else {
			float arc = z + .37 - 1.45 * x + .73 * x * x;
			float span = smoothstep(.02, .25, x) * (1. - smoothstep(.79, .98, r));
			float gap = abs(arc - .18 * spread);
			float echo = abs(arc + .08 * spread);
			streak = span * (exp(-68. * gap * gap) + .44 * exp(-85. * echo * echo));
			glint = span * (1. - smoothstep(.01, .058, min(gap, echo)));
		}
		float wave = (1. - smoothstep(.006, .036, abs(pulse))) * (.48 + .41 * sin(UV.x * TAU * 7. + t));
		ALBEDO = mix(dark, light, clamp(.42 * mist + glint + wave, 0., 1.));
		ALPHA = fade * min(.94, .63 * mist + .91 * streak + .58 * glint + .54 * wave) * (1. - smoothstep(.93, 1., r));
	}
	if (bounds.z > bounds.x && (any(lessThan(floor_pos, bounds.xy)) || any(greaterThan(floor_pos, bounds.zw)))) ALPHA = 0.;
}

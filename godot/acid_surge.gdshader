shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;

uniform float age;
uniform vec4 shelf;
uniform bool reduced;
varying float life;
varying float crest;
const float FOOT = 4. / 14.;
const vec3 AMBER = vec3(.59, .79, .16);
const vec3 MOSS = vec3(.018, .112, .044);
const vec3 GLINT = vec3(.97, 1.08, .74);

void vertex() {
	float t = reduced ? .42 : age;
	float a = TAU * (UV2.x > .5 ? UV2.y : UV.x);
	crest = .5 + .5 * sin(11. * a + sin(5. * a) + .45 * cos(17. * a));
	float peak = crest * crest * (.65 + .35 * cos(3. * a));
	vec2 outward = vec2(cos(a), sin(a));
	life = t;
	if (UV2.x > .5) {
		float seed = fract(UV2.y * 37.61);
		float roll = fract(UV2.y * 71.39);
		life = clamp((t - .09 - .17 * seed) / (.48 + .24 * roll), 0., 1.);
		VERTEX.xz = outward * mix(.3 + seed * .14, .97 - roll * .19, life);
		VERTEX.y = .12 + 4. * life * (1. - life) * (.23 + .62 * peak + .34 * roll);
		float size = (.014 + .046 * seed * seed) * smoothstep(0., .1, life);
		vec2 p = 2. * UV - 1.;
		p.y *= 1. + .7 * abs(1. - 2. * life);
		vec3 offset = mat3(INV_VIEW_MATRIX) * vec3(p * size, 0.);
		VERTEX += offset / vec3(length(MODEL_MATRIX[0].xyz), 1., length(MODEL_MATRIX[2].xyz));
		if (reduced) VERTEX = vec3(0.);
	} else {
		float h = max(0., (UV.y - FOOT) / (1. - FOOT));
		float spread = 1. - pow(1. - t, 4.);
		float rim = (.26 + .56 * spread) * (.94 + .055 * sin(7. * a + sin(13. * a)) + .029 * sin(3. * a));
		float lift = 4. * t * (1. - t) * (reduced ? .12 : 1.);
		float r = rim * mix(.26, 1., min(1., UV.y / FOOT));
		r += lift * h * (.13 + .07 * crest - .076 * sin(PI * h));
		VERTEX.xz = outward * r;
		VERTEX.y = .073 + lift * h * (.048 + .62 * peak);
	}
	vec2 at = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y += clamp(dot(at, shelf.xy) + shelf.z, 0., shelf.w);
}

void fragment() {
	float fade = 1. - smoothstep(.37, .97, age);
	if (UV2.x > .5) {
		vec2 p = UV * 2. - 1.;
		float radius = length(p);
		float gleam = 1. - smoothstep(.08, .48, length(p - vec2(-.3, .33)));
		ALBEDO = mix(MOSS, AMBER, smoothstep(.1, .94, radius)) + GLINT * gleam;
		ALPHA = fade * (1. - smoothstep(.72, 1., radius)) * (1. - smoothstep(.83, 1., life));
	} else {
		float a = TAU * UV.x;
		float h = (UV.y - FOOT) / (1. - FOOT);
		float ripple = sin(19. * a + 2. * sin(7. * a) + 11. * h - 5. * life);
		float film = .5 + .5 * ripple;
		float beads = .5 + .5 * sin(37. * a + 3. * ripple + 14. * h);
		float rim = smoothstep(.84, 1., h + .032 * ripple);
		float line = h + .052 + .009 * ripple;
		float ring = 1. - smoothstep(.006, .017 + min(.03, fwidth(line)), abs(line));
		float light = .5 + .5 * cos(a - .8 + .8 * ripple);
		float foam = smoothstep(.46, .87, .35 * beads + .35 * film + .3 * crest);
		float opacity = smoothstep(-.36, -.018, h) * (.25 + .26 * film + .22 * crest);
		ALBEDO = mix(MOSS, AMBER, .13 + .35 * crest * film + .31 * ring + .18 * foam);
		ALBEDO += GLINT * (rim * (.21 + .68 * light * beads) + .18 * ring * film + .32 * foam);
		ALPHA = fade * min(.86, opacity + .2 * rim + .27 * ring + .2 * foam);
	}
}

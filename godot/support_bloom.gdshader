shader_type spatial;
render_mode blend_add, unshaded, depth_draw_never, shadows_disabled, cull_disabled, fog_disabled;

uniform float age;
uniform bool guarded;
uniform bool still;
uniform bool subtle;
uniform int school = 0;
varying float strength;
varying float spark;

const int RECOVER = 4;
const int SHELTER = 5;
const int RETORT = 6;
const int BULWARK = 7;
const int CHORUS = 8;
const int WELL = 9;
const int BREACH = 10;
const int ECHO = 11;
const int RIPPLE = 12;
const int NECTAR = 13;

vec3 healing_wave(float t, float u, float side, float spin) {
	float crest = sin(PI * u);
	float lift = smoothstep(0., .92, t);
	float angle = spin;
	float radius;
	float height;
	if (school == RIPPLE) {
		float band = mod(round(spin * 6. / TAU), 2.);
		float rise = smoothstep(.12 * band, .86 + .12 * band, t);
		angle += 2.12 * u + rise * .75;
		radius = .41 + rise * (.61 - .24 * band) + (.094 - .08 * band) * side;
		height = .12 + (.08 + .71 * band) * rise + .065 * crest + side * (.012 + .091 * band);
		height += (.025 + .043 * band) * sin(angle * 3. - 4. * t);
	} else {
		angle += (u - .5) * .78 + .38 * lift;
		float petal = pow(max(0., crest), .75);
		radius = .27 + .59 * petal + .15 * lift + .095 * side * petal;
		height = .16 + .64 * lift + (.26 + .43 * lift) * petal + side * .13 * petal;
	}
	return vec3(radius * cos(angle), height, radius * sin(angle));
}

vec3 talent_path(float t, float u, float side, float spin) {
	float arc = sin(PI * u);
	float lift = smoothstep(.02, .72, t);
	float angle = spin;
	float r = .74;
	float y = .15;
	float width = side * .105 * arc;
	if (school == RECOVER) {
		angle += u * .78 + lift * .56;
		r += .14 * arc - .32 * lift;
		y += u * (1.13 + .37 * lift) + width;
	} else if (school == SHELTER) {
		angle += (u - .5) * .98;
		r += .13 * lift;
		y += .16 + .75 * lift + .47 * arc + width;
	} else if (school == RETORT) {
		angle -= 1.5 * t + u * .95;
		r += width + .17 * smoothstep(.62, 1., u);
		y += .18 + .61 * (1. - u) + width;
	} else if (school == BULWARK) {
		angle += (u - .5) * .89;
		r += .18 * lift;
		y += .21 + .48 * abs(2. * u - 1.) + .41 * lift + side * .12;
	} else if (school == CHORUS) {
		angle += u * 1.76 - t * 1.89;
		r += .23 * arc;
		y += .52 * u + .25 * sin(u * TAU + spin * 3.) + .69 * t + width;
	} else if (school == WELL) {
		angle += .67 * u + side * .095 * arc;
		r = .32 + .7 * u;
		y += arc * (.71 + .45 * lift) + width;
	} else if (school == BREACH) {
		angle += .48 * u + side * .12 * arc;
		r = .37 + (.34 + .52 * lift) * u;
		y += .94 * u * u + width;
	} else if (school == ECHO) {
		float twin = mod(round(spin * 6. / TAU), 2.);
		angle += 2.32 * u + (twin - .5) * 2.1 * t;
		r += .18 * twin;
		y += .24 + .39 * twin + .25 * sin(PI * u + TAU * t) + width;
	}
	return vec3(r * cos(angle), y, r * sin(angle));
}

void vertex() {
	float t = still ? 0.43 : age;
	float u = UV.x;
	float side = 2.0 * UV.y - 1.0;
	float p = UV2.y;
	float spin = TAU * p;
	spark = UV2.x;
	strength = (1.0 - smoothstep(0.54, 1.0, age)) * smoothstep(0.0, 0.09, age);
	vec3 at;
	if (spark > 0.5) {
		// Soft four-point stars briefly cling to the edge, then float free.
		float seed = fract(13.71 * p);
		float s = clamp(t * 1.38 - seed * 0.37, 0.0, 1.0);
		float radius = 0.62 + 0.34 * fract(8.31 * p) + 0.14 * s;
		float angle = spin + s * (guarded ? -0.25 : 1.0);
		at = vec3(radius * cos(angle), 0.16 + s * (1.1 + seed), radius * sin(angle));
		if (school == RIPPLE || school == NECTAR) {
			float reach = .46 + s * (.37 + .25 * seed);
			float y = school == RIPPLE ? .16 + 4. * s * (1. - s) * (.71 + .66 * seed) : 1.86 - s * s * (1.21 + .36 * seed);
			at = vec3(reach * cos(angle), y, reach * sin(angle));
		}
		float size = (school == 2 ? 0.063 + seed * 0.09 : 0.035 + seed * 0.07) * sin(PI * s);
		vec3 offset = vec3(side, (2.0 * u - 1.0) * (school == 2 ? 1.0 : 1.8), 0.0) * size;
		at += transpose(mat3(MODELVIEW_MATRIX)) * offset;
		if (still || subtle) {
			strength = 0.0;
		}
	} else if (school == RIPPLE || school == NECTAR) {
		at = healing_wave(t, u, side, spin);
	} else if (school >= RECOVER) {
		at = talent_path(t, u, side, spin);
	} else if (guarded) {
		// Six tapered facets assemble around the cuirass, leaving the face clear.
		float brace = smoothstep(0.0, 0.26, t);
		float radius = 0.57 + 0.25 * brace + 0.11 * sin(u * PI);
		float angle = spin + (1.0 - brace) * 0.34;
		float spread = smoothstep(0.0, 0.36, u) * (1.0 - smoothstep(0.78, 1.0, u));
		vec2 rim = vec2(cos(angle), sin(angle));
		vec2 panel_edge = rim * radius + vec2(-rim.y, rim.x) * side * (0.03 + 0.38 * spread);
		at = vec3(panel_edge.x, 0.13 + u * (0.68 + 0.71 * brace), panel_edge.y);
	} else if (school == 1) {
		float rise = smoothstep(0.0, 0.48, t);
		float arch = 1.0 - abs(2.0 * u - 1.0);
		float angle = spin + (u - 0.5) * 0.92;
		float radius = 0.67 + rise * 0.15;
		float height = 0.13 + rise * (0.61 + 0.67 * sqrt(arch)) + t * 0.27;
		at = vec3(radius * cos(angle), height + side * 0.155, radius * sin(angle));
	} else if (school == 2) {
		float lane = mod(round(p * 6.0), 2.0);
		float angle = spin + (u + t * 1.85) * (lane == 0.0 ? 1.0 : -1.0) * 1.91;
		float radius = 0.73 + 0.14 * sin(PI * u + t * 4.0);
		float height = 0.08 + (0.85 + lane * 0.9) * t + 0.23 * u;
		at = vec3(radius * cos(angle), height + side * 0.12, radius * sin(angle));
	} else if (school == 3) {
		float open_leaf = smoothstep(0.0, 0.62, t);
		float curl = sin(PI * u);
		float radius = 0.38 + u * open_leaf * 0.59 + 0.22 * curl;
		float angle = spin + u * 0.55 + side * 0.35 * curl;
		float height = 0.08 + u * (0.52 + open_leaf * 1.13) + 0.13 * curl;
		at = vec3(radius * cos(angle), height, radius * sin(angle));
	} else {
		// Stagger the two whorls of three petals. The bright tip reaches the
		// shoulder while the fading tail still marks the recipient's feet.
		float outer = mod(round(p * 6.0), 2.0);
		float climb = clamp(1.72 * t - (1.0 - u) * 0.74 - outer * 0.12, 0.0, 1.0);
		float arc = sin(PI * climb);
		float angle = spin + climb * (2.6 + 0.95 * outer);
		float radius = 0.44 + arc * (0.28 + 0.19 * outer);
		float height = 0.08 + climb * (1.96 - outer * 0.59);
		height += side * 0.14 * sin(PI * u);
		at = vec3(radius * cos(angle), height, radius * sin(angle));
		strength *= 1.0 - 0.29 * outer;
	}
	if (subtle) {
		at.y *= 0.63;
		strength *= 0.42;
	}
	VERTEX = at;
}

void fragment() {
	float x = UV.x;
	float y = abs(2.0 * UV.y - 1.0);
	vec3 color;
	float opacity;
	if (school == RIPPLE || school == NECTAR) {
		vec3 tint = school == RIPPLE ? vec3(.015, .71, .99) : vec3(.99, .53, .026);
		float d = spark > .5 ? length(UV * 2. - 1.) : y;
		float rim = exp(-d * d * 21.);
		color = mix(tint, vec3(.93, 1., .79), rim);
		opacity = .56 * (1. - smoothstep(.12, 1., d)) + rim * .5;
		if (spark < .5) {
			opacity *= smoothstep(0., .1, min(x, 1. - x));
		}
		if (still) opacity *= .72;
	} else if (school >= RECOVER) {
		vec3 hue = school <= SHELTER ? vec3(.035, .91, .48) :
			school <= BULWARK ? vec3(1., .5, .035) :
			school <= WELL ? vec3(.065, .42, 1.) :
			school == BREACH ? vec3(1., .135, .025) : vec3(.57, .085, 1.);
		float d = spark > .5 ? abs(x * 2. - 1.) + y : y;
		float line = exp(-d * d * 31.);
		color = mix(hue, vec3(1., .99, .8), line * .78);
		opacity = (.53 * (1. - smoothstep(.12, 1., d)) + .47 * line);
		if (spark < .5) opacity *= smoothstep(0., .16, min(x, 1. - x));
		if (still) opacity *= .68;
	} else if (spark > 0.5 && school == 2) {
		vec2 center = UV * 2.0 - 1.0;
		float d = length(center);
		float gloss = 1.0 - smoothstep(0.04, 0.38, length(center - vec2(0.27, 0.4)));
		color = mix(vec3(0.03, 0.94, 0.93), vec3(0.89, 1.0, 1.0), gloss);
		opacity = (0.22 + d * 0.67 + gloss) * (1.0 - smoothstep(0.69, 0.99, d));
	} else if (spark > 0.5) {
		float d = abs(2.0 * x - 1.0) + y;
		color = vec3(1.0, 0.92, 0.53);
		opacity = 1.0 - smoothstep(0.13, 0.95, d);
	} else if (guarded) {
		float edge = max(y, abs(2.0 * x - 1.0));
		float rim = smoothstep(0.86, 0.98, edge);
		float bevel = exp(-abs(edge - 0.87) * 12.0);
		float sheen = exp(-abs(x - 0.5 + 0.28 * y) * 20.0);
		color = mix(vec3(0.10, 0.51, 1.0), vec3(1.0, 0.72, 0.22), rim);
		opacity = 0.11 + 0.30 * bevel + 0.47 * rim + 0.24 * sheen;
	} else if (school == 1) {
		float line = 1.0 - smoothstep(0.10, 0.35, y);
		color = mix(vec3(1.0, 0.51, 0.04), vec3(1.0, 1.0, 0.61), line);
		opacity = (0.57 * (1.0 - y) + 0.56 * line) * smoothstep(0.0, 0.15, min(x, 1.0 - x));
	} else if (school == 2) {
		float bead = length(vec2(fract(x * 4.0) * 2.0 - 1.0, y * 1.32));
		color = mix(vec3(0.01, 0.87, 0.74), vec3(0.75, 1.0, 1.0), 1.0 - smoothstep(0.0, 0.62, bead));
		opacity = (0.27 * (1.0 - y) + 0.8 * (1.0 - smoothstep(0.28, 0.85, bead))) * smoothstep(0.0, 0.42, x);
	} else if (school == 3) {
		float vein = 1.0 - smoothstep(0.025, 0.15, y);
		float edge = smoothstep(0.74, 0.98, y);
		color = mix(vec3(0.035, 0.77, 0.06), vec3(0.81, 1.0, 0.24), max(vein, edge * x));
		opacity = (0.28 + vein * 0.61 + edge * 0.41) * smoothstep(0.0, 0.34, x);
	} else {
		float core = exp(-y * y * 22.0);
		float veil = exp(-y * y * 3.0);
		color = mix(vec3(0.025, 1.0, 0.44), vec3(0.91, 1.0, 0.58), core * x);
		opacity = (0.42 * veil + 0.62 * core) * smoothstep(0.0, 0.55, x);
	}
	ALBEDO = color;
	ALPHA = opacity * strength;
}

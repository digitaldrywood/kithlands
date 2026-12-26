shader_type spatial;
render_mode blend_add, unshaded, depth_draw_never, shadows_disabled, cull_disabled, fog_disabled;

const int CHORD = 5;
const int CUT = 6;
const int STONE = 7;
const int DUSK = 8;
const int IRON = 9;
const int CONTACT = 10;
const int ARROW = 11;
const int PRISM = 12;
const int WARD = 13;
const int BREAK_CAST = 14;

uniform float age;
uniform float break_size = 1.;
uniform int style;
uniform bool still;
uniform vec3 contact_color : source_color;
uniform vec3 incoming;
varying float strength;

vec2 strike(float bearing, vec2 layer, float t, float u, float side, float seed, float angle, float burst, inout float intensity) {
	float sign_x = bearing > 0. ? -1. : 1.;
	float strip = round(layer.y * 9.);
	float edge = sin(PI * u);
	float sweep = smoothstep(.0, .46, t);
	vec2 point;
	if (layer.x > .5) {
		float spread = .25 + .62 * seed;
		float travel = style == DUSK ? 1. - smoothstep(.04, .82, t) : burst;
		vec2 axis = vec2(cos(angle), sin(angle));
		point = axis * (.12 + spread * travel + .113 * (u - .5));
		point += vec2(-axis.y, axis.x) * side * .027;
		point.y += style == DUSK ? .08 * sin(t * PI) : t * (.47 - .89 * t);
		intensity *= still ? 0. : smoothstep(.0, .13, t);
	} else if (style == CUT) {
		float x = (u - .5) * 1.52 + .37 * (sweep - .5);
		float trail = strip * .019 * (.2 + edge);
		float taper = strip == 0. ? .034 : .087;
		point = vec2(x, .53 * x - .31 * x * x + .26 * sweep - trail + side * taper * edge);
		intensity *= (strip == 0. ? 1. : .29 - strip * .03) * smoothstep(u * .19, .09 + u * .19, t);
	} else if (style == STONE) {
		float travel = (.3 + .48 * seed) * burst;
		vec2 axis = vec2(cos(angle), sin(angle));
		point = axis * (travel + (.19 + .24 * seed) * (u - .5));
		point += vec2(-axis.y, axis.x) * side * (.036 + .056 * seed) * min(3. * u, 1.5 * (1. - u));
		point.y += t * (.3 - .83 * t);
	} else if (style == DUSK) {
		float orbit = TAU * floor(strip / 3.) / 3. + t * 1.72 + u * 1.98;
		float inset = mod(strip, 3.) * .044;
		float reach = .82 - .54 * smoothstep(.03, .83, t) - inset;
		point = vec2(cos(orbit), sin(orbit)) * (reach + edge * (side * .073 - .12));
		intensity *= .85 - inset * 7.;
	} else {
		float strand = strip < 5. ? 1. : -1.;
		float link = strip < 5. ? strip - 2. : strip - 6.5;
		float theta = TAU * u;
		vec2 axis = vec2(.8, .6 * strand);
		float ring = 1. + side * .28;
		float tilt = mod(strip, 2.) == 0. ? .054 : .094;
		float gap = (1. - sweep) * .25 * strand;
		point = axis * (link * .268 + .16 * cos(theta) * ring);
		point += vec2(-axis.y, axis.x) * (gap + tilt * sin(theta) * ring);
	}
	point.x *= sign_x;
	return point;
}

void vertex() {
	float t = still ? 0.26 : age;
	float u = UV.x;
	float side = 2.0 * UV.y - 1.0;
	float seed = fract(UV2.y * 5.72 + 0.21);
	float angle = TAU * UV2.y + 0.21 * seed;
	float burst = 1.0 - pow(1.0 - t, 4.0);
	float radius = 0.14 + 0.34 * burst + (0.25 + 0.28 * seed) * (u - 0.48);
	float width = 0.13 * sin(PI * u);
	float rise = 0.0;
	strength = 1.0 - smoothstep(0.25, 1.0, age);
	vec2 ray;
	if (style == BREAK_CAST) {
		float shard = round(UV2.y * 9.);
		float split = smoothstep(.14, .83, t);
		if (UV2.x > .5) {
			vec2 axis = vec2(cos(angle), sin(angle));
			ray = axis * (.38 + burst * (.22 + .4 * seed) + .19 * u);
			ray += vec2(-axis.y, axis.x) * side * .038;
			strength *= still ? 0. : 1. - smoothstep(.22, .76, t);
		} else if (shard < 8.) {
			float mid = (shard + .5) * PI * .25 - .84;
			float theta = mid + (u - .5) * (.70 - split * .36) + (seed - .5) * split;
			vec2 axis = vec2(cos(theta), sin(theta));
			float distance_out = .40 + .12 * burst + side * (.025 + .042 * sin(PI * u));
			ray = axis * distance_out + vec2(cos(mid), sin(mid)) * split * (.1 + seed * .35);
			ray.y -= .27 * split * split;
		} else {
			ray = vec2(.65, .76) * (u - .5) * (1.05 + .49 * burst);
			ray += vec2(-.76, .65) * side * .115 * sin(PI * u);
		}
	} else if (style == WARD) {
		float strip = round(UV2.y * 9.);
		float mirror = mod(strip, 2.) * 2. - 1.;
		if (UV2.x > .5) {
			vec2 axis = vec2(cos(angle), sin(angle));
			ray = axis * (.21 + burst * (.28 + seed * .26) + u * .16);
			ray += vec2(-axis.y, axis.x) * side * .038;
			strength *= still ? 0. : 1. - smoothstep(.15, .6, t);
		} else if (strip < 4.) {
			float v = min(1., u * 4. / 3.);
			vec2 rim = vec2(.38 * (1. - pow(1. - v, 3.)), -.46 + .72 * v);
			vec2 normal = normalize(vec2(.72, -1.14 * (1. - v) * (1. - v)));
			if (u >= .75) {
				rim += vec2(-.38, .14) * (u - .75) * 4.;
				normal = vec2(.35, .94);
			}
			ray = rim * (strip < 2. ? 1. : .79) + normal * side * (strip < 2. ? .067 : .032);
			ray.x *= mirror;
		} else {
			float theta = (strip - 4.) * PI * .5;
			vec2 axis = vec2(cos(theta), sin(theta));
			ray = axis * u * .24 + vec2(-axis.y, axis.x) * side * (.08 - .075 * u);
			if (strip == 8.) ray = vec2(side * .03, mix(-.36,.3,u));
		}
		ray *= .78 + .27 * burst;
	} else if (style == PRISM) {
		float facet = floor(UV2.y * 9. + .5);
		float phase = facet * TAU / 9. + .18;
		vec2 axis = vec2(cos(phase), sin(phase));
		float span = (.29 + .16 * seed) * (1. - .42 * t);
		float drift = .09 + (.36 + .32 * seed) * burst;
		float edge = min(u * 3., (1. - u) * 1.5);
		vec2 shard = vec2((u - .42) * span, side * .105 * edge);
		float roll = (.5 - seed) * (1.1 + 4. * t);
		shard = mat2(vec2(cos(roll), sin(roll)), vec2(-sin(roll), cos(roll))) * shard;
		ray = axis * (drift + shard.x) + vec2(-axis.y, axis.x) * shard.y;
		ray.y -= t * t * .42;
		if (UV2.x > .5) {
			ray = vec2(cos(angle), sin(angle)) * (.13 + .85 * burst + .19 * u) + vec2(-sin(angle), cos(angle)) * side * .045;
			strength *= still ? 0. : 1. - smoothstep(.25, .65, t);
		}
	} else if (style == ARROW) {
		vec2 from = (mat3(VIEW_MATRIX) * incoming).xy;
		vec2 axis = length(from) > .001 ? normalize(from) : vec2(0., 1.);
		float strip = round(UV2.y * 9.);
		float wing = mod(strip, 2.) * 2. - 1.;
		float reach = .83 - .16 * burst;
		float bend = still ? 0. : .065 * sin(t * 22.) * (1. - t);
		vec2 shaft = vec2(u * reach, bend * u * u + side * .024);
		if (strip >= 1. && strip <= 2.) {
			shaft = vec2(reach - .23 + .21 * u, bend + wing * (.018 + .075 * u) + side * .048 * sin(PI * u));
		} else if (strip > 2.) {
			float theta = wing * (.54 + floor((strip - 3.) * .5) * .78);
			shaft = vec2(cos(theta), sin(theta)) * (.055 + .28 * burst + .29 * u);
			shaft += vec2(-sin(theta), cos(theta)) * side * .045 * sin(PI * u);
			strength *= 1. - smoothstep(.24, .72, t);
		}
		if (UV2.x > .5) {
			shaft = vec2(cos(angle), sin(angle)) * ((.29 + seed * .48) * burst + .10 * u) + vec2(-sin(angle), cos(angle)) * side * .025;
			strength *= still ? 0. : smoothstep(.03, .21, t);
		}
		ray = axis * shaft.x + vec2(-axis.y, axis.x) * shaft.y;
	} else if (style == CONTACT) {
		vec2 from = (mat3(VIEW_MATRIX) * incoming).xy;
		float bearing = length(from) > .001 ? atan(from.y, from.x) : 1.57;
		vec2 face = vec2(cos(bearing), sin(bearing));
		bool spark = UV2.x > .5;
		float flare = .5 + .5 * cos(TAU * UV2.y);
		float extent = spark ? .13 : .085 + .34 * seed + .06 * flare;
		float reach = spark ? (.23 + seed * .41) * burst : .12 * burst;
		float spread = spark ? 3.1 : 3.85;
		angle = bearing + (UV2.y - .445) * spread + .26 * seed;
		vec2 axis = vec2(cos(angle), sin(angle));
		float taper = (spark ? .026 : .042) * sin(PI * u) * (1. - .8 * u);
		ray = .19 * face + axis * (reach + extent * u) + vec2(-axis.y, axis.x) * side * taper;
		if (spark) {
			ray.y -= .28 * t * t;
			strength *= still ? 0. : smoothstep(.0, .19, t);
		} else {
			strength *= 1. - smoothstep(.16, .81, t);
		}
	} else if (style >= CUT) {
		ray = strike((mat3(VIEW_MATRIX) * incoming).x, UV2, t, u, side, seed, angle, burst, strength);
	} else if (style == CHORD) {
		if (UV2.x > .5) {
			radius = .26 + .68 * burst + .14 * (u - .5);
			width = .045;
			strength *= still ? 0. : smoothstep(.07, .19, t);
		} else {
			float strip = round(UV2.y * 9.);
			float voice = floor(strip / 3.);
			float phase = clamp((t - .056 * voice) * 1.38, 0., 1.);
			float wave = 1. - pow(1. - phase, 3.);
			angle = (mod(strip, 3.) + .5) * TAU / 3. + (u - .5) * 1.86 + .24 * voice;
			radius = .19 + .76 * wave - .137 * voice;
			radius += .028 * sin(u * TAU * 2. + voice + phase * PI);
			radius += side * .074 * sin(PI * u);
			width = 0.;
			strength *= smoothstep(.0, .092, phase);
		}
	} else if (style == 3 || style == 4) {
		// Compact flecks scatter back from the struck side. Keep the
		// camera-relative fall independent of the recipient's facing.
		vec2 from = (mat3(VIEW_MATRIX) * incoming).xy;
		float bearing = length(from) > .001 ? atan(from.y, from.x) : 1.57;
		bool chip = style == 3;
		bool mote = UV2.x > .5;
		angle = bearing + (UV2.y - .46) * (chip ? 3.05 : 5.25) + .55 * seed;
		float reach = (.24 + .41 * seed) * (mote ? 1.35 : .84);
		float lengthwise = mote ? .08 : chip ? .24 : .17;
		radius = .07 + burst * reach + lengthwise * (u - .5);
		width = (mote ? .027 : chip ? .029 : .064) * sin(PI * u);
		if (mote) {
			width = .030;
			strength *= still ? 0. : smoothstep(.03, .16, t);
		}
		rise = .14 * t - (chip ? .35 : .49) * t * t;
		if (!chip) angle += .24 * u;
	} else if (UV2.x > 0.5) {
		// Small cinders travel beyond the tips after the main strike.
		radius = 0.23 + (0.5 + 0.51 * seed) * burst + 0.14 * (u - 0.5);
		rise = t * t * (style == 0 ? 0.59 : -0.24);
		width = 0.042;
		strength *= still ? 0.0 : smoothstep(0.04, 0.25, t);
	} else if (style == 0) {
		// Swept tongues curl up and break away.
		angle += 0.4 * u + 0.18 * sin(5.1 * u + seed + t * 5.0);
		rise = t * (0.28 + 0.25 * seed) + 0.18 * u * u;
	} else if (style == 1) {
		// Faceted splinters with broad roots.
		width = 0.115 * min(u * 4.0, 1.25 * (1.0 - u));
	} else {
		// Paired, curved vanes.
		angle -= u * 0.37;
		width *= 0.78;
	}
	if (style < CUT) {
		vec2 direction = vec2(cos(angle), sin(angle));
		ray = direction * radius + vec2(-direction.y, direction.x) * side * width;
		// Face the camera, staying above the floor and clear of the nameplate.
		ray.y = 0.68 * ray.y + rise;
	}
	float depth = style >= CONTACT ? .84 : .32;
	if (style == BREAK_CAST) {
		ray *= break_size;
		depth = min(1.55, .84 + 1.65 * max(0., break_size - 1.));
	}
	VERTEX = transpose(mat3(MODELVIEW_MATRIX)) * vec3(ray, depth);
}

void fragment() {
	float y = abs(2.0 * UV.y - 1.0);
	float core = exp(-y * y * 13.0);
	vec3 hue = style == 0 ? vec3(1.0, 0.18, 0.015) :
		(style == 1 ? vec3(0.11, 0.57, 1.0) : vec3(0.34, 0.88, 0.12));
	float opacity = 0.44 * exp(-y * y * 3.1) + 0.53 * core;
	if (UV2.x > 0.5) {
		opacity = 1.0 - smoothstep(0.2, 1.0, y + abs(2.0 * UV.x - 1.0));
	} else if (style == 1) {
		opacity = (UV.y > 0.5 ? 0.49 : 0.22) + 0.4 * core;
	} else if (style == 2) {
		opacity *= 0.6 + 0.4 * sin(UV.x * 32.0 - y * 6.0);
	}
	ALBEDO = mix(hue, style == 1 ? vec3(0.7, 1.0, 1.0) : vec3(1.0, 0.84, 0.24), core * 0.77);
	if (style == BREAK_CAST) {
		bool slash = UV2.x > .5 || UV2.y > .85;
		ALBEDO = mix(slash ? vec3(1.1, .42, .04) : vec3(.08, .68, .82), vec3(1.2, 1.18, .94), core);
		if (UV2.x < .5) opacity = 1. - smoothstep(.12, 1., y);
	} else if (style == WARD) {
		vec3 gilding = mix(vec3(1., .35, .045), vec3(1.4, 1.05, .48), core);
		ALBEDO = UV2.y < .2 || UV2.x > .5 ? gilding : mix(vec3(.02, .56, .91), vec3(.55, 1.16, 1.31), core);
		if (UV2.x < .5) opacity = .92 * (1. - smoothstep(.3, 1., y));
	} else if (style == PRISM) {
		ALBEDO = mix(vec3(.01, .82, .72), vec3(.86, 1.13, 1.2), max(core, y * y));
		if (UV2.x < .5) opacity = (UV.y > .5 ? .70 : .24) + .28 * max(core, y * y);
	} else if (style == ARROW) {
		ALBEDO = mix(contact_color, vec3(1.2, 1.16, .83), core * .79);
		if (UV2.x < .5 && UV2.y < .26) opacity = .92 - .38 * y;
	} else if (style == CONTACT) {
		ALBEDO = mix(contact_color, vec3(1.5, 1.22, .83), core * (1. - UV.x));
	} else if (style >= CUT) {
		vec3 metal = style == CUT ? vec3(.95, .36, .055) :
			(style == STONE ? vec3(.99, .48, .1) :
			(style == DUSK ? vec3(.52, .044, .92) : vec3(.17, .62, .95)));
		vec3 glint = style == DUSK ? vec3(1.4, .52, .83) : vec3(1.25, 1.14, .79);
		float sheen = style == IRON ? .32 + .52 * pow(abs(sin(TAU * UV.x + .5)), 6.) : .86;
		if (style == CUT && UV2.y > .05) sheen = .15;
		ALBEDO = mix(metal, glint, core * sheen);
		if (style == STONE && UV2.x < .5) opacity = UV.y > .5 ? .84 : .34;
	} else if (style == CHORD) {
		ALBEDO = mix(vec3(.08, .94, .93), vec3(1.5, 1.24, .49), UV2.x > .5 ? 1. : core * .6);
	} else if (style == 3 || style == 4) {
		ALBEDO = mix(contact_color, vec3(1., .98, .81), core * .58);
		opacity *= style == 3 ? .96 : .82;
	}
	ALPHA = opacity * strength * (still ? 0.64 : 1.0);
}

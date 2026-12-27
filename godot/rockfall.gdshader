shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;

#include "res://rock_seam.gdshaderinc"

uniform float age;
uniform bool reduced;
uniform bool crust;
uniform int volley = 0;
uniform bool lantern;
uniform vec4 shelf;
uniform vec4 bounds;
varying vec2 floor_pos;
varying float life;
varying float ridge;

void vertex() {
	float t = reduced ? .47 : age;
	float a = TAU * (UV2.x > .5 ? UV2.y : UV.x);
	vec2 axis = vec2(cos(a), sin(a));
	ridge = .5 + .5 * sin(a * 13. + 1.7 * sin(5. * a) + .6 * cos(23. * a));
	life = t;
	if (UV2.x > .5) {
		float seed = fract(37.91 * UV2.y);
		float roll = fract(17.37 * UV2.y);
		life = clamp((t - .1 * seed) / (.53 + .4 * roll), 0., 1.);
		float angle = 6. * seed + life * (2. + 5. * roll);
		float c = cos(angle);
		float s = sin(angle);
		vec3 local_chip = VERTEX;
		vec3 chip = VERTEX * (.032 + .116 * seed * seed);
		chip.xy = mat2(vec2(c, s), vec2(-s, c)) * chip.xy;
		chip.xz = mat2(axis, vec2(-axis.y, axis.x)) * chip.xz;
		float distance_out = .045 + .28 * seed + (.28 + .37 * roll) * life;
		if (crust) {
			chip *= vec3(1.35, .68, 1.35);
			distance_out = .26 + .28 * seed + (.16 + .29 * roll) * life;
		}
		if (lantern) {
			chip *= vec3(.37, .92, .37);
			distance_out = .22 + .29 * seed + (.18 + .24 * roll) * life;
		}
		VERTEX = vec3(axis.x * distance_out, .065, axis.y * distance_out);
		VERTEX.y += 4. * life * (1. - life) * (.25 + .73 * roll * roll);
		if (lantern) VERTEX.y += .54 * life * (1. - seed);
		VERTEX += chip / vec3(length(MODEL_MATRIX[0].xyz), 1., length(MODEL_MATRIX[2].xyz));
		if (volley > 0) {
			float depth = .42 + .98 * roll;
			life = clamp(t * 4.1 - .67 * seed, 0., 1.);
			float rise = depth * (1. - life);
			vec3 dart = local_chip * vec3(.026, .52, .026);
			dart.x += (dart.y + rise) * .33;
			float reach = .11 + .76 * sqrt(seed);
			VERTEX = vec3(axis.x * reach, rise + .16, axis.y * reach);
			VERTEX += dart / vec3(length(MODEL_MATRIX[0].xyz), 1., length(MODEL_MATRIX[2].xyz));
			if (volley == 1 && roll < .66) VERTEX = vec3(0.);
		}
		if (reduced) VERTEX = vec3(0.);
	} else {
		float spread = 1. - pow(1. - t, 3.);
		float radius = UV.y * (.26 + .72 * spread) * (.9 + .1 * ridge);
		if (crust) {
			radius = UV.y * (.92 + .06 * ridge);
		}
		VERTEX.xz = axis * radius;
		float plume = smoothstep(.52, .88, UV.y) * (1. - smoothstep(.88, 1., UV.y));
		VERTEX.y = .054 + plume * (reduced ? .01 : (.09 + .28 * ridge) * spread);
		if (crust && !reduced) {
			float lift = clamp((t - .15 * UV.y) * 1.75, 0., 1.);
			VERTEX.y += plume * (.13 + .31 * ridge) * 4. * lift * (1. - lift);
		}
	}
	floor_pos = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y += clamp(dot(floor_pos, shelf.xy) + shelf.z, 0., shelf.w);
}

void fragment() {
	float fade = 1. - smoothstep(.39, .99, age);
	if (UV2.x > .5) {
		vec3 normal = normalize(cross(dFdx(VERTEX), dFdy(VERTEX)));
		float light = clamp(dot(normal, normalize(vec3(-.4, .83, .4))), 0., 1.);
		ALBEDO = mix(vec3(.17, .114, .086), vec3(.96, .75, .52), light);
		if (crust) {
			float glow = (1. - smoothstep(.12, .83, life)) * (.25 + .75 * ridge);
			ALBEDO = vec3(.06, .048, .064) + light * vec3(.3, .21, .16)
				+ glow * vec3(1.9, .41, .025);
		}
		if (lantern) {
			ALBEDO = mix(vec3(2.2, 1.6, .55), vec3(.92, .16, .018), life) * (.75 + .55 * light);
		}
		ALPHA = (1. - smoothstep(.76, 1., life)) * smoothstep(0., .07, life);
		if (volley > 0) {
			ALBEDO = mix(vec3(.083, .22, .41), vec3(.63, 1.12, 1.35), light + .35 * (1. - life));
			ALPHA = fade;
		}
	} else {
		float a = TAU * UV.x;
		float r = UV.y;
		float grit = sin(31. * a + 4. * sin(7. * a) + 36. * r);
		vec2 p = vec2(cos(a), sin(a)) * r;
		if (volley > 0) {
			float burst = abs(r - .78 + .06 * grit);
			float aa = clamp(fwidth(r), .003, .04);
			float lining = 1. - smoothstep(.047, .077 + aa, burst);
			float flash = 1. - smoothstep(.013, .028 + aa, burst);
			ALBEDO = mix(vec3(.018, .035, .084), vec3(.81, 1.19, 1.41), flash);
			ALPHA = fade * (.17 + .80 * lining) * smoothstep(.27, .59, r) * (1. - smoothstep(.89, 1., r));
		} else if (lantern) {
			float t = reduced ? .36 : age;
			float wick = abs(r - .61 + .15 * cos(7. * a) + .018 * grit);
			float edge = clamp(fwidth(wick), .009, .045);
			float core = 1. - smoothstep(.012, .024 + edge, wick);
			float flame = 1. - smoothstep(.03, .23, wick);
			float soot = smoothstep(.19, .5, r) * (1. - smoothstep(.76, .99, r));
			float heat = 1. - smoothstep(.24, .86, t + .12 * ridge);
			ALBEDO = vec3(.14, .035, .028) + heat * (vec3(1.36, .32, .018) * flame + vec3(1.7, 1.38, .56) * core);
			ALPHA = fade * min(.98, .57 * soot + .5 * flame + core);
		} else {
			float seam = rock_seam(p);
			float crack = (1. - smoothstep(.003, .012 + min(.025, fwidth(seam)), seam)) * (1. - smoothstep(.32, .78, r + .09 * grit));
			float cloud = smoothstep(.39, .84, r) * (1. - smoothstep(.83, 1., r));
			float dust = cloud * (.42 + .36 * ridge + .11 * grit);
			ALBEDO = mix(vec3(.13, .074, .037), vec3(.91, .67, .42), .26 + .6 * cloud + .1 * grit);
			ALBEDO = mix(ALBEDO, vec3(.052, .031, .024), crack);
			ALPHA = fade * min(.83, dust + .75 * crack + .28 * (1. - smoothstep(.1, .68, r)));
			if (crust) {
				float t = reduced ? .34 : age;
				float line = abs(r - .77 + .057 * ridge + .014 * grit);
				float joint = min(seam, line);
				float width = clamp(fwidth(joint), .005, .023);
				float hot = 1. - smoothstep(.005, .016 + width, joint);
				float halo = 1. - smoothstep(.01, .11, joint);
				float cooling = 1. - smoothstep(.12, .77, t + .21 * (1. - r));
				float rim = smoothstep(.72, .86, r) * (1. - smoothstep(.86, .94, r));
				vec3 basalt = vec3(.073, .048, .061) * (1. + .3 * grit + 1.6 * ridge * rim);
				ALBEDO = basalt + (.31 + cooling) * (vec3(1., .12, .007) * halo
					+ vec3(1.8, .93, .16) * hot + vec3(.68, .14, .018) * rim);
				ALPHA = fade * smoothstep(.09, .36, r) * (1. - smoothstep(.89, 1., r))
					* min(.96, .61 + .25 * halo + .23 * rim);
			}
		}
	}
	if (bounds.z > bounds.x && (any(lessThan(floor_pos, bounds.xy)) || any(greaterThan(floor_pos, bounds.zw)))) ALPHA = 0.;
}

shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;

uniform float age;
uniform bool reduced;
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
		vec3 chip = VERTEX * (.032 + .116 * seed * seed);
		chip.xy = mat2(vec2(c, s), vec2(-s, c)) * chip.xy;
		chip.xz = mat2(axis, vec2(-axis.y, axis.x)) * chip.xz;
		float distance_out = .045 + .28 * seed + (.28 + .37 * roll) * life;
		VERTEX = vec3(axis.x * distance_out, .065, axis.y * distance_out);
		VERTEX.y += 4. * life * (1. - life) * (.25 + .73 * roll * roll);
		VERTEX += chip / vec3(length(MODEL_MATRIX[0].xyz), 1., length(MODEL_MATRIX[2].xyz));
		if (reduced) VERTEX = vec3(0.);
	} else {
		float spread = 1. - pow(1. - t, 3.);
		float radius = UV.y * (.26 + .72 * spread) * (.9 + .1 * ridge);
		VERTEX.xz = axis * radius;
		float plume = smoothstep(.52, .88, UV.y) * (1. - smoothstep(.88, 1., UV.y));
		VERTEX.y = .054 + plume * (reduced ? .01 : (.09 + .28 * ridge) * spread);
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
		ALPHA = (1. - smoothstep(.76, 1., life)) * smoothstep(0., .07, life);
	} else {
		float a = TAU * UV.x;
		float r = UV.y;
		float grit = sin(31. * a + 4. * sin(7. * a) + 36. * r);
		vec2 p = vec2(cos(a), sin(a)) * r;
		p += .047 * sin(p.yx * 14. + .8 * sin(p * 24.));
		vec2 fold = abs(mat2(vec2(.81, .59), vec2(-.59, .81)) * (p - vec2(.056, -.091)));
		float seam = min(abs(fold.x - .39 * fold.y), abs(fold.y - .16 * fold.x));
		seam = min(seam, abs(p.x * .64 + p.y - .1));
		seam = min(seam, abs(p.x - p.y - .31) * .72);
		float crack = (1. - smoothstep(.003, .012 + min(.025, fwidth(seam)), seam)) * (1. - smoothstep(.32, .78, r + .09 * grit));
		float cloud = smoothstep(.39, .84, r) * (1. - smoothstep(.83, 1., r));
		float dust = cloud * (.42 + .36 * ridge + .11 * grit);
		ALBEDO = mix(vec3(.13, .074, .037), vec3(.91, .67, .42), .26 + .6 * cloud + .1 * grit);
		ALBEDO = mix(ALBEDO, vec3(.052, .031, .024), crack);
		ALPHA = fade * min(.83, dust + .75 * crack + .28 * (1. - smoothstep(.1, .68, r)));
	}
	if (bounds.z > bounds.x && (any(lessThan(floor_pos, bounds.xy)) || any(greaterThan(floor_pos, bounds.zw)))) ALPHA = 0.;
}

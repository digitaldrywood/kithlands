shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;

uniform float age;
uniform bool reduced;
uniform vec4 shelf;
uniform vec4 bounds;
uniform int levy;
varying vec2 floor_pos;
varying float life;
varying float gleam;

void vertex() {
	float t = reduced ? .38 : age;
	life = t;
	gleam = 0.;
	if (UV2.x > .5) {
		float seed = fract(UV2.y * 34.171);
		float spin = fract(UV2.y * 19.708);
		life = clamp((t - .16 * seed) / (.58 + .26 * spin), 0., 1.);
		float a = TAU * UV2.y + (levy == 1 ? 1.55 * life : .08 * spin);
		vec2 axis = vec2(cos(a), sin(a));
		vec2 side = vec2(-axis.y, axis.x);
		float roll = TAU * (seed + life * (1. + spin));
		gleam = abs(cos(roll));
		float r = levy == 1 ? .92 - .78 * life : .47 + .19 * seed + .27 * life;
		float arc = 4. * life * (1. - life);
		float rise = levy == 1 ? life * (1. + spin) : arc * (.3 + spin * (levy == 2 ? 1.32 : .39));
		vec2 card = (UV * 2. - 1.) * (.049 + .048 * seed);
		float span = length(MODEL_MATRIX[0].xyz);
		VERTEX.xz = r * axis + side * card.x / span;
		VERTEX.y = .09 + rise;
		if (levy == 1) {
			VERTEX.xz -= axis * card.y * 2. / span;
			VERTEX.y += card.y * 2.;
		} else {
			VERTEX.xz += axis * sin(roll) * card.y / span;
			VERTEX.y += card.y * cos(roll);
		}
		if (reduced) VERTEX = vec3(0.);
	} else {
		float a = TAU * UV.x;
		VERTEX.xz = vec2(cos(a), sin(a)) * UV.y;
		VERTEX.y = .054;
		if (levy == 0 && !reduced) VERTEX.y += .24 * (1. - smoothstep(0., .16, t));
	}
	floor_pos = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y += clamp(dot(floor_pos, shelf.xy) + shelf.z, 0., shelf.w);
}

float stroke(float d, float width) {
	return 1. - smoothstep(width, width + .009, abs(d));
}

void fragment() {
	float t = reduced ? .38 : age;
	vec3 glow = levy == 1 ? vec3(.17, .93, 1.) : vec3(1., .73, .21);
	vec3 base = levy == 1 ? vec3(.02, .21, .31) : vec3(.42, .145, .024);
	float fade = 1. - smoothstep(.42, 1., age);
	if (UV2.x > .5) {
		vec2 p = UV * 2. - 1.;
		float d = length(p);
		float edge = smoothstep(.56, .74, d);
		float hole = smoothstep(.16, .32, max(abs(p.x), abs(p.y)));
		float disc = hole * (1. - smoothstep(.79, 1., d));
		if (levy == 1) disc = 1. - smoothstep(.1, .83, abs(p.x) + abs(p.y));
		ALBEDO = mix(base, glow, .46 + .52 * gleam) + vec3(.42, .34, .18) * edge * gleam;
		ALPHA = disc * smoothstep(0., .09, life) * (1. - smoothstep(.7, 1., life)) * fade;
	} else {
		float a = UV.x * TAU;
		float r = UV.y;
		float rim = stroke(r - .94, .009) + stroke(r - .86, .006);
		float ticks = smoothstep(.73, .91, cos(48. * a)) * stroke(r - .9, .022);
		float mark;
		if (levy == 0) {
			vec2 p = abs(vec2(cos(a), sin(a))) * r;
			float seal = max(p.x, p.y) + .28 * min(p.x, p.y);
			mark = stroke(seal - .57, .019) + stroke(seal - .46, .007);
			mark += stroke(max(p.x, p.y) - .21, .023);
		} else if (levy == 1) {
			float spiral = .5 + .5 * cos(8. * a + 9. * r + 9. * t);
			mark = pow(spiral, 9.) * smoothstep(.07, .21, r) * (1. - smoothstep(.58, .86, r));
			mark += stroke(r - (.84 - .69 * t), .022);
		} else {
			vec2 link = vec2(fract(UV.x * 12.) - .5, (r - .64) * 4.6);
			float chain = length(vec2(max(abs(link.x) - .17, 0.), link.y));
			mark = 1. - smoothstep(.04, .086, abs(chain - .28));
			mark += stroke(r - .34, .014) * smoothstep(-.4, .1, cos(a * 12.));
		}
		float line = min(1., mark + rim + ticks);
		float sheen = pow(.5 + .5 * cos(3. * a - 4. * t), 4.);
		ALBEDO = mix(base, glow, line) + vec3(.42, .35, .25) * sheen * line;
		ALPHA = fade * min(.94, .13 * (1. - smoothstep(.76, .98, r)) + .83 * line);
	}
	if (bounds.z > bounds.x && (any(lessThan(floor_pos, bounds.xy)) || any(greaterThan(floor_pos, bounds.zw)))) ALPHA = 0.;
}

shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;

uniform float age;
uniform vec4 shelf;
uniform bool reduced;
uniform int current;
varying float crest;
varying float visibility_factor;
varying vec3 pos;

void vertex() {
	float t = reduced ? .38 : age;
	float lift = 4. * t * (1. - t);
	visibility_factor = 1.;
	if (UV2.x > .5) {
		float n = UV2.y;
		float seed = fract(n * 33.618);
		float life = clamp((t - seed * .15) * 1.23, 0., 1.);
		float arc = 4. * life * (1. - life);
		float a = TAU * n + .14 * seed;
		float r = .64 + .32 * life;
		float height = arc * (.52 + .85 * seed);
		if (current == 1) {
			r = .94 - .48 * life;
			a += life * .88;
			height = life * (.9 + .97 * seed);
		} else if (current == 2) {
			a -= 1.45 * life;
			r = .93 - .44 * life;
		}
		vec2 axis = vec2(cos(a), sin(a));
		float roll = 6. * seed + 4. * life;
		vec2 paper = mat2(vec2(cos(roll),sin(roll)),vec2(-sin(roll),cos(roll))) * (UV - .5);
		vec2 side = vec2(-axis.y, axis.x);
		float size = current == 1 ? .056 : .024;
		VERTEX.xz = axis * r + size * paper.x * side;
		VERTEX.y = height + paper.y * size * 4. + .09;
		crest = seed;
		visibility_factor = reduced || current == 3 ? 0. : smoothstep(.02,.27,arc);
	} else {
		float a = UV.x * TAU;
		float v = UV.y;
		float h = smoothstep(.44, 1., v);
		float swirl = .5 + .5 * cos(7. * a + 1.5 * sin(4. * a));
		float r = mix(.35, .95, min(1., v * 1.47));
		float rise = 0.;
		if (current == 0) {
			r *= .62 + .38 * smoothstep(0., .36, t);
			r += .035 * sin(13. * a + 3. * v) - .08 * h * h;
			rise = h * (.5 + .78 * swirl) * (.78 + .22 * cos(21. * a));
			a += .19 * h + .15 * t;
		} else if (current == 1) {
			r = .39 + v * .54 + .04 * sin(8. * a);
			rise = (.32 + .41 * swirl) * h;
			a += .6 * v + .92 * t;
		} else if (current == 2) {
			float curl = pow(.5 + .5 * cos(5. * a), 3.);
			r = .31 + .66 * v;
			rise = (.14 + curl * 1.09) * sin(v * 2.84);
			a -= 1.7 * t + 1.54 * (1. - v);
		} else {
			r = .34 + .62 * v;
			rise = .12 * sin(11. * v - 4. * t);
		}
		crest = rise;
		VERTEX.xz = r * vec2(cos(a), sin(a));
		VERTEX.y = max(.0, rise) * lift * (reduced ? .18 : 1.) + .084;
	}
	vec2 floor_pos = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y += clamp(dot(floor_pos, shelf.xy) + shelf.z, 0., shelf.w);
	pos = VERTEX;
}

void fragment() {
	float t = reduced ? .38 : age;
	float a = UV.x * TAU;
	float v = UV.y;
	vec3 deep = vec3(.007,.043,.103);
	vec3 surf = vec3(.025,.51,.71);
	vec3 glint = vec3(.7,1.53,1.8);
	if (current == 1) {
		deep = vec3(.071,.021,.105);
		surf = vec3(.41,.137,.47);
		glint = vec3(1.86,1.26,.41);
	} else if (current == 2) {
		surf = vec3(.035,.65,.54);
		glint = vec3(.59,1.68,1.39);
	}
	vec3 ink;
	float opacity;
	if (UV2.x > .5) {
		float d = length(UV - .5);
		if (current == 1) {
			float glyph = step(.24, UV.x) * step(UV.x,.84) * step(.36, fract(v * 4.));
			ink = mix(glint, deep, glyph * .71);
			opacity = .88;
		} else {
			ink = mix(surf, glint, crest);
			opacity = 1. - smoothstep(.19, .52, d);
		}
	} else {
		float flow = v + .028 * sin(15. * a + 4. * v - 3. * t);
		float d = abs(fract(3. * flow - 1.6 * t) - .5);
		float foam = smoothstep(.68,1., v + .1 * sin(26. * a + 7. * v));
		if (current == 1) {
			d = abs(abs(fract(12. * UV.x) - .5) - .38 * (1. - v));
			foam = .67 * smoothstep(.68, 1., v);
		} else if (current == 2) {
			d = abs(fract(5. * UV.x + .09 * sin(9. * v + 4. * t)) - .5);
			foam = min(1., crest * 1.15);
		} else if (current == 3) {
			d = abs(fract(2. * v - t) - .5);
			foam = .34 * smoothstep(.65, 1., v);
		}
		float line = 1. - smoothstep(.017, .046 + min(.13, fwidth(d)), d);
		vec3 n = normalize(cross(dFdx(pos), dFdy(pos)));
		float light = abs(dot(n, normalize(vec3(.53, .48, -.72))));
		float ripple = .48 + .22 * sin(22. * flow + 4. * a) + .3 * light;
		ink = mix(deep, surf, ripple * .69) + glint * (line * .69 + foam * light);
		opacity = smoothstep(0., .25, v) * (.48 + .32 * foam + .19 * line);
	}
	ALBEDO = ink;
	ALPHA = visibility_factor * opacity * (1. - smoothstep(.42, 1., age)) * (reduced ? .7 : 1.);
}

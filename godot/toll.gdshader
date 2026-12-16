shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;

uniform float age;
uniform int peal;
uniform bool reduced;
uniform vec4 shelf;
uniform vec4 bounds = vec4(0.);
varying vec2 floor_pos;
varying vec3 surface_pos;
varying float strength;

void vertex() {
	float t = reduced ? .38 : age;
	float seed = UV2.y;
	float v = UV.y;
	vec2 radial = normalize(VERTEX.xz);
	vec2 across = vec2(-radial.y, radial.x);
	strength = 1.;
	float lift = 0.;
	if (UV2.x < .5) {
		float pulse = smoothstep(0., .24, t) * (1. - smoothstep(.48, 1., t));
		float rim = .6 + .4 * smoothstep(0., .21, t);
		float gap = 0.;
		float h = .38 + .12 * cos(24. * atan(radial.y, radial.x));
		if (peal == 1) {
			gap = .16 + .45 * t;
			h = .24 + seed * .91;
			rim -= .12 * seed * pulse;
			h *= 1. + .54 * (UV.x - .5) * sign(seed - .5);
		} else if (peal == 2) {
			float crown = pow(abs(cos(4. * atan(radial.y, radial.x))), 6.);
			h = .32 + .99 * crown;
			gap = .065;
			rim += .07 * sin(15. * t) * v;
		}
		VERTEX.xz *= rim;
		VERTEX.xz -= across * (UV.x - .5) * gap * .22;
		lift = v * h * pulse;
	} else if (UV2.x < 1.5) {
		float flight = clamp((t - .14 * seed) * 1.22, 0., 1.);
		float arc = 4. * flight * (1. - flight);
		float size = peal == 1 ? .085 : .04;
		float spin = seed * 18. + flight * 9.;
		float angle = seed * 104.09;
		vec2 axis = vec2(cos(angle), sin(angle));
		vec2 tangent = vec2(-axis.y, axis.x);
		vec2 facet = mat2(vec2(cos(spin), sin(spin)), vec2(-sin(spin), cos(spin))) * (UV - .5);
		VERTEX.xz = axis * (.58 + .37 * flight) + tangent * (size * facet.x + .1 * arc);
		lift = arc * (.4 + .73 * seed) + facet.y * size * 3.;
		strength = reduced ? 0. : smoothstep(.0, .2, arc);
	}
	floor_pos = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y = clamp(dot(floor_pos, shelf.xy) + shelf.z, 0., shelf.w) + .075 + lift * (reduced ? .24 : 1.);
	surface_pos = VERTEX;
}

void fragment() {
	float t = reduced ? .38 : age;
	vec3 rim = vec3(1.74, 1.09, .34);
	vec3 deep = vec3(.045, .091, .092);
	vec3 metal = vec3(.59, .27, .054);
	if (peal == 1) {
		rim = vec3(.84, 1.62, 1.95);
		metal = vec3(.085, .48, .55);
	} else if (peal == 2) {
		rim = vec3(2.1, .77, .22);
		metal = vec3(.63, .075, .036);
		deep = vec3(.11, .017, .06);
	}
	vec3 ink;
	float opacity;
	if (UV2.x > 1.5) {
		float ring = UV.y - .82 * t;
		float dist = abs(fract(ring * (peal == 2 ? 4. : 2.) + .5) - .5);
		float ripple = 1. - smoothstep(.018, .048 + min(.18, fwidth(dist)), dist);
		float spoke = pow(abs(cos(UV.x * TAU * 12.)), 16.);
		float bed = smoothstep(0., .3, UV.y) * (1. - smoothstep(.91, 1., UV.y));
		ink = mix(deep, rim, ripple * .84 + spoke * .15);
		opacity = (.22 + .56 * ripple + .24 * spoke) * bed;
	} else if (UV2.x > .5) {
		ink = mix(metal, rim, UV.y);
		opacity = 1. - smoothstep(.25, .49, abs(UV.x - .5) + .58 * UV.y);
	} else {
		vec3 n = normalize(cross(dFdx(surface_pos), dFdy(surface_pos)));
		float glint = pow(abs(dot(n, normalize(vec3(.61, .34, -.72)))), 7.);
		float trim = abs(abs(UV.y - .47) - .36);
		float bevel = 1. - smoothstep(.014, .045 + fwidth(trim), trim);
		float diamond = abs(abs(UV.x - .5) + abs(UV.y - .46) - .23);
		float etching = 1. - smoothstep(.015, .04 + fwidth(diamond), diamond);
		float grain = .12 * sin(56. * UV.y + 2. * cos(UV.x * 13.));
		ink = mix(deep, metal, .24 + grain + .55 * UV.y);
		ink += rim * (.78 * bevel + .52 * etching + glint * .62);
		opacity = .82 + .16 * bevel;
	}
	float room = bounds.z > bounds.x ? float(all(greaterThanEqual(floor_pos, bounds.xy)) && all(lessThanEqual(floor_pos, bounds.zw))) : 1.;
	ALBEDO = ink;
	ALPHA = opacity * strength * room * (1. - smoothstep(.43, 1., age)) * (reduced ? .72 : 1.);
}

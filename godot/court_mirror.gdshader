shader_type spatial;
render_mode unshaded, cull_disabled, shadows_disabled;

uniform float hour;
uniform float sunlight;
varying flat float side;
varying vec3 axis;

void vertex() {
	side = UV2.x;
	axis = normalize(mat3(MODELVIEW_MATRIX) * vec3(0., 0., side));
}

float band(float dist, float half_width, float pixel) {
	return 1. - smoothstep(half_width, half_width + pixel, abs(dist));
}

void fragment() {
	vec2 p = UV;
	float r = length(p);
	float pixel = max(fwidth(r), .002);
	float angle = atan(p.y, p.x + .00001);
	vec3 n = normalize(axis + mat3(VIEW_MATRIX) * mat3(MODEL_MATRIX) * vec3(p * .24, 0.));
	vec3 ray = mat3(INV_VIEW_MATRIX) * reflect(-VIEW, n);
	vec3 metal = mix(vec3(.36,.18,.072), vec3(1.,.76,.36), .5 + .5*cos(angle * 3. + ray.x * 7.));
	vec3 color;
	if (side < 0.) {
		vec2 moon = vec2(p.x, -p.y);
		float lunar = (1. - smoothstep(.27, .27 + pixel, r)) * smoothstep(.237, .237 + pixel, length(moon - vec2(.115, .058)));
		float rays = band(r - .36 - .29 * pow(abs(cos(angle * 4.)), 9.), .014, pixel);
		float stars = band(r - .53, .012, pixel) * smoothstep(.96, 1., sin(angle * 8.));
		color = mix(vec3(.012,.025,.055), vec3(.08,.17,.25), .5 + .5*sin(ray.x * 10. + r));
		color = mix(color, metal, max(lunar, max(rays, stars)));
	} else {
		vec2 q = p - vec2(hour * .34, .28 - abs(hour) * .19) + .13 * ray.xy;
		float d = length(q);
		float ridge = -.29 + .12 * sin(ray.x * 14.) - .09 * abs(sin(ray.x * 45. + hour));
		float sky = smoothstep(ridge, ridge + pixel, p.y + .17 * ray.y);
		vec3 dusk = mix(vec3(1.,.43,.16), vec3(.095,.26,.64), smoothstep(-.18, .93, p.y + .17 * ray.y));
		color = mix(vec3(.041,.12,.2) + .12 * (1. + ray.x), dusk, sky);
		float spikes = pow(abs(cos(atan(q.y, q.x + .00001) * 6.)), 12.);
		float sun = 1. - smoothstep(.14, .14 + pixel, d);
		color += vec3(1.,.72,.32) * (sun * 3. + 1.3 * exp2(-7. * d) + spikes * exp2(-5. * d));
		color *= .18 + sunlight * .91;
	}
	float engraving = max(band(r - .94, .008, pixel), band(r - .812, .006, pixel));
	float teeth = smoothstep(.89, 1., cos(angle * 48.)) * band(r - .88, .027, pixel);
	color = mix(color, metal, max(engraving, teeth));
	ALBEDO = OUTPUT_IS_SRGB ? sqrt(max(color, vec3(0.))) : color;
}

shader_type spatial;
render_mode cull_disabled;

uniform bool coals = false;
varying vec2 column;
varying float height;
varying float flame;

void vertex() {
	column = VERTEX.xz;
	height = VERTEX.y;
	flame = step(.97, COLOR.r);
	if (coals && flame > .5) VERTEX.y = 1.67 + (height - 1.72) * .15;
}

void fragment() {
	float tip = smoothstep(1.53, 2.43, height);
	float facing = abs(dot(NORMAL, VIEW));
	float facet = .65 + .35 * facing;
	vec3 fire = mix(vec3(1.48, .89, .32), vec3(1.17, .14, .01), tip) * facet;
	if (coals) fire = mix(vec3(.23,.012,.002), vec3(1.64,.29,.012), tip) * facet;
	float gilt = smoothstep(.25, .72, COLOR.r);
	float seam = min(abs(height - .10), min(abs(height - 1.14), abs(height - 1.58)));
	float width = max(.004, fwidth(height) * .6);
	float ring = 1. - smoothstep(.025 - width, .025 + width, seam);
	vec3 metal = mix(COLOR.rgb, vec3(.81, .42, .11), ring);
	if (coals && height < 1.18) {
		float angle = atan(column.y, column.x + .00001);
		float reed = .5 + .5 * cos(angle * 24.);
		float shaft = smoothstep(.14, .26, height) * (1. - smoothstep(.97, 1.08, height));
		float collar = min(abs(height - .19), abs(height - 1.035));
		float edge = 1. - smoothstep(.012 - width, .012 + width, collar);
		float inlay = abs(height - .96) + abs(sin(angle * 4.)) * .13;
		float band = 1. - smoothstep(.009 - width, .009 + width, abs(inlay - .107));
		metal *= 1. + shaft * (.77 * reed - .32);
		metal = mix(metal, vec3(.59,.284,.091), max(edge, band) * .91);
	}
	ALBEDO = metal * mix(.88, .12, flame);
	ROUGHNESS = mix(.51, .33, gilt);
	METALLIC = .67 * (1. - flame);
	float edge = (1. - facing) * (1. - facing);
	vec3 reflected = metal * (.24 + .30 * smoothstep(1.1, 1.9, height) + .38 * edge);
	reflected += vec3(.018, .25, .27) * (1. - smoothstep(0., .69, height)) * (.46 + edge);
	reflected += vec3(.16, .047, .008) * smoothstep(.74, 1.8, height) * (.5 + edge);
	EMISSION = mix(reflected, fire, flame);
}

shader_type spatial;
render_mode cull_disabled;

varying float height;
varying float flame;

void vertex() {
	height = VERTEX.y;
	flame = step(.97, COLOR.r);
}

void fragment() {
	float tip = smoothstep(1.53, 2.43, height);
	float facing = abs(dot(NORMAL, VIEW));
	float facet = .65 + .35 * facing;
	vec3 fire = mix(vec3(1.48, .89, .32), vec3(1.17, .14, .01), tip) * facet;
	float gilt = smoothstep(.25, .72, COLOR.r);
	float seam = min(abs(height - .10), min(abs(height - 1.14), abs(height - 1.58)));
	float width = max(.004, fwidth(height) * .6);
	float ring = 1. - smoothstep(.025 - width, .025 + width, seam);
	vec3 metal = mix(COLOR.rgb, vec3(.81, .42, .11), ring);
	ALBEDO = metal * mix(.88, .12, flame);
	ROUGHNESS = mix(.51, .33, gilt);
	METALLIC = .67 * (1. - flame);
	float edge = (1. - facing) * (1. - facing);
	vec3 reflected = metal * (.24 + .30 * smoothstep(1.1, 1.9, height) + .38 * edge);
	reflected += vec3(.018, .25, .27) * (1. - smoothstep(0., .69, height)) * (.46 + edge);
	reflected += vec3(.16, .047, .008) * smoothstep(.74, 1.8, height) * (.5 + edge);
	EMISSION = mix(reflected, fire, flame);
}

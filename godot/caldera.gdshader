shader_type spatial;
render_mode cull_disabled;

uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
uniform sampler2D geology : repeat_enable, filter_linear_mipmap_anisotropic;
uniform sampler2D cleft : repeat_enable, filter_linear_mipmap_anisotropic;
varying vec2 river;

void vertex() {
	river = (MODEL_MATRIX * vec4(VERTEX, 1.0)).xz;
	float depth = smoothstep(.0, .36, -.244 - UV.y);
	VERTEX.y += depth * (.034 * sin(dot(river, vec2(.42, 1.5)) - TIME * 1.2)
		+ .019 * cos(river.x * 2.4 + TIME * .85));
}

void fragment() {
	// A slow skin moving over a faster current. Broad lateral eddies bend
	// both the slab boundaries and the glowing ropes exposed at the tears.
	float depth = smoothstep(.0, .41, -.244 - UV.y);
	vec2 axis = mat2(vec2(.94, -.342), vec2(.342, .94)) * river;
	vec2 skin = axis - vec2(.018, .117) * TIME;
	vec2 warp = vec2(
		texture(grain, skin * .025 + vec2(.0, .0012) * TIME).r,
		texture(grain, skin.yx * .033 + vec2(.0021, .41)).r
	) - .5;
	vec2 p = skin + warp * vec2(1.46, .61);
	vec4 plate = texture(geology, p * vec2(.093, .052));
	vec4 detail = texture(cleft, p * vec2(.49, .31));
	float current = texture(grain, (p - vec2(.0, .123) * TIME) * vec2(.106, .031)).r;
	float pool = .64 * current + .36 * (.5 + warp.x);
	float fold = texture(geology, p.yx * vec2(.09, .137) - vec2(.026, .0) * TIME).b;
	float conduit = pool + .17 * (depth - .78) + .055 * (fold - .5);
	float crack = plate.r * .48 + (.63 - plate.g) * .33;
	float heat = smoothstep(.467, .798, conduit + crack);
	float skin_mask = 1. - smoothstep(.05, .46, heat);
	// Charred violet glass, dull iron-red rims, orange channels and a few
	// nearly white incandescent cores. Keep the banks darker than midstream.
	vec3 rock = mix(vec3(.014,.009,.018), vec3(.083,.058,.081),
		smoothstep(.49,.87,plate.g)) * detail.b;
	ALBEDO = rock * skin_mask;
	float charge = heat * (.83 + .17 * fold);
	vec3 fire = vec3(1.34, .057, .006) * smoothstep(.0, .61, charge);
	fire += vec3(1.12, .52, .038) * smoothstep(.45, .96, charge);
	fire += vec3(.42, .26, .155) * smoothstep(.9, 1., charge);
	EMISSION = fire + vec3(.096,.007,.002) * depth;
	if(OUTPUT_IS_SRGB){
		EMISSION += vec3(.63,.43,.38)*max(sqrt(EMISSION)-EMISSION,vec3(0.));
	}
	ROUGHNESS = mix(.34, detail.a, skin_mask);
	vec2 slope = (detail.rg - .5) * (.18 + .64 * skin_mask);
	NORMAL = normalize(NORMAL + mat3(VIEW_MATRIX) * vec3(slope.x, .0, slope.y));
}

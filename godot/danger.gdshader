shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never;
uniform float charge = 0.;
uniform vec4 shelf = vec4(0.);
void vertex() {
	vec2 world = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y += clamp(dot(world, shelf.xy) + shelf.z, 0., shelf.w);
}
void fragment() {
	float d = length(UV * 2.0 - 1.0);
	float aa = clamp(fwidth(d), .004, .035);
	float edge = smoothstep(.90 - aa, .935 + aa, d);
	float rim = smoothstep(.94 - aa, .966 + aa, d);
	float wave = 1.0 - smoothstep(.012, .024 + aa, abs(d - charge * .94));
	float rising = 1.0 - smoothstep(charge * .94 - aa, charge * .94 + aa, d);
	vec3 fill = mix(vec3(.72, .009, .031), vec3(.99, .058, .014), rising);
	// A dark keyline keeps the outer edge distinct on snow and hot lava.
	vec3 ink = mix(fill, vec3(.085, .008, .023), edge);
	ALBEDO = mix(ink, vec3(1.0, .68, .26), max(rim, wave * .9));
	ALPHA = (1.0 - smoothstep(.99 - aa, 1., d)) *
		max(.17 + rising * .16 + charge * .06, max(.89 * edge, .71 * wave));
}

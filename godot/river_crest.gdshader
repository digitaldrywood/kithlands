shader_type spatial;
render_mode cull_disabled;

varying float foam;

void vertex() {
	float distance_out = abs(VERTEX.x);
	float wave = distance_out * 13.0 + VERTEX.z * 4.0 - TIME * 6.4;
	float spread = smoothstep(0.04, 0.78, distance_out);
	VERTEX.y += spread * (0.062 * sin(wave) + 0.025 * sin(wave * 1.7));
	VERTEX.z += spread * 0.042 * cos(wave);
	foam = smoothstep(0.4, 1.0, sin(wave)) * spread;
}

void fragment() {
	vec3 water = mix(vec3(0.006, 0.16, 0.21), vec3(0.04, 0.51, 0.55), COLOR.r);
	vec3 froth = vec3(0.59, 0.92, 0.93);
	ALBEDO = mix(water, froth, max(foam, smoothstep(0.72, 0.96, COLOR.r)));
	ROUGHNESS = 0.29;
	EMISSION = ALBEDO * 0.18;
}

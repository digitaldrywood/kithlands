shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never;

// A pair of small fish rise beneath intermittent surface ripples.
float fry(vec2 p, float phase) {
	p.y += sin(phase * 9.0 - p.x * 23.0) * 0.014;
	float body = 1.0 - smoothstep(0.94, 1.0, length(p / vec2(0.088, 0.03)));
	float tail = step(-0.13, p.x) * step(p.x, -0.061) * step(abs(p.y), (-p.x - 0.061) * 0.62);
	return max(body, tail);
}
void fragment() {
	vec2 p = UV - 0.5;
	float t = TIME + MODEL_MATRIX[3].z;
	float phase = fract(t * 0.48);
	float r = length(p + 0.005 * sin(47.0 * p.yx + t * 3.0));
	float ring = (1.0 - smoothstep(0.002, 0.012, abs(r - 0.38 * phase))) * (1.0 - phase);
	float fish = 0.0;
	for (int i = 0; i < 3; i++) {
		float a = t * 0.9 + float(i) * 2.1;
		vec2 q = mat2(vec2(cos(a), sin(a)), vec2(-sin(a), cos(a))) * p;
		fish += fry(q - vec2(0.0, 0.17 + 0.047 * sin(t * 2.0 + a)), a);
	}
	ALBEDO = mix(vec3(0.57, 0.98, 1.0), vec3(0.22, 0.71, 0.73), fish);
	ALPHA = clamp(ring + fish * (0.68 + 0.15 * sin(t * 5.0)), 0.0, 1.0);
}

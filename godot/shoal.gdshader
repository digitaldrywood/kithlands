shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never;

float wake(vec2 p, float age) {
	float radius = length(p * vec2(1.0, 0.94));
	float crest = radius - age * 0.32;
	float line = max(0.007, fwidth(radius));
	float rim = 1.0 - smoothstep(0.0, line * 1.65, abs(crest));
	float echo = 1.0 - smoothstep(0.0, line * 1.3, abs(crest + 0.057));
	float arc = 0.76 + 0.24 * sin(43.0 * p.x + age * 4.0 + p.y * 18.0);
	return (rim + 0.55 * echo) * arc * smoothstep(0.0, 0.12, age) * (1.0 - smoothstep(0.48, 1.0, age));
}

void fragment() {
	vec2 p = UV - 0.5;
	float t = TIME + MODEL_MATRIX[3].z;
	p += 0.005 * sin(47.0 * p.yx + t * 3.0);
	float rise = fract(t * 0.42);
	float foam = wake(p - vec2(0.06, -0.04), rise);
	foam += wake(p + vec2(0.09, 0.06), fract(rise + 0.48));
	float far_bank = smoothstep(14.0, 23.0, length(VERTEX));
	float fish = 0.0;
	float flash = 0.0;
	for (int i = 0; i < 3; i++) {
		float phase = float(i) * 2.094;
		float a = t * 1.12 + phase + 0.28 * sin(t + phase);
		vec2 axes = vec2(0.19, 0.22) + 0.04 * sin(phase + t * 0.63);
		vec2 d = p - axes * vec2(cos(a), sin(a));
		vec2 heading = normalize(axes * vec2(-sin(a), cos(a)));
		vec2 q = vec2(dot(d, heading), dot(d, vec2(-heading.y, heading.x)));
		q.y += sin(phase + t * 12.0 + q.x * 29.0) * (0.004 + 0.016 * smoothstep(0.0, 0.11, -q.x));
		float width = 0.023 + 0.009 * sin(phase + t * 1.9) + 0.011 * far_bank;
		float body = 1.0 - smoothstep(0.80, 1.12, length(q / vec2(0.102, width)));
		float fin = smoothstep(0.075, 0.09, -q.x) * (1.0 - smoothstep(0.126, 0.14, -q.x));
		fin *= 1.0 - smoothstep(0.0, 0.01, abs(q.y) - (-q.x - 0.075) * 0.48);
		float glint = smoothstep(0.16, 0.96, sin(a * 2.0 + 0.7));
		flash += body * glint * (1.0 - smoothstep(0.0, 0.022, abs(q.y + 0.009)));
		fish = max(fish, max(body, fin));
	}
	vec3 flank = mix(vec3(0.012, 0.052, 0.058), vec3(0.92, 0.84, 0.52), flash);
	flank += vec3(1.1, 1.0, 0.7) * flash * far_bank;
	foam *= 1.0 + 0.85 * far_bank;
	ALBEDO = mix(flank, vec3(0.76, 0.99, 1.0), clamp(foam, 0.0, 1.0));
	ALPHA = clamp(foam + fish * 0.82, 0.0, 1.0);
}

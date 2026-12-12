shader_type spatial;
render_mode blend_add, unshaded, depth_draw_never, shadows_disabled, cull_disabled, fog_disabled;

uniform float age;
uniform int style;
uniform bool still;
varying float strength;

void vertex() {
	float t = still ? 0.26 : age;
	float u = UV.x;
	float side = 2.0 * UV.y - 1.0;
	float seed = fract(UV2.y * 5.72 + 0.21);
	float angle = TAU * UV2.y + 0.21 * seed;
	float burst = 1.0 - pow(1.0 - t, 4.0);
	float radius = 0.14 + 0.34 * burst + (0.25 + 0.28 * seed) * (u - 0.48);
	float width = 0.13 * sin(PI * u);
	float rise = 0.0;
	strength = 1.0 - smoothstep(0.25, 1.0, age);
	if (UV2.x > 0.5) {
		// Small cinders travel beyond the tips after the main strike.
		radius = 0.23 + (0.5 + 0.51 * seed) * burst + 0.14 * (u - 0.5);
		rise = t * t * (style == 0 ? 0.59 : -0.24);
		width = 0.042;
		strength *= still ? 0.0 : smoothstep(0.04, 0.25, t);
	} else if (style == 0) {
		// Swept tongues curl up and break away.
		angle += 0.4 * u + 0.18 * sin(5.1 * u + seed + t * 5.0);
		rise = t * (0.28 + 0.25 * seed) + 0.18 * u * u;
	} else if (style == 1) {
		// Faceted splinters with broad roots.
		width = 0.115 * min(u * 4.0, 1.25 * (1.0 - u));
	} else {
		// Paired, curved vanes.
		angle -= u * 0.37;
		width *= 0.78;
	}
	vec2 direction = vec2(cos(angle), sin(angle));
	vec2 ray = direction * radius + vec2(-direction.y, direction.x) * side * width;
	// Face the camera, staying above the floor and clear of the nameplate.
	ray.y = 0.68 * ray.y + rise;
	VERTEX = transpose(mat3(MODELVIEW_MATRIX)) * vec3(ray, 0.32);
}

void fragment() {
	float y = abs(2.0 * UV.y - 1.0);
	float core = exp(-y * y * 13.0);
	vec3 hue = style == 0 ? vec3(1.0, 0.18, 0.015) :
		(style == 1 ? vec3(0.11, 0.57, 1.0) : vec3(0.34, 0.88, 0.12));
	float opacity = 0.44 * exp(-y * y * 3.1) + 0.53 * core;
	if (UV2.x > 0.5) {
		opacity = 1.0 - smoothstep(0.2, 1.0, y + abs(2.0 * UV.x - 1.0));
	} else if (style == 1) {
		opacity = (UV.y > 0.5 ? 0.49 : 0.22) + 0.4 * core;
	} else if (style == 2) {
		opacity *= 0.6 + 0.4 * sin(UV.x * 32.0 - y * 6.0);
	}
	ALBEDO = mix(hue, style == 1 ? vec3(0.7, 1.0, 1.0) : vec3(1.0, 0.84, 0.24), core * 0.77);
	ALPHA = opacity * strength * (still ? 0.64 : 1.0);
}

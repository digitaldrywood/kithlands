shader_type spatial;
render_mode blend_add, unshaded, depth_draw_never, shadows_disabled, cull_disabled, fog_disabled;

uniform float age;
uniform bool guarded;
uniform bool still;
uniform bool subtle;
uniform int school = 0;
varying float strength;
varying float spark;

void vertex() {
	float t = still ? 0.43 : age;
	float u = UV.x;
	float side = 2.0 * UV.y - 1.0;
	float p = UV2.y;
	float spin = TAU * p;
	spark = UV2.x;
	strength = (1.0 - smoothstep(0.54, 1.0, age)) * smoothstep(0.0, 0.09, age);
	vec3 at;
	if (spark > 0.5) {
		// Soft four-point stars briefly cling to the edge, then float free.
		float seed = fract(13.71 * p);
		float s = clamp(t * 1.38 - seed * 0.37, 0.0, 1.0);
		float radius = 0.62 + 0.34 * fract(8.31 * p) + 0.14 * s;
		float angle = spin + s * (guarded ? -0.25 : 1.0);
		at = vec3(radius * cos(angle), 0.16 + s * (1.1 + seed), radius * sin(angle));
		float size = (school == 2 ? 0.063 + seed * 0.09 : 0.035 + seed * 0.07) * sin(PI * s);
		vec3 offset = vec3(side, (2.0 * u - 1.0) * (school == 2 ? 1.0 : 1.8), 0.0) * size;
		at += transpose(mat3(MODELVIEW_MATRIX)) * offset;
		if (still || subtle) {
			strength = 0.0;
		}
	} else if (guarded) {
		// Six tapered facets assemble around the cuirass, leaving the face clear.
		float brace = smoothstep(0.0, 0.26, t);
		float radius = 0.57 + 0.25 * brace + 0.11 * sin(u * PI);
		float angle = spin + (1.0 - brace) * 0.34;
		float spread = smoothstep(0.0, 0.36, u) * (1.0 - smoothstep(0.78, 1.0, u));
		vec2 rim = vec2(cos(angle), sin(angle));
		vec2 panel_edge = rim * radius + vec2(-rim.y, rim.x) * side * (0.03 + 0.38 * spread);
		at = vec3(panel_edge.x, 0.13 + u * (0.68 + 0.71 * brace), panel_edge.y);
	} else if (school == 1) {
		float rise = smoothstep(0.0, 0.48, t);
		float arch = 1.0 - abs(2.0 * u - 1.0);
		float angle = spin + (u - 0.5) * 0.92;
		float radius = 0.67 + rise * 0.15;
		float height = 0.13 + rise * (0.61 + 0.67 * sqrt(arch)) + t * 0.27;
		at = vec3(radius * cos(angle), height + side * 0.155, radius * sin(angle));
	} else if (school == 2) {
		float lane = mod(round(p * 6.0), 2.0);
		float angle = spin + (u + t * 1.85) * (lane == 0.0 ? 1.0 : -1.0) * 1.91;
		float radius = 0.73 + 0.14 * sin(PI * u + t * 4.0);
		float height = 0.08 + (0.85 + lane * 0.9) * t + 0.23 * u;
		at = vec3(radius * cos(angle), height + side * 0.12, radius * sin(angle));
	} else if (school == 3) {
		float open_leaf = smoothstep(0.0, 0.62, t);
		float curl = sin(PI * u);
		float radius = 0.38 + u * open_leaf * 0.59 + 0.22 * curl;
		float angle = spin + u * 0.55 + side * 0.35 * curl;
		float height = 0.08 + u * (0.52 + open_leaf * 1.13) + 0.13 * curl;
		at = vec3(radius * cos(angle), height, radius * sin(angle));
	} else {
		// Stagger the two whorls of three petals. The bright tip reaches the
		// shoulder while the fading tail still marks the recipient's feet.
		float outer = mod(round(p * 6.0), 2.0);
		float climb = clamp(1.72 * t - (1.0 - u) * 0.74 - outer * 0.12, 0.0, 1.0);
		float arc = sin(PI * climb);
		float angle = spin + climb * (2.6 + 0.95 * outer);
		float radius = 0.44 + arc * (0.28 + 0.19 * outer);
		float height = 0.08 + climb * (1.96 - outer * 0.59);
		height += side * 0.14 * sin(PI * u);
		at = vec3(radius * cos(angle), height, radius * sin(angle));
		strength *= 1.0 - 0.29 * outer;
	}
	if (subtle) {
		at.y *= 0.63;
		strength *= 0.42;
	}
	VERTEX = at;
}

void fragment() {
	float x = UV.x;
	float y = abs(2.0 * UV.y - 1.0);
	vec3 color;
	float opacity;
	if (spark > 0.5 && school == 2) {
		vec2 center = UV * 2.0 - 1.0;
		float d = length(center);
		float gloss = 1.0 - smoothstep(0.04, 0.38, length(center - vec2(0.27, 0.4)));
		color = mix(vec3(0.03, 0.94, 0.93), vec3(0.89, 1.0, 1.0), gloss);
		opacity = (0.22 + d * 0.67 + gloss) * (1.0 - smoothstep(0.69, 0.99, d));
	} else if (spark > 0.5) {
		float d = abs(2.0 * x - 1.0) + y;
		color = vec3(1.0, 0.92, 0.53);
		opacity = 1.0 - smoothstep(0.13, 0.95, d);
	} else if (guarded) {
		float edge = max(y, abs(2.0 * x - 1.0));
		float rim = smoothstep(0.86, 0.98, edge);
		float bevel = exp(-abs(edge - 0.87) * 12.0);
		float sheen = exp(-abs(x - 0.5 + 0.28 * y) * 20.0);
		color = mix(vec3(0.10, 0.51, 1.0), vec3(1.0, 0.72, 0.22), rim);
		opacity = 0.11 + 0.30 * bevel + 0.47 * rim + 0.24 * sheen;
	} else if (school == 1) {
		float line = 1.0 - smoothstep(0.10, 0.35, y);
		color = mix(vec3(1.0, 0.51, 0.04), vec3(1.0, 1.0, 0.61), line);
		opacity = (0.57 * (1.0 - y) + 0.56 * line) * smoothstep(0.0, 0.15, min(x, 1.0 - x));
	} else if (school == 2) {
		float bead = length(vec2(fract(x * 4.0) * 2.0 - 1.0, y * 1.32));
		color = mix(vec3(0.01, 0.87, 0.74), vec3(0.75, 1.0, 1.0), 1.0 - smoothstep(0.0, 0.62, bead));
		opacity = (0.27 * (1.0 - y) + 0.8 * (1.0 - smoothstep(0.28, 0.85, bead))) * smoothstep(0.0, 0.42, x);
	} else if (school == 3) {
		float vein = 1.0 - smoothstep(0.025, 0.15, y);
		float edge = smoothstep(0.74, 0.98, y);
		color = mix(vec3(0.035, 0.77, 0.06), vec3(0.81, 1.0, 0.24), max(vein, edge * x));
		opacity = (0.28 + vein * 0.61 + edge * 0.41) * smoothstep(0.0, 0.34, x);
	} else {
		float core = exp(-y * y * 22.0);
		float veil = exp(-y * y * 3.0);
		color = mix(vec3(0.025, 1.0, 0.44), vec3(0.91, 1.0, 0.58), core * x);
		opacity = (0.42 * veil + 0.62 * core) * smoothstep(0.0, 0.55, x);
	}
	ALBEDO = color;
	ALPHA = opacity * strength;
}

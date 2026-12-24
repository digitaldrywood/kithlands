shader_type spatial;
render_mode unshaded, blend_mix, depth_draw_never;

// Each endpoint stores its projected position, clearance and contact width.
uniform vec4 heel_l;
uniform vec4 toe_l;
uniform vec4 heel_r;
uniform vec4 toe_r;
uniform vec2 body_radius = vec2(0.675, 0.84);
uniform float presence = 1.0;
uniform float standing = 0.0;
uniform float lift = 0.0;
varying vec2 ground;

#include "res://footprint.gdshaderinc"

void vertex() {
	VERTEX.y += bend_footprint(MODEL_MATRIX, VERTEX);
	ground = VERTEX.xz;
}

float contact(vec4 start, vec4 end) {
	vec2 axis = end.xy - start.xy;
	float t = clamp(dot(ground - start.xy, axis) / max(dot(axis, axis), 0.00001), 0.0, 1.0);
	vec4 at = mix(start, end, t);
	float gap = max(at.z, 0.0);
	float radius = max(at.w, 0.01) + 0.48 * gap;
	float d = distance(ground, at.xy) / radius;
	float core = 1.0 - smoothstep(0.42, 1.26, d);
	float soft = 1.0 - smoothstep(0.0, 2.1, d);
	return (0.48 * core + 0.42 * soft) * (1.0 - smoothstep(0.0, 0.29, gap));
}

void fragment() {
	float height = smoothstep(0.0, 1.0, lift);
	float r = length(ground / body_radius) / (1.0 + 0.34 * height);
	float body = mix(0.76, 0.46, standing) * (1.0 - smoothstep(0.04, 0.96, r));
	body *= 1.0 - 0.64 * height;
	float feet = max(contact(heel_l, toe_l), contact(heel_r, toe_r));
	float edge = max(abs(UV.x - 0.5), abs(UV.y - 0.5));
	ALBEDO = OUTPUT_IS_SRGB ? 0.74 * vec3(0.1121, 0.0861, 0.1680) : vec3(0.012, 0.008, 0.024);
	ALPHA = presence * (body + (1.0 - body) * standing * feet * (1.0 - smoothstep(0.44, 0.5, edge)));
}

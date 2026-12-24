shader_type spatial;
render_mode unshaded, blend_mix, depth_draw_never;

// One plane per creature. The newt leaves two zero-width entries.
uniform vec4 feet[6];
uniform float support = 0.0;
uniform float size_factor = 1.0;
uniform vec2 extent = vec2(0.675, 0.84);
uniform float strength = 1.0;
uniform vec4 wings[2];
uniform vec2 chest;
uniform vec2 tail;
varying vec2 ground;

#include "res://footprint.gdshaderinc"

void vertex() {
	VERTEX.y += bend_footprint(MODEL_MATRIX, VERTEX);
	ground = VERTEX.xz;
}

float print_at(vec4 mark) {
	float lift = max(mark.z, 0.0);
	vec2 offset = ground - mark.xy;
	float radius = max(mark.w + lift * 0.42, 0.001);
	float d = length(offset * vec2(1.0, 0.83)) / radius;
	float weight = 1.0 - smoothstep(0.012, 0.112, lift / size_factor);
	return weight * (0.52 * (1.0 - smoothstep(0.12, 1.08, d))
		+ 0.38 * (1.0 - smoothstep(0.0, 1.95, d)));
}

void fragment() {
	vec2 p = (ground - chest * support) / mix(1.0, size_factor, support);
	float body = length(p / mix(vec2(0.675, 0.84), extent, support));
	float shade = 0.76 * (1.0 - smoothstep(0.04, 0.96, body));
	float pads = 0.0;
	for (int i = 0; i < 6; i++) {
		if (feet[i].w > 0.0) {
			pads = max(pads, print_at(feet[i]));
		}
	}
	for (int i = 0; i < 2; i++) {
		if (wings[i].w > 0.0) {
			vec2 delta = (ground - wings[i].xy) / size_factor;
			float d = length(delta / wings[i].zw);
			pads = max(pads, 0.52 * (1.0 - smoothstep(0.0, 1.0, d)));
		}
	}
	// The tail narrows from the haunch to the last moving joint.
	vec2 axis = (tail - chest) / size_factor;
	float t = clamp(dot(p, axis) / max(dot(axis, axis), 0.001), 0.0, 1.0);
	float trail = length(p - t * axis) / mix(0.36, 0.125, t);
	float keel = 0.5 * (1.0 - smoothstep(0.0, 1.0, trail));
	float edge = max(abs(UV.x - 0.5), abs(UV.y - 0.5));
	float detail = max(keel, pads);
	ALBEDO = OUTPUT_IS_SRGB ? 0.74 * vec3(0.1121, 0.0861, 0.1680) : vec3(0.012, 0.008, 0.024);
	ALPHA = (shade + (1.0 - shade) * support * detail)
		* mix(1.0, strength, support) * (1.0 - smoothstep(0.43, 0.5, edge));
}

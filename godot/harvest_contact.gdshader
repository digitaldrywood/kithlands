shader_type spatial;
render_mode unshaded, blend_mix, depth_draw_never, world_vertex_coords;

// Each homeland grade consists of two shelves joined by a ramp.
uniform vec4 shelf;
uniform sampler2D footprint : filter_linear_mipmap, repeat_disable;

void vertex() {
	VERTEX.y = clamp(dot(VERTEX.xz, shelf.xy) + shelf.z, 0.0, shelf.w) + 0.006;
}

void fragment() {
	ALBEDO = OUTPUT_IS_SRGB ? 0.74 * vec3(0.0932, 0.0785, 0.1334) : vec3(0.009, 0.007, 0.016);
	ALPHA = texture(footprint, UV).r;
}

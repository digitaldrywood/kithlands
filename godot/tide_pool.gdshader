shader_type spatial;
render_mode unshaded, blend_add, depth_draw_never, world_vertex_coords, fog_disabled;
uniform vec4 shelf;
uniform float brightness;

void vertex() {
	VERTEX.y = clamp(dot(VERTEX.xz, shelf.xy) + shelf.z, 0., shelf.w) + .012;
}

void fragment() {
	vec2 p = (UV - .5) * 2.;
	float r = length(p);
	float light = 1. - smoothstep(.07, 1., r);
	float angle = atan(p.y, p.x + .0001);
	float ribs = smoothstep(.84, 1., cos(5. * angle + .38));
	float shade = smoothstep(.22, .42, r) * (1. - smoothstep(.04, .18, abs(p.y)));
	float rim = smoothstep(.01, .36, r);
	ALBEDO = vec3(1., .43, .082);
	ALPHA = brightness * light * (.10 + .19 * rim) * (1. - .73 * shade) * (1. - .34 * ribs * rim);
}

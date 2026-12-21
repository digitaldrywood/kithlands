shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;

uniform vec4 shelf = vec4(0.);
uniform vec3 first_ring;
varying vec2 floor_pos;

void vertex() {
	float angle = UV.x * TAU;
	VERTEX.xz = vec2(cos(angle), sin(angle)) * mix(.79, 1., UV.y);
	floor_pos = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y = clamp(dot(floor_pos, shelf.xy) + shelf.z, 0., shelf.w);
}

void fragment() {
	float gap = distance(floor_pos, first_ring.xy) - first_ring.z;
	float outside = smoothstep(.0, .085, gap);
	vec2 p = vec2(fract(UV.x * 16.) - .5, UV.y - .62);
	float aa = clamp(fwidth(UV.y), .018, .16);
	float bar = max((abs(p.x) - .31) * 1.65, abs(p.y) - .135);
	float tip = abs(abs(p.x) - .5) * 2.9 + abs(p.y + .18) - .235;
	float shape = min(bar, tip);
	float core = 1. - smoothstep(-aa, aa, shape);
	float outline = 1. - smoothstep(.105 - aa, .105 + aa, shape);
	ALBEDO = mix(vec3(.055, .012, .009), vec3(1., .55, .11), core);
	ALPHA = outside * outline * .93;
}

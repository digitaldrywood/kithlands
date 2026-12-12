shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never;
uniform vec4 shelf = vec4(0.);
void vertex() {
	vec2 world = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y += clamp(dot(world, shelf.xy) + shelf.z, 0., shelf.w);
}
void fragment() {
	float d=length(UV*2.0-1.0);
	float pulse=fract(TIME*1.6);
	float edge=smoothstep(.91,.98,d);
	float wave=1.0-smoothstep(.0,.06,abs(d-pulse));
	ALBEDO=mix(vec3(.97,.015,.004),vec3(1.,.52,.12),edge+wave*.25);
	ALPHA=(1.0-smoothstep(.98,1.,d))*(.24+.58*edge+.23*wave);
}

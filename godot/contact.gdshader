shader_type spatial;
render_mode unshaded, blend_mix, depth_draw_never;
void fragment(){
	float r = length(UV-0.5)*2.0;
	ALBEDO = OUTPUT_IS_SRGB ? 0.74 * vec3(0.1121, 0.0861, 0.1680) : vec3(0.012,0.008,0.024);
	ALPHA = 0.76*(1.0-smoothstep(0.04,0.96,r));
}

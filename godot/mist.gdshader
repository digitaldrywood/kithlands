shader_type spatial;
render_mode unshaded, blend_mix, depth_draw_never, cull_disabled;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
void vertex(){
	MODELVIEW_MATRIX=VIEW_MATRIX*mat4(INV_VIEW_MATRIX[0],INV_VIEW_MATRIX[1],INV_VIEW_MATRIX[2],MODEL_MATRIX[3]);
}
void fragment(){
	vec2 drift = UV*vec2(0.68,0.13)-TIME*vec2(0.029,0.008);
	float wisps = texture(grain,drift).r * texture(grain,0.66*drift+TIME*0.012).r;
	ALBEDO = vec3(0.48,0.61,0.82);
	ALPHA = 0.54*wisps*(1.0-smoothstep(0.05,0.5,length(UV-0.5)));
}

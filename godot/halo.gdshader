shader_type spatial;
render_mode unshaded, blend_add, depth_draw_never, cull_disabled;
#include "res://sightline.gdshaderinc"
void vertex(){
	MODELVIEW_MATRIX=VIEW_MATRIX*mat4(INV_VIEW_MATRIX[0],INV_VIEW_MATRIX[1],INV_VIEW_MATRIX[2],MODEL_MATRIX[3]);
}
void fragment(){
	float cover = view_coverage(MODEL_MATRIX[3].xyz,CAMERA_POSITION_WORLD,PROJECTION_MATRIX,vec2(1.44,6.25));
	float r = length(UV-0.5)*2.0;
	ALBEDO = vec3(1.0,0.44,0.12);
	ALPHA = (1.0-cover)*pow(max(0.0,1.0-r),3.6)*(0.82+0.025*sin(TIME*8.0));
}

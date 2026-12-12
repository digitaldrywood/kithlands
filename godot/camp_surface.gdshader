shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
uniform vec4 paint : source_color;
uniform vec3 glow : source_color;
uniform bool dyed;
uniform float rough;
uniform float metal;
varying vec3 world;
void vertex(){
	world=(MODEL_MATRIX*vec4(VERTEX,1.)).xyz;
}
void fragment(){
	if(cuts_view(world,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	if(dot(NORMAL,VIEW)<0.) NORMAL=-NORMAL;
	ALBEDO=paint.rgb*(dyed?COLOR.rgb:vec3(1.));
	EMISSION=glow;
	ROUGHNESS=rough;
	METALLIC=metal;
}

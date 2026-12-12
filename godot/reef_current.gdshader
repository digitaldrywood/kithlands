shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"

varying vec3 position;
varying vec3 pigment;
void vertex(){
	float clock=TIME*.39 + INSTANCE_CUSTOM.r*6.28318;
	float phase=clock + INSTANCE_CUSTOM.g*.78;
	float size=length(MODEL_MATRIX[0].xyz);
	float bend=TIME*(5.6+INSTANCE_CUSTOM.a*2.2)+INSTANCE_CUSTOM.b*9.;
	float tail=1.-smoothstep(-.46,.17,VERTEX.x);
	VERTEX.z+=sin(bend+VERTEX.x*6.)*tail*tail*.137;
	VERTEX.y+=.035*tail*cos(bend+VERTEX.x*6.);
	vec2 tangent=normalize(vec2(-3.1*sin(phase),1.54*cos(phase)));
	mat2 turn=mat2(tangent,vec2(-tangent.y,tangent.x));
	VERTEX.xz=turn*VERTEX.xz+vec2(3.1*cos(phase),1.54*sin(phase))/size;
	VERTEX.y+=.23*cos(phase*2.+INSTANCE_CUSTOM.g*1.1)/size;
	NORMAL.xz=turn*NORMAL.xz;
	position=(MODEL_MATRIX*vec4(VERTEX,1.)).xyz;
	pigment=COLOR.rgb;
	if(INSTANCE_CUSTOM.b>.69&&pigment.b>pigment.r){
		pigment=pigment.bgr*vec3(1.29,.67,.64);
	}
}
void fragment(){
	if(cuts_view(position,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	if(dot(NORMAL,VIEW)<0.) NORMAL=-NORMAL;
	ALBEDO=pigment;
	METALLIC=.19;
	ROUGHNESS=.31;
	EMISSION=pigment*.31;
}

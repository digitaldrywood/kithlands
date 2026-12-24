shader_type spatial;
render_mode unshaded;
#include "res://sightline.gdshaderinc"
uniform float mill_cut = 0.;
varying vec3 world;
void vertex(){world=(MODEL_MATRIX*vec4(VERTEX,1.0)).xyz;}
void fragment(){
	if(mill_cut>0. && PROJECTION_MATRIX[3][3]<.5 && world.z< -1.48 && world.x>1.12 && world.y>mix(6.5,.55,mill_cut)) discard;
	if(cuts_combat_view(world,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	float center = 1.0-smoothstep(0.02,0.54,abs(world.y-1.52));
	float flame = 0.04*sin(8.0*TIME+world.x*3.5+world.y);
	ALBEDO = mix(vec3(0.93,0.25,0.024),vec3(1.0,0.88,0.43),center+flame);
	ALBEDO *= mix(vec3(1.), COLOR.rgb, 0.55) * (world.y>2.4 ? 0.68:1.0);
}

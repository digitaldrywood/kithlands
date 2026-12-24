shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
uniform bool molten = false;
uniform bool icy = false;
varying vec3 world;
void vertex() {
	// The lip throws the sheet forward. The bottom spreads into a shallow fan.
	float t = UV.y;
	VERTEX.x *= .78 + .22*t + .27*smoothstep(.83,1.,t);
	VERTEX.z += sqrt(t) * 1.58 + .44*smoothstep(.87,1.,t);
	VERTEX.z += .046*sin(VERTEX.x*18.+TIME*1.56+t*3.1);
	world=(MODEL_MATRIX*vec4(VERTEX,1.)).xyz;
}
void fragment() {
	if(cuts_combat_view(world,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	float rate=TIME*(molten?.34:1.21);
	vec2 flow=vec2(UV.x*1.34,sqrt(UV.y)*.69-rate);
	float coarse=texture(grain,flow*.57).r;
	float fine=texture(grain,flow*vec2(4.2,1.9)+.03*coarse).r;
	float curtain=coarse*.73+fine*.27;
	float edge=abs(UV.x-.5)*2.;
	if(edge>.89+.31*(coarse-.32)) discard;
	float spray=smoothstep(.73,1.,UV.y+.23*(fine-.41));
	float strands=smoothstep(.25,.71,curtain);
	if(molten) {
		ALBEDO=vec3(.21,.03,.005)*(1.-strands);
		EMISSION=mix(vec3(.42,.018,.001),vec3(1.84,.66,.052),strands);
		EMISSION+=vec3(.55,.24,.01)*spray;
		ROUGHNESS=.68;
	} else {
		vec3 tone=icy ? vec3(.12,.31,.56) : vec3(.018,.29,.25);
		ALBEDO=mix(tone,vec3(.7,.96,1.),strands*.59+spray*.33);
		EMISSION=ALBEDO*(.13+.29*spray);
		ROUGHNESS=.23+.51*spray;
	}
}

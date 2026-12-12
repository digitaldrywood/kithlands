shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
uniform sampler2D oak : repeat_enable, filter_linear_mipmap_anisotropic;
uniform sampler2D moraine : repeat_enable, filter_linear_mipmap_anisotropic;
uniform float wet;
uniform bool timber;
uniform bool foliage;
varying vec3 local;
varying vec3 world;
varying vec3 face;
void vertex(){
	local = VERTEX;
	world = (MODEL_MATRIX*vec4(VERTEX,1.0)).xyz;
	face = NORMAL;
	if(foliage){
		VERTEX.x += smoothstep(1.3,4.5,world.y)*0.045*sin(TIME*1.6+world.z*1.5+world.x);
	}
}
void fragment(){
	if(cuts_view(world,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	vec3 n = abs(face);
	vec2 p = n.y>max(n.x,n.z) ? local.xz : vec2(n.x>n.z?local.z:local.x,local.y);
	float patchiness = texture(grain,p*0.31).r;
	vec2 stretch = timber ? vec2(1.85,0.19) : vec2(0.88);
	float detail = texture(grain,p*stretch+0.07*patchiness).r;
	float grit = texture(grain,p*3.17).r;
	float stain = clamp(patchiness*0.88 + detail*0.98 + grit*0.6 - 0.29,0.49,1.46);
	float sheen = wet*smoothstep(0.38,0.72,patchiness*0.85+grit*0.15);
	if(foliage){sheen *= 0.16;}
	ALBEDO = COLOR.rgb*stain*(1.0-0.18*sheen);
	ROUGHNESS = mix(0.86,0.26,sheen);
	SPECULAR = 0.14 + 0.27*sheen;
	if(dot(NORMAL, VIEW)<0.0) NORMAL=-NORMAL;
	if(foliage){
		ALBEDO *= mix(vec3(0.54,0.59,0.50),vec3(0.82,0.96,0.89),smoothstep(0.0,4.2,world.y));
	} else if(true){
		vec4 relief = timber ? texture(oak,p*vec2(0.68,0.45)) : texture(moraine,p*0.32);
		vec2 tilt = relief.rg*2.0-1.0;
		vec3 bump = n.y>max(n.x,n.z) ? vec3(tilt.x,0.,tilt.y) :
			(n.x>n.z ? vec3(0.,tilt.y,tilt.x) : vec3(tilt,0.));
		vec3 slope = (VIEW_MATRIX*MODEL_MATRIX*vec4(bump,0.)).xyz;
		NORMAL = normalize(NORMAL + slope*(timber ? 0.62 : 0.76));
		AO = relief.b;
		ALBEDO *= mix(0.24,1.74,relief.a)*relief.b;
		ROUGHNESS = clamp(ROUGHNESS+0.32*(0.52-relief.a),0.19,0.98);
	}
}

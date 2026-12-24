shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
uniform sampler2D oak : repeat_enable, filter_linear_mipmap_anisotropic;
uniform sampler2D cleft : repeat_enable, filter_linear_mipmap_anisotropic;
uniform float wet;
uniform bool timber;
uniform bool foliage;
varying vec3 local;
uniform float mill_cut = 0.;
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
	if(mill_cut>0. && PROJECTION_MATRIX[3][3]<.5 && world.z< -1.48 && world.x>1.12 && world.y>mix(6.5,.55,mill_cut)) discard;
	if(cuts_combat_view(world,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	vec3 n = abs(face);
	vec2 p = n.y>max(n.x,n.z) ? local.xz : vec2(n.x>n.z?local.z:local.x,local.y);
	float patchiness = texture(grain,p*0.31).r;
	vec2 stretch = timber ? vec2(1.85,0.19) : vec2(0.88);
	float detail = texture(grain,p*stretch+0.07*patchiness).r;
	float stain = .70 + patchiness*.32 + detail*.28;
	float sheen = wet*smoothstep(0.38,0.72,patchiness*.85+detail*.15);
	if(foliage){sheen *= 0.16;}
	ALBEDO = COLOR.rgb*stain*(1.0-0.18*sheen);
	if(mill_cut>0. && world.y<.01 && n.y>.99 && abs(world.x-4.)<2. && abs(world.z+4.)<1.7){
		float row=(world.x-2.)*5.;
		float board=floor(row);
		float variation=fract(board*.618);
		vec2 plank=vec2(row,(world.z+4.)*.58+variation);
		vec2 edge=abs(fract(plank)-.5);
		float seam=max(smoothstep(.445,.50,edge.x),smoothstep(.491,.50,edge.y));
		float surround=smoothstep(0.,.36,min(2.-abs(world.x-4.),1.7-abs(world.z+4.)));
		ALBEDO *= vec3(.74,.58,.45)*(.76+.32*variation)*(1.-.78*seam)*(.41+.59*surround);
	}
	ROUGHNESS = mix(0.86,0.26,sheen);
	SPECULAR = 0.14 + 0.27*sheen;
	if(dot(NORMAL, VIEW)<0.0) NORMAL=-NORMAL;
	if(foliage){
		ALBEDO *= mix(vec3(0.54,0.59,0.50),vec3(0.82,0.96,0.89),smoothstep(0.0,4.2,world.y));
	} else {
		vec4 relief = timber ? texture(oak,p*vec2(0.68,0.45)) : texture(cleft,p*.51);
		vec2 tilt = relief.rg*2.0-1.0;
		vec3 bump = n.y>max(n.x,n.z) ? vec3(tilt.x,0.,tilt.y) :
			(n.x>n.z ? vec3(0.,tilt.y,tilt.x) : vec3(tilt,0.));
		vec3 slope = (VIEW_MATRIX*MODEL_MATRIX*vec4(bump,0.)).xyz;
		NORMAL=normalize(NORMAL+(slope-NORMAL*dot(slope,NORMAL))*(timber?.48:.68));
		AO = relief.b;
		ALBEDO *= (timber ? .57+.81*relief.a : 1.24-.33*relief.a)*relief.b;
		ROUGHNESS=clamp((timber ? .94-.32*relief.a : relief.a)-.48*sheen,.2,.97);
	}
}

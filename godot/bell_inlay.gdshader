shader_type spatial;
#include "res://sightline.gdshaderinc"
uniform int symbol;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
varying vec3 world;
varying flat float floor_mark;

void vertex(){
	floor_mark=abs(MODEL_MATRIX[2].y);
	world=(MODEL_MATRIX*vec4(VERTEX,1.)).xyz;
}

float emblem(vec2 p,float r,float angle){
	if(symbol==0){
		float ray=abs(fract(angle*1.90986+.5)-.5);
		float points=max(.365-r, r-.761+ray*.99);
		return min(points,r-.308);
	}
	if(symbol==1){
		float moon=max(length(p+vec2(.04,0.))-.598,.515-length(p-vec2(.17,-.146)));
		vec2 star=abs(p-vec2(.31,-.22));
		return min(moon, min(star.x+star.y*.36,star.y+star.x*.36)+.71*max(star.x,star.y)-.224);
	}
	vec2 q=abs(p);
	float box=max(q.x-.564,q.y-.413);
	float line=min(abs(q.x-.385)-.044,abs(p.y+.075)-.046);
	float outline=max(box,min(-box-.07,line));
	float lock=max(q.x-.113,abs(p.y+.012)-.135);
	return min(outline,lock);
}

void fragment(){
	if(cuts_combat_view(world,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	vec2 p=UV*2.-1.;
	float r=length(p);
	float angle=atan(p.y,p.x);
	float grit=texture(grain,UV*7.).r;
	float d=emblem(p,r,angle);
	float ring=min(abs(r-.906)-.038,abs(r-.811)-.012);
	float notch=max(abs(r-.861)-.032,abs(fract(angle*3.81972)-.5)-.083);
	float line=min(d,min(ring,notch))+.016*(grit-.5);
	float aa=max(fwidth(r)*.64,.003);
	float face=1.-smoothstep(-aa,aa,line);
	float patina=texture(grain,UV*2.1).r;
	vec3 tint=symbol==0?vec3(1.,.35,.055):(symbol==1?vec3(.13,.53,1.):vec3(.055,.86,.38));
	vec3 bronze=vec3(.53,.259,.073);
	vec3 inlay=mix(tint,bronze,step(.76,r));
	float rim=1.-smoothstep(.0,.034,abs(line));
	float facet=dot(normalize(vec2(dFdx(line),dFdy(line))+vec2(.00001)),vec2(-.52,.85));
	if(r>.968 || (floor_mark>.98 && r<.79 && d>.035)) discard;
	float cut=clamp(.51+.57*grit+.47*patina+.72*rim*facet,.15,1.68);
	vec3 slate=mix(vec3(.044,.078,.11),vec3(.19,.19,.17),patina);
	ALBEDO=mix(slate,inlay,face)*cut;
	ALBEDO*=1.-.45*smoothstep(.732,.744,r)*(1.-smoothstep(.76,.77,r));
	ROUGHNESS=.6-.28*face;
	METALLIC=.57;
	EMISSION=inlay*face*(r>.76?.16:.46)*cut;
}

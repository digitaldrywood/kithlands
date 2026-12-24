shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
uniform vec4 paint : source_color;
uniform vec3 glow : source_color;
uniform bool dyed;
uniform float rough;
uniform float metal;
uniform sampler2D relief : repeat_enable, filter_linear_mipmap_anisotropic;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
uniform bool timber;
uniform bool canvas;
uniform float wet;
varying vec3 local;
varying vec3 face;
varying vec3 world;
void vertex(){
	local=VERTEX;
	face=NORMAL;
	world=(MODEL_MATRIX*vec4(VERTEX,1.)).xyz;
}
void fragment(){
	if(cuts_combat_view(world,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	if(dot(NORMAL,VIEW)<0.) NORMAL=-NORMAL;
	ALBEDO=paint.rgb*(dyed?COLOR.rgb:vec3(1.));
	EMISSION=glow;
	ROUGHNESS=rough;
	METALLIC=metal;
	if(max(glow.r,max(glow.g,glow.b))<.001){
		vec3 n=abs(face);
		bool cap=n.y>max(n.x,n.z);
		vec2 p=cap ? local.xz : vec2(n.x>n.z ? local.z : local.x,local.y);
		vec2 tile=timber ? vec2(1.24,.73) : vec2(canvas ? 1.78 : 3.2);
		vec4 grain_map=texture(relief,p*tile);
		vec2 tilt=(grain_map.rg-.5)*(timber ? .93 : .71);
		vec3 bump=cap ? vec3(tilt.x,0.,tilt.y) : (n.x>n.z ? vec3(0.,tilt.y,tilt.x) : vec3(tilt,0.));
		vec3 slope=mat3(VIEW_MATRIX)*mat3(MODEL_MATRIX)*bump;
		NORMAL=normalize(NORMAL+slope-NORMAL*dot(slope,NORMAL));
		AO=grain_map.b;
		float stain=texture(grain,p*.88).r;
		float exposed=smoothstep(1.65,1.95,local.y);
		float film=wet*exposed*(.28+.72*smoothstep(.14,.89,n.y))*(.56+.44*stain);
		float dry=timber ? .98-.38*grain_map.a : mix(rough,grain_map.a,.58);
		ALBEDO*=grain_map.b*(timber ? .66+.68*grain_map.a : .94+.12*stain);
		ALBEDO*=1.-film*(canvas ? .33 : .24);
		ROUGHNESS=mix(dry,.22,film);
	}
}

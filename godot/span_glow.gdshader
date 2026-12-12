shader_type spatial;
render_mode unshaded, blend_add, depth_draw_never, cull_disabled, shadows_disabled, fog_disabled;
#include "res://sightline.gdshaderinc"

uniform bool pearl;
varying float strength;

void vertex(){
	vec3 center = MODEL_MATRIX[3].xyz;
	float distance_to_eye = distance(CAMERA_POSITION_WORLD, center);
	float phase = dot(center.xz, vec2(1.7, 3.3));
	float pulse = pearl ? .97+.03*sin(TIME*1.3+phase) : .92+.08*sin(TIME*5.2+phase);
	strength = pulse * (1.-smoothstep(17., 29., distance_to_eye));
	// Use each instance's actual centre. A foreground post cut away
	// to reveal an actor must not leave a floating disc on the actor.
	vec3 ray = center-CAMERA_POSITION_WORLD;
	float cover = max(sight_cone(CAMERA_POSITION_WORLD,ray,field_lead),
	                   sight_cone(CAMERA_POSITION_WORLD,ray,field_second));
	cover = max(cover,max(sight_cone(CAMERA_POSITION_WORLD,ray,field_third),
	                      sight_cone(CAMERA_POSITION_WORLD,ray,field_mark)));
	strength *= (1.-smoothstep(.03,.56,cover))*smoothstep(1.2,2.5,distance_to_eye);
	// Place the haze at the near lip of the glass. Keep normal depth
	// testing so a house, pillar or foreground character can hide it.
	vec3 eye = (VIEW_MATRIX*vec4(center,1.)).xyz;
	eye.z += pearl ? .30 : .19;
	POSITION = PROJECTION_MATRIX*vec4(eye + VERTEX, 1.);
}

void fragment(){
	if(strength<=0.) discard;
	vec2 q = UV*2.-1.;
	float r2 = dot(q,q);
	float haze = exp2(-6.*r2);
	float core = exp2(-42.*r2);
	vec3 hue = pearl ? vec3(.052,.82,1.) : vec3(1.,.29,.038);
	ALBEDO = hue*(.33*haze+.65*core);
	if(OUTPUT_IS_SRGB) ALBEDO = sqrt(ALBEDO)*.7;
	ALPHA = strength*(pearl ? .88 : .58)*(1.-smoothstep(.48,1.,r2));
}

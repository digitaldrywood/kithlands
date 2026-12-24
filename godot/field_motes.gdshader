shader_type spatial;
render_mode unshaded, blend_mix, depth_draw_never, cull_disabled;
#include "res://sightline.gdshaderinc"

uniform vec2 mote_size = vec2(1.);
uniform vec4 populations = vec4(0.);
varying float visibility;

// Fade the entire mote before it crosses an actor. Extend the corridor
// right up to the body so a fold in a cape cannot expose a bright disc.
float veil(vec3 eye, vec3 ray, vec4 subject) {
	if (subject.w <= 0.) return 0.;
	vec3 line = subject.xyz - eye;
	float t = clamp(dot(ray,line) / max(.01,dot(line,line)), 0., 1.);
	float width = subject.w * (.23 + .47*t);
	return 1.-smoothstep(.56,1.4,length(ray-t*line)/width);
}

void vertex() {
	vec3 origin = MODEL_MATRIX[3].xyz;
	vec3 ray = origin - CAMERA_POSITION_WORLD;
	float cover = max(veil(CAMERA_POSITION_WORLD,ray,field_lead),veil(CAMERA_POSITION_WORLD,ray,field_second));
	cover = max(cover,max(veil(CAMERA_POSITION_WORLD,ray,field_third),veil(CAMERA_POSITION_WORLD,ray,field_mark)));
	visibility = (1.-cover) * smoothstep(.68,1.9,length(ray));
	if (populations.x > 0.) {
		float slot = float((INSTANCE_ID * 103) % int(populations.w));
		visibility *= mix(step(slot + .5, populations.x), step(slot + .5, populations.y), populations.z);
	}
	VERTEX.xy *= mote_size;
	MODELVIEW_MATRIX = VIEW_MATRIX * mat4(INV_VIEW_MATRIX[0],INV_VIEW_MATRIX[1],
		INV_VIEW_MATRIX[2],MODEL_MATRIX[3]);
}

void fragment() {
	vec2 q = 2. * UV - 1.;
	float r = length(q);
	ALBEDO = COLOR.rgb;
	ALPHA = COLOR.a * visibility * (1. - smoothstep(0., 1., r));
}

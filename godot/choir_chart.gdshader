shader_type spatial;
render_mode unshaded, blend_mix, cull_disabled, depth_draw_never, shadows_disabled;
#include "res://sightline.gdshaderinc"
uniform bool lens = false;
uniform float reveal = 1.;
varying vec3 world;
const vec2 STARS[5] = {vec2(-.346,.199),vec2(-.291,-.060),vec2(.125,.067),vec2(.182,-.140),vec2(.376,.045)};

void vertex() {
	world = (MODEL_MATRIX * vec4(VERTEX,1.)).xyz;
}

void fragment() {
	float cover = view_coverage(world, CAMERA_POSITION_WORLD, PROJECTION_MATRIX, vec2(1.44,6.25));
	vec2 p = vec2(UV.x - .5, .5 - UV.y);
	float stars = 0.;
	float path = 0.;
	float glow = 0.;
	for(int i = 0; i < 5; i++) {
		vec2 offset = p - STARS[i];
		float pulse = .84 + .16 * sin(TIME * 2.3 + float(i)*4.);
		float reach = smoothstep(.0,.17,reveal - float(i)*.2);
		float r = length(offset);
		float crosslight = min(abs(offset.x), abs(offset.y));
		float ray = (1. - smoothstep(.0007,.0038,crosslight)) * (1. - smoothstep(.0,.071,r));
		stars += reach * pulse * (ray + 1.-smoothstep(.007,.017,r));
		glow += reach * pulse * exp(-42.*r);
		if(i>0) {
			vec2 edge = STARS[i-1] - STARS[i];
			float along = clamp(dot(offset,edge) / dot(edge,edge), 0., 1.);
			float trail = length(offset-along*edge);
			float lit = smoothstep(.0,.055,reveal - (float(i)-along)*.2);
			path += lit * (1.-smoothstep(.0008,.0045,trail));
		}
	}
	vec3 light = vec3(.21,.78,1.) * (glow * 1.45 + path * .68) + vec3(1.,.94,.72) * stars * 1.8;
	float opacity = clamp(glow * 1.26 + path * .88 + stars,0.,1.);
	if(lens) {
		float rim = length(p);
		vec2 q = p + VIEW.xy * .11;
		float wave = sin(14.*q.y + 5.*q.x + TIME*.38 + 1.7*sin(q.x*7. + TIME*.23));
		float silver = pow(smoothstep(.36,.455,rim),2.);
		light += vec3(.008,.028,.081) + vec3(.009,.069,.112) * (.5+.5*wave);
		light += vec3(.25,.57,.78) * silver;
		opacity = .99 * (1.-smoothstep(.436,.459,rim));
	}
	ALBEDO = light;
	ALPHA = (1.0-cover) * opacity * smoothstep(.65,1.45,length(VERTEX));
}

shader_type spatial;
render_mode unshaded, blend_mix, depth_draw_never, cull_disabled;

uniform bool camp;
uniform bool wet;
uniform sampler2D footprint : filter_linear_mipmap, repeat_disable;
uniform vec4 area;
uniform float width;
varying vec3 local;

void vertex(){
	local = VERTEX;
	VERTEX.y += .0025;
}

void fragment(){
	vec2 limit = camp ? vec2(.73,.417) : vec2(.933,.595);
	if(any(greaterThan(abs(local.xz), limit)) || local.y < .108) discard;
	vec2 uv = (local.xz/area.zw - area.xy)/width + .5;
	float shade = texture(footprint, uv).r;
	float soaked = camp && wet ? .43 + .12 * smoothstep(.13,.19,local.y) : 0.;
	ALBEDO = vec3(.014,.009,.024);
	ALPHA = soaked + (1. - soaked) * .82 * shade;
}

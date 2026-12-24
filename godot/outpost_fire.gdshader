shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never;

#include "res://sightline.gdshaderinc"

varying vec3 point;
uniform sampler2D swell : repeat_enable, filter_linear_mipmap;
uniform bool spirit = false;
uniform bool still = false;
varying flat float phase;
varying flat float overhead;

void vertex() {
	vec3 base = MODEL_MATRIX[3].xyz;
	float size = length(MODEL_MATRIX[0].xyz);
	vec3 sight = normalize(CAMERA_POSITION_WORLD - base);
	overhead = smoothstep(.35, .95, sight.y);
	phase = dot(base.xz, vec2(1.785, 3.167));
	vec3 right = INV_VIEW_MATRIX[0].xyz;
	vec3 up = INV_VIEW_MATRIX[1].xyz;
	vec3 world = base + size * (right * VERTEX.x + up * (VERTEX.y * (1. - .29 * overhead) + .34 * (1. - overhead)));
	point = world;
	POSITION = PROJECTION_MATRIX * VIEW_MATRIX * vec4(world, 1.);
}

void fragment() {
	float t = (still ? 0. : TIME) + phase;
	vec2 p = vec2((UV.x - .5) * 1.38, (1. - UV.y) * 1.48 - .40);
	vec2 curl = texture(swell, p * vec2(.29,.19) - vec2(.023,.32) * t).rg - .5;
	float heat = texture(swell, p * vec2(.6,.31) + curl * .15 - vec2(-.05,.47) * t).r;
	float high = smoothstep(.0,.95,p.y);
	p.x += high * (.095 * sin(6. * p.y - 5. * t) + .24 * curl.x);
	float y = p.y - high * (.14 * sin(t * 4.) + .21 * curl.y);
	float height = (y - .12) * mix(1.13, 1.46, overhead);
	float center = .74 - length(vec2(p.x * (3.12 + 2.2 * high), height));
	float split = .135 + .065 * sin(t * 4.6 - p.y * 8.4);
	vec2 edges = p.x + vec2(split, -.17) + .037 * sin(vec2(4.1, 5.9) * t - 7. * p.y);
	vec2 peaks = vec2(.48, .41) + .13 * sin(vec2(3.8, 4.5) * t);
	float left = peaks.x - length(vec2(edges.x * 4.6, height));
	float right = peaks.y - length(vec2(edges.y * 3.7, height));
	float intensity = max(center, max(left, right)) + (.16 + .36 * high) * (heat - .5) + .22 * curl.y;
	float body = smoothstep(-.08, .15, intensity) * smoothstep(-.16, .04, p.y);
	float glow = max(0., 1. - length(vec2(p.x * 1.52, (p.y - .19) * 1.43)));
	float core = smoothstep(.04,.57,intensity);
	vec3 fire = mix(vec3(1.14,.147,.007), vec3(1.82,.58,.036), core);
	fire += vec3(.26, .78, .37) * core * core;
	if (cuts_combat_view(point,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	if (spirit) {
		fire = mix(vec3(.015,.21,.9), vec3(.034,1.24,1.67), core);
		fire += vec3(.65,.23,.19) * core * core;
		if (OUTPUT_IS_SRGB) fire = sqrt(fire);
	}
	ALBEDO = fire;
	ALPHA = min(.98, body * (.57 + .43 * core) + glow * glow * .38);
}

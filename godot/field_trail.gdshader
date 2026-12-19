shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never;

varying vec4 dye;
varying float bubble;
varying float cinder;

void vertex() {
	float age = INSTANCE_CUSTOM.r;
	float water = INSTANCE_CUSTOM.g;
	float power = INSTANCE_CUSTOM.b;
	float seed = INSTANCE_CUSTOM.a;
	float n = UV2.x;
	float rand = fract(UV2.y + seed);
	float t = clamp(age * (1. + .38 * rand), 0., 1.);
	float theta = n * 2.39996 + seed * 6.28318;
	vec2 direction = vec2(cos(theta), sin(theta));
	float grain = step(4.5, n);
	bubble = water * grain;
	cinder = (1. - water) * grain;
	float radius = (.12 + (.28 + .4 * rand) * (1. - pow(1. - t, 3.))) * power * mix(1.42, 1., water);
	vec3 offset = vec3(direction.x * radius, .045, direction.y * radius);
	offset.y += (.12 + .16 * rand) * (1. - (1. - t) * (1. - t)) * power;
	offset.y += grain * power * mix((1. + .92 * rand) * t * (1. - t), (.65 + .77 * rand) * t, water);
	offset.x += water * t * (.22 + .08 * sin(12. * t + theta));
	float size = mix((.27 + .44 * t) * (.84 + .34 * rand), .027 + .049 * rand, grain) * power;
	size *= 1. + 1.85 * cinder;
	float fade = (1. - smoothstep(.16, 1., t)) * smoothstep(0., .06, t);
	vec3 cloud = mix(vec3(.58, .42, .35), vec3(.46, .83, .78), water);
	vec3 bright = mix(mix(vec3(1., .37, .055), vec3(1., .86, .42), rand), vec3(.79, .98, 1.), water);
	dye = vec4(mix(cloud, bright, grain), fade * mix(mix(.46, .29, water), .94, grain));
	vec4 center = VIEW_MATRIX * vec4(MODEL_MATRIX[3].xyz + offset, 1.);
	center.xy += VERTEX.xy * size * vec2(1., 1. + .48 * cinder);
	POSITION = PROJECTION_MATRIX * center;
}

void fragment() {
	vec2 q = UV * 2. - 1.;
	float d = dot(q, q);
	float rim = smoothstep(.27, .76, d) + .9 * (1. - smoothstep(.0, .22, dot(q + .32, q + .32)));
	float falloff = mix(pow(max(0., 1. - d), 2.), rim * (1. - smoothstep(.64, 1., d)), bubble);
	float core = 1. - smoothstep(.01, .105, d);
	ALBEDO = mix(dye.rgb, mix(vec3(1., .21, .016), vec3(1., .95, .62), core), cinder);
	ALPHA = dye.a * mix(falloff, min(1., .48 * falloff + core), cinder);
}

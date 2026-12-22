shader_type spatial;
render_mode unshaded, blend_add, depth_draw_never, cull_disabled, shadows_disabled, fog_disabled;
uniform float phase;
uniform float lift;
varying flat float kind;
varying flat float seed;
varying flat float power;

void vertex(){
	kind = UV2.x;
	seed = UV2.y * 2.39996;
	vec3 center = VERTEX;
	vec2 q = UV * 2. - 1.;
	float size = length(MODEL_MATRIX[0].xyz);
	float hot = .5 + .5 * sin(phase * 4.2 + seed);
	vec2 span;
	power = lift;
	if(kind < .5){
		float height = (.39 + .22 * hot) * lift;
		center.y += height;
		span = vec2(.3, height + .095);
	}else if(kind < 1.5){
		float age = fract(phase * (.51 + .17 * sin(seed)) + seed);
		center.y += (.28 + 2.46 * age * (1.4 - .4 * age)) * lift;
		center.xz += age * vec2(.42*sin(seed+phase) + .25,.51*cos(seed-phase));
		power *= smoothstep(0., .17, age) * (1. - smoothstep(.48, 1., age));
		span = vec2(.011, .022 + .018 * sin(seed)) * (1. + .42 * hot);
		q.x += q.y * (.66 * sin(phase + seed) + .42);
	}else if(kind > 2.5){
		float age = fract(phase * .67 + seed);
		float drift = age * age;
		center.y += lift * (.18 + 2.92 * age);
		center.xz += normalize(center.xz) * .36 * age + drift * vec2(.74, .33 * sin(seed));
		span = vec2(.17 + .48 * age, .38 + .54 * age) * lift;
		power *= smoothstep(0., .16, age) * (1. - smoothstep(.48, 1., age));
	}else{
		center.y -= .24 * (1. - lift);
		span = vec2(.69, .64 * lift);
	}
	vec4 eye = MODELVIEW_MATRIX * vec4(center, 1.);
	power *= 1. - smoothstep(20., 31., length(eye.xyz));
	eye.xy += q * size * span;
	POSITION = PROJECTION_MATRIX * eye;
}

void fragment(){
	vec2 q = UV * 2. - 1.;
	vec3 fire;
	if(kind < .5){
		float y = UV.y;
		float x = q.x + .25 * y * sin(10. * y - 6. * phase + seed);
		float stream = exp2(-12. * x * x) * (1. - y);
		float mist = exp2(-5. * x * x) * y;
		fire = vec3(1.9,.52,.055) * stream + vec3(.4,.18,.09) * mist;
		fire *= smoothstep(0.,.13,y) * (1. - smoothstep(.55,1.,y));
	}else if(kind < 1.5){
		fire = vec3(2.4,1.31,.41) * (1.-smoothstep(.1,1.,dot(q,q)));
	}else if(kind > 2.5){
		q.x += .19 * sin(q.y * 5. + phase * 2. + seed);
		float billow = .72 + .28 * sin(q.x * 6. + seed) * cos(q.y * 8. - phase * 3.);
		fire = vec3(.46, .37, .32) * billow * (1. - smoothstep(.02, .94, dot(q,q)));
	}else{
		float r = dot(q,q);
		fire = vec3(1.,.21,.026) * (.21 * exp2(-5.*r) + .94 * exp2(-28.*r));
	}
	ALBEDO = OUTPUT_IS_SRGB ? sqrt(fire) * .47 : fire;
	vec2 edge = abs(UV * 2. - 1.);
	ALPHA = power * (1. - smoothstep(.76, 1., max(edge.x, edge.y)));
}

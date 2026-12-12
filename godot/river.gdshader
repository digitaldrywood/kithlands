shader_type spatial;
render_mode cull_disabled;
#include "res://stream_bed.gdshaderinc"
#include "res://millrace.gdshaderinc"
uniform sampler2D gravel : repeat_enable, filter_linear_mipmap;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
uniform sampler2D swell : repeat_enable, filter_linear_mipmap;
uniform vec3 deep : source_color;
uniform vec3 crest : source_color;
varying vec2 stream;
varying float height;

void vertex(){
	// Adjacent spans sample the same wave and foam at their shared edge.
	stream = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y += 0.018*sin(stream.y*9.0 - TIME*5.0 + 2.5*sin(stream.x*7.0))
		+ 0.012*cos(stream.y*16.0 - TIME*8.0 + stream.x*9.0);
	height = (MODEL_MATRIX * vec4(VERTEX, 1.)).y;
}

void fragment(){
	// Two speeds break up the crests where the current hits the banks.
	vec2 flow = vec2(stream.x + 0.08*sin(stream.y*3.0 - TIME*1.9), stream.y - TIME*0.92);
	float eddy = texture(grain,flow*vec2(0.18,0.086)).r;
	float waves = texture(grain,flow*vec2(0.19,0.24)+vec2(eddy*0.23,TIME*0.19)).r;
	float wave = waves*0.67 + eddy*0.33;
	float banks = smoothstep(0.9,1.51,abs(stream.x)+0.13*sin(stream.y*5.0));
	float churn = 1.0-smoothstep(0.1,1.15,length((stream-vec2(1.16,-2.94))*vec2(1.7,0.75)));
	// Short capillary waves trail the millrace. An opposing, slower wave
	// breaks up the normals where the current returns from the banks.
	vec4 ripple=texture(swell,flow.yx*vec2(.17,.26)+eddy*.04);
	vec4 return_wave=texture(swell,stream*vec2(.24,.39)+vec2(-.037,.073)*TIME+.06*ripple.b);
	float lip=smoothstep(.66,.94,banks+.18*(ripple.b-.5));
	float white=smoothstep(.68,.87,wave+.1*banks+churn*.28+.12*(return_wave.a-.5));
	white=max(white,lip*smoothstep(.46,.83,.62*ripple.a+.38*return_wave.b));
	vec3 water=mix(deep,crest,smoothstep(.25,1.06,wave+.12*(ripple.b-.5)));
	water=mix(water,water*vec3(1.25,1.35,1.06),banks);
	vec2 slope=(ripple.gr-.5)*vec2(.43,.63)+(return_wave.rg-.5)*(.22+.26*banks);
	NORMAL=normalize((VIEW_MATRIX*vec4(slope.x,1.,slope.y,0.)).xyz);
	float reflection=pow(1.-clamp(dot(NORMAL,VIEW),0.,1.),3.);
	vec3 eye_ray = mat3(INV_VIEW_MATRIX) * -VIEW;
	float depth = mix(.86, .13, banks) + .13 * (1. - eddy);
	water = bed_light(gravel, stream, eye_ray, normalize(vec3(slope.x,1.,slope.y)),
			depth, ripple.b, water, .86 * (1. - reflection));
	float lantern = 0.;
	if (stream.y > -11. && stream.y < 6.) {
		vec3 ray = reflect(eye_ray, normalize(vec3(slope.x*.26, 1., slope.y*.26)));
		vec3 surface = vec3(stream.x, height, stream.y);
		float lod = clamp(log2(max(.1, -VERTEX.z)*.135), 0., 2.);
		vec4 panel = mill_image(surface, ray, lod);
		float fade = smoothstep(-11., -8., stream.y) * (1. - smoothstep(4., 6., stream.y));
		float strength = (.19 + .48 * reflection) * smoothstep(.02, .28, ray.y);
		water = mix(water, panel.rgb * vec3(.49, .55, .6), strength * panel.a * fade);
		// The closest approach of this reflected ray to each lamp. Warm
		// highlights move across the river when the player orbits.
		for (int i = 0; i < 3; i++) {
			vec3 delta = lanterns[i] - surface;
			vec3 miss = delta - ray * max(0., dot(ray, delta));
			float spread = 1. + dot(miss, miss) * 23.;
			lantern += 1. / (spread * spread);
		}
		lantern *= lamp_power * fade * (1. - white);
	}
	ALBEDO=mix(water,vec3(.49,.7,.74),white);
	SPECULAR=.33;
	ROUGHNESS=mix(.18+.06*return_wave.b,.69,white);
	float shimmer=smoothstep(.54,.85,ripple.b*.66+waves*.34);
	EMISSION=water*.08+vec3(.38,.68,.81)*(shimmer*.032+white*.14)
		+vec3(1.,.39,.08)*lantern*.55
		+vec3(.16,.24,.31)*reflection*(1.-white);
}

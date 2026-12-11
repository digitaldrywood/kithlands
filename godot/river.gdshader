shader_type spatial;
render_mode cull_disabled;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
uniform vec3 deep : source_color;
uniform vec3 crest : source_color;
varying vec2 stream;

void vertex(){
	stream = VERTEX.xz;
	VERTEX.y += 0.018*sin(stream.y*9.0 - TIME*5.0 + 2.5*sin(stream.x*7.0))
		+ 0.012*cos(stream.y*16.0 - TIME*8.0 + stream.x*9.0);
}

void fragment(){
	// Two speeds break up the crests where the current hits the banks.
	vec2 flow = vec2(stream.x + 0.08*sin(stream.y*3.0 - TIME*1.9), stream.y - TIME*0.92);
	float eddy = texture(grain,flow*vec2(0.18,0.086)).r;
	float waves = texture(grain,flow*vec2(0.19,0.24)+vec2(eddy*0.23,TIME*0.19)).r;
	float wave = waves*0.67 + eddy*0.33;
	float banks = smoothstep(0.9,1.51,abs(stream.x)+0.13*sin(stream.y*5.0));
	float churn = 1.0-smoothstep(0.1,1.15,length((stream-vec2(1.16,-2.94))*vec2(1.7,0.75)));
	float white = smoothstep(0.71,0.84,wave+banks*0.105+churn*0.32);
	vec3 water = mix(deep,crest,smoothstep(0.25,1.06,wave));
	ALBEDO = mix(water,vec3(0.46,0.68,0.76),white);
	vec2 crossflow=texture(grain,flow*vec2(0.23,0.38)+eddy*0.11).rr;
	crossflow.y=texture(grain,flow.yx*vec2(0.35,0.17)-TIME*0.05).r;
	vec2 slope=(crossflow-0.5)*vec2(0.29,0.62);
	NORMAL=normalize((VIEW_MATRIX*vec4(slope.x,1.0,slope.y,0.0)).xyz);
	SPECULAR=0.27;
	ROUGHNESS = 0.125 + 0.6*white;
	float shimmer = smoothstep(0.62,0.81,waves);
	float windows = exp(-abs(stream.x-0.86+0.16*eddy)*3.8)*smoothstep(1.0,2.3,-stream.y);
	EMISSION = water*0.14 + vec3(0.38,0.68,0.81)*(shimmer*0.035+white*0.2)
		+ vec3(1.0,0.39,0.08)*windows*shimmer*0.6;
}

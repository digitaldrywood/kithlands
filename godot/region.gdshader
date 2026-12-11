shader_type spatial;
render_mode cull_disabled;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
uniform sampler2D oak : repeat_enable, filter_linear_mipmap_anisotropic;
uniform sampler2D moraine : repeat_enable, filter_linear_mipmap_anisotropic;
uniform float wet;
uniform bool foliage;
uniform bool timber;
uniform bool ground;
uniform bool pool;
uniform bool lava;
uniform bool reef;
uniform vec3 subject;
varying vec3 position;
varying vec3 axis;
void vertex(){
	position = (MODEL_MATRIX*vec4(VERTEX,1.0)).xyz;
	axis = abs((MODEL_MATRIX*vec4(NORMAL,0.0)).xyz);
	if(foliage){
		VERTEX.x += smoothstep(1.0,4.0,VERTEX.y)*0.048*sin(TIME*1.5+position.z*1.7+position.x);
	}
}
void fragment(){
	// Cut a soft-edged aperture through scenery between the camera and party.
	if(!ground && position.y>0.25){
		vec3 local = (VIEW_MATRIX*vec4(position-subject,0.0)).xyz;
		float r = length((local.xy-vec2(0.0,0.65))*vec2(0.78,1.0));
		float cover = (1.0-smoothstep(1.12,1.68,r))*smoothstep(0.35,1.5,local.z);
		float h = fract(52.982*fract(dot(FRAGCOORD.xy,vec2(0.06711,0.00583))));
		if (cover>h) discard;
	}
	vec2 p = axis.y>max(axis.x,axis.z) ? position.xz : vec2(axis.x>axis.z ? position.z:position.x,position.y);
	float stain = texture(grain,p*0.25).r;
	float detail = texture(grain,p*(timber ? vec2(1.46,0.19):vec2(0.96))+stain*0.06).r;
	float grit = texture(grain,p*2.9).r;
	float sheen=wet*smoothstep(0.38,0.72,stain*0.85+grit*0.15)*(foliage ? 0.17:1.0);
	ALBEDO = COLOR.rgb*clamp(0.88*stain+0.94*detail+0.64*grit-0.25,0.56,1.46)*(1.0-0.22*sheen);
	ROUGHNESS=mix(0.9,0.26,sheen);
	SPECULAR=0.15+0.23*sheen;
	if (COLOR.r>0.98 && COLOR.g>0.35) EMISSION=vec3(1.0,0.46,0.07)*0.9;
	else if(COLOR.g>0.75 && COLOR.b>0.67) EMISSION=vec3(0.04,0.62,0.67)*0.74;
	if(pool){
		EMISSION=vec3(0.0);
		vec2 flow=position.xz*vec2(0.24,0.75);
		float ripples=texture(grain,flow+vec2(TIME*0.08,-TIME*0.17)).r;
		float caustic=texture(grain,flow*0.53+vec2(-TIME*0.08,TIME*0.03)).r;
		ALBEDO=mix(vec3(0.009,0.052,0.076),vec3(0.08,0.44,0.46),smoothstep(0.34,0.78,ripples*0.6+caustic*0.4));
		ROUGHNESS=0.38;
		SPECULAR=0.09;
	}
	if(lava){
		vec2 stream=position.xz*vec2(0.26,0.33);
		float crust=texture(grain,stream+vec2(-0.08,0.11)*TIME).r;
		float heat=texture(grain,stream*0.62+vec2(0.09,-0.05)*TIME+crust*0.31).r;
		float edge=smoothstep(0.49,0.8,heat+crust*0.12);
		ALBEDO=vec3(0.065,0.002,0.003);
		EMISSION=mix(vec3(0.58,0.017,0.0),vec3(1.55,0.58,0.011),edge)*smoothstep(0.31,0.45,crust+heat*0.18);
		ROUGHNESS=0.8;
	}
	if(reef){
		vec2 uv=position.xz*vec2(0.28,0.36);
		float a=texture(grain,uv+TIME*vec2(0.038,0.051)+detail*0.11).r;
		float b=texture(grain,uv*0.71-TIME*vec2(0.027,0.043)).r;
		float foam=1.0-smoothstep(0.0,0.058,abs(a+b-1.01));
		EMISSION=vec3(0.032,0.14,0.159)*foam;
		ROUGHNESS=0.76;
	}
	vec3 n = axis;
	if(dot(NORMAL, VIEW)<0.0) NORMAL=-NORMAL;
	if(foliage){
		ALBEDO *= mix(vec3(0.54,0.59,0.50),vec3(0.82,0.96,0.89),smoothstep(0.0,4.2,position.y));
	} else if(!reef && !lava && !pool){
		vec4 relief = timber ? texture(oak,p*vec2(0.68,0.45)) : texture(moraine,p*0.32);
		vec2 tilt = relief.rg*2.0-1.0;
		vec3 bump = n.y>max(n.x,n.z) ? vec3(tilt.x,0.,tilt.y) :
			(n.x>n.z ? vec3(0.,tilt.y,tilt.x) : vec3(tilt,0.));
		vec3 slope = (VIEW_MATRIX*vec4(bump,0.)).xyz;
		NORMAL = normalize(NORMAL + slope*(timber ? 0.62 : 0.76));
		AO = relief.b;
		ALBEDO *= mix(0.24,1.74,relief.a)*relief.b;
		ROUGHNESS = clamp(ROUGHNESS+0.32*(0.52-relief.a),0.19,0.98);
	}
}

// The disk remains the precise boundary. Curl inside it as the pressure builds.
shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled, blend_add;
uniform float charge;
uniform bool undertow;
uniform vec4 shelf;
varying float crest;

void vertex(){
	float a = UV.x * TAU;
	float h = 1.0 - 2.0 * UV.y;
	float t = TIME * 3.0;
	float roll = sin(5.0*a + t) * .5 + .5;
	float chop = sin(11.0*a - t*1.6) * .5 + .5;
	crest = mix(roll*roll, chop, undertow ? .22 : .58);
	float curl = undertow ? .10*sin(PI*h) - .19*h*h : .035*sin(a*7.0+t+h*3.0);
	VERTEX.xz *= .79 + curl;
	vec2 world = (MODEL_MATRIX*vec4(VERTEX,1.)).xz;
	VERTEX.y = clamp(dot(world,shelf.xy)+shelf.z,0.,shelf.w)
		+ h*(.28+.74*charge)*(.24+.92*crest) - .035;
}
void fragment(){
	float h = 1.0-2.0*UV.y;
	float a = UV.x*TAU;
	float eddy = sin(a*9.0+TIME*4.0+h*6.0);
	float whisk = sin(a*27.0 + eddy*1.9 + (undertow ? TIME*6.0 : -h*3.0));
	float edge = .65 + .13*eddy + .09*whisk;
	float line = 1.0-smoothstep(.014,.14,abs(edge-h));
	float foam = smoothstep(.12,.88,whisk)*smoothstep(.31,.8,h);
	float body = (1.0-smoothstep(.12,edge,h))*(.35+.38*crest+.26*whisk);
	vec3 base = undertow ? vec3(.01,.45,.8) : vec3(1.,.095,.004);
	vec3 hot = undertow ? vec3(.46,1.,1.) : vec3(1.,.73,.14);
	ALBEDO = mix(base,hot,clamp(line+foam,0.,1.));
	ALPHA = clamp(body + line*(undertow ? .68 : .26) + .68*foam,0.,1.)
		* (.53+.47*charge) * (1.0-smoothstep(.89,1.,h));
}

// The sheet breaks into a crown, with individual plumes shedding a second
// flight of sparks or foam. Radius and center match the expired warning.
shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;
uniform float age;
uniform vec4 shelf;
uniform bool sea;
uniform bool reduced;
varying float heat;

void vertex(){
	float a = UV.x * TAU;
	float h = UV.y;
	float seed = .5 + .5 * sin(9.*a + 2.*sin(a*3.));
	float tooth = .5 + .5 * cos(23.*a + sin(a*5.));
	heat = mix(seed, tooth, sea ? .23 : .57);
	float t = reduced ? .34 : age;
	float lift = max(0., 4.*t*(1.-t));
	float travel = 1.-pow(1.-t,3.);
	float r = mix(.08, .84, travel) + .11*heat - .44*(1.-h);
	a += sea ? .52*(t+h) : .035*sin(a*13.)*h;
	VERTEX.xz = vec2(cos(a),sin(a))*max(.025,r);
	vec2 at = (MODEL_MATRIX*vec4(VERTEX,1.)).xz;
	float ground = clamp(dot(at,shelf.xy)+shelf.z,0.,shelf.w);
	float arc = sea ? sin(h*1.95) : h*h;
	VERTEX.y = ground+.078 + arc * (.17+1.85*heat*heat)*lift*(reduced ? .21 : 1.);
}

void fragment(){
	float a = UV.x * TAU;
	float h = UV.y;
	float stria = .5+.5*sin(a*39.+sin(a*11.)*3.+h*4.);
	float ripple = sin(h*31.+heat*5.-age*7.)*.05;
	float crest = .36+.52*heat+.1*stria+ripple;
	float foam = smoothstep(crest-.18,crest,h);
	float split = abs(h-crest-.11);
	float droplet = (1.-smoothstep(.012,.055,split))*smoothstep(.56,.96,stria);
	float body = (1.-smoothstep(crest-.06,crest,h))*smoothstep(.02,.43,h);
	vec3 deep = sea ? vec3(.012,.28,.42) : vec3(.68,.033,.004);
	vec3 light = sea ? vec3(.57,1.36,1.62) : vec3(2.,.94,.18);
	ALBEDO = mix(deep,light,clamp(foam+droplet+.23*stria+.13*heat,0.,1.));
	ALPHA = (body*(.25+.49*stria+.2*foam)+droplet)*(1.-smoothstep(.34,1.,age));
}

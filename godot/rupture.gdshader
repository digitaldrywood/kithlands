// The sheet breaks into a crown, with individual plumes shedding a second
// flight of sparks or foam. Radius and center match the expired warning.
shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;
uniform float age;
uniform vec4 shelf;
uniform bool sea;
uniform bool reduced;
varying float heat;
const float FOOT = 4. / 14.;

void vertex(){
	float a = UV.x * TAU;
	float h = max(0., (UV.y - FOOT) / (1. - FOOT));
	float seed = .5 + .5 * sin(9.*a + 2.*sin(a*3.));
	float tooth = .5 + .5 * cos(23.*a + sin(a*5.));
	heat = mix(seed, tooth, sea ? .23 : .57);
	float t = reduced ? .34 : age;
	float lift = max(0., 4.*t*(1.-t));
	float travel = 1.-pow(1.-t,3.);
	// Let the trailing sheet climb the same bank as the crown. The
	// shared seam stays on the ground as the spires lift.
	float rim = mix(.37, .86, travel) + .11 * heat;
	float base = rim * .73;
	float r = UV.y < FOOT ? base * mix(.20, 1., UV.y / FOOT) : mix(base, rim, h);
	a += sea ? .52*(t+h) : .035*sin(a*13.)*h;
	VERTEX.xz = vec2(cos(a),sin(a))*max(.025,r);
	vec2 at = (MODEL_MATRIX*vec4(VERTEX,1.)).xz;
	float ground = clamp(dot(at,shelf.xy)+shelf.z,0.,shelf.w);
	float arc = sea ? sin(h*1.95) : h*h;
	VERTEX.y = ground+.078 + arc * (.17+1.85*heat*heat)*lift*(reduced ? .21 : 1.);
}

void fragment(){
	float a = UV.x * TAU;
	float h = max(0., (UV.y - FOOT) / (1. - FOOT));
	float stria = .5+.5*sin(a*39.+sin(a*11.)*3.+h*4.);
	float t = reduced ? .34 : age;
	float ripple = sin(h*31.+heat*5.-t*7.)*.05;
	float crest = .36+.52*heat+.1*stria+ripple;
	float foam = smoothstep(crest-.18,crest,h);
	float split = abs(h-crest-.11);
	float droplet = (1.-smoothstep(.012,.055,split))*smoothstep(.56,.96,stria);
	float body = (1.-smoothstep(crest-.06,crest,h))*smoothstep(.02,.43,h);
	vec3 deep = sea ? vec3(.012,.28,.42) : vec3(.68,.033,.004);
	vec3 light = sea ? vec3(.57,1.36,1.62) : vec3(2.,.94,.18);
	ALBEDO = mix(deep,light,clamp(foam+droplet+.23*stria+.13*heat,0.,1.));
	float opacity = body * (.44 + .43 * stria + .19 * foam) + droplet;
	if (UV.y < FOOT) {
		// Turquoise backwash and a braided foam edge, or broken black
		// scoria with a yellow-hot leading seam. Leave the center clear.
		float v = UV.y / FOOT;
		float grain = sin(17.*a + 5.*sin(7.*a) + v*11. - 4.*t);
		float line = v - .72 + .065 * grain + .07 * (heat - .5);
		float aa = clamp(fwidth(line), .025, .16);
		float lace = 1. - smoothstep(.035, .075 + aa, abs(line));
		float wake = 1. - smoothstep(.01, .05 + aa, abs(line + .25 + .08*stria));
		vec3 bed = sea ? vec3(.006, .12, .19) : vec3(.071, .009, .005);
		vec3 edge = sea ? vec3(.70, 1.25, 1.55) : vec3(1.85, .72, .07);
		float glow = exp(-line*line*23.);
		ALBEDO = mix(bed, deep, .52*glow) + edge * (lace + .45*wake*stria);
		opacity = smoothstep(.04, .52, v) * (1. - smoothstep(.91, 1., v))
				* (.49 + .42*lace + .14*grain);
	}
	ALPHA = opacity * (1. - smoothstep(.34, 1., age)) * (reduced ? .72 : 1.);
}

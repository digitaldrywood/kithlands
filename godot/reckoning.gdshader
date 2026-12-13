// Reuse the 160-sector rupture sheet. Six concentric rows trace the mark
// on the floor, eight climb off its rim. The center stays clear for feet.
shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;
uniform float age;
uniform vec4 shelf;
uniform bool reduced;
uniform int sigil;
const float FOOT = 6. / 14.;
varying float crest;

void vertex() {
	float t = reduced ? .38 : age;
	float a = UV.x * TAU;
	float h = max(0., (UV.y - FOOT) / (1. - FOOT));
	float lift = 4. * t * (1. - t);
	float reach = 1. - pow(1. - t, 4.);
	float radius = .36 + .55 * reach;
	float y;
	if (sigil == 0) {
		// Ilyra's singing glasses lean inward, in alternating registers.
		crest = .5 + .5 * cos(10.*a);
		y = (.45 + 1.25*crest + .34*cos(5.*a)) * h;
		radius *= 1. - .13*h*h;
	} else if (sigil == 1) {
		// Hot splinters fan out from the anvil in short ballistic arcs.
		crest = .5 + .5 * sin(19.*a + 2.*sin(7.*a));
		y = (.36 + 1.72*crest*crest) * h;
		radius = .23 + .49*reach + (.11 + .15*reach)*h;
	} else {
		// The Pilot's four sails curl around a compass rose.
		crest = .5 + .5*cos(4.*a);
		a += .68*h + .38*t;
		radius *= 1. - .23*h*h;
		y = (.28 + 1.54*crest*crest)*sin(h*1.75);
	}
	float r = mix(.14, radius, min(1., UV.y / FOOT));
	VERTEX.xz = r * vec2(cos(a), sin(a));
	vec2 at = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	float ground = clamp(dot(at,shelf.xy)+shelf.z,0.,shelf.w);
	VERTEX.y = ground + .084 + y*lift*(reduced ? .18 : 1.);
}

float trace(float d, float w) {
	return 1. - smoothstep(w, w + clamp(fwidth(d), .009, .085), abs(d));
}

void fragment() {
	float a = UV.x * TAU;
	float v = UV.y / FOOT;
	float h = max(0., (UV.y-FOOT)/(1.-FOOT));
	float t = reduced ? .38 : age;
	float edge = trace(v-.94, .018);
	float light;
	float veil;
	vec3 tint;
	vec3 glint;
	if (sigil == 0) {
		tint = vec3(.21,.095,.65);
		glint = vec3(.66,1.25,1.75);
		float wave = sin(a*5. + t*4.);
		float note = .58 + .20*wave;
		float chord = trace(v-note,.014) + trace(v-1.16+note,.012);
		float arch = .23 + .70*crest;
		float pipe = trace(h-arch,.018) + .46*trace(h-arch+.095,.007);
		float flute = pow(.5+.5*cos(50.*a), 4.);
		light = v < 1. ? chord + edge : pipe + flute*.45;
		veil = v < 1. ? .25 : (.13 + .36*crest)*(1.-smoothstep(arch-.26,arch,h));
	} else if (sigil == 1) {
		tint = vec3(.69,.062,.009);
		glint = vec3(2.,1.18,.18);
		float fault = abs(fract(a*12./TAU + .09*sin(v*16.+a*4.))-.5);
		float crack = trace(fault,.012) * smoothstep(.07,.59,v);
		float rings = trace(v-.82,.048) + .67*trace(v-.67,.012);
		float shard = fract(a*39./TAU+.14*sin(a*12.))-.5;
		float head = .52 + .35*sin(a*21.+1.5*sin(6.*a));
		float spark = trace(shard,.063) * trace(h-head,.06);
		light = v < 1. ? rings + crack : spark + .48*trace(shard,.026)*step(h,head);
		veil = v < 1. ? .33 : .55*pow(1.-h,4.);
	} else {
		tint = vec3(.01,.32,.36);
		glint = vec3(1.68,1.23,.47);
		float ray = abs(fract(a*8./TAU+.5)-.5);
		float point = v + 2.7*ray - .70 - .18*cos(a*4.);
		float needle = trace(point,.014) + .55*trace(ray,.012)*step(point,0.);
		float fold = .65 + .21*sin(4.*a - t*3.);
		float sail = trace(h-fold,.014) + .5*trace(h-fold+.09,.01);
		light = v < 1. ? needle + edge : sail*crest;
		veil = v < 1. ? .21 + .22*step(point,0.) : (.11+.47*crest)*(1.-smoothstep(fold-.3,fold,h));
	}
	ALBEDO = mix(tint, glint, clamp(light,0.,1.));
	ALPHA = min(.96,veil+.78*light) * smoothstep(.025,.24,v)
		* (1.-smoothstep(.32,1.,age)) * (reduced ? .74 : 1.);
}

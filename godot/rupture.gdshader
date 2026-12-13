// The sheet breaks into a crown, with individual plumes shedding a second
// flight of sparks or foam. Radius and center match the expired warning.
shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;
uniform float age;
uniform vec4 shelf;
uniform bool sea;
uniform bool reduced;
varying float heat;
varying float flight;
const float FOOT = 4. / 14.;

// Each quad leaves its own point on the crest. In the reef, buoyant
// glints slow as they rise. Ash cools and falls back toward the bank.
vec3 fleck(vec2 tag, vec2 corner, mat4 model, mat4 eye, out float life, out float seed) {
	seed = fract(tag.y * 37.61);
	float roll = fract(tag.y * 61.39);
	float launch = .07 + .21 * roll;
	life = clamp((age - launch) / (.58 + .2 * seed), 0., 1.);
	float a = TAU * tag.y + .09 * sin(43. * tag.y);
	float spread = life * (1. - .35 * life);
	a += sea ? .33 * spread : .07 * roll;
	vec2 outward = vec2(cos(a), sin(a));
	float radius = .64 + .15 * roll + (.28 + .26 * seed) * spread;
	vec2 disk = radius * outward;
	vec2 at = (model * vec4(disk.x, 0., disk.y, 1.)).xz;
	float bank = clamp(dot(at, shelf.xy) + shelf.z, 0., shelf.w);
	float lift = mix(.46, 2.05, seed * seed);
	float y = sea ? (.21 + lift * life * (1.85 - life)) : (.19 + 4. * lift * life * (1. - life));
	vec3 center = vec3(disk.x, bank + y, disk.y);
	// A short trail follows the velocity instead of pointing straight up.
	vec3 direction = vec3(outward.x, sea ? 1.7 * (1. - life) : 4. * (1. - 2. * life), outward.y);
	vec2 screen = (direction * mat3(eye)).xy;
	vec2 axis = screen / max(length(screen), .001);
	float size = sea ? .014 + .026 * roll : .010 + .025 * roll * roll;
	size *= smoothstep(0., .08, life);
	vec2 offset = axis * corner.y * (sea ? 1.28 : 2.2) + vec2(-axis.y, axis.x) * corner.x;
	vec3 delta = mat3(eye) * vec3(offset * size, 0.);
	return center + delta / vec3(length(model[0].xyz), 1., length(model[2].xyz));
}

void vertex(){
	flight = 0.;
	if (UV2.x > .5) {
		if (reduced) {
			VERTEX = vec3(0.);
			heat = 0.;
		} else {
			float phase;
			float seed;
			VERTEX = fleck(UV2, 2. * UV - 1., MODEL_MATRIX, INV_VIEW_MATRIX, phase, seed);
			flight = phase;
			heat = seed;
		}
	} else {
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
		float rim = mix(.37, sea ? .77 : .86, travel) + .11 * heat;
		float base = rim * .73;
		float r = UV.y < FOOT ? base * mix(.20, 1., UV.y / FOOT) : mix(base, rim, h);
		// The lip curls over the face of the rising water. Vent jets
		// swing sideways in the updraft and break into narrower tongues.
		float curl = h * h * lift;
		r += sea ? .16 * curl * smoothstep(.35, .92, h) : .055 * curl * sin(a * 9. - t * 4.);
		a += sea ? .32*t+.22*h : .11*sin(a*13.+t*3.)*curl;
		VERTEX.xz = vec2(cos(a),sin(a))*max(.025,r);
		vec2 at = (MODEL_MATRIX*vec4(VERTEX,1.)).xz;
		float ground = clamp(dot(at,shelf.xy)+shelf.z,0.,shelf.w);
		float arc = sea ? .76*sin(h*2.15) : h*h;
		if (sea) {
			arc *= .98 + .11*sin(17.*a + h*9. - 4.*t);
			heat = smoothstep(-.14, .91, heat);
		}
		VERTEX.y = ground+.078 + arc * (.17+1.85*heat*heat)*lift*(reduced ? .21 : 1.);
	}
}

void fragment(){
	if (UV2.x > .5) {
		vec2 q = UV * 2. - 1.;
		float radius = length(q);
		float fade = (1. - smoothstep(.56, 1., flight)) * (1. - smoothstep(.91, 1., age));
		if (sea) {
			float rim = smoothstep(.42, .81, radius);
			float glint = 1. - smoothstep(.14, .55, length(q - vec2(-.27, .28)));
			ALBEDO = mix(vec3(.07, .59, .8), vec3(.85, 1.5, 1.85), .64 * rim + glint);
			fade *= .36 + .6 * rim + .69 * glint;
		} else {
			ALBEDO = mix(vec3(2.24, 1.02, .14), vec3(.52, .025, .002), flight);
			ALBEDO += max(0., 1. - radius) * vec3(.48, .24, .07);
		}
		ALPHA = clamp(fade * (1. - smoothstep(.57, 1., radius)), 0., 1.);
	} else {
		float a = UV.x * TAU;
		float h = max(0., (UV.y - FOOT) / (1. - FOOT));
		float stria = .5+.5*sin(a*39.+sin(a*11.)*3.+h*4.);
		float t = reduced ? .34 : age;
		float ripple = sin(h*31.+heat*5.-t*7.)*.05;
		float eddy = .5 + .5*sin(a*22. + 3.*sin(h*12. - t*6. + a*4.) + t*4.);
		float crest = sea ? .38 + .36*heat + .09*stria + ripple + .09*eddy
		                  : .36 + .52*heat + .1*stria + ripple;
		float foam = smoothstep(crest-.18,crest,h);
		float split = abs(h-crest-.11);
		float droplet = (1.-smoothstep(.012,.055,split))*smoothstep(.56,.96,stria);
		float body = (1.-smoothstep(crest-.06,crest,h))*smoothstep(.02,.43,h);
		vec3 deep = sea ? vec3(.012,.28,.42) : vec3(.68,.033,.004);
		vec3 light = sea ? vec3(.57,1.36,1.62) : vec3(2.,.94,.18);
		ALBEDO = mix(deep,light,clamp(foam+droplet+.23*stria+.13*heat,0.,1.));
		// Use the actual sloping surface to shade the faces of the plume.
		vec3 face = cross(dFdx(VERTEX), dFdy(VERTEX));
		vec3 normal = face / max(length(face), .000001);
		float bevel = abs(dot(normal, vec3(.36, .8, .48)));
		ALBEDO *= .74 + .4 * bevel;
		ALBEDO += light * (.32 * pow(bevel, 6.) * stria * h);
		float opacity = body * (.44 + .43 * stria + .19 * foam) + droplet;
		if (sea && UV.y >= FOOT) {
			// Foam collects in broken veins on the rolling lip, with
			// translucent gaps through which the bank and feet stay visible.
			float cap = smoothstep(.49, .84, h) * (1. - smoothstep(.81, 1., h));
			float froth = smoothstep(.68, .97, eddy + .31*stria);
			float holes = smoothstep(.24, .6, h) * (1. - smoothstep(.03, .43, eddy + .25*stria));
			ALBEDO = mix(ALBEDO, vec3(.69, 1.14, 1.45), cap * (.18 + .70*froth));
			opacity = (opacity + .38*cap*froth) * (1. - .91*holes);
		}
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
}

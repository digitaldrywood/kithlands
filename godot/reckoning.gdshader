// Reuse the 160-sector rupture sheet. Six concentric rows trace the mark
// on the floor, eight climb off its rim. The center stays clear for feet.
shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;
uniform float age;
uniform vec4 shelf;
uniform vec4 bounds;
uniform vec3 next_impact = vec3(0.);
uniform bool reduced;
uniform int sigil;
const float FOOT = 6. / 14.;
varying float crest;
varying vec2 floor_pos;
varying float progress;
varying float facet_height;

vec3 fragment_motion(vec3 corner, float id, float t, float width, out float life) {
	float seed = fract(37.91 * id);
	float roll = fract(17.37 * id);
	float a = TAU * id;
	life = clamp((t - .14 * seed) / (.59 + .26 * roll), 0., 1.);
	float arc = 4. * life * (1. - life);
	float radial;
	float height;
	vec3 piece;
	if (sigil == 0) {
		float pitch = .5 + .5 * cos(10. * a);
		float rise = smoothstep(0., .42, life) * (1. - smoothstep(.58, 1., life));
		float length_up = (.24 + .62 * pitch * pitch + .31 * roll) * rise;
		radial = .74 + .16 * seed;
		height = .06 + .63 * length_up;
		piece = corner * vec3(.075, length_up, .114) * vec3(rise, 1., rise);
		piece.x -= piece.y * (.08 + .16 * roll);
	} else if (sigil == 1) {
		float spin = 6. * seed + life * (4. + 7. * roll);
		float c = cos(spin);
		float s = sin(spin);
		piece = corner * (.041 + .094 * roll * roll) * vec3(.73, 1.46, .79);
		piece.xy = mat2(vec2(c, s), vec2(-s, c)) * piece.xy;
		radial = .26 + .24 * seed + (.22 + .22 * roll) * life;
		height = .09 + (.36 + 1.31 * roll) * arc;
	} else {
		float swell = .5 + .5 * cos(4. * a);
		a += .48 * life + .31 * seed;
		radial = .58 + .24 * seed + .13 * arc;
		height = .08 + (.39 + .96 * swell + .27 * seed) * arc;
		piece = corner * (.035 + .046 * roll) * vec3(.73, 1.46, .96);
		piece.z += piece.y * (1. - 2. * life);
	}
	vec2 axis = vec2(cos(a), sin(a));
	vec2 offset = axis * radial + mat2(axis, vec2(-axis.y, axis.x)) * piece.xz / width;
	return vec3(offset.x, height + piece.y, offset.y);
}

void vertex() {
	float t = reduced ? .38 : age;
	progress = 0.;
	facet_height = 0.;
	crest = 0.;
	if (UV2.x > .5) {
		facet_height = VERTEX.y;
		VERTEX = fragment_motion(VERTEX, UV2.y, t, length(MODEL_MATRIX[0].xyz), progress);
		if (reduced) VERTEX = vec3(0.);
	} else {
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
		VERTEX.y = .084 + y*lift*(reduced ? .18 : 1.);
	}
	floor_pos = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y += clamp(dot(floor_pos, shelf.xy) + shelf.z, 0., shelf.w);
}

float trace(float d, float w) {
	return 1. - smoothstep(w, w + clamp(fwidth(d), .009, .085), abs(d));
}

void fragment() {
	if (UV2.x > .5) {
		vec3 n = normalize(cross(dFdx(VERTEX), dFdy(VERTEX)));
		float key = clamp(dot(n, vec3(-.43, .81, .4)), 0., 1.);
		float tip = smoothstep(-.55, .81, facet_height);
		if (sigil == 0) {
			ALBEDO = mix(vec3(.115, .083, .52), vec3(.61, 1.13, 1.72), .58 * key + .42 * tip);
			ALBEDO += vec3(.66, .81, 1.) * pow(tip, 8.);
		} else if (sigil == 1) {
			float heat = (1. - smoothstep(.1, .9, progress)) * (.39 + .61 * tip);
			ALBEDO = vec3(.076, .034, .018) + key * vec3(.49, .18, .08) + vec3(2.4, .86, .055) * heat;
		} else {
			ALBEDO = mix(vec3(.026, .39, .48), vec3(.87, 1.16, 1.22), .4 * key + .6 * tip);
		}
		ALPHA = reduced ? 0. : smoothstep(0., .12, progress) * (1. - smoothstep(.67, .98, progress));
	} else {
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
			tint = OUTPUT_IS_SRGB ? vec3(.025,.17,.25) : vec3(.003,.046,.094);
			glint = vec3(1.68,1.23,.47);
			float ray = abs(fract(a*8./TAU+.5)-.5);
			float point = v + 2.7*ray - .70 - .18*cos(a*4.);
			float needle = trace(point,.014) + .55*trace(ray,.012)*step(point,0.);
			float eddy = sin(21.*a + 8.*h - 4.*t + 1.2*sin(11.*a - 9.*h));
			float fold = .65 + .21*sin(4.*a - t*3.) + .035*eddy;
			float lip = fold - h;
			float spray = smoothstep(.18, .94, eddy) * trace(lip-.074,.033);
			float foam = trace(lip,.018) + .43*trace(lip-.09,.009) + .48*spray;
			float swell = smoothstep(.05,.78,crest);
			if (v < 1.) {
				light = needle + edge;
				veil = .16 + .24*step(point,0.) + .42*smoothstep(.72,.94,v);
			} else {
				tint += vec3(.01,.20,.23) * (1.-smoothstep(.06,.38,lip)) * (.55+.45*eddy);
				glint = vec3(.74,1.28,1.46);
				light = foam * swell;
				veil = (.21+.5*swell)*(1.-smoothstep(fold-.09,fold+.035,h));
			}
		}
		ALBEDO = mix(tint, glint, clamp(light,0.,1.));
		ALPHA = min(.96,veil+.78*light) * smoothstep(.025,.24,v)
			* (1.-smoothstep(.32,1.,age)) * (reduced ? .74 : 1.);
	}
	if (next_impact.z > 0.) {
		float gap = distance(floor_pos, next_impact.xy) - next_impact.z;
		ALPHA *= mix(.065, 1., smoothstep(.04, .54, gap));
	}
	if (bounds.z > bounds.x && (any(lessThan(floor_pos, bounds.xy)) || any(greaterThan(floor_pos, bounds.zw)))) ALPHA = 0.;
}

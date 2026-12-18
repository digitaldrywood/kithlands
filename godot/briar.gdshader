// Sap, wildfire and rime run the same length of the orchard's thorn collar.
shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never, shadows_disabled;
uniform float age;
uniform int season;
uniform vec3 next_impact = vec3(0.);
uniform bool reduced;
uniform vec4 shelf;
varying float height;

uniform vec4 bounds = vec4(0.);
varying vec2 floor_pos;

void vertex() {
	float t = reduced ? .44 : age;
	if (UV2.x > 2.5) {
		float seed = UV2.y;
		float drift = fract(seed * 31.7);
		float a = TAU * seed + .49 * sin(6. * TAU * seed) + (.8 + .52 * drift) * t;
		float r = .73 + .14 * sin(seed * 94. + 5. * t) + .062 * sin(seed * 223.);
		vec2 ray = vec2(cos(a), sin(a));
		float beat = sin(42. * t + 213. * seed);
		vec2 local = VERTEX.xz;
		float flap = step(3.5, UV2.x) * beat;
		height = .23 + (.46 + .83 * drift) * sin(PI * t) + .14 * cos(9. * t + seed * 61.);
		VERTEX.xz = r * ray + (vec2(-ray.y,ray.x) * local.x + ray * local.y * (1. - .36 * abs(flap))) / length(MODEL_MATRIX[0].xyz);
		floor_pos = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
		VERTEX.y = clamp(dot(floor_pos, shelf.xy) + shelf.z, 0., shelf.w) + height * (reduced ? .24 : 1.) + abs(local.y) * flap;
	} else {
		float lift = smoothstep(0., .32 + UV2.y * .12, t) * (1. - smoothstep(.52, 1., t));
		float sprout = smoothstep(0., .24, t);
		VERTEX.xz *= .85 + .15 * sprout;
		// Wildfire curls around the collar. Frost draws the taller shoots
		// inward, turning the rim into a row of long ice splinters.
		float rise = max(0., VERTEX.y);
		if (season == 1) {
			float turn = .26 * rise * lift;
			VERTEX.xz = mat2(vec2(cos(turn),sin(turn)),vec2(-sin(turn),cos(turn))) * VERTEX.xz;
		} else if (season == 2) {
			VERTEX.xz *= 1. - .16 * rise;
			rise *= 1.28;
		}
		floor_pos = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
		float ground = clamp(dot(floor_pos, shelf.xy) + shelf.z, 0., shelf.w);
		height = rise;
		VERTEX.y = ground + .07 + height * lift * (reduced ? .23 : 1.);
	}
}

void fragment() {
	float t = reduced ? .44 : age;
	vec3 wood = vec3(.095,.032,.016);
	vec3 sap = vec3(.48,.86,.075);
	vec3 tip = vec3(1.65,1.17,.34);
	if (season == 1) {
		wood = vec3(.062,.016,.008);
		sap = vec3(1.3,.21,.024);
		tip = vec3(2.1,1.45,.29);
	} else if (season == 2) {
		wood = vec3(.023,.085,.22);
		sap = vec3(.15,.78,1.62);
		tip = vec3(1.3,1.95,2.);
	}
	float fade = 1. - smoothstep(.47, 1., age);
	vec3 color;
	float opacity;
	if (UV2.x > 2.5) {
		vec2 p = UV * 2. - 1.;
		float d = dot(p,p);
		float stripe = smoothstep(.13,.26,abs(fract(UV.x * 2.8) - .5));
		color = mix(vec3(.074,.032,.006),vec3(1.64,.71,.045),stripe);
		opacity = 1. - smoothstep(.61,1.,d);
		if (UV2.x > 3.5) {
			color = mix(vec3(1.36,.83,.21),vec3(1.85,1.72,.93),d);
			opacity *= .78;
		}
	} else if (UV2.x > 1.5) {
		// Two broken tendrils on the ground between the roots.
		float a = TAU * UV.x;
		float scroll = sin(7.*a + t*3.);
		float d = abs(abs(UV.y - .49) - .24 * scroll);
		if (season == 1) {
			float crack = sin(9.*a + 1.1*sin(4.*a)) + .49*sin(22.*a + sin(17.*a));
			float split = .041*abs(fract(39.*UV.x + .22*crack)-.5);
			float seam = UV.y - .47 + .092*crack + split;
			d = min(abs(seam), abs(seam - .24*sin(7.*a + crack)) + .018);
			d += .016;
		} else if (season == 2) {
			float facet = abs(fract(14.*UV.x) - .5);
			d = abs(abs(UV.y - .5) - .34 + facet * .86);
		}
		if (season == 3) {
			float cell = abs(fract(18. * UV.x) - .5);
			d = abs(abs(UV.y - .5) - .27 + max(0.,cell-.24) * .92);
			sap = vec3(1.2,.44,.05);
			tip = vec3(1.84,1.31,.31);
		}
		float width = clamp(fwidth(d), .02, .14);
		float thread = 1. - smoothstep(.013, .034 + width, d);
		float scar = .5 + .5 * cos(14.*a);
		float bed = max(0., 1. - abs(UV.y-.5)*2.);
		color = mix(wood, sap, thread) + tip * thread * scar * scar;
		opacity = bed * .38 + thread * .62;
		if (season == 1) {
			float coal = smoothstep(.05, .71, .5 + .29*sin(17.*a) + .23*cos(37.*a + UV.y*13.));
			float heat = (.28 + .72*coal) * (1. - smoothstep(.23,.9,t));
			color = wood + heat * (sap * thread + .36 * tip * thread * thread);
			opacity = bed * .34 + .54 * thread;
		}
	} else {
		float barb = step(.5, UV2.x);
		float vein = max(0., cos(UV.x * TAU * 3. + UV.y*4. - 4.*t));
		float edge = 1. - abs(NORMAL.z);
		float pulse = 1. - smoothstep(.03, .32, abs(height + .16*UV2.y - t*2.));
		float sapwood = .045 + .21*edge + .2*vein + .3*barb;
		color = wood + sap * (sapwood + .42*pulse);
		color += tip * (smoothstep(.54,1.,UV.y) + .2*pulse*vein);
		if (season == 1) {
			float grain = sin(6.*TAU*UV.x + 3.*sin(5.*UV.y + 7.*UV2.y));
			float split = smoothstep(.81,.99,grain) * (.26 + .74*vein);
			float hot = smoothstep(.61,.99,UV.y) + .58*pulse;
			vec3 bark = wood * (.58 + 1.6*edge + .5*grain);
			color = bark + sap * (.08 + .42*vein + .38*barb + hot + split);
			color += tip * (.43*hot*hot + .28*split);
		}
		opacity = .96;
	}
	ALBEDO = color;
	float room = bounds.z > bounds.x ? float(all(greaterThanEqual(floor_pos, bounds.xy)) && all(lessThanEqual(floor_pos, bounds.zw))) : 1.;
	if (next_impact.z > 0.) {
		float gap = distance(floor_pos, next_impact.xy) - next_impact.z;
		float clear = smoothstep(.04, .54, gap);
		opacity *= mix(.065, 1., clear);
	}
	ALPHA = room * opacity * fade * (reduced ? .76 : 1.);
}

shader_type spatial;
render_mode unshaded, blend_mix, cull_disabled, shadows_disabled, depth_draw_never;

// Shared with the spell ribbon. The head reaches its recipient at age 1/1.36.
// Keep the silhouette in camera space so foreshortening never hides the tip.
uniform float age;
uniform vec3 travel;
uniform vec3 hue : source_color;
uniform float lift;
uniform int shape; // 0 spark, 1 arrow, 2 stone, 3 fluid, 4 leaf, 5 sun
uniform bool hostile;
uniform bool quiet;
uniform bool solid_stone;
uniform bool ricochet;
uniform bool cinder;
varying vec2 local;
varying vec2 key_light;

void vertex() {
	float head = min(age * 1.36, 1.0);
	float reach = (ricochet || cinder) ? 5.65 : (quiet ? 1.30 : 2.39);
	float span = (1.0 - UV.x) * reach - .15;
	vec3 tangent = travel + vec3(0., 4. * lift * (1. - 2. * head), 0.);
	vec2 heading = (mat3(VIEW_MATRIX) * tangent).xy;
	float width = (UV.y * 2. - 1.) * .40;
	vec2 forward = length(heading) > .001 ? normalize(heading) : vec2(0.,1.);
	vec2 side = vec2(-forward.y, forward.x);
	vec2 sun = vec2(-.48, .88);
	key_light = vec2(-dot(forward, sun), dot(side, sun));
	float extent = (shape == 1 || solid_stone) ? length(tangent) : length(heading);
	float t = clamp(head - span / max(extent, .1), 0., 1.);
	vec3 p = travel * t;
	p.y += 4. * lift * t * (1. - t);
	float profile = shape == 1 ? clamp(length(heading) / max(extent, .1), .23, 1.) : 1.;
	if (ricochet) {
		profile = max(profile, .82);
	}
	VERTEX = p + mat3(INV_VIEW_MATRIX) * vec3(side * width * profile, 0.);
	local = vec2(span, width);
}

void fragment() {
	float x = local.x;
	float y = abs(local.y);
	float a = clamp(fwidth(local.y) * .6, .008, .045);
	float fade = smoothstep(.0, .065, age) * (1. - smoothstep(.74, 1., age));
	float tail = max(0., 1. - x / ((ricochet || cinder) ? 5.5 : (quiet ? 1.15 : 2.24)));
	vec2 p = local - vec2(.17, 0.);
	float r = length(p);
	float d = r - .114;
	float glint = exp(-42. * length(p - .048 * key_light));
	vec3 body = hue * (1.5 - 5. * r) + vec3(.91) * exp(-r * r * 165.);
	if (solid_stone) {
		d = length(vec2((x - .15) * .58, y)) - .052;
		body = hue;
	} else if (shape == 1) {
		float flare = length(vec2((x - .082) * .63, y));
		d = flare - .017;
		body = mix(hue, vec3(1.), exp(-flare * 30.));
	} else if (shape == 2) {
		// Tumble a chipped stone, keeping a sunlit upper facet as it turns.
		float t = quiet ? 0. : age * 4.;
		vec2 q = mat2(vec2(cos(t),sin(t)),vec2(-sin(t),cos(t))) * p;
		d = max(max(abs(q.x) - .13, abs(q.y) - .107), (abs(q.x) + abs(q.y) - .173) * .707);
		float plane = dot(p, key_light) * 6. + .54;
		float chip = step(.034, q.x + .37 * q.y) * .19 - step(.03, q.y - .5 * q.x) * .13;
		float light = floor(clamp(plane + chip, .0, 1.) * 5.) * .2;
		body = mix(vec3(.16,.085,.062), vec3(.93,.74,.48), light);
		body += vec3(.21,.18,.15) * smoothstep(-.016,.0,d);
		if (!quiet) {
			d = min(d, length(local - vec2(.48,.095)) - .033);
			d = min(d, length(local - vec2(.62,-.052)) - .023);
		}
	} else if (shape == 3) {
		d = min(d, max(.17 - x, y - .114 + .22 * (x - .17)));
		body = hue * (.72 + dot(p,key_light) * 2.1) + vec3(.85) * glint;
		if (!quiet) {
			d = min(d, length(local - vec2(.61, .115)) - .046);
			d = min(d, length(local - vec2(.88, -.087)) - .032);
		}
	} else if (shape == 7) {
		float phase = quiet ? 0. : age * 12.;
		float behind = max(0., p.x);
		float billow = sin(behind * 10. - phase) * min(behind, .4);
		float axis = local.y - billow * .16;
		float taper = smoothstep(0., .3, behind) * .045 + behind * .18;
		float heart = length(vec2(min(p.x, 0.), axis)) + taper;
		d = heart - .143;
		if (!quiet) {
			float curl = sin(behind * 9. - phase + 1.4);
			float fork = local.y + min(behind * .57, .135) + .066 * curl;
			float wisp = length(vec2(min(behind - .11, 0.), fork)) - .062 + behind * .084;
			float bridge = max(.05 - abs(d - wisp), 0.);
			d = min(d, wisp) - bridge * bridge * 5.;
			d = min(d, length(local - vec2(.77, .13 + billow * .11)) - .033);
			d = min(d, length(local - vec2(.96, -.067)) - .021);
		}
		body = mix(vec3(1., .056, .006), hue, 1. - smoothstep(.055, .15, heart));
		body = mix(body, vec3(1., 1., .79), 1. - smoothstep(.033, .094, heart + .13 * behind));
	} else if (shape == 6) {
		vec2 q = local - vec2(.28, 0.);
		float phase = quiet ? 0. : age * 10.;
		float crest = length(q) - .209;
		float curl = length(q - vec2(.078, .044)) - .158;
		d = max(crest, -curl);
		float wake = (x - .28) * 5.;
		float swell = .176 * cos(wake) + .036 * sin(wake * 2. - phase) * smoothstep(.26, .64, x);
		float band = abs(local.y - swell) - max(.0, .055 - .048 * x);
		float foam = max(band, max(.19 - x, x - 1.11));
		if (!quiet) {
			float blend = max(.07 - abs(d - foam), 0.);
			d = min(d, foam) - blend * blend / .28;
			d = min(d, length(local - vec2(.53, -.068 + .035 * sin(phase))) - .046);
			d = min(d, length(local - vec2(.76, .119)) - .027);
		}
		float edge = smoothstep(-.062, -.008, crest);
		body = mix(vec3(.025, .26, .52), hue, .5 + .5 * sin(q.y * 17. - phase));
		float wash = .66 + .27 * sin(29. * x - phase);
		body = mix(body, vec3(.83, 1., .96), max(edge * wash, 1. - smoothstep(.0, .028, curl)));
	} else if (shape == 8) {
		float pulse = quiet ? 0. : sin(8. * age - 5. * x);
		float drop = local.y - .058 * pulse * smoothstep(.22, .84, x);
		float taper = max(.0, x - .17);
		float radius = length(vec2(min(.0, x - .17), drop)) + taper * .28;
		d = radius - .157;
		float edge = smoothstep(.085, .155, radius);
		float pearl = 1. - smoothstep(.016, .093, length(p - .057 * key_light));
		body = mix(vec3(.012, .33, .38), hue, clamp(edge + .31 + drop * 2., .0, 1.));
		body = mix(body, vec3(.89, 1., .95), pearl);
		if (!quiet) {
			float foam = length(local - vec2(.6, .112 + .024 * pulse)) - .052;
			float mist = length(local - vec2(.8, -.064 - .046 * pulse)) - .034;
			d = min(d, min(foam, mist));
			float spray = abs(y - .114 * sin(4.4 * (x - .68))) - .019;
			d = min(d, max(spray, abs(x - 1.) - .32));
		}
	} else if (shape == 9) {
		vec2 gem = local - vec2(.26, .0);
		float facets = abs(gem.x) * .53 + y;
		d = max(facets - .194, abs(gem.x) - .238);
		float spine = abs(local.y + .22 * gem.x);
		float slant = local.y - .52 * gem.x;
		body = mix(vec3(.06, .2, .56), hue, .38 + .44 * step(.0, slant));
		body = mix(body, vec3(.71, 1., 1.), .46 * step(.0, local.y + .22 * gem.x));
		body += vec3(.67, .86, .96) * (1. - smoothstep(.0, .031, min(spine, abs(slant))));
		if (!quiet) {
			float spread = .097 + .039 * cos(age * 8.);
			float splinter = abs(x - .62 - sign(local.y) * .105) * .39 + abs(y - spread) - .063;
			d = min(d, splinter);
			d = min(d, abs(x - .99) * .37 + y - .038);
		}
	} else if (shape == 4) {
		float bend = .04 * sin(5. * x);
		float rib = abs(local.y - bend);
		float radial = (x - .34) / .33;
		d = rib - .108 * (1. - radial * radial);
		float veins = smoothstep(.63, .98, cos(56. * (x + rib * 1.17)));
		body = hue * (.55 + .33 * step(bend, local.y) + .17 * veins) + vec3(.45) * exp(-rib * 86.);
		if (!quiet) {
			float bud = (x - .7 - sign(local.y) * .12) / .24;
			float sprout = abs(y - .105 - .055 * bud) - .057 * (1. - bud * bud);
			d = min(d, sprout);
			body += vec3(.38, .22, .075) * smoothstep(.04, .16, y);
		}
	} else if (shape == 5) {
		// The four-ray crest leaves its outer ring behind in the wake.
		vec2 q = abs(local - vec2(.29, 0.));
		float rays = min(q.x, q.y) + .28 * max(q.x, q.y) - .078;
		float ring = abs(length(q) - .174) - .018;
		d = min(rays, ring);
		body = mix(hue, vec3(1., .99, .85), 1. - smoothstep(.0, .19, length(q)));
		if (!quiet) {
			float wake = abs(y - .12 * sin((x - .44) * 4.6));
			d = min(d, max(wake - .016, abs(x - .78) - .32));
		}
	}
	float core = 1. - smoothstep(-a, a, d);
	float rim = 1. - smoothstep(.011 - a, .011 + a, d);
	float streak = exp(-y * 15.) * tail;
	float halo = exp(-max(0., d) * 12.);
	vec3 outline = hostile ? vec3(.38,.095,.04) : vec3(.075,.14,.12);
	vec3 ink = mix(hue, outline, rim);
	ink = mix(ink, body, core);
	float alpha = max(rim, (.59 * halo + .75 * streak) * (quiet ? .33 : 1.));
	if (shape == 1 || solid_stone) {
		ink = body;
		float wake = smoothstep(0., .42, min(age * 1.36, 1.) * length(travel) - x);
		alpha = (.85 * halo + .68 * streak * wake) * (quiet ? .34 : .81);
	}
	if (ricochet) {
		float line = 1. - smoothstep(.019 - a, .032 + a, y);
		float light = exp(-y * 11.);
		float tip = exp(-12. * length(vec2(x * .42, y)));
		float taper = smoothstep(.0, .28, tail);
		ink = mix(vec3(.04, .53, .43), vec3(.63, 1., .88), line);
		ink = mix(ink, vec3(1., .82, .34), tip);
		alpha = max(alpha, (line * .86 + light * .46 + tip) * taper);
	}
	if (cinder) {
		float wave = sin(x * 8. - age * 13.);
		float heat = exp(-abs(local.y - .034 * wave) * 17.);
		float spark = exp(-abs(local.y + .08 * wave) * 43.) * smoothstep(.1, .8, cos(x * 16. + age * 11.));
		float flame = clamp(heat + spark + halo, 0., 1.);
		ink = mix(vec3(.94, .085, .012), vec3(1., .76, .17), flame);
		ink += vec3(.32, .34, .86) * core;
		alpha = max(alpha, (.26 * exp(-y * 7.) + flame) * smoothstep(.2, .9, tail));
	}
	ALBEDO = ink;
	ALPHA = min(alpha, 1.) * fade * smoothstep(0.,.10,tail) * smoothstep(-.15,0.,x);
}

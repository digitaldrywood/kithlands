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
varying vec2 local;
varying vec2 key_light;

void vertex() {
	float head = min(age * 1.36, 1.0);
	float span = (1.0 - UV.x) * (quiet ? 1.30 : 2.39) - .15;
	vec3 tangent = travel + vec3(0., 4. * lift * (1. - 2. * head), 0.);
	vec2 heading = (mat3(VIEW_MATRIX) * tangent).xy;
	float width = (UV.y * 2. - 1.) * .40;
	vec2 forward = length(heading) > .001 ? normalize(heading) : vec2(0.,1.);
	vec2 side = vec2(-forward.y, forward.x);
	vec2 sun = vec2(-.48, .88);
	key_light = vec2(-dot(forward, sun), dot(side, sun));
	float t = clamp(head - span / max(length(heading), .1), 0., 1.);
	vec3 p = travel * t;
	p.y += 4. * lift * t * (1. - t);
	VERTEX = p + mat3(INV_VIEW_MATRIX) * vec3(side * width, 0.);
	local = vec2(span, width);
}

void fragment() {
	float x = local.x;
	float y = abs(local.y);
	float a = clamp(fwidth(local.y) * .6, .008, .045);
	float fade = smoothstep(.0, .065, age) * (1. - smoothstep(.74, 1., age));
	float tail = max(0., 1. - x / (quiet ? 1.15 : 2.24));
	vec2 p = local - vec2(.17, 0.);
	float r = length(p);
	float d = r - .114;
	float glint = exp(-42. * length(p - .048 * key_light));
	vec3 body = hue * (1.5 - 5. * r) + vec3(.91) * exp(-r * r * 165.);
	if (shape == 1) {
		// Two bevels on the point catch light from opposite sides. A narrow
		// varnished shaft separates the head from a pair of cut vanes.
		float tip = max(y - .32 * x, x + .92 * y - .264);
		float shaft = max(y - .017, max(.13 - x, x - 1.08));
		float vane = max(y - .069, abs(x - .924 - y * 1.78) - .086);
		d = min(tip, min(shaft, vane));
		float lit = smoothstep(-a, a, local.y * key_light.y);
		body = vec3(.55,.31,.12) + vec3(.42,.45,.43) * lit;
		if (tip < shaft) {
			body = mix(vec3(.24,.35,.41), vec3(.9,.98,1.), lit);
			body += vec3(.42) * exp(-y * 107.);
		} else if (vane < shaft) {
			float barb = smoothstep(-.2,.2,sin(147. * (x - y * 1.78)));
			body = hue * (.42 + .38 * lit + .2 * barb);
		}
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
	} else if (shape == 4) {
		float bend = .04 * sin(5. * x);
		float rib = abs(local.y - bend);
		float radial = (x - .34) / .33;
		d = rib - .108 * (1. - radial * radial);
		float veins = smoothstep(.63, .98, cos(56. * (x + rib * 1.17)));
		body = hue * (.55 + .33 * step(bend, local.y) + .17 * veins) + vec3(.45) * exp(-rib * 86.);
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
	ALBEDO = ink;
	ALPHA = min(alpha, 1.) * fade * smoothstep(0.,.10,tail) * smoothstep(-.15,0.,x);
}

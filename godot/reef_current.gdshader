shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
#include "res://refracted_light.gdshaderinc"
uniform int resident_count = 0;
uniform vec4 residents[6];
varying vec3 reef_position;
varying float skyward;
varying flat float lens_fade;

// Use the nearest point on the sightline even when the camera is low.
// The whole fish moves as one so no fin is cut away.
vec2 rise(vec3 center, vec3 velocity, vec4 subject, vec3 eye) {
	if (subject.w <= 0.) return vec2(0.);
	vec3 ray = eye - subject.xyz;
	float t = clamp(dot(center - subject.xyz, ray) / max(.01, dot(ray, ray)), 0., .94);
	vec3 delta = center - subject.xyz - ray * t;
	float span = max(.001, length(delta));
	float u = clamp((span / subject.w - .32) / 2.03, 0., 1.);
	float slope = -6. * u * (1. - u) * dot(delta, velocity) / (2.03 * span * subject.w);
	return vec2(1. - u * u * (3. - 2. * u), slope);
}

float clear_face(vec3 center, vec4 face, vec3 eye) {
	vec3 ray = eye - face.xyz;
	float t = clamp(dot(center.xz - face.xz, ray.xz) / max(.01, dot(ray.xz, ray.xz)), 0., .94);
	vec3 delta = center - face.xyz - ray * t;
	float approach = 1. - smoothstep(face.w, 2.6 * face.w, length(delta.xz));
	float below = smoothstep(-3.2, -1.95, delta.y);
	return approach * below * clamp(1.02 - delta.y, 0., 2.68);
}

vec2 blend_rise(vec2 a, vec2 b) {
	float band = .08 * (a.x + b.x);
	if (band <= 0.) return vec2(0.);
	float weight = clamp(.5 + .5 * (a.x - b.x) / band, 0., 1.);
	return mix(b, a, weight) + .08 * weight * (1. - weight) * (a + b);
}

void paddle(inout vec3 point, inout vec3 normal, float beat) {
	float side = sign(point.z);
	vec3 hinge = vec3(.112, .005, .082 * side);
	vec3 axis = normalize(vec3(-.029, -.049, 0.));
	float stroke = side * (.205 * sin(beat) + .035 * sin(2. * beat));
	float s = sin(stroke);
	float c = cos(stroke);
	vec3 ray = point - hinge;
	point = hinge + c * ray + s * cross(axis, ray) + (1. - c) * axis * dot(axis, ray);
	normal = c * normal + s * cross(axis, normal) + (1. - c) * axis * dot(axis, normal);
}

varying vec3 pigment;
varying vec2 flank;
varying float variety;

float target_cover(vec3 center, vec3 eye, vec4 subject, float size) {
	vec3 ray = subject.xyz - eye;
	float depth = dot(center - eye, ray) / max(.001, dot(ray, ray));
	if (depth <= 0. || depth >= 1.) return 0.;
	float gap = length(center - eye - depth * ray);
	float width = subject.w * depth;
	return (1. - smoothstep(.38 * size + .55 * width, .58 * size + .90 * width, gap))
		* (1. - smoothstep(.95, 1., depth));
}

void vertex() {
	float seed = INSTANCE_CUSTOM.r * 6.28318;
	float phase = TIME * .39 + seed;
	// Vary speed for the whole group before spacing the ranks. Independent
	// angular speeds would eventually send the fish through one another.
	float lane = float(INSTANCE_ID % 3) - 1.;
	float rank = float(INSTANCE_ID / 3);
	float turn_in = phase * 2. + 2.1 * lane;
	float surge = phase * 3. - .42 * rank;
	float stagger = lane == 0. ? .36 : -.15 * lane;
	float pace = 1. + .24 * cos(surge) + .22 * cos(turn_in);
	phase += .08 * sin(surge) + .11 * sin(turn_in) + rank * .94 + stagger;
	phase += .042 * (INSTANCE_CUSTOM.a - .5);
	float size = length(MODEL_MATRIX[0].xyz);
	float beat = TIME * (6.3 + INSTANCE_CUSTOM.a * 1.64) + INSTANCE_CUSTOM.b * 9.;
	beat += .68 * sin(surge) + .86 * sin(turn_in);
	flank = VERTEX.xy;
	variety = INSTANCE_CUSTOM.b;
	if (COLOR.a < .5) paddle(VERTEX, NORMAL, beat);
	// A travelling wave grows from the shoulder to the fork. Transport
	// normals through the same shear to keep highlights on bending scales.
	float flex = clamp((.10 - VERTEX.x) / .62, 0., 1.);
	float wave = beat + VERTEX.x * 6.4;
	float drive = .76 + .24 * smoothstep(.68, 1.18, pace);
	float amplitude = .133 * drive * flex * flex;
	float slope = amplitude * 6.4 * cos(wave) - (.266 / .62) * drive * flex * sin(wave);
	VERTEX.z += amplitude * sin(wave);
	NORMAL.x -= slope * NORMAL.z;
	NORMAL = normalize(NORMAL);
	float wide = 3.45 + .74 * lane;
	float deep = 2.12 + .74 * lane;
	vec2 travel = vec2(-wide * sin(phase), deep * cos(phase));
	float speed = length(travel);
	vec2 tangent = travel / speed;
	mat2 turn = mat2(tangent, vec2(-tangent.y, tangent.x));
	float tilt = atan(.075 * wide * deep * pace * pace / speed) + .026 * sin(beat);
	mat2 bank = mat2(vec2(cos(tilt), sin(tilt)), vec2(-sin(tilt), cos(tilt)));
	VERTEX.yz = bank * VERTEX.yz;
	NORMAL.yz = bank * NORMAL.yz;
	vec2 swim = vec2(wide * cos(phase), deep * sin(phase));
	float dive = phase * 2. + lane * .71 + INSTANCE_CUSTOM.b * 1.7;
	float swell_phase = seed + phase - rank * .45;
	float bob = .21 * cos(dive) + .14 * sin(swell_phase);
	float ascent = -.42 * sin(dive) + .14 * cos(swell_phase);
	vec3 center = MODEL_MATRIX[3].xyz + vec3(swim.x, bob, swim.y);
	float lift = 1.45 + .47 * INSTANCE_CUSTOM.g;
	vec3 velocity = vec3(travel.x, ascent, travel.y);
	vec3 eye = MAIN_CAM_INV_VIEW_MATRIX[3].xyz;
	vec2 climb = rise(center, velocity, field_lead, eye);
	vec2 second = rise(center, velocity, field_second, eye);
	vec2 third = rise(center, velocity, field_third, eye);
	vec2 mark = rise(center, velocity, field_mark, eye);
	climb = blend_rise(blend_rise(climb, second), blend_rise(third, mark));
	for (int i = 0; i < resident_count; i++) {
		vec4 face = residents[i];
		if (face.w <= 0.) continue;
		float height = clear_face(center, face, eye);
		if (height * 1.08 > .92 * lift * climb.x) {
			float ahead = clear_face(center + .006 * velocity, face, eye);
			float behind = clear_face(center - .006 * velocity, face, eye);
			climb = blend_rise(climb, vec2(height, (ahead - behind) / .012) / lift);
		}
	}
	ascent += clamp(climb.y * lift / speed, -.52, .52) * speed;
	vec2 slope_dir = normalize(vec2(speed, ascent));
	mat2 pitch = mat2(slope_dir, vec2(-slope_dir.y, slope_dir.x));
	VERTEX.xy = pitch * VERTEX.xy;
	NORMAL.xy = pitch * NORMAL.xy;
	VERTEX.xz = turn * VERTEX.xz + swim / size;
	center.y += lift * climb.x;
	lens_fade = 1. - smoothstep(1.32, 2.05, distance(center, eye) / size);
	if (field_mark.w > 0. && PROJECTION_MATRIX[3][3] < .5) {
		lens_fade = max(lens_fade, target_cover(center, eye, field_mark, size));
	}
	VERTEX.y += (bob + lift * climb.x) / size;
	NORMAL.xz = turn * NORMAL.xz;
	reef_position = (MODEL_MATRIX * vec4(VERTEX, 1.)).xyz;
	skyward = NORMAL.y;
	pigment = COLOR.rgb;
}

void fragment() {
	if (lens_fade > 0. && lens_fade > fract(52.982 * fract(dot(FRAGCOORD.xy, vec2(.06711, .00583))))) discard;
	if (dot(NORMAL, VIEW) < 0.) NORMAL = -NORMAL;
	vec3 ink = pigment;
	float line = 0.;
	float gloss = .44;
	if (min(min(ink.g, ink.b), ink.r) > .82) {
		float x = flank.x;
		float y = flank.y;
		float gold = smoothstep(.54, .82, variety);
		float aa = max(.001, fwidth(x) + .35 * fwidth(y));
		// A bronze or lagoon back fades into a warm pearl belly.
		vec3 back = mix(vec3(.016, .145, .182), vec3(.32, .104, .039), gold);
		vec3 side = mix(vec3(.071, .42, .44), vec3(.78, .355, .065), gold);
		ink = mix(vec3(.72, .68, .49), side, smoothstep(-.098, .035, y));
		ink = mix(ink, back, smoothstep(.024, .145, y));
		float arc = x + .16 * y - 1.8 * y * y;
		float bars = abs(sin(17.2 * arc + .48 + .19 * sin(34. * arc)));
		float mask = 1. - smoothstep(.28, .56 + aa * 10., bars);
		mask *= smoothstep(-.152, -.055, y) * (1. - smoothstep(.106, .165, x));
		ink = mix(ink, ink * .22 + vec3(.008, .025, .036), mask);
		// Fine staggered scale arcs disappear before they alias at play distance.
		vec2 cell = vec2(x * 42., y * 58.);
		cell.x += .5 * mod(floor(cell.y), 2.);
		vec2 tile = fract(cell) - .5;
		float arc_edge = abs(tile.x + .14 - 1.36 * tile.y * tile.y);
		float scale = (1. - smoothstep(.014, .19, arc_edge)) * (1. - smoothstep(.34, .50, abs(tile.y)));
		float scales = (1. - smoothstep(.003, .013, aa)) * (1. - smoothstep(.093, .155, x));
		ink *= 1. + (scale - .16) * .24 * scales;
		float stripe = abs(y - .017 - .019 * cos(12. * x));
		line = (1. - smoothstep(.002, .006 + aa, stripe)) * smoothstep(-.276, -.16, x)
			* (1. - smoothstep(.06, .139, x)) * clamp(.011 / aa, .0, 1.);
		ink = mix(ink, vec3(.39, .79, .74), line * .74);
		// A crescent gill cover and lower jaw. Limit both to the cheek.
		float gill = abs(x - .132 - 4.5 * y * y);
		float lip = abs(y + .006 + .105 * (x - .31));
		float crease = (1. - smoothstep(.002, .006 + aa, gill)) * (1. - smoothstep(.048, .091, abs(y)));
		crease += (1. - smoothstep(.001, .004 + aa, lip)) * smoothstep(.257, .294, x);
		ink *= 1. - .74 * min(1., crease) * clamp(.012 / aa, .0, 1.);
		gloss = .39 + .09 * smoothstep(.015, .13, y);
	} else if (flank.x < .12) {
		// Pigment thins at the ray tips. Preserve the silhouette and depth
		// of an opaque fin without an extra transparent sorting pass.
		float tip = smoothstep(.114, .265, abs(flank.y)) + smoothstep(.30, .47, -flank.x);
		float vein = sin(87. * atan(flank.y, flank.x - .10));
		ink = mix(ink, vec3(.21, .44, .43), .43 * tip);
		ink *= 1. + .10 * vein;
		gloss = .56;
	}
	float exposure = smoothstep(-.23, .68, FRONT_FACING ? skyward : -skyward);
	float shimmer = refracted_light(reef_position, vec2(.012, -.008) * TIME) * exposure;
	ALBEDO = ink * (vec3(.86, .96, 1.) + vec3(.5, 1.32, 1.23) * shimmer);
	METALLIC = .035;
	ROUGHNESS = gloss;
	EMISSION = ink * .074 + vec3(.07, .37, .39) * line * .21;
	EMISSION += vec3(.06, .24, .25) * shimmer * (.3 + ALBEDO);
}

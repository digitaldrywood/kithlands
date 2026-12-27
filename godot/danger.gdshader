shader_type spatial;
render_mode unshaded, cull_disabled, depth_draw_never;
#include "res://rock_seam.gdshaderinc"

uniform bool follow_up = false;
uniform float spill_origin = 0.;
uniform bool rebound = false;
uniform int pattern = 0;
uniform bool arrival = false;
uniform float charge = 0.;
uniform vec4 shelf = vec4(0.);
uniform vec4 bounds = vec4(0.);
varying vec2 floor_pos;

void vertex() {
	floor_pos = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y += clamp(dot(floor_pos, shelf.xy) + shelf.z, 0., shelf.w);
}
void fragment() {
	float d = length(UV * 2.0 - 1.0);
	float aa = clamp(fwidth(d), .004, .035);
	float edge = smoothstep(.87 - aa, .89 + aa, d);
	float rim = 1. - smoothstep(.021 - aa * .5, .032 + aa * .5, abs(d - .937));
	bool spill = spill_origin > 0.;
	float front = mix(spill_origin, .94, charge);
	float wave = 1.0 - smoothstep(.012, .024 + aa, abs(d - front));
	float rising = 1.0 - smoothstep(front - aa, front + aa, d);
	vec3 fill = mix(vec3(.72, .009, .031), vec3(.99, .058, .014), rising);
	// A dark keyline keeps the outer edge distinct on snow and hot lava.
	vec3 ink = mix(fill, vec3(.085, .008, .023), edge);
	vec3 light = vec3(1., .75, .32);
	if (pattern == 1) {
		light = vec3(.86, 1., .27);
	} else if (pattern == 3) {
		light = vec3(.61, 1., 1.);
	} else if (pattern == 4) {
		light = vec3(1., .92, .65);
	}
	float opacity = max(.17 + rising * .16 + charge * .06, max(.89 * edge, .71 * wave));
	bool guardian = pattern >= 7 && pattern <= 16 && !follow_up && !rebound && !arrival && !spill;
	if (guardian) {
		vec2 p = abs(UV * 2. - 1.);
		float r = max(max(p.x, p.y), (p.x + p.y) * .707107);
		float w = min(min(p.x, p.y), abs(p.x - p.y) * .707107);
		float h = r - .68;
		float mark;
		if (pattern == 7) {
			float shard = w + abs(h) * .55 - .098;
			float cut = .031 - w - abs(h) * .46;
			mark = max(shard, cut);
			light = vec3(.68, .91, 1.);
		} else if (pattern == 8) {
			float hammer = max(w - .148, abs(h - .091) - .061);
			float haft = max(w - .032, abs(h + .059) - .105);
			mark = min(hammer, haft);
			light = vec3(1., .68, .21);
		} else if (pattern == 9) {
			float stock = max(w - .094, abs(h - .07) - .026);
			float shank = max(w - .026, abs(h - .005) - .146);
			float hook = max(abs(h + .134 - 4.4 * w * w) - .031, w - .152);
			mark = min(min(stock, shank), hook);
			light = vec3(.39, 1., .92);
		} else if (pattern == 10) {
			float thorn = abs(w - .091 - .38 * h + 3. * h * h) + .21 * h - .031;
			float stem = max(w - .024, abs(h + .031) - .133);
			mark = min(stem, max(thorn, abs(h - .007) - .133));
			light = vec3(.76, 1., .34);
		} else if (pattern == 11) {
			float flame = max(w + .38 * h - .072, length(vec2(w, h + .041)) - .116);
			float tip = max(w + .36 * h - .065, -h);
			float spark = max(abs(w - .109 - .29 * h) + .18 * h - .028, abs(h - .017) - .086);
			mark = min(spark, max(min(flame, tip), .045 - w - .34 * (h + .091)));
			light = vec3(1., .57, .12);
		} else if (pattern == 12) {
			float ice = max(w - .023, abs(h) - .172);
			float branch = max(abs(w * .58 - abs(h)) - .029, w - .137);
			mark = min(ice, branch);
			light = vec3(.43, .94, 1.);
		} else if (pattern == 13) {
			float wing = length(vec2((w - .102) * 1.23, h - w * .6)) - .081;
			float tail = length(vec2(w - .086, h + .074)) - .055;
			mark = min(min(wing, tail), max(w - .02, abs(h) - .128));
			light = vec3(1., .81, .26);
		} else if (pattern == 14) {
			float dome = max(length(vec2(w, h - .036)) - .103, .03 - h);
			float skirt = max(w + .25 * h - .111, abs(h + .023) - .067);
			mark = min(min(dome, skirt), length(vec2(w, h + .134)) - .036);
			light = vec3(1., .83, .49);
		} else if (pattern == 15) {
			float shard = w + abs(h - .043) * .33 - .049;
			float splinter = abs(w - .103 + h * .24) + abs(h + .031) * .36 - .041;
			mark = min(shard, splinter);
			light = vec3(.92, .66, 1.);
		} else {
			float crown = length(vec2(w, h - .042)) - .131;
			float jaw = max(w - .079, abs(h + .081) - .065);
			float eyes = .042 - length(vec2(w - .06, h - .031));
			mark = max(min(crown, jaw), eyes);
			light = vec3(1., .94, .76);
		}
		float border = 1. - smoothstep(.029 - aa, .029 + aa, mark);
		float glyph = 1. - smoothstep(-aa, aa, mark);
		ink = mix(ink, mix(vec3(.04, .005, .02), light, glyph), border);
		opacity = max(opacity, border);
	}
	if ((pattern == 3 || pattern == 4 || pattern == 6 || pattern == 20 || guardian) && !follow_up && !rebound && !arrival) {
		float distance_to_wave = abs(d - charge * .94);
		float shadow = 1. - smoothstep(.045, .06 + aa, distance_to_wave);
		float contrast = shadow * (1. - edge);
		ink = mix(ink, vec3(.12, .008, .026), .52 - .21 * rising);
		ink = mix(ink, vec3(.036, .009, .024), contrast);
		opacity = max(opacity, max(.38 + .19 * rising, contrast));
		wave = 1. - smoothstep(.018 - .35 * aa, .024 + .55 * aa, distance_to_wave);
	}
	if (pattern == 20 && !follow_up && !rebound && !arrival) {
		vec2 p = abs(UV * 2. - 1.);
		float axis = min(p.x, p.y);
		float seam = abs(p.x - p.y) * .707107;
		float band = clamp(round((d - .54) / .125), 0., 2.);
		float taper = smoothstep(.035, .23, seam);
		float crest = abs(d - .54 - .125 * band) - .024 * taper;
		float arc = max(crest, .071 + .04 * (2. - band) - seam);
		float star = min(seam + abs(d - .68) * .29 - .052, axis + abs(d - .66) * .18 - .039);
		float note = min(arc, star);
		float key = 1. - smoothstep(.025 - aa, .025 + aa, note);
		float lit = 1. - smoothstep(-aa, aa, note);
		light = vec3(1., .85, .49);
		vec3 chime = mix(vec3(.64, .44, 1.), vec3(1., .94, .71), rising);
		ink = mix(ink, mix(vec3(.035, .006, .079), chime, lit), key);
		opacity = max(opacity, key);
		wave *= 1. - key;
	}
	if (pattern == 6 && !follow_up && !rebound && !arrival) {
		vec2 p = abs(UV * 2. - 1.);
		float x = min(p.x, p.y) * 1.28;
		float y = (max(p.x, p.y) - .73) * 1.24 + .73;
		float crown = .78 + .28 * x - .78 * x * x;
		float scallop = .62 + .08 * sin(19. * x);
		float wing = max(max(y - crown, max(scallop, .48 + x) - y), x - .32);
		float body = abs(y - .67) * .42 + x - .074;
		float crest = min(wing, body);
		float border = 1. - smoothstep(.031 - aa, .031 + aa, crest);
		float feather = 1. - smoothstep(-aa, aa, crest);
		light = vec3(1., .88, .58);
		vec3 plume = mix(vec3(.38, .16, .58), vec3(.94, .81, 1.), smoothstep(.54, .86, y));
		ink = mix(ink, mix(vec3(.043, .008, .046), plume, feather), border);
		opacity = max(opacity, border);
	}
	if ((pattern == 1 || pattern == 2) && !follow_up && !rebound && !spill) {
		vec2 p = abs(UV * 2. - 1.);
		float x = max(max(p.x, p.y), (p.x + p.y) * .707107);
		float y = min(min(p.x, p.y), abs(p.x - p.y) * .707107);
		float mark = pattern == 1 ? abs(length(vec2(x - .795, y)) - .057) - .021
			: max(.66 + y * 2.6 - x, x - .905);
		float border = 1. - smoothstep(.022 - aa, .022 + aa, mark);
		float glyph = 1. - smoothstep(-aa, aa, mark);
		ink = mix(ink, mix(vec3(.05, .008, .018), light, glyph), border);
		opacity = max(opacity, border);
		wave *= 1. - border;
	}
	if ((pattern == 18 || pattern == 19) && !follow_up && !rebound && !arrival) {
		vec2 p = abs(UV * 2. - 1.);
		float x = max(p.x, p.y);
		float y = min(p.x, p.y);
		float wing = pattern == 19 ? min(y, abs(y - .216)) : y;
		float u = (pattern == 19 && y > .108 ? .758 : .853) - x;
		float head = max(wing - .58 * u, u - .107 - .37 * wing);
		float shaft = max(wing - .019, abs(u - .197) - .104);
		float tail = max(abs(u - .262 - wing * .67) - .021, wing - .056);
		float dart = min(head, min(shaft, tail));
		float outline = 1. - smoothstep(.017 - aa, .025 + aa, dart);
		float point = 1. - smoothstep(-aa, aa, dart);
		light = vec3(.9, .98, 1.);
		vec3 steel = mix(vec3(.56, .87, 1.), vec3(1., .98, .83), smoothstep(.12, .79, charge));
		ink = mix(ink, mix(vec3(.012, .025, .095), steel, point), outline);
		opacity = max(opacity, outline);
		wave *= 1. - outline;
	}
	if (pattern == 17 && !follow_up && !rebound) {
		vec2 p = abs(UV * 2. - 1.);
		float x = max(p.x, p.y);
		float y = min(p.x, p.y);
		float stroke = abs(abs(x - .65 - .65 * y) - .074);
		float mark = max(stroke - .025, y - .185);
		float trim = 1. - smoothstep(.021 - aa, .031 + aa, mark);
		float stripe = 1. - smoothstep(-aa, aa, mark);
		ink = mix(ink, mix(vec3(.052, .014, .005), vec3(1., .72 + .23 * charge, .22), stripe), trim);
		opacity = max(opacity, trim);
	}
	if (pattern == 5 && !follow_up && !rebound) {
		float gap = rock_seam(UV * 2. - 1.);
		float reach = .49 + .37 * charge;
		float depth = 1. - smoothstep(reach - .18, reach, d);
		float split = 1. - smoothstep(.009, .018 + aa, gap);
		float lip = 1. - smoothstep(.027, .038 + aa, gap);
		vec3 ember = mix(vec3(.76, .23, .046), vec3(1., .78, .35), charge);
		ink = mix(ink, mix(ember, vec3(.062, .018, .012), split), lip * depth);
		opacity = max(opacity, .9 * lip * depth);
	}
	if (rebound && !follow_up) {
		vec2 p = abs(UV * 2. - 1.);
		float x = max(p.x, p.y);
		float y = min(p.x, p.y);
		float stem = max(y - .023, abs(x - .589) - .081);
		float fork = max(abs(y - .84 * (x - .65)) - .031, abs(x - .716) - .074);
		float point_tip = .72 * abs(x - .788) + abs(y - .117) - .058;
		float mark = min(min(stem, fork), point_tip);
		float border = 1. - smoothstep(.022 - aa, .022 + aa, mark);
		float glyph = 1. - smoothstep(-aa, aa, mark);
		ink = mix(ink, vec3(.08, .009, .02), border);
		ink = mix(ink, mix(vec3(1., .49, .12), vec3(1., .94, .67), charge), glyph);
		opacity = max(opacity, border * .98);
	}
	if (follow_up || spill) {
		// Fold the disk into eight wedges. Each pair points out of the
		// second hit. Keep the actual damage boundary and timing wave.
		vec2 p = abs(UV * 2. - 1.);
		float x = max(max(p.x, p.y), (p.x + p.y) * .707107);
		float y = min(min(p.x, p.y), abs(p.x - p.y) * .707107);
		float tip = x + .78 * y - .83;
		float stroke = max(abs(abs(tip) - .055) - .024, y - .135);
		float border = 1. - smoothstep(.018 - aa, .018 + aa, stroke);
		float glyph = 1. - smoothstep(-aa, aa, stroke);
		if (spill) {
			float crest = abs(d - front);
			float foam = 1. - smoothstep(.045, .068 + aa, crest);
			ink = mix(ink, vec3(.19, .26, .018), rising * (1. - edge));
			ink = mix(ink, vec3(.028, .031, .008), foam * (1. - edge));
			opacity = max(opacity, foam);
		} else {
			light = vec3(1., .91, .62);
		}
		float rail = 1. - smoothstep(.008, .017 + aa, abs(d - .905));
		float inset = 1. - smoothstep(.005, .019 + aa, abs(y - .209));
		float notch = inset * smoothstep(.70, .87, d) * (1. - rim);
		float cut = max(rail, notch);
		ink = mix(ink, vec3(.102, .013, .018), .55 * (1. - rim));
		ink = mix(ink, spill ? vec3(.57, .82, .055) : vec3(1., .41, .095), cut);
		float backing = spill ? .43 : mix(.22, .43, smoothstep(.0, .45, charge));
		opacity = max(opacity, max(backing + .13 * rising, cut));
		wave *= 1. - cut;
		ink = mix(ink, vec3(.086, .002, .018), border);
		ink = mix(ink, light, glyph);
		wave *= 1. - border;
		opacity = max(opacity, border * .97);
	}
	ALBEDO = mix(ink, light, max(rim, wave * .9 * (1. - edge)));
	float room = 1.;
	if (bounds.z > bounds.x) {
		vec2 gap = min(floor_pos - bounds.xy, bounds.zw - floor_pos);
		float wall = min(gap.x, gap.y);
		room = step(0., wall);
		float band = (1. - smoothstep(1.04, 1.12, wall)) * (1. - smoothstep(.84, .95, d));
		float axis = gap.x < gap.y ? floor_pos.y : floor_pos.x;
		float along = abs(fract(axis * 1.4) - .5);
		float across = abs(wall - .79);
		float gem = along * .57 + across;
		float stroke = min(abs(gem - .184), max(across, .32 - along));
		float filigree = 1. - smoothstep(.018, .052, stroke);
		float coal = 1. - smoothstep(.052, .097, gem);
		vec3 stop = mix(vec3(.125, .009, .004), vec3(.98, .21, .037), filigree);
		stop = mix(stop, vec3(1., .64, .18), coal);
		ALBEDO = mix(ALBEDO, stop, band);
		opacity = max(opacity, band * .94);
	}
	ALPHA = room * (1. - smoothstep(.99 - aa, 1., d)) * opacity;
	if (arrival) {
		vec2 p = abs(UV * 2. - 1.);
		float x = max(p.x, p.y);
		float y = min(p.x, p.y);
		float tips = max(abs(x - y * .82 - mix(.64, .23, charge)) - .046, y - .23);
		float arcs = max(abs(d - .88) - .033, .28 - y);
		float core = abs(p.x + p.y - .118) - .045;
		float mark = min(min(tips, arcs), core);
		float gold = 1. - smoothstep(-aa, aa, mark);
		float outline = 1. - smoothstep(.045 - aa, .045 + aa, mark);
		ALBEDO = mix(vec3(.048, .014, .009), mix(vec3(1., .38, .04), vec3(1., .88, .38), charge), gold);
		ALPHA = max(outline, .25 * (1. - smoothstep(.42, .91, d)));
	}
}

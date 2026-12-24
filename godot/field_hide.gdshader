shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
#include "res://refracted_light.gdshaderinc"
uniform bool kiln_back;
uniform bool towering;
uniform sampler2D texture_field : repeat_enable, filter_linear_mipmap_anisotropic;
uniform bool pelt;
uniform bool newt;
uniform bool kiln_horn;
uniform bool shell;
uniform bool stained;
uniform vec3 coal_center = vec3(0.);
uniform bool winter;
uniform bool wing;
instance uniform float wing_lag = 0.;
uniform bool silk;
uniform bool gel;
uniform bool bell;
uniform bool elite;
uniform bool focused;
uniform bool lootable;
uniform vec3 marking : source_color;
uniform float rough;
uniform float metal;
varying vec3 p;
varying vec3 direction;

void vertex(){
	p = VERTEX;
	// The fingers and membrane bend together from the carpal joint.
	// Use the current wing's elevation, independent of camera or yaw.
	if (wing) {
		float lift = clamp(normalize(MODEL_MATRIX[0].xyz).y + wing_lag, -1., 1.);
		float reach = max(0., abs(p.x)-.39);
		float bend = -lift*reach*1.37;
		float cs=cos(bend), sn=sin(bend);
		vec2 wrist=vec2(sign(p.x)*.39,.35);
		mat2 hinge=mat2(vec2(cs,sn),vec2(-sn,cs));
		VERTEX.xy = wrist + hinge*(p.xy-wrist);
		NORMAL.xy = hinge*NORMAL.xy;
	}
	if (bell && gel && !lootable) {
		// A pair of travelling waves along the creeping edge. Fade out
		// below the rigid pores, mandibles and plant attachments.
		float phase = TIME * 4.3 + MODEL_MATRIX[3].x * .73;
		float wave = sin(p.x * 11.0 + phase) * cos(p.z * 8.0 - phase * .83);
		float rim = 1.0 - smoothstep(.05, .245, p.y);
		VERTEX.xz *= 1.0 + .073 * wave * rim;
		VERTEX.y += .019 * rim * (wave + 1.);
	}
	direction = abs(NORMAL);
}

vec3 relief_normal(vec3 n, mat3 axes, vec3 w, vec2 side, vec2 top, vec2 front, float strength) {
	vec3 slope = vec3(0., side - .5) * w.x
		+ vec3(top.x - .5, 0., top.y - .5) * w.y
		+ vec3(front - .5, 0.) * w.z;
	vec3 bump = normalize(axes[0]) * slope.x
		+ normalize(axes[1]) * slope.y
		+ normalize(axes[2]) * slope.z;
	return normalize(n + (bump - n * dot(bump, n)) * strength);
}

float party_cover(vec3 eye, vec3 ray, vec4 member) {
	member.w = min(.74, member.w * .59);
	member.y += .24;
	return sight_cone(eye, ray, member);
}

float seam_distance(vec3 at, vec3 a, vec3 b){
	vec3 ab = b - a;
	vec3 delta = at - a;
	vec3 nearest = delta - ab * clamp(dot(delta, ab) / dot(ab, ab), 0., 1.);
	return dot(nearest, nearest);
}

float seam_heat(vec3 at, float z){
	float h = .574 - .31 * z * z + .105 * z;
	float width = .306 - .32 * z * z;
	vec3 a = vec3(.074, h, z - .08);
	vec3 b = vec3(.122, h + .008, z - .018);
	vec3 c = vec3(width * .765, h - .064, z + .023);
	vec3 d = vec3(width * .902, h - .139, z + .045);
	float radius2 = min(seam_distance(at, a, b), min(seam_distance(at, b, c), seam_distance(at, c, d)));
	float heat = max(0., 1. - radius2 * 185.);
	return heat * heat * (.86 + .14 * sin(TIME * 3.6 - z * 12.));
}

void fragment(){
	if (towering && !lootable && PROJECTION_MATRIX[3][3] < .5 && field_lead.w > 0.) {
		vec3 ray = mat3(INV_VIEW_MATRIX) * VERTEX;
		float cover = party_cover(CAMERA_POSITION_WORLD, ray, field_lead);
		cover = max(cover, party_cover(CAMERA_POSITION_WORLD, ray, field_second));
		cover = max(cover, party_cover(CAMERA_POSITION_WORLD, ray, field_third));
		float pattern = fract(52.982 * fract(dot(FRAGCOORD.xy, vec2(.06711, .00583))));
		if (cover > .14 + .75 * pattern) discard;
	}
	// Use the smooth authored silhouette before detail normals add fibre noise.
	float grazing=abs(dot(NORMAL,VIEW));
	// The coordinate frame follows each articulated mesh. Vary the lay of
	// the fibres with the plane so that they flow back along the flank.
	vec3 w = pow(direction, vec3(4.));
	w /= max(0.0001, dot(w,vec3(1.0)));
	vec2 stretch = pelt ? vec2(1.92, 1.38) : vec2(1.68);
	if (newt) stretch = vec2(1.48, 1.19);
	vec4 side = texture(texture_field, p.yz*stretch);
	vec4 top = texture(texture_field, p.xz*stretch);
	vec4 front = texture(texture_field, p.xy*stretch);
	vec4 detail = side*w.x + top*w.y + front*w.z;
	float value = dot(COLOR.rgb, vec3(.21,.72,.07));
	vec3 hide = mix(vec3(value), COLOR.rgb, 0.81);
	if (winter) hide = mix(hide, vec3(.76,.83,.94)*(.62+value*.56), smoothstep(.025,.13,value));
	float variation = pelt ? detail.b - .768 : clamp(detail.a - 0.53,-0.29,0.33);
	float occlusion = mix(0.83,1.,detail.b);
	ALBEDO = hide * (0.88 + variation*(pelt ? 1.19:0.74))*occlusion;
	ROUGHNESS = clamp(rough - variation*0.38,0.12,1.);
	METALLIC = metal;
	if (dot(NORMAL,VIEW)<0.) NORMAL=-NORMAL;
	float strength = pelt ? 1.25 : .19;
	AO = pelt ? detail.b : 1.;
	RIM = pelt ? .13 * detail.b : 0.;
	RIM_TINT = .76;
	if (pelt) {
		ROUGHNESS = detail.a;
		SPECULAR = .28;
	}
	// Both patterns use mesh space, so the markings turn with the limb.
	// Attenuate at gameplay distances before the small bands alias.
	if (newt || shell) {
		float near_detail = 1.0 - smoothstep(.004, .019, length(fwidth(p)));
		float fold = sin(31.0*p.z + 7.0*p.y + 1.4*sin(18.0*p.x));
		float spots = sin(49.0*p.x + 3.0*fold) * sin(37.0*p.y + 29.0*p.z);
		if (newt) {
			// Raised skin islands bordered by darker grooves and russet flecks.
			float ridge = smoothstep(.84, .99, detail.b);
			float fleck = smoothstep(.51, .91, spots + variation) * near_detail;
			ALBEDO *= mix(.48, 1.12, ridge) * (1.0 + .16 * fold);
			ALBEDO += vec3(.25, .072, .016) * fleck * ridge;
			strength *= 5.2;
			ROUGHNESS = clamp(detail.a - .14*ridge, .32, .79);
		} else {
			// Thin pale growth lines and bands of deep blue at the shell edge.
			float stripe = sin(96.0*p.z + 29.0*p.y + 2.5*fold + 3.0*variation);
			float rim = pow(1.0 - clamp(grazing, 0.0, 1.0), 2.);
			float bead = smoothstep(.61, .9, spots + variation) * near_detail;
			ALBEDO *= mix(vec3(.56,.67,.73), vec3(.98), smoothstep(-.95, .4, fold));
			ALBEDO += vec3(.087,.14,.12) * bead;
			ALBEDO *= 1.0 + .16 * stripe * near_detail;
			ROUGHNESS = clamp(.36 + .09*stripe*near_detail - .48*variation, .22, .66);
			strength *= 1.85;
			EMISSION += vec3(.012,.075,.084) * rim;
			if (stained) {
				float drip = .11 * pow(max(0., sin(44. * p.x + 19. * p.z + fold)), 4.);
				float edge = p.y + drip + .065 * spots + variation * .2;
				float stain = smoothstep(.194, .213, edge) * (1. - smoothstep(.49, .56, p.y));
				vec3 ink = OUTPUT_IS_SRGB ? vec3(.045,.19,.83) : vec3(.004,.035,.66);
				ALBEDO = mix(ALBEDO, ink * (.94 + .3 * fold + variation), .96 * stain);
				ROUGHNESS = mix(ROUGHNESS, .17, stain);
				EMISSION += ink * stain * (.13 + rim * .28);
			}
		}
	}
	if (OUTPUT_IS_SRGB && (newt || kiln_horn)) {
		float warmth = smoothstep(.008, .06, COLOR.r - COLOR.b);
		float lift = kiln_horn ? .49 : mix(.32, .37, warmth);
		ALBEDO = mix(ALBEDO, sqrt(max(ALBEDO, vec3(0.))), lift);
		if (!kiln_horn) {
			ALBEDO *= mix(vec3(1.12, 1., 1.08), vec3(1.21, .79, .95), warmth);
			SPECULAR = mix(.37, .5, warmth);
		}
	}
	NORMAL = relief_normal(NORMAL, mat3(VIEW_MATRIX) * mat3(MODEL_MATRIX), w, side.rg, top.rg, front.rg, strength);
	if(gel){
		// Pale moss trapped behind the wet skin, with a grazing-angle sheen.
		float edge = pow(1.-clamp(dot(NORMAL,VIEW),0.,1.),3.);
		ALBEDO *= vec3(0.71,0.68,0.49);
		ALBEDO += vec3(.035,.049,.003)*smoothstep(.61,.78,detail.a);
		float cells = smoothstep(.38,.63,detail.a);
		ALBEDO = mix(ALBEDO, ALBEDO*vec3(.47,.72,.74), cells*.59);
		ROUGHNESS = .24+variation*.25;
		SPECULAR = .69;
		EMISSION = vec3(.05,.15,.068)*edge;
	}
	if (silk) {
		float glancing=pow(1.-clamp(dot(NORMAL,VIEW),0.,1.),2.);
		ROUGHNESS=.65-variation*.22;
		EMISSION+=ALBEDO*(.047+glancing*.28);
	}
	if(elite){
		// Name-specific pigment with broken bands along the flank.
		float bands = sin(p.y*27.0+sin(p.x*11.0)*2.0+p.z*8.0+variation*2.5);
		float raised = smoothstep(.54,.93,bands);
		float pigment = dot(ALBEDO,vec3(.21,.72,.07));
		vec3 dye = marking*(.24+pigment*1.24);
		ALBEDO = mix(ALBEDO,dye, (.43+.48*raised)*smoothstep(.01,.15,value));
		METALLIC = min(1.,METALLIC+.22*raised);
		EMISSION += marking*raised*.081;
	}
	if (shell) {
		vec3 surface = (INV_VIEW_MATRIX * vec4(VERTEX, 1.)).xyz;
		float skyward = (mat3(INV_VIEW_MATRIX) * NORMAL).y;
		float shimmer = refracted_light(surface, tide_drift(TIME)) * smoothstep(-.23, .68, skyward);
		ALBEDO *= vec3(.86, .96, 1.) + vec3(.5, 1.32, 1.23) * shimmer;
		EMISSION += vec3(.06, .24, .25) * shimmer * (.3 + ALBEDO);
	}
	if (kiln_back) {
		vec3 at = vec3(abs(p.x), p.y + .365, p.z);
		float z = clamp(floor((p.z + .4685) / .137), 0., 4.) * .137 - .451;
		float reflected = max(seam_heat(at, z), seam_heat(at, z + .137));
		EMISSION += vec3(.55, .091, .012) * reflected * occlusion;
	}
	if (coal_center.z > 0.) {
		float heat = 1. - smoothstep(.11, .34, distance(p, coal_center));
		EMISSION += vec3(.88, .164, .012) * heat * heat;
	}
	if (lootable) {
		// The same finish follows each moving part. Keep the central
		// pigment legible while the rim catches a slow amber pulse.
		float pulse = .80 + .20 * sin(TIME * 3.0);
		// Widen the band as the silhouette shrinks at field zoom.
		float wide = smoothstep(5.2, 11.4, -VERTEX.z);
		float band = OUTPUT_IS_SRGB ? .58 : .37;
		float edge = 1.0 - smoothstep(.04, mix(band, .80, wide), grazing);
		vec3 gold = OUTPUT_IS_SRGB ? vec3(.65,.34,.075) : vec3(1.02,.40,.055);
		float fill = OUTPUT_IS_SRGB ? .085 : .012;
		EMISSION += gold * (mix(fill, .15, wide) + (.84 + .34 * wide) * edge) * pulse;
	}
	if(focused){
		// Warm reflected light on grazing facets. At portrait distance
		// the existing shell ridges, wing veins and fur carry the outline.
		float wide=smoothstep(2.8,8.8,-VERTEX.z);
		float trace=1.-smoothstep(.01,.54+.10*wide,grazing);
		if (wing && silk) {
			float thin = smoothstep(.05, .29, COLOR.r);
			vec3 transmitted = OUTPUT_IS_SRGB ? vec3(.38,.145,.051) : vec3(.25,.061,.017);
			EMISSION += transmitted * wide * (.20 + .80 * thin) * (.73 + variation);
		}
		vec3 edge=OUTPUT_IS_SRGB ? vec3(.54,.31,.14) : vec3(.48,.26,.091);
		EMISSION+=edge*(wide*trace);
	}
}

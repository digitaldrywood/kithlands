shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"

varying vec3 point;

uniform sampler2D forged : repeat_enable, filter_linear_mipmap;
uniform bool kiln = false;
uniform bool pan = false;
uniform bool spirit = false;
uniform bool coals = false;
varying vec2 column;
varying float height;
varying float flame;

void vertex() {
	column = VERTEX.xz;
	height = VERTEX.y;
	flame = step(.97, COLOR.r);
	if (kiln) {
		float bed = pan ? .35 : 1.53;
		float radius = pan ? .49 : .37;
		flame = smoothstep(.22, .84, COLOR.r) * step(bed, height) * (1. - step(1.75, height)) * (1. - step(radius, length(column)));
	} else if (coals && flame > .5) VERTEX.y = 1.67 + (height - 1.72) * .15;
	point = (MODEL_MATRIX * vec4(VERTEX, 1.)).xyz;
}

void fragment() {
	float tip = pan ? smoothstep(.43, .91, height) : smoothstep(1.53, 2.43, height);
	float facing = abs(dot(NORMAL, VIEW));
	float facet = .65 + .35 * facing;
	vec3 fire = mix(vec3(1.48, .89, .32), vec3(1.17, .14, .01), tip) * facet;
	if (coals) fire = mix(vec3(.23,.012,.002), vec3(1.64,.29,.012), tip) * facet;
	float gilt = smoothstep(.25, .72, COLOR.r);
	float seam = min(abs(height - .10), min(abs(height - 1.14), abs(height - 1.58)));
	float width = max(.004, fwidth(height) * .6);
	if (coals && cuts_combat_view(point,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	float ring = 1. - smoothstep(.025 - width, .025 + width, seam);
	vec3 metal = mix(COLOR.rgb, vec3(.81, .42, .11), ring);
	if (coals && !pan && height < 1.18) {
		float angle = atan(column.y, column.x + .00001);
		float reed = .5 + .5 * cos(angle * 24.);
		float shaft = smoothstep(.14, .26, height) * (1. - smoothstep(.97, 1.08, height));
		float collar = min(abs(height - .19), abs(height - 1.035));
		float edge = 1. - smoothstep(.012 - width, .012 + width, collar);
		float inlay = abs(height - .96) + abs(sin(angle * 4.)) * .13;
		float band = 1. - smoothstep(.009 - width, .009 + width, abs(inlay - .107));
		metal *= 1. + shaft * (.77 * reed - .32);
		metal = mix(metal, vec3(.59,.284,.091), max(edge, band) * .91);
	}
	ALBEDO = metal * mix(.88, .12, flame);
	ROUGHNESS = mix(.51, .33, gilt);
	METALLIC = .67 * (1. - flame);
	float edge = (1. - facing) * (1. - facing);
	vec3 reflected = metal * (.24 + .30 * smoothstep(1.1, 1.9, height) + .38 * edge);
	reflected += vec3(.018, .25, .27) * (1. - smoothstep(0., .69, height)) * (.46 + edge);
	reflected += vec3(.16, .047, .008) * smoothstep(.74, 1.8, height) * (.5 + edge);
	if (kiln) {
		vec2 uv = point.xz + vec2(.37, .93) * point.y;
		vec4 wear = texture(forged, uv * 1.8);
		float patina = clamp(wear.b * .76 + wear.r * .55 - .19, .0, 1.);
		float lip = pan ? smoothstep(.28, .43, height) : smoothstep(1.18, 1.67, height);
		vec3 bronze = mix(vec3(.10,.067,.055), vec3(.61,.33,.13), patina);
		metal = mix(metal * .71, bronze, .36 + .38 * lip);
		ALBEDO = metal * (.45 + .63 * wear.b);
		ROUGHNESS = .31 + .53 * wear.a;
		reflected = metal * (.13 + .24 * edge) + vec3(.41,.095,.009) * lip * lip * (.32 + patina);
		vec4 charred = texture(forged, uv * 3.6);
		float crust = smoothstep(.35, .63, charred.r + .37 * (wear.g - .5));
		float core = 1. - smoothstep(.06, pan ? .48 : .29, length(column));
		fire = mix(vec3(.061,.014,.008), vec3(1.45,.22,.009), crust);
		fire += vec3(.64,.23,.019) * core * (.23 + .77 * crust);
		if (pan || (height > 1.529 && height < 1.75 && length(column) < .374)) {
			float ash = smoothstep(.423, .47, height - (pan ? 0. : 1.192)) * (1. - flame);
			fire = mix(vec3(.87,.068,.003), vec3(1.82,.49,.028), crust) * (.78 + .22 * core);
			METALLIC *= 1. - ash;
			reflected *= .12 + .88 * flame;
			reflected += vec3(.105,.019,.004) * lip * (1. - ash);
			ALBEDO = mix(ALBEDO, COLOR.rgb * (.34 + .93 * crust), ash);
			ROUGHNESS = mix(ROUGHNESS, .92, ash);
		} else {
			float guard = smoothstep(1.59, 1.64, height);
			ALBEDO = mix(ALBEDO, COLOR.rgb * (.67 + .74 * wear.b), .64);
			reflected *= .32;
			reflected += vec3(.28,.056,.004) * lip * (.18 + edge) * (1. - guard * .44);
		}
		ALBEDO *= 1. - .82 * flame;
	}
	if (spirit) {
		reflected = reflected.bgr * vec3(.6,1.,1.3) + vec3(.003,.16,.23) * smoothstep(1.16,1.68,height);
		fire = mix(vec3(.002,.052,.17), vec3(.019,.87,1.56), tip) * facet;
	}
	EMISSION = mix(reflected, fire, flame);
	if (OUTPUT_IS_SRGB && spirit) EMISSION = sqrt(max(EMISSION, vec3(0.)));
}

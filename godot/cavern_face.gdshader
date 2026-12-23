shader_type spatial;
render_mode ambient_light_disabled, cull_back;
#include "res://sightline.gdshaderinc"
uniform sampler2D geology : repeat_enable, filter_linear_mipmap_anisotropic;
uniform bool resin;
varying vec3 rock;
varying vec3 face;
varying float wall_visibility;

void vertex(){
	rock = (MODEL_MATRIX * vec4(VERTEX,1.)).xyz;
	face = MODEL_NORMAL_MATRIX * NORMAL;
	vec2 eye = CAMERA_POSITION_WORLD.xz - MODEL_MATRIX[3].xz;
	float clearance = dot(UV2 - eye, normalize(UV2));
	wall_visibility = smoothstep(1.4, 2.25, clearance);
}
void fragment(){
	if (wall_visibility < 1.) {
		float pattern = fract(52.982 * fract(dot(FRAGCOORD.xy, vec2(.06711,.00583))));
		if (pattern >= wall_visibility) discard;
	}
	if (cuts_view(rock, CAMERA_POSITION_WORLD, FRAGCOORD.xy, PROJECTION_MATRIX)) discard;
	vec2 bedding = vec2(UV.x + rock.z * .06, UV.y + sin(UV.x * .61) * .16);
	vec2 uv = bedding * vec2(.092, .168);
	vec4 strata = texture(geology, uv);
	vec2 tilt = vec2(bedding.x + .19*bedding.y, bedding.y - .14*bedding.x);
	vec4 split = texture(geology, tilt * vec2(.183,.071) + strata.gr*.042);
	vec2 axis = normalize(UV2);
	vec2 light_step = vec2(dot(vec2(-axis.y,axis.x),vec2(.38,-.14)),.65);
	vec4 uphill = texture(geology, uv + light_step * vec2(.008,.014));
	float relief = clamp((strata.g - uphill.g) * 1.7, -.32, .38);
	float ledge = strata.g * .7 + split.g * .3;
	float fissure = smoothstep(.055,.48,strata.r);
	float seam = smoothstep(.08,.44,split.r) * smoothstep(.38,.64,strata.g);
	float rim = clamp(.54 + dot(normalize(face),vec3(.38,.65,-.14)) + relief,.12,1.);
	float wet = 1. - smoothstep(-1.85,.55,rock.y + (ledge-.5)*1.3);
	vec3 stone = resin ? vec3(.095,.047,.044) : vec3(.028,.062,.084);
	vec3 mineral = resin ? vec3(.68,.166,.022) : vec3(.035,.32,.42);
	vec3 haze = resin ? vec3(.022,.008,.017) : vec3(.006,.016,.032);
	vec3 color = stone * rim * (.12 + 1.48 * ledge) * (1. - .73*fissure) * (1. - .35*wet);
	color += mineral * (seam * (.18 + .54*split.r) + .018 + wet * (.14 + .48*strata.a));
	color = mix(color,haze,smoothstep(3.,10.,rock.y)*.86);
	color *= .42 + .58*smoothstep(-2.,2.,rock.y);
	EMISSION = color;
	if (OUTPUT_IS_SRGB) {
		float vein = smoothstep(.045, .23, max(color.r, max(color.g, color.b)));
		EMISSION = sqrt(color) * mix(.53, 1., vein);
	}
	vec3 pigment = mix(stone * 3.4, mineral, seam * .46);
	pigment *= (.38 + ledge) * (1. - .71*fissure);
	ALBEDO = OUTPUT_IS_SRGB ? sqrt(pigment) : pigment;
	ROUGHNESS = mix(.89, .37, wet);
	vec3 slope = vec3(-axis.y, .0, axis.x) * (split.g - .5) * .38;
	slope.y = relief * 1.15;
	NORMAL = normalize(NORMAL + mat3(VIEW_MATRIX) * slope);
}

void light(){
	if (!LIGHT_IS_DIRECTIONAL) {
		float facing = max(0., dot(NORMAL, LIGHT));
		vec3 irradiance = LIGHT_COLOR * ATTENUATION * facing / PI;
		DIFFUSE_LIGHT += irradiance;
		float sheen = pow(max(0., dot(NORMAL, normalize(LIGHT + VIEW))), 18.);
		SPECULAR_LIGHT += irradiance * sheen * (1. - ROUGHNESS) * .42;
	}
}

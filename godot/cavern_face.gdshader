shader_type spatial;
render_mode unshaded, cull_back;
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
	vec4 strata = texture(geology, UV * vec2(.117,.094));
	vec2 tilt = vec2(UV.x + .19*UV.y, UV.y - .14*UV.x);
	vec4 split = texture(geology, tilt * vec2(.183,.071) + strata.gr*.042);
	float ledge = strata.g * .42 + split.g * .44 + strata.b * .14;
	float fissure = smoothstep(.32,.68,split.a) * smoothstep(.19,.67,strata.g);
	float glow = .42 + .58 * smoothstep(.05,.49,strata.r);
	float rim = clamp(.54 + dot(normalize(face),vec3(.38,.65,-.14)),.12,1.);
	vec3 stone = resin ? vec3(.095,.047,.044) : vec3(.028,.062,.084);
	vec3 mineral = resin ? vec3(.68,.166,.022) : vec3(.035,.32,.42);
	vec3 haze = resin ? vec3(.022,.008,.017) : vec3(.006,.016,.032);
	vec3 color = stone * rim * (.28 + 1.13 * ledge) + mineral * glow * (fissure + .024);
	color = mix(color,haze,smoothstep(3.,10.,rock.y)*.86);
	color *= .42 + .58*smoothstep(-2.,2.,rock.y);
	ALBEDO = OUTPUT_IS_SRGB ? sqrt(color) : color;
}

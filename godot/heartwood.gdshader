shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
uniform sampler2D grain : repeat_enable, filter_linear_mipmap_anisotropic;
uniform vec3 tint = vec3(1.0);
uniform float glow = 1.0;
varying float height;
varying vec3 world_position;

void vertex() {
	height = VERTEX.y;
	world_position = (MODEL_MATRIX * vec4(VERTEX, 1.)).xyz;
}

void fragment() {
	if (cuts_combat_view(world_position, CAMERA_POSITION_WORLD, FRAGCOORD.xy, PROJECTION_MATRIX)) discard;
	vec4 oak = texture(grain, UV);
	NORMAL_MAP = vec3(oak.rg, 1.);
	NORMAL_MAP_DEPTH = .82;
	float ridges = smoothstep(.71, 1.08, UV2.y);
	float under = smoothstep(-.06, .38, height);
	float cut = sin(TAU*UV.x*5.0 + sin(UV.y*3.0) + 2.0*oak.a);
	float sap = smoothstep(.85,.995,cut) * smoothstep(.47,.7,oak.a)
			* smoothstep(.16,.28,UV2.x) * under;
	vec3 bark = mix(vec3(.068,.021,.014), vec3(.36,.178,.072), ridges);
	ALBEDO = tint * bark * (.28+1.12*oak.a) * oak.b * (.58+.42*under);
	ROUGHNESS = .91 - .57*sap;
	AO = oak.b * (.55 + .45*ridges);
	float veins = smoothstep(.84,.98,cut) * smoothstep(.28,.65,oak.a) * smoothstep(.5,2.0,height);
	EMISSION = vec3(2.2,.57,.038) * (sap * min(glow,1.) + veins * max(glow-1.,0.));
}

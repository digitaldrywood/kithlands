shader_type spatial;
render_mode unshaded, skip_vertex_transform, blend_mix, depth_draw_never, fog_disabled, shadows_disabled;

uniform vec3 air : source_color;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
uniform float visibility = 1.;
varying vec3 edge;

void vertex() {
	edge = VERTEX + vec3(CAMERA_POSITION_WORLD.x, 8., CAMERA_POSITION_WORLD.z);
	VERTEX = (VIEW_MATRIX * vec4(edge, 1.)).xyz;
}

void fragment() {
	vec3 ray = edge - CAMERA_POSITION_WORLD;
	vec3 ridge = CAMERA_POSITION_WORLD + ray * 2.1;
	vec3 wood = CAMERA_POSITION_WORLD + ray * 1.32;
	float roll = texture(grain, ridge.xz * .005).r;
	float folds = texture(grain, ridge.xz * .024).r;
	float hill = 2.4 + 8.4 * smoothstep(.28, .74, roll) + 2.6 * folds;
	float high = 1. - smoothstep(hill - .32, hill + .32, ridge.y);
	float stand = texture(grain, wood.xz * .009).r;
	float leaf = texture(grain, wood.xz * .052).r;
	float tips = texture(grain, wood.xz * .154).r;
	float bank = 1.2 + 3.2 * smoothstep(.28, .68, stand);
	float crowns = bank + 1.7 * leaf + .48 * tips + 1.45 * smoothstep(.56, .73, leaf);
	float fringe = 1. - smoothstep(crowns - .095, crowns + .095, wood.y);
	float shade = smoothstep(bank - 2., crowns, wood.y);
	float detail = texture(grain, wood.xz * .032 + vec2(.002, -.014) * wood.y).r;
	vec3 slope = air * mix(vec3(.48, .60, .69), vec3(.74, .81, .82), folds);
	vec3 canopy = air * mix(vec3(.25, .41, .43), vec3(.56, .66, .56), .43 * shade + .57 * detail);
	float cover = fringe * (.64 + .26 * stand);
	float mist = smoothstep(.0, 2.6, edge.y);
	ALBEDO = mix(slope, canopy, cover);
	ALPHA = visibility * mist * max(.62 * high, cover);
}

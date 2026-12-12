shader_type spatial;
render_mode unshaded, cull_disabled, fog_disabled, depth_draw_never;
uniform sampler2D scene : hint_screen_texture, repeat_disable, filter_linear;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;
varying vec2 river;

void vertex() {
	river = (MODEL_MATRIX * vec4(VERTEX, 1.)).xz;
	VERTEX.y += .58;
}

void fragment() {
	// A low sheet of rising air refracts just the submerged channel.
	// Mask out dry land, foreground geometry (depth test) and distant hills.
	float mask = smoothstep(.024, .39, -.244 - UV.y) * (1. - smoothstep(13., 23., -VERTEX.z));
	if (mask < .01) {
		discard;
	}
	vec2 p = river * vec2(.097, .067);
	vec2 wave = vec2(texture(grain, p + vec2(.013, -.097) * TIME).r,
		texture(grain, p.yx + vec2(-.061, .027) * TIME).r) - .5;
	vec2 bend = wave * vec2(6., 4.) * mask / VIEWPORT_SIZE;
	ALBEDO = texture(scene, SCREEN_UV + bend).rgb;
	ALPHA = .81 * mask;
}

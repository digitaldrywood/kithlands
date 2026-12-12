shader_type canvas_item;
render_mode unshaded;
uniform sampler2D homeland : source_color, filter_linear, repeat_disable;

void fragment() {
	vec2 aspect = SCREEN_PIXEL_SIZE / min(SCREEN_PIXEL_SIZE.x, SCREEN_PIXEL_SIZE.y);
	vec2 p = (UV - 0.5) / aspect;
	vec3 scenery = texture(homeland, p + 0.5).rgb;
	float lum = dot(scenery, vec3(0.25, 0.6, 0.15));
	float ring = smoothstep(0.30,0.82,length(UV - 0.5));
	vec3 ink = vec3(0.021, 0.039, 0.066);
	vec3 light = mix(vec3(lum), scenery, 0.71) * vec3(0.24, 0.26, 0.29);
	float glow = (1.0 - smoothstep(0.0, 0.5, abs(UV.x - 0.5))) * (1.0 - UV.y);
	COLOR = vec4(ink + light * (0.95 - 0.77 * ring) + glow * vec3(0.09,0.065,0.03), 1.0);
}

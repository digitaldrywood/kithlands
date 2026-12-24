shader_type spatial;
render_mode depth_draw_never, cull_disabled, specular_disabled;

varying vec3 stamp;

void vertex() {
	stamp = INSTANCE_CUSTOM.rgb;
}

void fragment() {
	vec2 p = (UV - .5) * vec2(2.44, 4.08);
	p.x *= mix(-1., 1., stamp.y);
	float grain = sin(23. * p.x + 7. * p.y) * sin(19. * p.y - 11. * stamp.z);
	vec2 front = vec2(p.x + .07 - .08 * p.y, p.y - .69);
	float toe = length(max(abs(front) - vec2(.19, .37), vec2(0.))) - .54;
	toe += .18 * smoothstep(.25, .82, -front.y) * smoothstep(-.52, .3, -front.x);
	vec2 back = abs(vec2(p.x - .035, p.y + 1.02));
	float heel = length(max(back - vec2(.32, .18), vec2(0.))) - .33;
	float edge = min(toe, heel) + .058 * grain;
	float aa = clamp(fwidth(edge), .034, .32);
	float press = 1. - smoothstep(-aa, aa, edge);
	float lip = 1. - smoothstep(.04, .13 + aa, abs(edge - .08));
	float tread = smoothstep(.25, .86, cos(15. * p.y + abs(p.x) * 7.)) * (1. - smoothstep(.055, .23, aa));
	vec3 bed = mix(vec3(.15, .22, .34), vec3(.27, .36, .49), tread);
	ALBEDO = mix(vec3(.69, .81, .95), bed, press);
	ROUGHNESS = .89;
	ALPHA = stamp.x * (.59 + .09 * grain) * max(press, .69 * lip);
}

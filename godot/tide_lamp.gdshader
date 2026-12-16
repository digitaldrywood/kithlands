shader_type spatial;

uniform float flame : hint_range(0.0, 1.2) = 0.;
varying float pane;
varying vec3 local;

void vertex() {
	pane = step(.93, COLOR.r);
	local = VERTEX;
}

void fragment() {
	float height = smoothstep(-.31, .30, local.y);
	float core = 1. - smoothstep(.03, .32, abs(local.y + .065));
	float ribs = abs(sin(atan(local.z, local.x + .0001) * 10.));
	vec3 glass = mix(vec3(.018,.045,.061), vec3(.068,.13,.14), height);
	vec3 warmth = mix(vec3(1.,.18,.018), vec3(1.,.78,.27), core);
	ALBEDO = mix(COLOR.rgb, mix(glass, warmth, min(1., flame)), pane);
	ROUGHNESS = mix(.54, .21, pane);
	METALLIC = .58 * (1. - pane);
	EMISSION = warmth * pane * flame * (1.3 + 2.7 * core) * (.87 + .13 * ribs);
}

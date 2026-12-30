shader_type spatial;
render_mode unshaded, shadows_disabled;

uniform float remaining : hint_range(0., 1.) = 1.;
varying vec2 edge;

void vertex() {
	edge = VERTEX.xz;
}

void fragment() {
	float arc = atan(edge.x, -edge.y + .00001) / TAU + .5;
	float charred = step(remaining, arc);
	float stitches = smoothstep(.45, .55, fract(arc * 64.));
	vec3 soot = mix(vec3(.11, .043, .018), vec3(.35, .14, .043), stitches);
	ALBEDO = mix(COLOR.rgb, soot, charred);
}

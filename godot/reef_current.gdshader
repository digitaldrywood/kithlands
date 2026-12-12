shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"

// Swim up over the party. Compute a shared offset for the entire animal
// so crossing the sight line never punches holes in the fins.
float rise(vec3 center, vec4 subject, vec3 eye) {
	if (subject.w <= 0.) return 0.;
	vec3 to_eye = eye - subject.xyz;
	float t = clamp((center.y - subject.y) / max(to_eye.y, .1), .0, .88);
	vec2 gap = center.xz - (subject.xz + to_eye.xz * t);
	return 1. - smoothstep(.35, 3.15, length(gap) / subject.w);
}

varying vec3 pigment;
varying vec2 flank;
varying float variety;

void vertex() {
	float seed = INSTANCE_CUSTOM.r * 6.28318;
	float phase = TIME*.39 + seed + INSTANCE_CUSTOM.g*1.24;
	phase += .11*sin(phase*3.);
	float size = length(MODEL_MATRIX[0].xyz);
	float beat = TIME*(6.3+INSTANCE_CUSTOM.a*1.64) + INSTANCE_CUSTOM.b*9. + VERTEX.x*7.;
	flank = VERTEX.xy;
	variety = INSTANCE_CUSTOM.b;
	float tail = 1.-smoothstep(-.52,.12,VERTEX.x);
	VERTEX.z += sin(beat)*tail*tail*.152;
	VERTEX.y += .029*tail*cos(beat);
	float wide = 3.24 + .63*INSTANCE_CUSTOM.b;
	float deep = 1.45 + .53*INSTANCE_CUSTOM.a;
	vec2 tangent = normalize(vec2(-wide*sin(phase),deep*cos(phase)));
	mat2 turn = mat2(tangent,vec2(-tangent.y,tangent.x));
	float tilt = .34*sin(phase*2.+seed);
	mat2 bank = mat2(vec2(cos(tilt),sin(tilt)),vec2(-sin(tilt),cos(tilt)));
	VERTEX.yz = bank*VERTEX.yz;
	NORMAL.yz = bank*NORMAL.yz;
	vec2 swim = vec2(wide*cos(phase),deep*sin(phase));
	vec3 center = MODEL_MATRIX[3].xyz + vec3(swim.x, 0., swim.y);
	float lift = max(rise(center, field_lead, CAMERA_POSITION_WORLD), rise(center, field_second, CAMERA_POSITION_WORLD));
	lift = max(lift, max(rise(center, field_third, CAMERA_POSITION_WORLD), rise(center, field_mark, CAMERA_POSITION_WORLD)));
	VERTEX.xz = turn*VERTEX.xz + swim/size;
	VERTEX.y += lift * (1.45 + .47*INSTANCE_CUSTOM.g) / size;
	VERTEX.y += (.29*cos(phase*2.+INSTANCE_CUSTOM.g*1.1) + .16*sin(seed+phase))/size;
	NORMAL.xz = turn*NORMAL.xz;
	pigment = COLOR.rgb;
}

void fragment() {
	if(dot(NORMAL,VIEW)<0.) NORMAL = -NORMAL;
	vec3 ink = pigment;
	float glow = 0.;
	if(min(min(ink.g,ink.b),ink.r)>.82) {
		float line = flank.x + .28*flank.y - 1.5*flank.y*flank.y;
		float stripe = abs(sin(18.6*line-.47));
		float band = smoothstep(.36,.54,stripe);
		vec3 blue = vec3(.006,.032,.107);
		vec3 jasper = mix(vec3(.02,.42,.56),vec3(.97,.29,.036),step(.68,variety));
		vec3 nacre = mix(vec3(.96,.92,.66),jasper,smoothstep(-.08,.12,flank.y));
		ink = mix(blue,nacre,band);
		glow = 1.-smoothstep(.004,.018,abs(flank.y-.043-.03*cos(flank.x*13.)));
		ink += vec3(.035,.56,.71)*glow;
	}
	ALBEDO = ink;
	METALLIC = .23;
	ROUGHNESS = .32;
	EMISSION = ink*.19 + vec3(.11,.85,1.)*glow*.86;
}

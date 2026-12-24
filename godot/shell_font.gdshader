shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"

uniform vec3 wick;
uniform bool raft;
varying vec3 world;
varying vec3 local;
varying vec3 face;
varying vec2 offset;

void vertex() {
	local = VERTEX;
	world = (MODEL_MATRIX * vec4(VERTEX, 1.)).xyz;
	offset = world.xz - MODEL_MATRIX[3].xz;
	face = NORMAL;
}

void fragment() {
	if (cuts_combat_view(world, CAMERA_POSITION_WORLD, FRAGCOORD.xy, PROJECTION_MATRIX)) discard;
	if (dot(NORMAL, VIEW) < 0.) NORMAL = -NORMAL;
	float grain = sin(dot(local,vec3(76.,95.,53.))) * sin(dot(local,vec3(-153.,107.,27.)));
	ALBEDO = COLOR.rgb * (.37 + .037 * grain);
	ROUGHNESS = .68;
	SPECULAR = .24;
	if (raft) {
		if (local.y < .115) {
			float fibers = .68 + .18*sin(247.*local.z+grain) + .12*grain;
			ALBEDO = COLOR.rgb * .44 * fibers;
		} else if (COLOR.g > .59 && COLOR.b > .14) {
			float flame = .92 + .06*sin(6.3*TIME) + .02*sin(13.*TIME);
			float core = 1. - smoothstep(.0,.21,abs(local.y-.287));
			ALBEDO = vec3(.37,.12,.012);
			EMISSION = mix(vec3(.95,.21,.013),vec3(2.6,1.02,.14),core)*flame;
		} else {
			ALBEDO = COLOR.rgb * (.22 + .046*grain);
			METALLIC = .64;
			ROUGHNESS = .37;
		}
	} else if (abs(local.y - .498) < .002 && abs(face.y) > .95) {
		vec2 delta = offset - wick.xy;
		float dist = length(delta);
		vec2 chop = vec2(sin(13.*offset.y + 5.*offset.x + TIME), cos(16.*offset.x - TIME*1.3));
		float wake = dot(chop, vec2(.46,.31));
		float rings = sin(31.*dist - 4.1*TIME + wake);
		vec2 slope = .048*chop + .084 * wick.z * rings * delta / max(.01,dist);
		NORMAL = normalize(mat3(VIEW_MATRIX) * vec3(slope.x, 1., slope.y));
		float edge = smoothstep(.84,1.22,length(offset));
		float sky = pow(1. - max(0.,dot(NORMAL,VIEW)), 3.);
		vec3 water = mix(vec3(.006,.105,.135), vec3(.009,.245,.225),edge);
		ALBEDO = water * (.59 + .09*chop.x*chop.y + .06*sin(33.*dist+2.*wake));
		ROUGHNESS = .23;
		SPECULAR = .37;
		float ripple = pow(max(0.,rings), 8.) * (1. - smoothstep(.2,1.45,dist));
		float flicker = .58 + .42*cos(22.*delta.x - 6.*TIME);
		float trail = exp(-18.*abs(delta.y - .045*delta.x + .021*chop.x)) * smoothstep(-.08,.08,delta.x);
		EMISSION = sky * vec3(.17,.47,.52) + .12 * edge * vec3(.1,.5,.42);
		EMISSION += wick.z * (vec3(.25,.87,.8) * ripple * (.34 + .32*wake) + vec3(1.,.52,.105) * (2.4*trail*flicker + .79*exp(-4.*dist)));
	} else if (local.z < -.69 && local.y > .48 && COLOR.b > .38) {
		vec2 ray = vec2(local.x,local.y-.354);
		float angle = atan(ray.x,ray.y);
		float ridge = .5 + .5*cos(34.9*angle);
		float band = sin(39.*length(ray) + 2.*ridge);
		float sheen = pow(1. - max(0.,dot(NORMAL,VIEW)), 2.);
		vec3 shell = mix(vec3(.22,.095,.085),vec3(.54,.395,.26),.22+.72*ridge);
		shell = mix(shell,vec3(.155,.356,.35),sheen*.75);
		ALBEDO = shell * (.65 + .065*band + grain*.019);
		ROUGHNESS = .34 + .15*band;
		EMISSION = vec3(.72,.26,.039)*wick.z*exp(-2.3*length(ray))*(.3+ridge);
	} else if (COLOR.r > .44 && COLOR.b < .3) {
		METALLIC = .53;
		ROUGHNESS = .31;
	} else if (local.y < .48) {
		float seam = smoothstep(.16,.18,local.y) - smoothstep(.195,.218,local.y);
		ALBEDO *= (.5 + .22*sin(36.*local.y+.4*grain) + .28*seam);
	}
}

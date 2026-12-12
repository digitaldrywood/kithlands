shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"

varying vec3 point;
varying vec3 tint;
varying float light;
varying vec2 blade;

void vertex() {
	vec3 root = MODEL_MATRIX[3].xyz;
	float phase = dot(root.xz,vec2(.57,.34)) - TIME*1.13;
	float h = VERTEX.y;
	float ripple = phase + h*2.5 + VERTEX.z;
	// Long surge follows the current regardless of a tuft's rotation.
	VERTEX += transpose(mat3(MODEL_MATRIX)) * vec3(.154*sin(phase+h),0.,.067*cos(ripple)) * h*h;
	VERTEX.x += .034*h*sin(ripple*2.);
	point = (MODEL_MATRIX*vec4(VERTEX,1.)).xyz;
	float height = smoothstep(.03,1.36,h);
	blade = COLOR.rg;
	float edge = smoothstep(.67,1.,blade.y);
	tint = mix(vec3(.009,.036,.058),vec3(.018,.37,.26),height);
	light = edge*height*(.55+.45*sin(phase-h*3.8));
}
void fragment() {
	if(cuts_view(point,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	if(dot(NORMAL,VIEW)<0.) NORMAL=-NORMAL;
	float rim = 1.-max(0.,dot(NORMAL,VIEW));
	float u = abs(blade.x-.5);
	float midrib = 1.-smoothstep(.01,.074,u);
	float vein = pow(.5+.5*cos(91.*blade.y-12.*u),6.);
	float lace = midrib + .29*vein + .47*smoothstep(.42,.5,u);
	ALBEDO = tint*(.76+lace*.34);
	ROUGHNESS = .32;
	EMISSION = vec3(.24,1.,.81)*light*(.84+.72*lace) + tint*rim*rim*.46;
}

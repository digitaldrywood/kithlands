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
	mat3 current = transpose(mat3(MODEL_MATRIX)) * inversesqrt(dot(MODEL_MATRIX[0].xyz, MODEL_MATRIX[0].xyz));
	vec3 surge = current * vec3(.154*sin(phase+h), 0., .067*cos(ripple));
	float flutter = .034*sin(2.*ripple);
	vec3 twist = current[2] * (-.067*h*h*sin(ripple));
	twist.x += .068*h*cos(2.*ripple);
	vec3 dy = vec3(flutter, 1., 0.) + 2.*h*surge + current[0] * (.154*h*h*cos(phase+h)) + 2.5*twist;
	vec3 dz = vec3(0., 0., 1.) + twist;
	vec3 dx = vec3(1., 0., 0.);
	NORMAL = normalize(mat3(cross(dy,dz), cross(dz,dx), cross(dx,dy)) * NORMAL);
	VERTEX += surge * h*h + dx * h*flutter;
	point = (MODEL_MATRIX*vec4(VERTEX,1.)).xyz;
	float height = smoothstep(.03,1.36,h);
	blade = COLOR.rg;
	float edge = smoothstep(.67,1.,blade.y);
	float maturity = fract(COLOR.b*6.18+dot(root.xz,vec2(.17,.31)));
	tint = mix(vec3(.009,.036,.058),vec3(.018,.37,.26),height);
	tint *= mix(vec3(.78,.83,1.11),vec3(1.32,1.08,.81),maturity);
	light = edge*height*(.55+.45*sin(phase-h*3.8));
}
void fragment() {
	float u = abs(blade.x-.5);
	float vein_phase = 91.*blade.y-12.*u;
	float resolution = 1.-smoothstep(.75, 3.14, fwidth(vein_phase));
	vec2 uv_dx = dFdx(blade);
	vec2 uv_dy = dFdy(blade);
	vec3 across = dFdx(VERTEX)*uv_dy.y-dFdy(VERTEX)*uv_dx.y;
	across *= sign(uv_dx.x*uv_dy.y-uv_dy.x*uv_dx.y);
	across *= inversesqrt(max(1e-14,dot(across,across)));
	if(cuts_combat_view(point,CAMERA_POSITION_WORLD,FRAGCOORD.xy,PROJECTION_MATRIX)) discard;
	if(dot(NORMAL,VIEW)<0.) NORMAL=-NORMAL;
	float midrib = 1.-smoothstep(.01,.074,u);
	float flank = smoothstep(.0,.046,u)*(1.-smoothstep(.046,.105,u));
	float curl = (.39*flank-.46*u+.084*sin(vein_phase)*resolution)*sign(blade.x-.5);
	NORMAL = normalize(NORMAL+across*curl);
	float rim = 1.-max(0.,dot(NORMAL,VIEW));
	float vein = mix(.225586, pow(.5+.5*cos(vein_phase),6.), resolution);
	float lace = midrib + .29*vein + .47*smoothstep(.42,.5,u);
	ALBEDO = tint*(.76+lace*.34)+vec3(.035,.108,.032)*midrib*blade.y;
	ROUGHNESS = .37-.105*midrib+.063*vein;
	EMISSION = vec3(.24,1.,.81)*light*(.84+.72*lace) + tint*rim*rim*.46;
	if(OUTPUT_IS_SRGB){
		ALBEDO = mix(ALBEDO,sqrt(ALBEDO),vec3(.50,.62,.69));
		EMISSION = mix(EMISSION,sqrt(EMISSION),vec3(.47,.17,.42));
	}
}

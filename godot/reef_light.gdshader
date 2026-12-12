shader_type spatial;
render_mode unshaded,blend_add,cull_disabled,depth_draw_never,fog_disabled,shadows_disabled;
varying float phase;
void vertex(){
	phase=MODEL_MATRIX[3].x*.847;
	VERTEX.x-=VERTEX.y*.38;
	VERTEX.z-=VERTEX.y*.12;
}
void fragment(){
	float band=UV.x+phase+.027*sin(TIME*.58+phase+UV.y*2.5);
	float light=.5+.5*sin(19.*band+1.3*sin(22.*band+TIME*.23));
	float slits=.61+.19*sin(57.*band+TIME*.17)+.2*cos(109.*band);
	float u=1.-smoothstep(.07,.49,abs(UV.x-.5));
	float v=smoothstep(.01,.22,UV.y)*(1.-smoothstep(.58,.94,UV.y));
	float camera=smoothstep(1.4,4.9,-VERTEX.z)*(1.-smoothstep(15.,21.,-VERTEX.z));
	ALBEDO=vec3(.43,.93,.92);
	ALPHA=light*slits*u*v*camera*(OUTPUT_IS_SRGB?.235:.19);
}

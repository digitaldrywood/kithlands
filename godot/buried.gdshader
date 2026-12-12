shader_type spatial;
render_mode unshaded, cull_disabled;
uniform sampler2D swell : repeat_enable, filter_linear_mipmap;
uniform sampler2D geology : repeat_enable, filter_linear_mipmap;
uniform bool resin;
varying vec2 world;
void vertex() {
	world=(MODEL_MATRIX*vec4(VERTEX,1.)).xz;
}
void fragment() {
	vec2 uv=world*.13;
	vec4 tide=texture(swell,uv+TIME*vec2(.012,.027));
	vec4 eddy=texture(swell,uv.yx*1.37+TIME*vec2(.015,-.02));
	vec2 distortion=(tide.rg+eddy.gr-1.)*.063;
	vec4 shelf=texture(geology,uv*.76+distortion);
	float foam=smoothstep(.48,.8,tide.a*.64+eddy.a*.5);
	float thread=smoothstep(.43,.62,shelf.a)*(.39+foam*.67);
	vec3 shallow=resin?vec3(.129,.039,.009):vec3(.013,.085,.108);
	vec3 vein=resin?vec3(.75,.152,.025):vec3(.112,.342,.357);
	vec3 base=resin?vec3(.018,.006,.009):vec3(.004,.013,.021);
	vec3 color=mix(base,shallow,clamp((shelf.b*.71+tide.b*.48+eddy.b*.27-.33),0.,1.));
	color+=vein*(thread*.74+foam*.114);
	ALBEDO=OUTPUT_IS_SRGB?sqrt(color):color;
}

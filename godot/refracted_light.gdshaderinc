uniform sampler2D geology : repeat_enable, filter_linear_mipmap_anisotropic;
uniform sampler2D swell : repeat_enable, filter_linear_mipmap;

global uniform float field_tide_clock;

vec2 tide_drift(float seconds){
	return vec2(.012,-.008)*(field_tide_clock < 0. ? seconds : field_tide_clock);
}

float refracted_light(vec3 surface, vec2 drift){
	vec2 projected=surface.xz+surface.y*vec2(-.38,-.12);
	vec2 crest=textureLod(swell,projected*.084+drift,3.7).rg-.5;
	vec3 entering=refract(normalize(vec3(.39,-1.,-.24)),
		normalize(vec3(crest.x,1.,crest.y)),1./1.333);
	vec2 lens=entering.xz/max(.52,-entering.y)*(.22-.013*clamp(surface.y,-3.,6.));
	vec2 focus=projected*.061+lens;
	float ridge=texture(geology,focus+drift*.64).a;
	float crossing=texture(geology,focus.yx*1.42-drift*.72).a;
	float ribbon=min(1.,ridge+.56*crossing);
	return ribbon*(.68+.32*ribbon);
}

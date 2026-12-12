shader_type sky;
// Sunlit cloud banks and two ridgelines, also reflected in polished surfaces.
uniform bool submerged = false;
uniform vec3 horizon : source_color;
uniform vec3 zenith : source_color;
uniform vec3 haze : source_color;
uniform sampler2D grain : repeat_enable, filter_linear_mipmap;

void sky(){
	vec3 ray=EYEDIR;
	vec2 bearing=ray.xz/max(length(ray.xz),.001);
	float y=ray.y;
	float n=texture(grain,bearing*.28).r;
	float ridge=texture(grain,bearing*.74).r;
	float fine=texture(grain,bearing*6.3).r;
	float cloud=texture(grain,ray.xz*.29/(.22+max(y,0.))).r;
	vec3 air=mix(horizon,zenith,smoothstep(-.02,.64,y));
	air=mix(air,haze,.29*smoothstep(.4,.7,cloud));
	float distant=.045+.168*(n-.31)+.047*(ridge-.35)+.011*(fine-.45);
	float near_line=.007+.112*(ridge-.44)+.018*(fine-.52);
	vec3 mountain=mix(zenith*.29,horizon,.55);
	air=mix(mountain,air,smoothstep(distant-.002,distant+.002,y));
	air=mix(mountain*.67,air,smoothstep(near_line-.002,near_line+.002,y));
	if (submerged) {
		// Refracted light shafts break at the rippled sea surface.
		float shafts = texture(grain, bearing * 1.41 + ray.xz * .18 + vec2(y * .36, 0.)).r;
		float wave = texture(grain, ray.xz * .51 / (.076 + max(y, 0.))).r;
		float ripples = 1. - smoothstep(.0, .09, abs(wave - .49));
		vec3 water = mix(horizon * .18, horizon, smoothstep(-.19, .43, y));
		water += haze * smoothstep(.34, .79, shafts) * smoothstep(-.17, .61, y) * .21;
		// Broken reef shelves fade into the open water.
		float shelf = .018 + smoothstep(.24, .62, ridge) * .071 + (fine - .42) * .05;
		water *= .73 + .27 * smoothstep(shelf - .014, shelf + .012, y);
		water *= .7 + .3 * smoothstep(near_line - .008, near_line + .008, y);
		COLOR = mix(water, haze, (.25 + .41 * ripples) * smoothstep(.39, .93, y));
	} else {
		COLOR=mix(air,vec3(.075,.061,.05),smoothstep(.06,.61,-y));
	}
}

shader_type sky;
// Sunlit cloud banks and two ridgelines, also reflected in polished surfaces.
uniform float starlight = 0.;
uniform vec3 relief = vec3(1.,0.,0.);
uniform bool cavern = false;
uniform bool submerged = false;
uniform bool kiln = false;
uniform bool highlands = false;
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
	// Directional cells keep the stars fixed as the camera turns.
	if (starlight > 0. && y > .0) {
		vec3 cell = ray * 123.;
		vec3 p = fract(floor(cell) * vec3(.1031,.11369,.13787));
		p += dot(p,p.yxz+19.19);
		float intensity = smoothstep(.957,1.,fract((p.x+p.y)*p.z));
		float spot = 1. - smoothstep(.03,.189,length(fract(cell)-.5));
		air += vec3(.76,.85,1.)*starlight*spot*intensity*smoothstep(.04,.24,y);
	}
	float distant=.045+.168*(n-.31)+.047*(ridge-.35)+.011*(fine-.45);
	float near_line=.007+.112*(ridge-.44)+.018*(fine-.52);
	distant*=relief.x;
	near_line*=relief.x;
	if (relief.y > .0) {
		// A serrated fringe of trees, denser on the nearer ridge.
		float crowns = 1. - abs(2. * fract(82.*bearing.x + 37.*bearing.y + fine) - 1.);
		near_line += relief.y * (.031 + .057 * fine + .02 * crowns);
		distant += relief.y * .077;
	}
	if (relief.z > .0) {
		float mist = smoothstep(.12,.56,cloud) * (1.-smoothstep(.09,.51,y));
		air=mix(air,haze,mist*relief.z*.56);
	}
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
		// The water behind the clipped floor receives the same light as
		// the last layer of depth fog. Keep the reef in the reflection probe.
		if (!AT_CUBEMAP_PASS) {
			COLOR = mix(horizon, COLOR, smoothstep(.025, .22, y));
		}
	} else {
		COLOR=mix(air,vec3(.075,.061,.05),smoothstep(.06,.61,-y));
		if (highlands && !AT_CUBEMAP_PASS) {
			float veil = smoothstep(-.048, .114, y + .024 * (cloud - .5));
			float bank = -.027 + .029 * (n - .42) + .016 * (ridge - .45) + .006 * fine;
			vec3 foothill = mix(horizon, mountain, .38 + .22 * fine);
			air = mix(foothill, air, smoothstep(bank - .005, bank + .005, y));
			COLOR = mix(horizon, air, veil);
		}
	}
	// The bottom of the reflection probe sees the seabed or the kiln,
	// while the background keeps the distant horizon. Fixed world-space
	// bands break up polished surfaces as their normals turn.
	if (cavern) {
		float angle=atan(bearing.y,bearing.x)*.15915494;
		vec2 wall=vec2(angle*12.,y*.84);
		float fluting=texture(grain,wall+.06*ridge).r;
		float rock=texture(grain,wall*3.+.11*fluting).r;
		float tooth=abs(fract(angle*143.+ridge)-.5);
		float edge=.22+.18*(n-.5)-.19*fluting-.08*rock+.11*tooth;
		float ceiling=smoothstep(edge-.007,edge+.007,y);
		float band=1.-smoothstep(.0,.2,abs(y+.05+.04*ridge));
		vec3 depth=horizon*(.47+band*(.38+.54*fluting));
		vec3 stone=horizon*(.25+.64*fluting+.47*rock);
		COLOR=mix(depth,stone,ceiling);
		if (AT_CUBEMAP_PASS) {
			COLOR+=zenith*.44*smoothstep(.39,.82,y)*rock;
		}
	}
	if (AT_CUBEMAP_PASS && (submerged || kiln)) {
		float lower = smoothstep(-.11, .55, -y);
		float band = smoothstep(.29, .67, ridge) * (.58 + .42 * n);
		vec3 reflected;
		if (submerged) {
			// Sand catches the blue daylight. Lose its return at night.
			reflected = haze * vec3(.74, .88, .84) * (.34 + .51 * band);
		} else {
			// Copper-orange seams within the darker cooled basalt.
			float fissure = 1. - smoothstep(.02, .12, abs(ridge - .52));
			reflected = vec3(.13, .11, .12) + vec3(.74, .22, .046) * fissure * (.42 + .58 * band);
		}
		COLOR = mix(COLOR, reflected, lower);
	}
}

// Match the linear vertex pigments authored in art/region.py and
// art/origin_evidence.py. Vertex colours are quantised to 8 bits on import.
// The flat classification is local to each face of the single batched prop.
const int CERAMIC=0;
const int OAK=1;
const int ALLOY=2;
const int VIAL=3;
const int PETAL=4;

bool dyed(vec3 color, vec3 pigment){
	// Constant authored sRGB triples. Match region.rgb's 2.2 power law.
	return all(lessThan(abs(color-pow(pigment/255.,vec3(2.2))),vec3(.006)));
}

// The seven half-timbered houses in art/region.py share one batched
// surface each. Identify the fixed workshop pigments once per vertex.
const int LIME=5;
const int GLASS_PANE=6;
const int LINEN=7;
const int SKYLIGHT=8;

const int REEF_FOOTING=9;
const int FANLIGHT=10;
const int REEF_LAMP=11;
const int REEF_BEACON=14;
const int EMBER=12;
const int IRON=13;

int furnace_finish(vec3 c){
	if(dyed(c,vec3(248.,133.,50.)) || dyed(c,vec3(255.,180.,73.)) ||
			dyed(c,vec3(236.,112.,43.)) || dyed(c,vec3(243.,140.,55.))) return EMBER;
	if(dyed(c,vec3(52.,60.,77.)) || dyed(c,vec3(38.,33.,43.))) return IRON;
	if(dyed(c,vec3(169.,112.,62.)) || dyed(c,vec3(200.,148.,66.))) return ALLOY;
	return CERAMIC;
}

vec3 reef_lamp_offset(vec3 point){
	return vec3(abs(point.x)-.998,point.y-1.685,point.z-2.39);
}

int conservatory_finish(vec3 c,vec3 point){
	if(point.y>4.85 && dot(point.xz,point.xz)<.1024){
		if(dyed(c,vec3(129.,238.,220.))) return REEF_BEACON;
		if(point.y>6.30 && c.g>.65 && c.b>.65) return REEF_BEACON;
	}
	if(dyed(c,vec3(255.,180.,73.))) return FANLIGHT;
	if(dyed(c,vec3(52.,60.,77.))){
		if(point.y<.68 && abs(length(point.xz)-2.55)<.012) return REEF_FOOTING;
		if(point.z>2.62) return ALLOY;
	}
	if(dyed(c,vec3(38.,86.,108.))) return REEF_FOOTING;
	if(point.z>2.59 && abs(point.x)<.65 && point.y<1.55){
		if(dyed(c,vec3(219.,163.,85.))) return ALLOY;
		if(c.r>.08 && c.r<.23 && c.g<c.r*.52 && c.b<c.g) return OAK;
	}
	if(dyed(c,vec3(128.,242.,237.))){
		vec3 lamp=reef_lamp_offset(point);
		if(abs(lamp.y)<.22 && dot(lamp.xz,lamp.xz)<.04) return REEF_LAMP;
		return GLASS_PANE;
	}
	if(dyed(c,vec3(84.,174.,185.)) ||
			dyed(c,vec3(82.,140.,155.))) return GLASS_PANE;
	if(dyed(c,vec3(54.,99.,133.)) || dyed(c,vec3(69.,127.,145.)) ||
			dyed(c,vec3(65.,152.,136.)) || dyed(c,vec3(72.,157.,165.)) ||
			dyed(c,vec3(96.,179.,184.))) return SKYLIGHT;
	if(dyed(c,vec3(169.,112.,62.)) || dyed(c,vec3(200.,148.,66.)) ||
			dyed(c,vec3(50.,112.,108.))) return ALLOY;
	return CERAMIC;
}

int house_finish(vec3 c){
	if(dyed(c,vec3(255.,180.,73.))) return GLASS_PANE;
	if(dyed(c,vec3(200.,148.,66.)) || dyed(c,vec3(52.,60.,77.))) return ALLOY;
	if(dyed(c,vec3(213.,188.,135.)) || dyed(c,vec3(37.,75.,104.)) ||
			dyed(c,vec3(130.,59.,50.)) || dyed(c,vec3(35.,85.,73.)) ||
			dyed(c,vec3(99.,53.,74.)) || dyed(c,vec3(207.,145.,62.)) ||
			dyed(c,vec3(222.,170.,101.)) || dyed(c,vec3(147.,184.,116.)) ||
			dyed(c,vec3(219.,143.,85.))) return LINEN;
	if(dyed(c,vec3(194.,144.,104.)) || dyed(c,vec3(210.,184.,128.)) ||
			dyed(c,vec3(149.,129.,118.)) || dyed(c,vec3(223.,190.,135.)) ||
			dyed(c,vec3(196.,179.,130.)) || dyed(c,vec3(204.,166.,121.))) return LIME;
	if(c.b>c.r || c.g>c.r || (c.g>.064 && abs(c.b-c.g)<.019)) return CERAMIC;
	return OAK;
}

int object_finish(vec3 c){
	if(dyed(c,vec3(200.,148.,66.)) || dyed(c,vec3(69.,81.,92.)) ||
			dyed(c,vec3(182.,121.,58.)) || dyed(c,vec3(255.,196.,104.))) return ALLOY;
	if(dyed(c,vec3(168.,246.,237.)) || dyed(c,vec3(85.,194.,162.)) ||
			dyed(c,vec3(33.,142.,171.)) || dyed(c,vec3(118.,89.,169.)) ||
			dyed(c,vec3(233.,133.,72.)) || dyed(c,vec3(88.,142.,210.)) ||
			dyed(c,vec3(72.,182.,175.))) return VIAL;
	if(dyed(c,vec3(237.,121.,159.)) || dyed(c,vec3(155.,199.,255.)) ||
			dyed(c,vec3(239.,100.,41.)) || dyed(c,vec3(239.,174.,194.)) ||
			(c.g>c.r*1.4 && c.g>c.b*1.5)) return PETAL;
	if(c.r>1.9*c.g && c.g>1.24*c.b && c.r<.26) return OAK;
	return CERAMIC;
}

// Use the projected gradients in the surface tangent plane, even on
// steep facets whose normals aren't aligned with world X, Y or Z.
vec3 projected_bump(vec3 n, vec2 tilt, mat4 view, vec3 normal){
	vec3 bump = n.y>max(n.x,n.z) ? vec3(tilt.x,0.,tilt.y) :
		(n.x>n.z ? vec3(0.,tilt.y,tilt.x) : vec3(tilt,0.));
	vec3 slope=(view*vec4(bump,0.)).xyz;
	return normalize(normal+slope-normal*dot(slope,normal));
}

// Terrain samples follow XZ even on banks where Z dominates the normal.
// Remove the component parallel to the face normal, preserving orientation.
vec3 bed_bump(vec2 tilt, mat4 view, vec3 normal){
	vec3 slope = (view * vec4(tilt.x, 0., tilt.y, 0.)).xyz;
	return normalize(normal + slope - normal * dot(slope, normal));
}

// Convert a height in metres to a normal tilt on a world XZ projection.
// Solve both screen derivatives together so turning the camera doesn't
// reverse the relief. Suppress grazing projections and cap sharp edges.
vec2 bed_tilt(vec2 bed, float height, float limit){
	vec2 u=dFdx(bed);
	vec2 v=dFdy(bed);
	float det=u.x*v.y-u.y*v.x;
	vec2 slope=dFdy(height)*vec2(u.y,-u.x)+dFdx(height)*vec2(-v.y,v.x);
	float scale=max(abs(det),length(slope)/limit);
	return slope*sign(det)/max(scale,1e-8);
}

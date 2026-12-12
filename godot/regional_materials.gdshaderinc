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

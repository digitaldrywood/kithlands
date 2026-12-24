// World-space sight cones shared by streamed scenery and the original mill.
// The four centres carry radii in metres. Zero means no actor in that slot.
global uniform vec4 field_lead;
global uniform vec4 field_second;
global uniform vec4 field_third;
global uniform vec4 field_mark;
global uniform vec4 field_threat_a;
global uniform vec4 field_threat_b;

float sight_cone(vec3 eye, vec3 ray, vec4 subject){
	if(subject.w<=0.) return 0.;
	vec3 line=subject.xyz-eye;
	float squared=dot(line,line);
	float along=dot(ray,line);
	if(along<=0. || along>=squared) return 0.;
	float t=along/max(.001,squared);
	vec3 offset=ray-t*line;
	float width=subject.w*(.31+.84*t);
	float distance2=dot(offset,offset)/(width*width);
	return (1.-smoothstep(.60,1.68,distance2))*(1.-smoothstep(.959,.999,t));
}

float view_coverage(vec3 p, vec3 eye, mat4 projection, vec2 squared_range, float radius_scale){
	// Leave the floor and bridge decking intact, and never perforate the
	// directional light's orthographic shadow map.
	if(p.y<.135 || projection[3][3]>.5 || (field_lead.w+field_second.w+field_third.w)<=0.) return 0.;
	vec3 ray=p-eye;
	// A camera inside a wall needs a clear near plane. Fade only surfaces
	// close to the eye, leaving distant sections of that mesh untouched.
	float amount=1.-smoothstep(squared_range.x,squared_range.y,dot(ray,ray));
	vec4 scale=vec4(1.,1.,1.,radius_scale);
	amount=max(amount,sight_cone(eye,ray,field_lead*scale));
	amount=max(amount,sight_cone(eye,ray,field_second*scale));
	amount=max(amount,sight_cone(eye,ray,field_third*scale));
	amount=max(amount,sight_cone(eye,ray,field_mark*scale));
	return amount*smoothstep(.135,.19,p.y);
}

float view_coverage(vec3 p, vec3 eye, mat4 projection, vec2 squared_range){
	return view_coverage(p,eye,projection,squared_range,1.);
}

bool cuts_view_range(vec3 p, vec3 eye, vec2 pixel, mat4 projection, vec2 squared_range){
	float coverage=view_coverage(p,eye,projection,squared_range);
	if(coverage<=.40) return false;
	float pattern=fract(52.982*fract(dot(pixel,vec2(.06711,.00583))));
	return coverage>.40+.12*pattern;
}

bool cuts_view(vec3 p, vec3 eye, vec2 pixel, mat4 projection){
	return cuts_view_range(p,eye,pixel,projection,vec2(1.44,6.25));
}

bool cuts_threat(vec3 p, vec3 eye, mat4 projection){
	if(field_threat_a.w<=0. || field_lead.w<=0. || p.y<=.16 || projection[3][3]>.5) return false;
	vec3 ray=p-eye;
	return max(sight_cone(eye,ray,field_threat_a),sight_cone(eye,ray,field_threat_b))>.40;
}

bool cuts_combat_view(vec3 p, vec3 eye, vec2 pixel, mat4 projection){
	return cuts_view(p,eye,pixel,projection) || cuts_threat(p,eye,projection);
}

// Optical depth through a moving storm deck. Linear radiance, in the same
// colour space as the Cycles passes. No game imagery is sampled here.
#include <metal_stdlib>
using namespace metal;

struct Settings {
    float2 size;
    float t;
    float shot;
    float horizon;
    float lens;
    float amber;
    float light;
    float2 origin;
    float radius;
    float power;
    float4 extra;
};

constant float3x3 spin = float3x3(float3(.00, -.80, -.60),
                                 float3(.80, .36, -.48),
                                 float3(.60, -.48, .64));

struct Field {
    texture3d<float, access::sample> noise;

    float n(float3 p) const {
        constexpr sampler smp(coord::normalized, address::repeat, filter::linear);
        float3 f = fract(p);
        return noise.sample(smp, (p+(f*f*(3.f-2.f*f)-f)+.5f)/128.f).r;
    }

    float cloud(float3 p, float t, int levels) const {
        float q = p.y;
        p = p*float3(1.14, 1.44, 1.) + float3(-.112*t, 16., .034*t);
        float sum = 0., amp = .517;
        for (int i = 0; i < levels; ++i) {
            sum += amp * (n(p)-.5);
            p = spin*p*2.095 + float3(36.1+.023*t, 22.3, 13.2);
            amp *= .534;
        }
        float shape = 1.0-abs(q-2.08)*.89;
        return saturate(.46*shape-.064+sum*1.51);
    }

    // A curl of plasma climbs the arm, then fans out behind the shoulder.
    // Light and optical depth are integrated from the front of the volume.
    float turbulence(float3 p, float t, int levels) const {
        float sum = 0., amp = .525;
        for (int i=0; i<levels; ++i) {
            sum += amp*(2.*n(p)-1.);
            amp *= .536;
            p = spin*p*2.21 + float3(8.12, -.29*t, 1.22);
        }
        return sum;
    }

    float4 invocation(float2 uv, constant Settings &s) const {
        float t = s.t;
        float2 p = (uv-s.origin)*float2(1.77778, 1.);
        if (p.x<-.18 || p.x>.83 || p.y>.303 || p.y<-.38 || s.power<=0.) return 0.;
        float along = saturate(p.x/.617);
        float start = smoothstep(.0, .12, along);
        float end = 1.-smoothstep(.77, 1.11, p.x/.617);
        float w = start*end*smoothstep(.0, .12, s.extra.x-along);
        float lift = sin(along*3.14159);
        float reach = s.extra.y;
        float dt = .335/40;
        float z = -.167+dt*fract(52.982*fract(dot(uv*s.size, float2(.0671,.00584))));
        float trans = 1.;
        float3 light = 0.;
        for (int i=0; i<40; ++i, z+=dt) {
            float3 q = float3(p, z);
            float d = length(q)/s.radius;
            float trailY = p.y-.148*along+.047*lift;
            float tail = length(float2(trailY,z));
            if (d>1.53 && (w<=0. || tail>.36)) continue;
            // Upward convection, turbulent eddies, and a slow twist around the core.
            float3 a = q*float3(12.1, 6.2, 9.3) + float3(-.37*t, 1.71*t, .33*t);
            float3 twist = float3(n(a),n(a+31.),n(a+48.3))-.5;
            float3 plume = a+1.14*twist;
            float f = turbulence(plume, t, 6);
            float b = turbulence(a*1.37+.53*twist, t+.7, 5);
            float shape = max(0., 1.-d+.49*f+.17*b);
            float hot = pow(saturate(.71-d+.17*f), 2.f);
            float shell = exp(-abs(d-.78+.31*f)*19.)*.28;
            float bustle = .071+.133*reach*lift;
            float upward = trailY<0. ? bustle : .088;
            float plumeD = length(float2(trailY/upward, z/.093));
            float stream = w*max(0., .782-plumeD+1.19*f+.53*b);
            float tongue = min(1.3f, stream*stream*stream);
            float alpha = 1.-exp(-dt*33.*(shape+.48*shell+stream));
            float3 scarlet = float3(.483, .001, .001)*(.49+.47*f);
            float3 amber = float3(2.21,.097,.002);
            float3 fire = scarlet+amber*(shape*shape+shell+.49*tongue);
            fire += hot*float3(19., 6., 1.4);
            fire *= .65+.45*saturate(1.4*f+.5);
            light += alpha*trans*fire;
            trans *= 1.-alpha;
            if (trans<.008) break;
        }
        return float4(light*s.power, 1.-trans);
    }

    // Wind shears the top of the dust column away from the broken battlement.
    float4 rubble(float2 uv, constant Settings &s) const {
        float t=s.t;
        float2 p=(uv-s.origin)*float2(1.77778, 1.);
        p.y+=.088*t;
        p.x+=.066*t;
        float r=.037+.101*(1.-exp(-2.*t))+.038*t;
        p /= r;
        if (abs(p.x)>2.1 || abs(p.y)>1.9) return 0.;
        float3 light=0.;
        float trans=1.;
        float z=-1.38+.04*fract(52.982*fract(dot(uv*s.size, float2(.0671,.00584))));
        for (int i=0; i<48; ++i, z+=.0575) {
            float3 q=float3(p, z);
            q.y*=1.18-.24*saturate(t);
            q.x-=q.y*.32;
            float3 flow=q*1.36+float3(.56*t, .23*t,-.466*t);
            flow+=.43*(n(flow*2.19)-.5);
            float f=turbulence(flow, t, 6);
            float l=length(q);
            float d=max(0.,.882-l+1.153*f)*s.power;
            if (d<.001) continue;
            float alpha=1.-exp(-d*.39);
            float exposed=exp(-2.3*d-1.53*max(0.,.6+z));
            float3 ash=float3(.192,.18,.157)*(.126+exposed+.553*s.light);
            float heat=exp(-3.*l*l-2.81*t);
            float3 ember=float3(4.28,1.37,.28)*heat*(.79+.61*f);
            light+=trans*alpha*(ash+ember);
            trans*=1.-alpha;
        }
        return float4(light,1.-trans);
    }

    // The ward is an optically thin spherical shell. Lightning travels over
    // it as bright contact arcs followed by rippling currents of amber light.
    float4 barrier(float2 uv, constant Settings &s) const {
        float t=s.t;
        float2 p=(uv-s.origin)*float2(1.77778,1.)/s.radius;
        float r=length(p);
        if (r>1.36) return 0.;
        float fresnel=sqrt(saturate(1.-r*r));
        float3 point=float3(p,fresnel);
        float2 spin=float2(cos(t*.785),sin(t*.785));
        float3 q=float3(dot(point.xz,spin), point.y+.214*t, dot(point.zx, spin*float2(1,-1)));
        float f=turbulence(2.36*q,t,6);
        float v=turbulence(7.31*q+.29*f,t,5);
        float edge=abs(r-.984+.027*f);
        float rim=.78*exp(-edge*152.)+.253*exp(-edge*28.)+.13*exp(-edge*11.);
        float thin=exp(-29.*abs(f+.151*v));
        float fork=exp(-21.*abs(v-.27));
        float haze=saturate((1.02-r)*5.);
        float ripples=dot(point, float3(-.85,-.23,.374));
        float wave=pow(saturate(.5+.5*cos(35.*ripples+29.*t+1.21*v)),5.f);
        float flow=saturate(.63-.58*fresnel+.43*f);
        float veins=haze*flow*(.114+thin*.548+fork*.31+wave*s.extra.x*.404);
        float3 amber=float3(1.,.251,.021);
        float3 filament=mix(amber,float3(1.,.72,.25),s.light*.41);
        float3 light=amber*(veins+.056*haze)+filament*rim*(.648+.73*f+.271*v);
        light+=float3(.86,.126,.003)*haze*.142*flow;
        return float4(max(float3(0.), light)*s.power,.136*haze*s.power);
    }

    float3 thermal(float v) const {
        float heat=saturate(v);
        float3 col=mix(float3(.161,.003,.001),float3(1.68,.048,.001),smoothstep(.0,.45,heat));
        col=mix(col,float3(3.04,.717,.008),smoothstep(.41,.74,heat));
        col+=float3(8.28,4.1,1.05)*pow(saturate((v-.69)*2.27), 1.36f);
        return col;
    }

    float4 missile(float2 uv, constant Settings &s) const {
        float2 unit=(uv-s.origin)*float2(1.77778, 1.)/s.radius;
        float2 axis=s.extra.xy;
        float2 p=float2(dot(unit,axis), dot(unit,float2(-axis.y,axis.x)));
        float trail=s.extra.z;
        if (p.x< -1.57 || p.x>1.57+trail || abs(p.y)>1.72) return 0.;
        float trans=1.;
        float3 light=0.;
        float z=-1.52+.062*fract(52.982*fract(dot(uv*s.size, float2(.0671,.00584))));
        float t=s.t;
        for (int i=0; i<48; ++i,z+=.0633) {
            float3 q=float3(p,z);
            float d=length(q);
            float tail=saturate(q.x/max(.001f,trail));
            float scale=1.-.53*tail;
            float omega=t*1.37+.713*q.x;
            float a=cos(omega), b=sin(omega);
            float3 v=float3(q.x-1.28*t,q.y*a-q.z*b,q.y*b+q.z*a)*1.536;
            v+=.63*float3(n(v*.93), n(v*.93+2.6),n(v*.93-8.))- .314;
            float f=turbulence(v,t,6);
            float fractal=turbulence(v*2.66+f*.74,t,5);
            float plume=length(float2(q.y+.073*sin(4.*q.x+t*6.),z));
            float fly=(.878-plume/scale+.617*f+.41*fractal)*smoothstep(0.,.46,q.x)*(1.-tail);
            float inside=1.-d+.566*f+.179*fractal;
            float vol=max(inside,fly);
            if (vol<.002) continue;
            float alpha=1.-exp(-vol*.431);
            float vein=exp(-24.*abs(f+.139*fractal-.04));
            float heat=.115+.733*vol+.225*max(0.,1.-d)+.191*vein+.477*fractal+.36*f;
            float3 col=thermal(heat);
            light+=trans*alpha*col;
            trans*=1.-alpha;
            if (trans<.012) break;
        }
        return float4(s.power*light,1.-trans);
    }

    // Time in seconds from the last drum hit. The camera crosses the fire
    // front. Bright radial filaments give way to buoyant, cooling gas over
    // the held note and release. The edit supplies the final fade to black.
    float4 impact(float2 uv, constant Settings &s) const {
        float2 p=(uv-s.origin)*float2(1.7778,1.);
        float r=max(length(p), .0001f);
        float2 dir=p/r;
        float age=max(0.f,s.t);
        float t=1.-exp(-1.61*(s.t+.271))+.48*s.t;
        float flight=exp(-2.64*age);
        float2 q=p*float2(1.,1.-.31*saturate(age));
        q.y+=.63*age*age/(1.+age);
        q.x+=.045*age+.071*sin(q.y*6.+t*3.)*(1.-flight);
        float3 gas=float3(q*(3.91+2.17*exp(-2.*t)),1.25*t-r*.464);
        float ash=turbulence(gas,t,7);
        float pockets=turbulence(gas*1.876+.54*ash,t,6);
        float3 v=float3(dir*1.91,t*-1.9+r*.71)+.47*ash;
        float ray=turbulence(float3(dir*13.424, r*.24-t),t,5);
        float g=turbulence(v,t,7);
        float f=turbulence(v*2.733+g*.475,t,6);
        float core=saturate(1.-r*1.18);
        float heat=.47+.41*core+(.26*g+.347*f+.18*ray)*flight
                   +.49*ash+.427*pockets-.41*age;
        float3 fire=thermal(heat)*exp(-.87*age*age);
        float shock=exp(-abs(s.t)*(s.t<0. ? 61. : 19.));
        fire+=float3(1.,.779,.354)*(2.64+6.*core)*shock;
        fire+=float3(1.,.521,.048)*(.055+.143*core+1.12*core*core*core)*flight;
        float sparks=smoothstep(.47,.683,pockets+.24*ash+.25*turbulence(gas*8.,t,4));
        fire+=float3(1.,.236,.018)*sparks*(1.-flight)*exp(-.91*age);
        return float4(fire,s.power);
    }

    float3 sky(float2 uv, constant Settings &s) const {
        float t = s.t;
        float3 rd = normalize(float3((uv.x-.5)*1.778, s.horizon-uv.y, s.lens));
        float3 ro = float3(-1.45, 0., 1.21);
        float3 light = normalize(float3(-.6, .51, 1.22));
        float moon = pow(saturate(dot(rd, light)), 12.f);
        float edge = exp(-4.5*abs(rd.y-.067));
        float3 cold = float3(.136, .229, .356);
        float3 sun = mix(float3(.39, .39, .476), float3(.84, .285, .084), s.amber);
        float3 base = mix(cold, sun, edge) * (.74+.83*moon);
        float3 fog = mix(float3(.079, .112, .157), float3(.172, .066, .044), s.amber);
        base = mix(fog, base, smoothstep(-.18, .09, rd.y));
        float2 d = (uv-s.origin)*float2(1.78, 1.);
        float lightning = s.light*exp(-dot(d,d)*3.2);
        float3 flash = float3(.69, .804, 1.)*lightning;
        base += flash;
        if (rd.y < .025) return base;
        float z = max(.1, .77/rd.y);
        float last = min(26.f, 3.43/rd.y);
        float dz = (last-z)/96.f;
        if (dz <= 0.) return base;
        // Interleaved sampling is fixed in screen space, so a locked-off
        // shot has no frame-to-frame sparkle in its dark clouds.
        z += dz*fract(52.982f*fract(dot(uv*s.size, float2(.0671, .00584))));
        float trans = 1.f;
        float3 result = 0.;
        for (int i=0; i<96; ++i) {
            float3 p = ro+rd*z;
            float density = cloud(p, t, 7);
            if (density>.001) {
                float shadow = cloud(p+.14*light, t, 5)*1.6
                             + cloud(p+.41*light, t, 4)*2.5
                             + cloud(p+.94*light, t, 3)*3.5;
                float through = exp(-shadow*1.8);
                float bounce = exp(-density*5.1-.65*shadow);
                float3 lit = float3(.009, .014, .025) + cold*(.09*through+.20*bounce);
                lit += (.86+2.*moon)*through*mix(cold, sun, edge*.74);
                lit += .088*edge*sun*exp(-density*4.);
                lit += flash*(.09+through*1.4+.47*exp(-density*6.));
                float haze = 1.-exp(-.00163*z*z);
                lit = mix(lit, base*.84, haze);
                float alpha = 1.-exp(-density*dz*6.);
                result += trans*alpha*lit;
                trans *= 1.-alpha;
                if (trans < .008) break;
            }
            z += dz;
        }
        return result+base*trans;
    }
};

kernel void volume(device half4 *raster [[buffer(0)]], constant Settings &s [[buffer(1)]],
                   texture3d<float, access::sample> tex [[texture(0)]],
                   uint2 xy [[thread_position_in_grid]]) {
    Field field{tex};
    float2 uv = (float2(xy)+.5f)/s.size;
    float4 value;
    if (s.shot==100.) value = field.invocation(uv, s);
    else if (s.shot==101.) value = field.rubble(uv, s);
    else if (s.shot==102.) value = field.barrier(uv, s);
    else if (s.shot==103.) value = field.missile(uv, s);
    else if (s.shot==104.) value = field.impact(uv, s);
    else value = float4(field.sky(uv, s), 1.);
    raster[xy.y*uint(s.size.x)+xy.x] = half4(value);
}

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
        float dz = (last-z)/66.f;
        if (dz <= 0.) return base;
        // Interleaved sampling is fixed in screen space, so a locked-off
        // shot has no frame-to-frame sparkle in its dark clouds.
        z += dz*fract(52.982f*fract(dot(uv*s.size, float2(.0671, .00584))));
        float trans = 1.f;
        float3 result = 0.;
        for (int i=0; i<66; ++i) {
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
    else value = float4(field.sky(uv, s), 1.);
    raster[xy.y*uint(s.size.x)+xy.x] = half4(value);
}

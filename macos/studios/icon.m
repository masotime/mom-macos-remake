// Compile the studio icons from project artwork. AppKit's source origin
// is the bottom left, where the blue knight lives on the company sheet.
#import <AppKit/AppKit.h>

static NSColor *rgb(unsigned color) {
    return [NSColor colorWithSRGBRed:(color >> 16) / 255.0 green:((color >> 8) & 255) / 255.0
                              blue:(color & 255) / 255.0 alpha:1.0];
}

static void flare(double x, double y, double size) {
    NSBezierPath *star = [NSBezierPath bezierPath];
    [star moveToPoint:NSMakePoint(x, y+size)];
    for (int i = 1; i < 8; i++) {
        double a = i * M_PI_4;
        double r = (i % 2 ? 0.24 : 1.0) * size;
        [star lineToPoint:NSMakePoint(x + 0.81*r*sin(a), y + r*cos(a))];
    }
    [star closePath];
    [rgb(0xfff1c9) setFill];
    [star fill];
}

int main(int argc, const char **argv) {
    @autoreleasepool {
        if (argc != 4) return 2;
        BOOL combat = strcmp(argv[1], "combat") == 0;
        NSImage *image = [[NSImage alloc] initWithContentsOfFile:@(argv[2])];
        if (!image) return 1;
        NSBitmapImageRep *bitmap = [[NSBitmapImageRep alloc] initWithBitmapDataPlanes:nil
            pixelsWide:1024 pixelsHigh:1024 bitsPerSample:8 samplesPerPixel:4 hasAlpha:YES
            isPlanar:NO colorSpaceName:NSDeviceRGBColorSpace bytesPerRow:0 bitsPerPixel:0];
        NSGraphicsContext *ctx = [NSGraphicsContext graphicsContextWithBitmapImageRep:bitmap];
        NSGraphicsContext.currentContext = ctx;
        ctx.imageInterpolation = NSImageInterpolationHigh;
        NSRect body = NSMakeRect(92,92,840,840);
        NSBezierPath *tile = [NSBezierPath bezierPathWithRoundedRect:body xRadius:190 yRadius:190];
        [tile addClip];
        NSGradient *sky = [[NSGradient alloc] initWithStartingColor:rgb(0x165078) endingColor:rgb(0x020f24)];
        [sky drawInRect:body angle:90];
        if (combat) {
            [image drawInRect:body fromRect:NSMakeRect(5,5,502,502)
                operation:NSCompositingOperationSourceOver fraction:1];
        } else if (strcmp(argv[1], "diplomacy") == 0) {
            // The chamber's brass orb and a short speech waveform.
            NSRect orb = NSMakeRect(192,245,640,640);
            NSBezierPath *rim = [NSBezierPath bezierPathWithOvalInRect:orb];
            [NSGraphicsContext saveGraphicsState];
            [rim addClip];
            [image drawInRect:orb fromRect:NSZeroRect operation:NSCompositingOperationSourceOver fraction:1];
            [NSGraphicsContext restoreGraphicsState];
            [rgb(0xffd98b) setStroke];
            rim.lineWidth = 15;
            [rim stroke];
            flare(232,745,64);
            flare(812,409,39);
            const double heights[] = {32,66,99,58,116,164,94,54,108,74,40};
            for (int i = 0; i < 11; i++) {
                double h = heights[i];
                NSRect bar = NSMakeRect(496+51*(i-5),230-h/2,32,h);
                NSBezierPath *pulse = [NSBezierPath bezierPathWithRoundedRect:bar xRadius:16 yRadius:16];
                [rgb(0x061b29) setStroke];
                pulse.lineWidth = 14;
                [pulse stroke];
                [rgb(0x84f8e1) setFill];
                [pulse fill];
            }
        } else if (strcmp(argv[1], "map") == 0) {
            // Chart and compass from the project's advisors atlas.
            [image drawInRect:NSMakeRect(102,177,820,757) fromRect:NSMakeRect(420,842,414,411)
                operation:NSCompositingOperationSourceOver fraction:1];
            [image drawInRect:NSMakeRect(115,109,366,366) fromRect:NSMakeRect(2,842,414,411)
                operation:NSCompositingOperationSourceOver fraction:1];
        } else {
            NSGradient *aura = [[NSGradient alloc] initWithStartingColor:rgb(0x64eaff)
                endingColor:[rgb(0x2344d7) colorWithAlphaComponent:0.0]];
            [aura drawFromCenter:NSMakePoint(512,660) radius:5 toCenter:NSMakePoint(512,660)
                radius:492 options:0];
            for (int i=-3;i<=3;i++) {
                NSBezierPath *ray = [NSBezierPath bezierPath];
                [ray moveToPoint:NSMakePoint(512,560)];
                [ray lineToPoint:NSMakePoint(512+i*146-30,940)];
                [ray lineToPoint:NSMakePoint(512+i*146+30,940)];
                [ray closePath];
                [[rgb(0xceffff) colorWithAlphaComponent:0.21] setFill];
                [ray fill];
            }
            [image drawInRect:NSMakeRect(163,-165,698,876) fromRect:NSZeroRect
                operation:NSCompositingOperationSourceOver fraction:1];
            flare(508,786,81);
            flare(328,769,31);
            flare(722,800,34);
        }
        [rgb(0xf2c16a) setStroke];
        tile.lineWidth = 33;
        [tile stroke];
        NSBezierPath *inner = [NSBezierPath bezierPathWithRoundedRect:NSInsetRect(body,27,27)
            xRadius:163 yRadius:163];
        inner.lineWidth = 5;
        [inner stroke];
        NSData *png = [bitmap representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
        return [png writeToFile:@(argv[3]) atomically:YES] ? 0 : 1;
    }
}

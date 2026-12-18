// Build tool only. Consume a length-prefixed sequence of the artist's WebPs.
// No scratch frame files and no WebP or FFmpeg dependency in the shipping app.
#import <AVFoundation/AVFoundation.h>
#import <VideoToolbox/VideoToolbox.h>
#include <webp/decode.h>

// Go decodes the master as video-range 4:2:0 with full-range alpha.
// Feed those planes directly to HEVC. An intermediate BGRA conversion
// filters the fine gold embroidery twice and changes opaque alpha to 253.
static void copyPlanes(CVPixelBufferRef pixel, WebPYUVABuffer buf, int w, int h) {
    uint8_t *luma = CVPixelBufferGetBaseAddressOfPlane(pixel, 0);
    uint8_t *chroma = CVPixelBufferGetBaseAddressOfPlane(pixel, 1);
    uint8_t *alpha = CVPixelBufferGetBaseAddressOfPlane(pixel, 2);
    size_t ys = CVPixelBufferGetBytesPerRowOfPlane(pixel, 0);
    size_t cs = CVPixelBufferGetBytesPerRowOfPlane(pixel, 1);
    size_t as = CVPixelBufferGetBytesPerRowOfPlane(pixel, 2);
    for (int y = 0; y < h; y++) {
        memcpy(luma + y*ys, buf.y + y*buf.y_stride, w);
        memcpy(alpha + y*as, buf.a + y*buf.a_stride, w);
    }
    for (int y = 0; y < h/2; y++) {
        uint8_t *row = chroma + y*cs;
        for (int x = 0; x < w/2; x++) {
            row[x*2] = buf.u[y*buf.u_stride + x];
            row[x*2+1] = buf.v[y*buf.v_stride + x];
        }
    }
}

static BOOL append(AVAssetWriterInputPixelBufferAdaptor *adaptor, int w, int h, int n) {
    uint32_t size;
    if (fread(&size, sizeof(size), 1, stdin) != 1 || !size || size > (4 << 20)) return NO;
    NSMutableData *packet = [NSMutableData dataWithLength:size];
    if (fread(packet.mutableBytes, 1, size, stdin) != size) return NO;
    int width, height;
    if (!WebPGetInfo(packet.bytes, size, &width, &height) || width != w || height != h) return NO;
    CVPixelBufferRef pixel = NULL;
    if (CVPixelBufferPoolCreatePixelBuffer(NULL, adaptor.pixelBufferPool, &pixel) != kCVReturnSuccess) return NO;
    BOOL ok = NO;
    if (CVPixelBufferLockBaseAddress(pixel, 0) == kCVReturnSuccess) {
        WebPDecoderConfig cfg;
        if (WebPInitDecoderConfig(&cfg) && CVPixelBufferGetPlaneCount(pixel) == 3) {
            cfg.output.colorspace = MODE_YUVA;
            if (WebPDecode(packet.bytes, size, &cfg) == VP8_STATUS_OK && cfg.output.u.YUVA.a) {
                copyPlanes(pixel, cfg.output.u.YUVA, w, h);
                ok = YES;
            }
            WebPFreeDecBuffer(&cfg.output);
        }
        CVPixelBufferUnlockBaseAddress(pixel, 0);
        CVBufferSetAttachment(pixel, kCVImageBufferAlphaChannelModeKey,
                              kCVImageBufferAlphaChannelMode_StraightAlpha, kCVAttachmentMode_ShouldPropagate);
        if (ok) ok = [adaptor appendPixelBuffer:pixel withPresentationTime:CMTimeMake(n, 30)];
    }
    CVPixelBufferRelease(pixel);
    return ok;
}

int main(int argc, char **argv) {
    @autoreleasepool {
        if (argc != 6) return 2;
        int w = atoi(argv[2]), h = atoi(argv[3]), count = atoi(argv[4]);
        if (w <= 0 || h <= 0 || ((w | h) & 1) || count <= 0) return 2;
        NSURL *url = [NSURL fileURLWithPath:@(argv[1])];
        NSError *error = nil;
        AVAssetWriter *writer = [AVAssetWriter assetWriterWithURL:url fileType:AVFileTypeQuickTimeMovie error:&error];
        if (!writer) { NSLog(@"%@", error); return 1; }
        NSDictionary *settings = @{
            AVVideoCodecKey: AVVideoCodecTypeHEVCWithAlpha,
            AVVideoColorPropertiesKey: @{
                AVVideoColorPrimariesKey: AVVideoColorPrimaries_ITU_R_709_2,
                AVVideoTransferFunctionKey: AVVideoTransferFunction_ITU_R_709_2,
                AVVideoYCbCrMatrixKey: AVVideoYCbCrMatrix_ITU_R_601_4
            },
            AVVideoWidthKey: @(w), AVVideoHeightKey: @(h),
            AVVideoCompressionPropertiesKey: @{
                AVVideoQualityKey: @(atof(argv[5])),
                AVVideoAllowFrameReorderingKey: @NO,
                AVVideoMaxKeyFrameIntervalKey: @30,
                AVVideoExpectedSourceFrameRateKey: @30,
                (id)kVTCompressionPropertyKey_AlphaChannelMode: (id)kVTAlphaChannelMode_StraightAlpha,
                (id)kVTCompressionPropertyKey_TargetQualityForAlpha: @1.0
            }
        };
        AVAssetWriterInput *input = [AVAssetWriterInput assetWriterInputWithMediaType:AVMediaTypeVideo outputSettings:settings];
        AVAssetWriterInputPixelBufferAdaptor *adaptor = [AVAssetWriterInputPixelBufferAdaptor
            assetWriterInputPixelBufferAdaptorWithAssetWriterInput:input sourcePixelBufferAttributes:@{
                (id)kCVPixelBufferPixelFormatTypeKey: @(kCVPixelFormatType_420YpCbCr8VideoRange_8A_TriPlanar),
                (id)kCVPixelBufferWidthKey: @(w), (id)kCVPixelBufferHeightKey: @(h),
                (id)kCVPixelBufferIOSurfacePropertiesKey: @{}
            }];
        [writer addInput:input];
        if (![writer startWriting]) { NSLog(@"%@", writer.error); return 1; }
        [writer startSessionAtSourceTime:kCMTimeZero];
        for (int n = 0; n < count; n++) @autoreleasepool {
            NSDate *deadline = [NSDate dateWithTimeIntervalSinceNow:30];
            while (!input.readyForMoreMediaData && writer.status == AVAssetWriterStatusWriting &&
                   deadline.timeIntervalSinceNow > 0) [NSThread sleepForTimeInterval:0.001];
            if (!input.readyForMoreMediaData || !append(adaptor, w, h, n)) {
                NSLog(@"Cannot encode frame %d of %@: %@", n, url, writer.error);
                [writer cancelWriting];
                return 1;
            }
        }
        [input markAsFinished];
        [writer endSessionAtSourceTime:CMTimeMake(count, 30)];
        dispatch_semaphore_t done = dispatch_semaphore_create(0);
        [writer finishWritingWithCompletionHandler:^{ dispatch_semaphore_signal(done); }];
        if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, 60 * NSEC_PER_SEC)) ||
            writer.status != AVAssetWriterStatusCompleted) { NSLog(@"%@", writer.error); return 1; }
    }
    return 0;
}

//go:build darwin && !ios && cgo

#import <AVFoundation/AVFoundation.h>

// Each actor decodes sequentially until the game seeks, skips or loops.
// Actor.At and Actor.Close join the prefetch before touching this state.
typedef struct {
    AVURLAsset *asset;
    AVAssetReader *reader;
    int width, height, next;
} ActorStream;

void *actorOpen(const char *path, int width, int height, int count) {
    @autoreleasepool {
        NSURL *url = [NSURL fileURLWithPath:[NSString stringWithUTF8String:path]];
        AVURLAsset *asset = [AVURLAsset URLAssetWithURL:url options:@{
            AVURLAssetPreferPreciseDurationAndTimingKey: @YES
        }];
        if (asset.tracks.count != 1) return NULL;
        AVAssetTrack *track = asset.tracks.firstObject;
        if (![track.mediaType isEqualToString:AVMediaTypeVideo] ||
            ![track hasMediaCharacteristic:AVMediaCharacteristicContainsAlphaChannel] ||
            track.naturalSize.width != width || track.naturalSize.height != height ||
            fabs(track.nominalFrameRate - 30) > 0.0001 ||
            CMTimeCompare(asset.duration, CMTimeMake(count, 30)) != 0) return NULL;
        ActorStream *s = calloc(1, sizeof(*s));
        if (s) {
            s->asset = [asset retain];
            s->width = width;
            s->height = height;
        }
        return s;
    }
}

static BOOL position(ActorStream *s, int n) {
    [s->reader cancelReading];
    [s->reader release];
    s->reader = nil;
    AVAssetReader *reader = [AVAssetReader assetReaderWithAsset:s->asset error:NULL];
    AVAssetReaderTrackOutput *output = [AVAssetReaderTrackOutput
        assetReaderTrackOutputWithTrack:s->asset.tracks.firstObject outputSettings:@{
            (id)kCVPixelBufferPixelFormatTypeKey: @(kCVPixelFormatType_420YpCbCr8VideoRange_8A_TriPlanar)
        }];
    if (!output || ![reader canAddOutput:output]) return NO;
    output.alwaysCopiesSampleData = NO;
    [reader addOutput:output];
    reader.timeRange = CMTimeRangeMake(CMTimeMake(n, 30), kCMTimePositiveInfinity);
    if (![reader startReading]) return NO;
    s->reader = [reader retain];
    s->next = n;
    return YES;
}

void *actorRead(void *ctx, int n) {
    @autoreleasepool {
        ActorStream *s = ctx;
        if ((!s->reader || s->next != n) && !position(s, n)) return 0;
        CMSampleBufferRef sample = [s->reader.outputs.firstObject copyNextSampleBuffer];
        if (!sample) return 0;
        CVPixelBufferRef p = CMSampleBufferGetImageBuffer(sample);
        CVPixelBufferRef locked = NULL;
        if (p && CVPixelBufferGetWidth(p) == s->width && CVPixelBufferGetHeight(p) == s->height &&
            CVPixelBufferGetPixelFormatType(p) == kCVPixelFormatType_420YpCbCr8VideoRange_8A_TriPlanar &&
            CVPixelBufferGetPlaneCount(p) == 3 &&
            CMTimeCompare(CMSampleBufferGetPresentationTimeStamp(sample), CMTimeMake(n,30)) == 0 &&
            CVPixelBufferLockBaseAddress(p, kCVPixelBufferLock_ReadOnly) == kCVReturnSuccess) {
            locked = CVPixelBufferRetain(p);
        }
        CFRelease(sample);
        s->next = locked ? n+1 : -1;
        return locked;
    }
}

void actorRelease(void *p) {
    CVPixelBufferUnlockBaseAddress(p, kCVPixelBufferLock_ReadOnly);
    CVPixelBufferRelease(p);
}

void actorClose(void *ctx) {
    @autoreleasepool {
        ActorStream *s = ctx;
        [s->reader cancelReading];
        [s->reader release];
        [s->asset release];
        free(s);
    }
}

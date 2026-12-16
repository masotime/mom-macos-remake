//go:build darwin && !ios && cgo

#import <AVFoundation/AVFoundation.h>
#import <Accelerate/Accelerate.h>

// AVAssetReader owns its track output. Each decoded buffer lives only
// until the end of openingRead, including on cancellation and errors.
void *openingReader(const char *path, int width, int height, int count, int fps) {
    @autoreleasepool {
        NSURL *url = [NSURL fileURLWithPath:[NSString stringWithUTF8String:path]];
        AVURLAsset *asset = [AVURLAsset URLAssetWithURL:url options:@{
            AVURLAssetPreferPreciseDurationAndTimingKey: @YES
        }];
        if (asset.tracks.count != 1) return NULL;
        AVAssetTrack *track = asset.tracks.firstObject;
        if (![track.mediaType isEqualToString:AVMediaTypeVideo] ||
            track.naturalSize.width != width || track.naturalSize.height != height ||
            fabs(track.nominalFrameRate - fps) > 0.0001 ||
            CMTimeCompare(asset.duration, CMTimeMake(count, fps)) != 0) return NULL;

        AVAssetReader *reader = [AVAssetReader assetReaderWithAsset:asset error:NULL];
        AVAssetReaderTrackOutput *output = [AVAssetReaderTrackOutput
            assetReaderTrackOutputWithTrack:track outputSettings:@{
                (id)kCVPixelBufferPixelFormatTypeKey: @(kCVPixelFormatType_32BGRA)
            }];
        output.alwaysCopiesSampleData = NO;
        if (!output || ![reader canAddOutput:output]) return NULL;
        [reader addOutput:output];
        if (![reader startReading]) return NULL;
        return [reader retain];
    }
}

int openingRead(void *context, unsigned char *pixels, int width, int height, int n, int fps) {
    @autoreleasepool {
        AVAssetReader *reader = context;
        CMSampleBufferRef sample = [reader.outputs.firstObject copyNextSampleBuffer];
        if (!sample) return 0;
        int ok = 0;
        CVPixelBufferRef image = CMSampleBufferGetImageBuffer(sample);
        if (image && CVPixelBufferGetWidth(image) == (size_t)width &&
            CVPixelBufferGetHeight(image) == (size_t)height &&
            CVPixelBufferGetPixelFormatType(image) == kCVPixelFormatType_32BGRA &&
            CMTimeCompare(CMSampleBufferGetPresentationTimeStamp(sample), CMTimeMake(n, fps)) == 0 &&
            CVPixelBufferLockBaseAddress(image, kCVPixelBufferLock_ReadOnly) == kCVReturnSuccess) {
            vImage_Buffer src = {CVPixelBufferGetBaseAddress(image), height, width,
                                 CVPixelBufferGetBytesPerRow(image)};
            vImage_Buffer dst = {pixels, height, width, 4 * width};
            const uint8_t channels[4] = {2, 1, 0, 3};
            ok = vImagePermuteChannels_ARGB8888(&src, &dst, channels, kvImageNoFlags) == kvImageNoError;
            CVPixelBufferUnlockBaseAddress(image, kCVPixelBufferLock_ReadOnly);
        }
        CFRelease(sample);
        return ok;
    }
}

void openingClose(void *context) {
    @autoreleasepool {
        AVAssetReader *reader = context;
        [reader cancelReading];
        [reader release];
    }
}

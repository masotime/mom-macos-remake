// Offline Metal pass for the atmospheric volume. The player only needs the movie.
// One process per shot. Each request and output raster has a fixed byte count.
#import <Foundation/Foundation.h>
#import <Metal/Metal.h>
#include <stdint.h>
#include <stdio.h>

static int fail(NSString *text) {
    fprintf(stderr, "%s\n", text.UTF8String);
    return 1;
}

int main(int argc, const char **argv) {
    @autoreleasepool {
        if (argc != 4) return fail(@"Expected source, width and height.");
        int w = atoi(argv[2]), h = atoi(argv[3]);
        if (w < 1 || h < 1 || w > 8192 || h > 8192) return fail(@"Invalid raster size.");
        id<MTLDevice> device = MTLCreateSystemDefaultDevice();
        if (!device) return fail(@"No Metal device found.");
        NSError *error = nil;
        NSString *path = [NSString stringWithUTF8String:argv[1]];
        NSString *src = [NSString stringWithContentsOfFile:path encoding:NSUTF8StringEncoding error:&error];
        if (!src) return fail(error.localizedDescription);
        id<MTLLibrary> lib = [device newLibraryWithSource:src options:nil error:&error];
        if (!lib) return fail(error.localizedDescription);
        id<MTLComputePipelineState> kernel =
            [device newComputePipelineStateWithFunction:[lib newFunctionWithName:@"volume"] error:&error];
        if (!kernel) return fail(error.localizedDescription);

        // A repeatable, periodic noise lattice. The sampler interpolates all
        // eight corners of the cell in one texture read.
        const int n = 128;
        MTLTextureDescriptor *desc = [MTLTextureDescriptor new];
        desc.textureType = MTLTextureType3D;
        desc.pixelFormat = MTLPixelFormatR8Unorm;
        desc.width = n;
        desc.height = n;
        desc.depth = n;
        desc.storageMode = MTLStorageModeShared;
        desc.usage = MTLTextureUsageShaderRead;
        id<MTLTexture> lattice = [device newTextureWithDescriptor:desc];
        NSMutableData *texels = [NSMutableData dataWithLength:n*n*n];
        uint8_t *values = texels.mutableBytes;
        uint32_t random = 0x4e6f7865;
        for (int i = 0; i < n*n*n; ++i) {
            random ^= random << 13;
            random ^= random >> 17;
            random ^= random << 5;
            values[i] = random >> 24;
        }
        [lattice replaceRegion:MTLRegionMake3D(0, 0, 0, n, n, n) mipmapLevel:0 slice:0
                     withBytes:values bytesPerRow:n bytesPerImage:n*n];
        id<MTLCommandQueue> queue = [device newCommandQueue];
        const size_t length = (size_t)w*h*4*2;
        id<MTLBuffer> output = [device newBufferWithLength:length options:MTLResourceStorageModeShared];
        if (!output || !queue || !lattice) return fail(@"Unable to prepare volume.");
        float params[16];
        while (fread(params, sizeof(params), 1, stdin) == 1) {
            @autoreleasepool {
                params[0] = w;
                params[1] = h;
                id<MTLCommandBuffer> buffer = [queue commandBuffer];
                id<MTLComputeCommandEncoder> pass = [buffer computeCommandEncoder];
                [pass setComputePipelineState:kernel];
                [pass setBuffer:output offset:0 atIndex:0];
                [pass setBytes:params length:sizeof(params) atIndex:1];
                [pass setTexture:lattice atIndex:0];
                [pass dispatchThreads:MTLSizeMake(w, h, 1) threadsPerThreadgroup:MTLSizeMake(16, 8, 1)];
                [pass endEncoding];
                [buffer commit];
                [buffer waitUntilCompleted];
                if (buffer.error) return fail(buffer.error.localizedDescription);
                if (fwrite(output.contents, length, 1, stdout) != 1 || fflush(stdout) != 0)
                    return fail(@"Unable to return finished volume.");
            }
        }
    }
    return 0;
}

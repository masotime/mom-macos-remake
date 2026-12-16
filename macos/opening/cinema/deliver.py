"""Encode the CG plates once. Assemble the cut by stream copy, with no sound."""
import argparse
from fractions import Fraction
from hashlib import sha256
import json
from pathlib import Path
import subprocess
import tempfile

import numpy as np

from edit import FPS, SHOTS, TOTAL, WIDTH, HEIGHT
from process import frames


def fade(shot, frame):
    """The in-game logo and end fades in display space, sampled at 30 Hz."""
    duration = 2*shot.count
    if shot.number <= 3:
        return min(1., (2*min(frame, shot.count-1-frame)+1)/min(26, duration//3+1))
    if shot.number == len(SHOTS):
        return min(1., (duration-2*frame-1)/min(duration, 17))
    return 1.


def inspect(path, count):
    result = subprocess.run([
        'ffprobe', '-v', 'error', '-show_entries',
        'stream=codec_type,codec_name,codec_tag_string,width,height,pix_fmt,r_frame_rate,'
        'time_base,duration_ts,color_range,color_space,color_transfer,color_primaries:'
        'frame=best_effort_timestamp', '-of', 'json', path,
    ], check=True, capture_output=True, text=True)
    info = json.loads(result.stdout)
    if result.stderr or len(info['streams']) != 1:
        raise ValueError(f'Expected one clean silent picture track at {path}: {result.stderr}')
    track = info['streams'][0]
    expected = dict(codec_type='video', codec_name='hevc', codec_tag_string='hvc1',
                    width=WIDTH, height=HEIGHT, pix_fmt='yuv420p10le', color_range='tv',
                    color_space='bt709', color_transfer='bt709', color_primaries='bt709')
    if any(track.get(k) != v for k, v in expected.items()):
        raise ValueError(f'Unexpected stream format in {path}: {track}')
    unit = Fraction(track['time_base'])
    if (Fraction(track['r_frame_rate']) != FPS or track['duration_ts']*unit*FPS != count
            or len(info['frames']) != count or any(
                row['best_effort_timestamp']*unit*FPS != i for i, row in enumerate(info['frames']))):
        raise ValueError(f'Bad presentation times in {path}')
    print(f'{path.name} verified {count} frames, {path.stat().st_size:,} bytes', flush=True)


def encode(src, volume, shot, destination):
    with tempfile.TemporaryDirectory(dir=destination.parent) as work:
        path = Path(work)/destination.name
        command = [
            'ffmpeg', '-nostdin', '-hide_banner', '-v', 'error', '-xerror', '-f', 'rawvideo',
            '-pixel_format', 'bgr48le', '-video_size', f'{WIDTH}x{HEIGHT}', '-framerate', str(FPS),
            '-i', 'pipe:0', '-map', '0:v:0', '-an',
            '-vf', 'scale=out_color_matrix=bt709:flags=lanczos+accurate_rnd+full_chroma_inp+full_chroma_int,'
                   'setparams=color_primaries=bt709:color_trc=bt709:colorspace=bt709',
            '-colorspace', 'bt709', '-color_primaries', 'bt709', '-color_trc', 'bt709',
            '-c:v', 'libx265', '-pix_fmt', 'yuv420p10le', '-tag:v', 'hvc1',
            '-crf', '15', '-preset', 'slow', '-x265-params',
            'pools=7:log-level=error:aq-mode=3:aq-strength=0.8:no-sao=1:keyint=60:open-gop=0:'
            'colorprim=bt709:transfer=bt709:colormatrix=bt709',
            '-video_track_timescale', '30000', path,
        ]
        with subprocess.Popen(command, stdin=subprocess.PIPE) as movie:
            with movie.stdin as pipe:
                for f, im in frames(src, volume, shot, shot.frames(), cinema=True):
                    if im.shape != (HEIGHT, WIDTH, 3) or im.dtype != np.dtype('<u2'):
                        raise ValueError(f'Wrong size or depth on shot {shot.number} frame {f}')
                    opacity = fade(shot, f)
                    if opacity < 1.:
                        im = np.rint(im.astype(np.float32)*opacity).astype(np.uint16)
                    pipe.write(im)
                    if f % 10 == 0:
                        print(f'Packing {shot.number:02}/{f:03}', flush=True)
            movie.wait()
            if movie.returncode:
                raise subprocess.CalledProcessError(movie.returncode, command)
        inspect(path, shot.count)
        path.replace(destination)


def join(reels, destination):
    """Only numbered, independently rendered reels can enter the silent package."""
    destination.parent.mkdir(parents=True, exist_ok=True)
    script = ''.join(f'file {n:02}.mp4\n' for n in SHOTS)
    with tempfile.TemporaryDirectory(dir=reels) as scratch:
        # ffconcat is relative to its input file. Keep the script and reels
        # together even when the working directory has spaces or quotes.
        playlist = Path(scratch)/'cut.ffconcat'
        playlist.write_text(script.replace('file ', 'file ../'))
        with tempfile.TemporaryDirectory(dir=destination.parent) as work:
            path = Path(work)/destination.name
            subprocess.run(['ffmpeg', '-nostdin', '-v', 'error', '-xerror', '-f', 'concat',
                            '-safe', '0', '-i', playlist, '-map', '0:v:0', '-c:v', 'copy',
                            '-an', '-movflags', '+faststart', '-video_track_timescale', '30000',
                            path], check=True)
            inspect(path, TOTAL)
            print(f'Picture SHA256 {sha256(path.read_bytes()).hexdigest()}')
            path.replace(destination)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--src', type=Path, required=True, help='Working folder for plates and reels')
    p.add_argument('--volume', type=Path, help='Compiled atmospheric renderer')
    p.add_argument('--shots', type=int, choices=SHOTS, nargs='+')
    p.add_argument('--movie', type=Path, help='Join all 13 reels to a silent MP4')
    args = p.parse_args()
    if not (args.shots or args.movie) or args.shots and not args.volume:
        p.error('Use --shots with --volume to encode, --movie to assemble, or both')
    reels = args.src/'reels'
    reels.mkdir(parents=True, exist_ok=True)
    for number in args.shots or ():
        encode(args.src, args.volume, SHOTS[number], reels/f'{number:02}.mp4')
    if args.movie:
        for n, shot in SHOTS.items():
            if n not in (args.shots or ()):
                inspect(reels/f'{n:02}.mp4', shot.count)
        join(reels, args.movie)


if __name__ == '__main__':
    main()

"""Publish a private QuickTime preview from a packaged HD game's own soundtrack."""
import argparse
from fractions import Fraction
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile

if __package__:
    from .picture import FPS, PAIRS, TOTAL
else:
    from picture import FPS, PAIRS, TOTAL

ROOT = Path(__file__).resolve().parents[2]
PREVIEWS = ROOT/'dist/Previews/Opening'
DEFAULT = ROOT/'dist/Master of Magic HD.app/Contents/Resources/GameData'


def digest(path):
    with path.open('rb') as file:
        return hashlib.file_digest(file, 'sha256').hexdigest()


def picture_hash(path):
    # The hash muxer sees the original compressed access units with -c:v copy.
    return subprocess.check_output(
        ['ffmpeg', '-nostdin', '-v', 'error', '-xerror', '-i', path, '-map', '0:v:0',
         '-c:v', 'copy', '-f', 'hash', '-hash', 'sha256', '-'], text=True).strip()


def streams(path, with_audio):
    info = json.loads(subprocess.check_output(
        ['ffprobe', '-v', 'error', '-show_streams', '-of', 'json', path]))
    tracks = info['streams']
    if len(tracks) != (2 if with_audio else 1):
        raise ValueError(f'Unexpected track count in {path}')
    for track in tracks:
        if track['start_pts'] != 0 or Fraction(track['time_base'])*track['duration_ts'] != Fraction(TOTAL, FPS):
            raise ValueError(f'Unexpected start time or duration in {path}')
    video = tracks[0]
    if (video['codec_tag_string'] != 'hvc1' or video['pix_fmt'] != 'yuv420p10le' or
            (video['width'], video['height']) != (2560, 1440) or
            int(video['nb_frames']) != TOTAL or Fraction(video['avg_frame_rate']) != FPS):
        raise ValueError(f'Expected the complete HD picture in {path}')
    if with_audio:
        audio = tracks[1]
        if audio['codec_name'] != 'aac' or audio['sample_rate'] != '44100' or audio['channels'] != 2:
            raise ValueError('Expected the 44.1 kHz stereo mix')


def export(data, folder):
    source, mix = data/'Opening.mp4', data/'Opening.f32'
    if mix.stat().st_size != PAIRS*8:
        raise ValueError('Unexpected soundtrack length')
    streams(source, False)
    target = folder/'Opening.mp4'
    if target.resolve() == source.resolve():
        raise ValueError('Do not overwrite the game picture')
    folder.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=folder) as temp:
        output = Path(temp)/target.name
        subprocess.run([
            'ffmpeg', '-nostdin', '-v', 'error', '-xerror', '-i', source,
            '-f', 'f32le', '-ar', '44100', '-ac', '2', '-i', mix,
            '-map', '0:v:0', '-map', '1:a:0', '-c:v', 'copy', '-c:a', 'aac', '-b:a', '288k',
            '-movie_timescale', '44100',
            '-metadata', 'title=Master of Magic HD — Opening', '-movflags', '+faststart', output,
        ], check=True)
        streams(output, True)
        if picture_hash(source) != picture_hash(output):
            raise ValueError('Export changed the picture')
        subprocess.run(['ffmpeg', '-v', 'error', '-xerror', '-nostdin', '-i', output,
                        '-map', '0', '-f', 'null', '-'], check=True)
        manifest = output.with_suffix('.json')
        manifest.write_text(json.dumps(dict(
            picture_sha256=digest(source), soundtrack_sha256=digest(mix),
            file_sha256=digest(output), frames=TOTAL, seconds=TOTAL/FPS, fps=FPS,
            video='HEVC Main 10, 2560x1440, stream copy',
            audio='Private Classic voice and effect recordings, original XMI score, 44100 Hz stereo AAC',
        ), indent=2)+'\n')
        output.replace(target)
        manifest.replace(target.with_suffix('.json'))
    print(f'Checked all {TOTAL:,} frames and {PAIRS:,} stereo sample pairs in {target}')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--data', type=Path, default=DEFAULT, help='Packaged GameData directory')
    parser.add_argument('--out', type=Path, default=PREVIEWS, help='Private preview folder')
    args = parser.parse_args()
    export(args.data, args.out)

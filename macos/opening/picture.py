"""Reassemble the silent opening at package time with only the Python stdlib."""
from hashlib import sha256
from pathlib import Path

if __package__:
    from .cinema.edit import FPS, SHOTS, TOTAL
else:
    from cinema.edit import FPS, SHOTS, TOTAL

ORIGINAL = '3c092a724ecf301aaa818600a28923e2ea241527d35f30fd71e3fc445f71563e'
REELS = Path(__file__).resolve().parent/'cinema/reels'
NAMES = tuple(f'{i:02}.mp4' for i in SHOTS)
HEADER = 'Opening.header'
MOVIE = 'Opening.mp4'
SUMS = 'Opening.sha256'
PAIRS = TOTAL*(44100//FPS)


def picture_digest(path):
    with path.open('rb') as stream:
        digest = sha256()
        for part in iter(lambda: stream.read(1024*1024), b''):
            digest.update(part)
        return digest.hexdigest()


def manifest(folder):
    entries = dict(reversed(line.split()) for line in (folder/SUMS).read_text().splitlines())
    if set(entries) != {MOVIE, HEADER, *NAMES}:
        raise ValueError('Incomplete picture manifest')
    return entries


def samples(data):
    """Locate the single media payload in our small, non-fragmented MP4 files."""
    pos = 0
    region = None
    while pos < len(data):
        size = int.from_bytes(data[pos:pos+4], 'big')
        if size < 8 or pos+size > len(data):
            raise ValueError('Invalid or unsupported MP4 box size')
        if data[pos+4:pos+8] == b'mdat':
            if region is not None:
                raise ValueError('Unexpected second MP4 media box')
            region = slice(pos+8, pos+size)
        pos += size
    if region is None:
        raise ValueError('No MP4 media box')
    return region


def assemble(folder, output=None):
    """Copy the fast-start header and thirteen unchanged runs of HEVC samples."""
    checksums = manifest(folder)
    combined = sha256()
    for name in (HEADER, *NAMES):
        data = (folder/name).read_bytes()
        if sha256(data).hexdigest() != checksums[name]:
            raise ValueError(f'Damaged cinematic asset {name}')
        part = data if name == HEADER else memoryview(data)[samples(data)]
        combined.update(part)
        if output is not None:
            output.write(part)
    if combined.hexdigest() != checksums[MOVIE]:
        raise ValueError('Unexpected HD picture after assembly')
    return combined.hexdigest()


def verify(data):
    if picture_digest(data/'INTRO.LBX') != ORIGINAL:
        raise ValueError('This edition needs its own opening')
    if (data/'Opening.f32').stat().st_size != PAIRS*8:
        raise ValueError('Incorrect length for the private stereo mix')
    picture = picture_digest(data/MOVIE)
    if picture != manifest(REELS)[MOVIE]:
        raise ValueError('Unexpected picture in packaged game')
    return picture

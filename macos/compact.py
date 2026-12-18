"""Make the Mac runtime assets. Keep the editable images and seekable reels intact."""
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
from pathlib import Path
import struct
from subprocess import CalledProcessError, check_output, PIPE, Popen, run
import tempfile
import zipfile

HERE = Path(__file__).resolve().parent
GAME = HERE.parent / "game/magic"
MOVIE_QUALITY = "0.72"
INDEX = "Art.json"
# Bump this when changing the manifest format. Recipes identify the codec settings.
VERSION = 1


def digest(path):
    with path.open('rb') as source:
        return hashlib.file_digest(source, 'sha256').hexdigest()


def recipe(path):
    if path.suffix == '.reel':
        return f'hevc-alpha-{MOVIE_QUALITY}'
    if path.suffix == '.jpg':
        return 'painting'
    # Only opaque RGB paintings are candidates for lossy compression. All
    # masks, terrain, pose sheets and sources with alpha retain visible RGBA.
    if path.parts[0] in ('skin', 'cityview') and path.suffix == '.png':
        with (GAME/path).open('rb') as image:
            header = image.read(26)
        if len(header) == 26 and header[25] == 2:  # IHDR truecolor
            return 'painting'
    return 'lossless-fast2'


def outputs(path):
    if path.suffix == '.reel':
        return path.with_suffix('.mov'), path.with_suffix('.json')
    return (path.with_suffix('.jxl'),)


def encode_image(source, target, kind):
    if kind == 'painting':
        flags = ['-d', '1', '--lossless_jpeg=0']
    else:
        # Reduces cold decode stalls when a new pose loads during combat.
        flags = ['-d', '0', '--keep_invisible=0', '--faster_decoding=2']
    command = ['cjxl', '-', str(target), '-e', '5', '--num_threads=2', *flags]
    if source.suffix == '.webp':
        # VP8L guard atlases. Some cjxl builds do not accept WebP directly.
        png = check_output(['dwebp', source, '-quiet', '-o', '-'])
        run(command, input=png, check=True, capture_output=True)
    else:
        command[1] = str(source)
        run(command, check=True, capture_output=True)


def compiler(target):
    flags = check_output(['pkg-config', '--cflags', '--libs', 'libwebp'], text=True).split()
    run(['xcrun', 'clang', '-fobjc-arc', '-O2', '-Wno-deprecated-declarations',
         HERE/'media/encode.m', '-o', target, *flags,
         '-framework', 'Foundation', '-framework', 'AVFoundation', '-framework', 'CoreVideo',
         '-framework', 'CoreMedia', '-framework', 'VideoToolbox'], check=True)


def encode_movie(tool, source, movie, cue):
    with zipfile.ZipFile(source) as take:
        track = take.read("take.json")
        info = json.loads(track)
        count = info.get("count", len(info.get("hand", [])))
        if info['fps'] != 30 or count <= 0 or count + 1 != len(take.filelist):
            raise ValueError(f'Bad reel {source}')
        args = [tool, movie, str(info['width']), str(info['height']), str(count), MOVIE_QUALITY]
        with Popen(args, stdin=PIPE) as child:
            with child.stdin as stream:
                for frame in range(count):
                    packet = take.read(f'{frame:03}.webp')
                    stream.write(struct.pack('<I', len(packet)))
                    stream.write(packet)
            if child.wait():
                raise ValueError(f'HEVC encoding failed for {source}')
        cue.write_bytes(track)


def load_index(resources):
    path = resources / INDEX
    if path.is_file() and not path.is_symlink():
        return json.loads(path.read_bytes())
    return {}


def fingerprint():
    return [VERSION, digest(HERE/'media/encode.m')]


def prepare(resources, paths, previous, store):
    """Reuse only verified files from the preceding signed build. No separate disk cache."""
    root = resources/'Art'
    for directory in {p.parent for p in paths}:
        (root/directory).mkdir(parents=True, exist_ok=True)
    index = load_index(previous)
    # Changing the movie encoder leaves the independent image recipes valid.
    version = index.get('version', [])
    old = index.get('assets', {}) if version[:1] == [VERSION] else {}
    same_encoder = version == fingerprint()
    entries, pending = {}, []
    for path in sorted(paths):
        key = str(path)
        kind = recipe(path)
        sha = digest(GAME/path)
        prior = old.get(key, {}) if path.suffix != '.reel' or same_encoder else {}
        files = outputs(path)
        if (prior.get('source') == sha and prior.get('recipe') == kind
                and all((previous/'Art'/p).is_file() and not (previous/'Art'/p).is_symlink()
                        and digest(previous/'Art'/p) == prior['files'].get(str(p)) for p in files)):
            for p in files:
                store(previous/'Art'/p, root/p)
            entries[key] = prior
        else:
            entries[key] = {'source': sha, 'recipe': kind}
            pending.append(path)

    print(f"Reused {len(entries)-len(pending)} inputs. Encoding {len(pending)}.", flush=True)
    with tempfile.TemporaryDirectory(dir=resources.parent) as scratch:
        tool = Path(scratch)/'encode'
        movies = [p for p in pending if p.suffix == '.reel']
        if movies:
            compiler(tool)

        def convert(path):
            files = [root/p for p in outputs(path)]
            try:
                if path.suffix == '.reel':
                    encode_movie(tool, GAME/path, *files)
                else:
                    encode_image(GAME/path, files[0], entries[str(path)]['recipe'])
            except CalledProcessError as exc:
                detail = (exc.stderr or b'').decode(errors='replace')
                raise RuntimeError(f'Could not encode {path} {detail}') from exc
            entries[str(path)]['files'] = {str(f.relative_to(root)): digest(f) for f in files}

        pictures = [p for p in pending if p.suffix != '.reel']
        for items, jobs, interval, label in [(movies, 2, 10, 'HEVC'), (pictures, 5, 250, 'JXL')]:
            with ThreadPoolExecutor(jobs) as pool:
                for i, _ in enumerate(pool.map(convert, items), 1):
                    if i % interval == 0 or i == len(items):
                        print(f"{label} inputs encoded {i}/{len(items)}", flush=True)
    write_index(resources, entries)


def write_index(resources, entries):
    (resources/INDEX).write_text(json.dumps({'version': fingerprint(), 'assets': entries}, sort_keys=True)+'\n')


def subset(resources, paths, game, store):
    index = load_index(game)['assets']
    for path in paths:
        (resources/'Art'/path.parent).mkdir(exist_ok=True, parents=True)
        for p in outputs(path):
            store(game/'Art'/p, resources/'Art'/p)
    write_index(resources, {str(p): index[str(p)] for p in paths})

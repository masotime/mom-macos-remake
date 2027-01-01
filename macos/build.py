"""Assemble personal Apple Silicon apps from the local GOG Classic data."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import plistlib
import shutil
from subprocess import check_output, run
import tempfile
import zipfile

if __package__:
    from . import compact
    from .screenshots import clone
    from .opening import picture
    from .voices.pack import include_voices
else:
    import compact
    from screenshots import clone
    from opening import picture
    from voices.pack import include_voices

ROOT = Path(__file__).resolve().parents[1]
BUILD = ROOT / '.build'
DIST = ROOT / 'dist'
DEFAULT_DATA = Path.home() / 'Downloads/master_of_magic_classic/DOS'


def copy_icon(resources, source):
    # GOG ships a square PNG in the Linux installer. Convert it to the Mac
    # icon container, keeping the original artwork outside the source tree.
    installer = source.parent / 'gog_master_of_magic_2.0.0.3.sh'
    if not installer.is_file():
        return {}
    with tempfile.TemporaryDirectory(dir=BUILD) as temp:
        png = Path(temp) / 'icon.png'
        with zipfile.ZipFile(installer) as package:
            png.write_bytes(package.read('data/noarch/support/icon.png'))
        return encode_icon(resources, png)


def encode_icon(resources, png):
    with tempfile.TemporaryDirectory(dir=BUILD) as temp:
        icons = Path(temp) / 'Game.iconset'
        icons.mkdir()
        for size in [16, 32, 128, 256, 512]:
            for scale in [1, 2]:
                out = icons / (f'icon_{size}x{size}' + ('@2x' if scale == 2 else '') + '.png')
                run(['sips', '-Z', str(size * scale), png, '--out', out], check=True, capture_output=True)
        run(['iconutil', '-c', 'icns', icons, '-o', resources / 'Game.icns'], check=True)
    return {'CFBundleIconFile': 'Game.icns'}


def include_opening(data, packed=False):
    source = hashlib.sha256((data / 'INTRO.LBX').read_bytes()).hexdigest()
    # The new picture is built entirely from the project rigs. Only a local
    # app gets its accompanying recording, mixed from the user's archives.
    if source == picture.ORIGINAL and picture.REELS.is_dir():
        with (data/picture.MOVIE).open('xb') as movie:
            picture.assemble(picture.REELS, movie)
        run(['go', 'run', '-mod=readonly', './macos/opening', '--soundtrack', data,
             data/'Opening.f32'], cwd=ROOT, check=True)
        picture.verify(data)
        print(f"3D opening with a private {picture.TOTAL/picture.FPS:.3f}-second soundtrack", flush=True)
        # Keep the independent restoration for development. When a packed
        # game has its verified movie, it can already live-scale INTRO.LBX
        # in the event of a decoder failure.
        if packed:
            return
    cache = BUILD / 'opening' / source
    if not cache.is_dir():
        if not (data/'Opening.mp4').exists():
            print("No matching HD opening. Using the built-in cinematic scaler.", flush=True)
        return
    index = json.loads((cache / 'index.json').read_text())
    if (index['source'] != source or len(index['frames']) != 330
            or set(index['frames'].values()) != set(index['sha256'])):
        raise ValueError(f'Incomplete opening in {cache}')
    dest = data / 'IntroHD'
    dest.mkdir()
    shutil.copyfile(cache / 'index.json', dest / 'index.json')
    for key, expected in index['sha256'].items():
        if len(key) != 64 or any(c not in '0123456789abcdef' for c in key):
            raise ValueError('Invalid opening key')
        file = cache / (key + '.png')
        if hashlib.sha256(file.read_bytes()).hexdigest() != expected:
            raise ValueError(f'Damaged restoration in {file}')
        # Share storage on APFS while keeping the signed app self-contained.
        target = dest / file.name
        if file.is_symlink() or not clone(file, target):
            shutil.copyfile(file, target)
    print(f"Opening cinematic with {len(index['frames'])} restored frames", flush=True)


def sign(path):
    run(['codesign', '--force', '--sign', '-', '--timestamp=none', path], check=True)


ART_GROUPS = ('skin', 'cinema', 'banish/hdart', 'combat/hdart', 'cityview/hdart', 'maplib/hdart', 'unitview')


def bundle_art():
    # Use the manifest tag to include the separately streamed cinema reels
    # without linking them into the game or the development binaries.
    game = ROOT/'game/magic'
    packages = ['./game/magic/'+g for g in ART_GROUPS]
    layout = r'{{$base := .Dir}}{{range .EmbedFiles}}{{$base}}/{{.}}{{"\n"}}{{end}}'
    paths = check_output(['go', 'list', '-mod=readonly', '-tags=embedcinema', '-f', layout, *packages], cwd=ROOT, text=True)
    images = [Path(path).relative_to(game) for path in paths.splitlines()
              if path.endswith(('.png', '.jpg', '.webp', '.reel'))]
    if {str(path.parent) for path in images} != set(ART_GROUPS):
        raise ValueError("Incomplete set of HD art groups")
    return images


def store(source, target):
    if source.is_symlink() or not clone(source, target):
        shutil.copyfile(source, target)


def include_art(resources, images):
    root = resources/'Art'
    for group in ART_GROUPS:
        (root/group).mkdir(parents=True)
    for image in images:
        store(ROOT/'game/magic'/image, root/image)


def licenses(resources):
    shutil.copyfile(ROOT/'LICENSE', resources/'Engine-License.txt')
    for path in [ROOT/'lib/font/Alegreya-OFL.txt', ROOT/'game/magic/game/hdart/Cinzel-OFL.txt',
                 ROOT/'macos/voices/Vorbis-License.txt']:
        shutil.copyfile(path, resources/path.name)


def include_dialogue(source, data):
    # The audience reads DIPLOMSG.LBX directly. Extract the prompts,
    # counteroffer fragments and choices from the English 1.31 executable.
    original = next((p for p in source.iterdir() if p.name.upper() == 'WIZARDS.EXE'), None)
    if original:
        buf = original.read_bytes()
        prompts = buf[0x2e256:0x2e339] + buf[0x2e360:0x2e3bc] + buf[0x2e3fc:0x2e47c]
        if hashlib.sha256(prompts).hexdigest() == 'ebd50c9fc7da1354d71b00b6147811ede0ceca37fc427ee31dfd88ff5bbea190':
            choices = buf[0x2e146:0x2e256] + buf[0x2e3bc:0x2e3fc]
            if hashlib.sha256(choices).hexdigest() == '2c43ce32abba46bf9b2e675d5db7b1cd9abb83310e1db193a0a5605d78c50b96':
                prompts += choices
            (data / 'DIPLO131.DAT').write_bytes(prompts)


def package(binary, source, classic=False, hd=False, images=(), packed=False):
    name = 'ReMoM Classic' if classic else 'Master of Magic'
    identifier = 'local.masotime.' + ('remomclassic' if classic else 'masterofmagic')
    if hd:
        name += ' HD'
        identifier += '.hd'
    target = DIST / (name + '.app')
    files = {p.name.upper(): p for p in source.iterdir() if p.suffix.lower() == '.lbx'}
    required = {'MAGIC.LBX', 'TERRAIN.LBX', 'UNITS1.LBX', 'SPELLS.LBX', 'MAINSCRN.LBX', 'INTRO.LBX', 'DIPLOMSG.LBX'}
    if len(files) != 101 or not required.issubset(files):
        raise ValueError(f'Expected the 101 English Classic LBX files in {source}')
    if classic:
        for extra in ['CONFIG.MOM', 'MAGIC.SET']:
            files[extra] = source/extra
    DIST.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(dir=DIST) as temp:
        app = Path(temp)/target.name
        contents = app/'Contents'
        resources = contents/'Resources'
        mac = contents/'MacOS'
        data = resources/'GameData'
        mac.mkdir(parents=True)
        data.mkdir(parents=True)
        for filename, original in files.items():
            store(original, data/filename)
        # The original starting picks are stored outside SPELLDAT.LBX.
        # Include only a verified local table, never an executable.
        if not classic:
            include_dialogue(source, data)
            include_voices(source, data, store)
            original = next((p for p in source.iterdir() if p.name.upper() == 'MAGIC.EXE'), None)
            if original:
                with original.open('rb') as game:
                    game.seek(0x2717a)
                    order = game.read(130)
                if hashlib.sha256(order).hexdigest() == 'fa1f97d68d8fb9fc4f60511624e709661173ee937c3e8a37a3767b27e2eb21f6':
                    (data / 'START131.DAT').write_bytes(order)
        if hd:
            include_opening(data, packed)
            if packed:
                compact.prepare(resources, images, target/'Contents/Resources', store)
            else:
                include_art(resources, images)
        executable = mac/name
        shutil.copy2(binary, executable)
        run(['lipo', '-verify_arch', 'arm64', executable], check=True)
        if classic:
            frameworks = contents/'Frameworks'
            frameworks.mkdir()
            for lib in ['SDL2', 'SDL2_mixer']:
                dylib = f'lib{lib}-2.0.0.dylib'
                shutil.copy2(BUILD/'sdl-local/lib'/dylib, frameworks/dylib)
                sign(frameworks/dylib)
                shutil.copyfile(BUILD/'sdl-local/share/licenses'/lib/'LICENSE.txt', resources/(lib+'.txt'))
            shutil.copyfile(BUILD/'classic-src/LICENSE.md', resources/'ReMoM-License.md')
        else:
            licenses(resources)
        info = dict(CFBundleIdentifier=identifier, CFBundleExecutable=name, CFBundleName=name,
                    CFBundleDisplayName=name, CFBundlePackageType='APPL', CFBundleVersion='1',
                    CFBundleShortVersionString='1.0', NSHighResolutionCapable=True,
                    LSApplicationCategoryType='public.app-category.strategy-games',
                    LSMinimumSystemVersion='14.0' if packed else '13.0', **copy_icon(resources, source))
        publish(app, info)


def publish(app, info):
    target = DIST / app.name
    (app/'Contents/Info.plist').write_bytes(plistlib.dumps(info))
    sign(app)
    run(['codesign', '--verify', '--deep', '--strict', app], check=True)
    # Only replace a previously generated bundle, after all checks.
    if target.is_symlink():
        raise ValueError(f'Unrelated app at {target}')
    previous = app.parent / 'previous.app'
    if target.exists():
        old = plistlib.loads((target/'Contents/Info.plist').read_bytes())
        if old.get('CFBundleIdentifier') != info['CFBundleIdentifier']:
            raise ValueError(f'Unrelated app at {target}')
        target.rename(previous)
    try:
        app.rename(target)
    except OSError:
        if previous.exists() and not target.exists():
            previous.rename(target)
        raise
    print(target, flush=True)


def compile_game(binary, hd, mode=None):
    flags = []
    if hd:
        link = '-X main.edition=HD'
        if mode:
            link += ' -X main.studioMode='+mode
        flags = ['-tags=macbundle', '-ldflags', link]
    run(['go', 'build', '-mod=readonly', '-trimpath', *flags, '-o', binary, './game/magic'], cwd=ROOT,
        env={**os.environ, 'GOARCH':'arm64', 'CGO_ENABLED':'1', 'MACOSX_DEPLOYMENT_TARGET':'13.0',
             'CGO_CFLAGS':'-O2 -g -mmacosx-version-min=13.0',
             'CGO_LDFLAGS':'-O2 -g -mmacosx-version-min=13.0'}, check=True)


STUDIOS = (
    ('cutscenes', 'Cutscene Studio', 'lectern', ('SPELLDAT', 'DESC', 'MUSIC', 'SOUNDFX', 'BUILDDAT')),
    ('combat', 'Combat Studio', 'company', ('CMBTSND', 'SOUNDFX', 'SPELLDAT', 'NEWSOUND')),
    ('map', 'Map Studio', 'advisors', ('TERRAIN', 'TERRSTAT')),
    ('diplomacy', 'Diplomacy Studio', 'wizard-merlin', ('DIPLOMSG', 'MUSIC')),
)


def studio_dialogue(game, data):
    # Reuse exactly the installed cast, including partial and text-only builds.
    # Nothing else from the game or the recording workspace belongs here.
    if (game/'DIPLO131.DAT').is_file():
        store(game/'DIPLO131.DAT', data/'DIPLO131.DAT')
    for actor in range(14):
        path = Path('WizardVoices')/f'{actor:02d}.zip'
        if (game/path).is_file():
            (data/path.parent).mkdir(exist_ok=True)
            store(game/path, data/path)


def studios(images, packed, only=None):
    # Each bundle has its own Mach-O entry point and identity. Unsigned
    # artwork inputs can share APFS blocks after the executables are signed.
    src = ROOT/'macos/studios'
    game = DIST/'Master of Magic HD.app/Contents/Resources/GameData'
    with tempfile.TemporaryDirectory(dir=BUILD) as temp:
        tools = Path(temp)
        run(['xcrun', 'clang', '-fobjc-arc', '-arch', 'arm64', '-mmacosx-version-min=13.0',
             '-framework', 'AppKit', src/'icon.m', '-o', tools/'icon'], check=True)
        for mode, name, art, required in STUDIOS:
            if only and mode != only:
                continue
            with tempfile.TemporaryDirectory(dir=DIST) as stage:
                app = Path(stage)/(name+'.app')
                mac, resources = app/'Contents/MacOS', app/'Contents/Resources'
                mac.mkdir(parents=True)
                data = resources/'GameData'
                data.mkdir(parents=True)
                compile_game(mac/name, True, mode)
                for item in required:
                    store(game/(item+'.LBX'), data/(item+'.LBX'))
                licenses(resources)
                # The map editor never enters combat, cities or wizard setup.
                art_files = images
                if mode == 'combat':
                    art_files = [f for f in images if f.parent not in {Path('cinema'), Path('banish/hdart')}]
                if mode == 'map':
                    art_files = [f for f in images if f.parent == Path('maplib/hdart')
                                 or str(f) in ('skin/advisors.png', 'skin/regalia.png', 'skin/leather.png')]
                if mode == 'diplomacy':
                    studio_dialogue(game, data)
                    art_files = [f for f in images if str(f).startswith(('cinema/reply-', 'skin/wizard-'))
                                 or str(f) in ('skin/audience.png', 'skin/regalia.png', 'skin/leather.png')]
                if packed and only:
                    # The existing game may predate changes in the checkout.
                    compact.prepare(resources, art_files, game.parent, store)
                elif packed:
                    compact.subset(resources, art_files, game.parent, store)
                else:
                    include_art(resources, art_files)
                png = tools/(mode+'.png')
                run([tools/'icon', mode, ROOT/'game/magic/skin'/(art+'.png'), png], check=True)
                publish(app, dict(CFBundleIdentifier='local.masotime.masterofmagic.hd.'+mode,
                                  CFBundleExecutable=name, CFBundleName=name, CFBundleDisplayName=name,
                                  CFBundlePackageType='APPL', CFBundleVersion='1',
                                  CFBundleShortVersionString='1.0', NSHighResolutionCapable=True,
                                  LSMinimumSystemVersion='14.0' if packed else '13.0',
                                  LSApplicationCategoryType='public.app-category.developer-tools',
                                  **encode_icon(resources, png)))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--data', type=Path, default=DEFAULT_DATA)
    parser.add_argument('--reference', action='store_true', help='Also build the ReMoM comparison app')
    parser.add_argument('--hd', action='store_true', help='Build the 1440p game and all four standalone studios')
    parser.add_argument('--studio', choices=[s[0] for s in STUDIOS],
                        help='Build only this studio using GameData from the HD app in dist')
    parser.add_argument('--original-art', action='store_true',
                        help='keep source formats and the optional restored opening for HD development')
    args = parser.parse_args()
    packed = args.hd and not args.original_art
    source = args.data.resolve()
    BUILD.mkdir(exist_ok=True)
    if args.studio:
        if args.hd or args.reference:
            parser.error('--studio builds one app. Omit --hd and --reference.')
        resources = DIST/'Master of Magic HD.app/Contents/Resources'
        if not (resources/'GameData').is_dir():
            parser.error('Build the game with --hd before using --studio.')
        studios(bundle_art(), not args.original_art and (resources/compact.INDEX).is_file(), args.studio)
        return
    # The signed app is the deliverable. Release the large unsigned staging
    # binary as soon as packaging finishes, including failed builds.
    with tempfile.TemporaryDirectory(dir=BUILD) as temp:
        binary = Path(temp)/('magic-hd' if args.hd else 'magic-game')
        images = bundle_art() if args.hd else ()
        compile_game(binary, args.hd)
        package(binary, source, hd=args.hd, images=images, packed=packed)
    if args.hd:
        studios(images, packed)
    if args.reference:
        import reference
        package(reference.build(), source, classic=True)


if __name__ == '__main__':
    main()

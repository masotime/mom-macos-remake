"""Assemble personal Apple Silicon apps from the local GOG Classic data."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import plistlib
import shutil
from subprocess import run
import tempfile
import zipfile

if __package__:
    from .screenshots import clone
else:
    from screenshots import clone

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
        icons = Path(temp) / 'Game.iconset'
        icons.mkdir()
        for size in [16, 32, 128, 256, 512]:
            for scale in [1, 2]:
                out = icons / (f'icon_{size}x{size}' + ('@2x' if scale == 2 else '') + '.png')
                run(['sips', '-Z', str(size * scale), png, '--out', out], check=True, capture_output=True)
        run(['iconutil', '-c', 'icns', icons, '-o', resources / 'Game.icns'], check=True)
    return {'CFBundleIconFile': 'Game.icns'}


def include_opening(data):
    source = hashlib.sha256((data / 'INTRO.LBX').read_bytes()).hexdigest()
    cache = BUILD / 'opening' / source
    if not cache.is_dir():
        print("No restoration for this INTRO.LBX. Using the built-in cinematic scaler.", flush=True)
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


def package(binary, source, classic=False, hd=False):
    name = 'ReMoM Classic' if classic else 'Master of Magic'
    identifier = 'local.masotime.' + ('remomclassic' if classic else 'masterofmagic')
    if hd:
        name += ' HD'
        identifier += '.hd'
    target = DIST / (name + '.app')
    files = {p.name.upper(): p for p in source.iterdir() if p.suffix.lower() == '.lbx'}
    required = {'MAGIC.LBX', 'TERRAIN.LBX', 'UNITS1.LBX', 'SPELLS.LBX', 'MAINSCRN.LBX', 'INTRO.LBX'}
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
            shutil.copyfile(original, data/filename)
        # The original starting picks are stored outside SPELLDAT.LBX.
        # Include only a verified local table, never an executable.
        if not classic:
            original = next((p for p in source.iterdir() if p.name.upper() == 'MAGIC.EXE'), None)
            if original:
                with original.open('rb') as game:
                    game.seek(0x2717a)
                    order = game.read(130)
                if hashlib.sha256(order).hexdigest() == 'fa1f97d68d8fb9fc4f60511624e709661173ee937c3e8a37a3767b27e2eb21f6':
                    (data / 'START131.DAT').write_bytes(order)
        if hd:
            include_opening(data)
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
            shutil.copyfile(ROOT/'LICENSE', resources/'Engine-License.txt')
            for path in [ROOT/'lib/font/Alegreya-OFL.txt', ROOT/'game/magic/game/hdart/Cinzel-OFL.txt']:
                shutil.copyfile(path, resources/path.name)
        info = dict(CFBundleIdentifier=identifier, CFBundleExecutable=name, CFBundleName=name,
                    CFBundleDisplayName=name, CFBundlePackageType='APPL', CFBundleVersion='1',
                    CFBundleShortVersionString='1.0', NSHighResolutionCapable=True,
                    LSApplicationCategoryType='public.app-category.strategy-games',
                    LSMinimumSystemVersion='13.0', **copy_icon(resources, source))
        (contents/'Info.plist').write_bytes(plistlib.dumps(info))
        sign(app)
        run(['codesign', '--verify', '--deep', '--strict', app], check=True)
        # Replace only our own previously generated bundle, after all checks.
        if target.exists():
            old = plistlib.loads((target/'Contents/Info.plist').read_bytes())
            if old.get('CFBundleIdentifier') != identifier or target.is_symlink():
                raise ValueError(f'Unrelated app at {target}')
            target.rename(Path(temp)/'previous.app')
        app.rename(target)
    print(target, flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--data', type=Path, default=DEFAULT_DATA)
    parser.add_argument('--reference', action='store_true', help='Also build the ReMoM comparison app')
    parser.add_argument('--hd', action='store_true', help='Build the 1440p edition with the opening movie and main menu')
    args = parser.parse_args()
    source = args.data.resolve()
    BUILD.mkdir(exist_ok=True)
    binary = BUILD/('magic-hd' if args.hd else 'magic-game')
    flags = ['-ldflags', '-X main.edition=HD'] if args.hd else []
    run(['go', 'build', '-mod=readonly', '-trimpath', *flags, '-o', binary, './game/magic'], cwd=ROOT,
        env={**os.environ, 'GOARCH':'arm64', 'CGO_ENABLED':'1', 'MACOSX_DEPLOYMENT_TARGET':'13.0',
             'CGO_CFLAGS':'-O2 -g -mmacosx-version-min=13.0',
             'CGO_LDFLAGS':'-O2 -g -mmacosx-version-min=13.0'}, check=True)
    package(binary, source, hd=args.hd)
    if args.reference:
        import reference
        package(reference.build(), source, classic=True)


if __name__ == '__main__':
    main()

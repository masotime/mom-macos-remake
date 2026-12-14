"""Build the optional 1.31 comparison engine locally, entirely from pinned sources."""
from pathlib import Path
from subprocess import run, check_output

BUILD = Path(__file__).resolve().parents[1] / '.build'
PREFIX = BUILD / 'sdl-local'
SOURCES = {
    'SDL': ('libsdl-org/SDL', '5d249570393f7a37e037abf22cd6012a4cc56a71'),
    'SDL_mixer': ('libsdl-org/SDL_mixer', 'b208916aed9250fe434360e6c6a95f0697bb7b01'),
    'googletest': ('google/googletest', '52eb8108c5bdec04579160ae17225d66034bd723'),
    'classic-src': ('jbalcomb/ReMoM', 'ab2e44aa3ab43e6dafaffc34da17238055839dba'),
}

def fetch():
    BUILD.mkdir(exist_ok=True)
    for folder, (repo, rev) in SOURCES.items():
        path = BUILD / folder
        if not path.exists():
            run(['git', 'init', '-q', path], check=True)
            run(['git', 'fetch', '--depth=1', f'https://github.com/{repo}.git', rev], cwd=path, check=True)
            run(['git', 'checkout', '--detach', rev], cwd=path, check=True)
        if check_output(['git', 'rev-parse', 'HEAD'], cwd=path, text=True).strip() != rev:
            raise RuntimeError(f'Unexpected {repo} revision in {path}')

def libraries():
    for source, options in [
        ('SDL', ['-DSDL_STATIC=OFF', '-DSDL_TEST=OFF', '-DSDL_RENDER_METAL=ON', '-DSDL_METAL=ON']),
        ('SDL_mixer', ['-DSDL2MIXER_MIDI_NATIVE=ON', '-DSDL2MIXER_VENDORED=OFF',
                       *[f'-DSDL2MIXER_{opt}=OFF' for opt in (
                           'SAMPLES', 'CMD', 'MOD', 'OPUS', 'WAVPACK', 'MIDI_FLUIDSYNTH', 'MIDI_TIMIDITY')]]),
    ]:
        out = BUILD / (source + '-build')
        run(['cmake', '-S', BUILD/source, '-B', out, '-G', 'Ninja', '-DCMAKE_BUILD_TYPE=Release',
             '-DCMAKE_OSX_ARCHITECTURES=arm64', '-DCMAKE_OSX_DEPLOYMENT_TARGET=13.0',
             f'-DCMAKE_INSTALL_PREFIX={PREFIX}', f'-DCMAKE_PREFIX_PATH={PREFIX}',
             '-DCMAKE_INSTALL_NAME_DIR=@rpath', '-DCMAKE_BUILD_WITH_INSTALL_RPATH=ON',
             '-DCMAKE_INSTALL_RPATH=@loader_path',
             '-DCMAKE_POLICY_VERSION_MINIMUM=3.10', *options], check=True)
        run(['cmake', '--build', out, '--parallel', '12', '--target', 'install'], check=True)


def build():
    fetch()
    libraries()
    source = BUILD/'classic-src'
    patch = Path(__file__).with_name('reference.patch').resolve()
    if run(['git', 'apply', '--check', '--reverse', patch], cwd=source, capture_output=True).returncode:
        run(['git', 'apply', patch], cwd=source, check=True)
    run(['cmake', '--preset', 'macos-release', '-DCMAKE_OSX_ARCHITECTURES=arm64',
         '-DCMAKE_OSX_DEPLOYMENT_TARGET=13.0', '-DCMAKE_BUILD_WITH_INSTALL_RPATH=ON',
         '-DCMAKE_INSTALL_RPATH=@executable_path/../Frameworks',
         '-DREMOM_VERSION=0.99.2-mac-ab2e44a',
         f'-DFETCHCONTENT_SOURCE_DIR_GOOGLETEST={BUILD}/googletest',
         f'-DSDL2_INCLUDE_DIR={PREFIX}/include/SDL2', f'-DSDL2_LIBRARY={PREFIX}/lib/libSDL2.dylib',
         f'-DSDL2_MIXER_INCLUDE_DIR={PREFIX}/include/SDL2',
         f'-DSDL2_MIXER_LIBRARY={PREFIX}/lib/libSDL2_mixer.dylib'], cwd=source, check=True)
    out = source/'out/build/macos-release'
    run(['cmake','--build',out,'--target','ReMoM','DeMoM','--parallel','12'],cwd=source,check=True)
    return out/'bin/Release/ReMoM'

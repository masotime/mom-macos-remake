"""Bake ceremonial robes with the standalone ZOZO contact solver.

Use the renderer's Python and pass the unpacked solver root in MOM_PPF
or --solver. The packaged interpreter runs only contact_worker.py.
"""

import argparse
import os
from pathlib import Path
from subprocess import run, STDOUT
import sys
from tempfile import TemporaryDirectory
from time import monotonic

sys.path.insert(0,str(Path(__file__).resolve().parents[3]/'opening/cinema'))

import bpy  # noqa: F401  Registers mathutils for headless use.
import numpy as np
from blocking import Take
from contact import Contact, check_finish, check_hands, cycle, repeat, mesh
from tailoring import CLOTH, SIDES, SCALE, check, path_for, pattern, read, reorder, sleeves, tube, write
import surcoat
from vestments import Train
from wardrobe import STANDING


def solve(base,config):
    python = base/'python/bin/python'
    worker = Path(__file__).with_name('contact_worker.py').resolve()
    with TemporaryDirectory(prefix='transfer-',dir=base) as tmp:
        scratch = Path(tmp)
        np.savez(scratch/'input.npz',**config)
        env = dict(os.environ, PYTHONNOUSERSITE='1', PYTHONDONTWRITEBYTECODE='1',
                   PYTHONPATH=str(base), PPF_CTS_BUILD_PYTHON=str(python),
                   MPLCONFIGDIR=str(scratch/'mpl'), IPYTHONDIR=str(scratch/'ipython'),
                   OMP_NUM_THREADS='1', OPENBLAS_NUM_THREADS='1')
        env.pop('PYTHONHOME',None)
        log = scratch/'worker.log'
        with log.open('wb') as out:
            proc = run([python,worker,scratch],cwd=base,env=env,stdout=out,stderr=STDOUT)
        if proc.returncode:
            raise RuntimeError(log.read_text(errors='replace')[-2400:])
        return reorder(np.load(scratch/'points.npy',allow_pickle=False),config)


def dressed(take,train,base,config):
    if take.role!='vortex':
        # Paired fitting permits contact when cowering or crossing the arms.
        return solve(base,config)
    if len(config['cloth']) == surcoat.COUNT:
        # A joined yoke transmits tension from one wrist to the other.
        # Settle and close the entire garment on the same breath.
        return cycle(take,solve(base,repeat(take,config,4)),config)
    # The arms remain spread throughout the invocation. Settle and match
    # their folds independently, then check both together on the same body.
    data = []
    for side in SIDES:
        cfg = pattern(take,train.frames,(side,))
        print(f'Fitting {take.role}-{take.index:02} {side:+}',flush=True)
        poses = solve(base,repeat(take,cfg,4))
        data.append(cycle(take,poses,cfg))
    return np.stack(data,axis=1)


def inspect(take,train,config,frames):
    check(frames,config)
    if not np.isfinite(frames).all():
        raise ValueError('Non-finite motion')
    if take.role=='vortex' and not np.array_equal(frames[take.start-1],frames[-1]):
        raise ValueError('Open seam in robe loop')
    surface = Contact(config)
    skirt = tube(*train.frames.shape[1:3]).tolist()
    for i in range(take.start,len(frames)):
        issue = surface.intersection(frames[i],i)
        if issue:
            raise ValueError(f'Intersection at exposure {i} ({issue})')
        # Also check the original pleats. A proxy that passes its own
        # contact test could still be too narrow at a lifted knee or shoe.
        robe = mesh(train.frames[i],skirt)
        hits = robe.overlap(mesh(frames[i],surface.shell))
        if hits:
            raise ValueError(f'Train intersects garment at exposure {i} ({hits[0]})')


def bake(take,base,out,replace,library=None,joined=None):
    path = path_for(take,out)
    if path.exists() and not replace:
        frames = read(take,out,full=True)
        if joined is not None and joined!=(frames.ndim==3):
            raise ValueError('The cut changed. Use a new output folder or --replace.')
        train = Train(take,joined=frames.ndim==3)
        config = pattern(take,train.frames,SIDES,joined=frames.ndim==3)
        inspect(take,train,config,frames)
        if library:
            check_hands(take,sleeves(frames),library,frames if frames.ndim==3 else None)
        return
    if not base:
        raise ValueError(f'No motion at {path}. Provide --solver to bake it.')
    print(f'Fitting {path.stem}',flush=True)
    train = Train(take,joined=joined is not False)
    config = pattern(take,train.frames,SIDES,joined=joined is not False)
    solved = dressed(take,train,base,config)
    # Inspect the actual quantized vertices before replacing a good bake.
    path.parent.mkdir(parents=True,exist_ok=True)
    with TemporaryDirectory(dir=path.parent) as scratch:
        folder = Path(scratch)
        temp = path_for(take,folder)
        write(temp,solved[None] if solved.ndim==3 else solved.swapaxes(0,1))
        data = read(take,folder,full=True)
        if np.max(np.abs(data-solved)) > .5/SCALE:
            raise ValueError(f'Unexpected quantization error in {path}')
        inspect(take,train,config,data)
        if library:
            check_hands(take,sleeves(data),library,data if data.ndim==3 else None)
        temp.replace(path)


def finished(take,folder,library):
    """Check the visible surfaces of a joined garment in the renderer."""
    from types import SimpleNamespace
    from performance3d import Actor
    from shoot import setup

    setup(SimpleNamespace(device='CPU',samples=1,width=832,preview=True))
    actor = Actor(take.role,take.index,library,folder)
    if not actor.skirt.joined:
        raise ValueError('Checking the finished surface requires the joined cut')
    check_finish(actor,range(take.start,take.count))


def handover(index,folder):
    """The guards enter only after both branches have raised a shield.

    Match the history of every pleat, then bound the one-frame movement
    between the two files. The lead-in is simulated but not rendered twice.
    """
    second = Take('surrender',index)
    n = second.start
    shield = read(Take('defend',index),folder,full=True)
    bow = read(second,folder,full=True)
    if shield.shape[1:]!=bow.shape[1:]:
        raise ValueError(f'Different robe cuts at the surrender branch for {index:02}')
    error = np.linalg.norm(shield[:n]-bow[:n],axis=-1).max()
    jump = np.linalg.norm(shield[n-1]-bow[n],axis=-1).max()
    if error>.002 or jump>.025:
        raise ValueError(f'Surrender discontinuity for {index:02}, '
                         f'prior motion differs by {error*1000:.1f} mm, '
                         f'first step is {jump*1000:.1f} mm')


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--solver',type=Path,default=os.environ.get('MOM_PPF'))
    p.add_argument('--out',type=Path,default=CLOTH)
    p.add_argument('--replace',action='store_true')
    p.add_argument('--joined',action=argparse.BooleanOptionalAction,default=None,
                   help='New bakes join both sleeves to the chest. --no-joined reproduces the earlier cut.')
    p.add_argument('--wizards',nargs='+',type=int,choices=range(14),default=range(14))
    p.add_argument('--check',action='store_true',help='verify existing motions without the solver')
    p.add_argument('--hands',action='store_true',help='also test the subdivided fingers against the sleeves')
    roles = ('study','summon','defend','cast','surrender','vortex')
    p.add_argument('--roles',nargs='+',choices=roles,default=roles)
    p.add_argument('--finish',action='store_true',help='check finished joined robes in Blender with --check')
    args = p.parse_args()
    if args.finish and not args.check:
        p.error('--finish requires --check')
    library = Path(os.environ.get('MOM_CINEMA_BASE',''))
    if (args.hands or args.finish) and not library.is_file():
        p.error('--hands and --finish require MOM_CINEMA_BASE pointing to the Blender character library')
    if args.check and args.replace:
        p.error('--check and --replace are incompatible')
    if not args.check and (not args.solver or not (args.solver/'python/bin/python').is_file()):
        p.error('Provide the root of a standalone macOS solver package with --solver or MOM_PPF')
    failed = []
    for index in args.wizards:
        if index in STANDING:
            print(f'{index:02} uses {STANDING[index]}. No robe to bake.')
            continue
        for role in args.roles:
            take = Take(role,index)
            name = path_for(take).stem
            start = monotonic()
            try:
                bake(take,None if args.check else args.solver.resolve(),args.out,args.replace,
                     library if args.hands else None,args.joined)
                if args.finish:
                    finished(take,args.out,library)
                print(f'Checked {name} in {monotonic()-start:.2f}s',flush=True)
            except (RuntimeError,ValueError,OSError) as exc:
                print(f'Failed {name} {exc}',file=sys.stderr,flush=True)
                failed.append(name)
        if 'defend' in args.roles and 'surrender' in args.roles:
            try:
                handover(index,args.out)
            except (ValueError,OSError) as exc:
                print(f'Failed handover {exc}',file=sys.stderr,flush=True)
                failed.append(f'handover-{index:02}')
    if failed:
        sys.exit('Missing or invalid takes: '+', '.join(failed))


if __name__=='__main__':
    main()

"""Run only with the packaged ZOZO interpreter. All distances are in metres.

The rig is in Blender. The standalone solver needs just the two meshes and
their prescribed seam / collider positions. No game or character data files
are loaded by this process.
"""
from contextlib import contextmanager
import os
from pathlib import Path
import sys
from tempfile import TemporaryDirectory

import numpy as np
from frontend import App


def animate(pin, positions, fps):
    for i in range(1,len(positions)):
        pin.move_to(positions[i], t_start=(i-1)/fps, t_end=i/fps)


def run(app, source):
    fps = int(source['fps'])
    cloth, faces = source['cloth'], source['faces']
    seam, body = source['seam'], source['body']
    scene = app.scene.create()
    app.asset.add.tri('brocade',cloth,faces)
    silk = scene.add('brocade')
    animate(silk.pin(source['pins'].tolist()),seam,fps)
    # Use the pressed folds as the stress-free shape. The lining and
    # woven band share the simulated shell and cannot slide apart.
    silk.param.set('young-mod',1050).set('bend',.171).set('bend-rest-from-geometry',1.)
    silk.param.set('bending-damping',.002).set('deformation-damping',.002)
    silk.param.set('contact-gap',.005).set('friction',.2).set('density',.321)
    app.asset.add.tri('figure',body[0],source['body_faces'])
    figure = scene.add('figure')
    figure.param.set('friction',.28).set('contact-gap',.006)
    animate(figure.pin(),body,fps)
    scene.add.invisible.wall([0,0,0],[0,0,1]).param.set('friction',.52)

    session = app.session.create(scene.build())
    session.param.set('gravity',[0.,0.,-9.81]).set('dt',1/120.)
    session.param.set('fps',fps).set('frames',len(seam)-1)
    session.param.set('air-density',.001).set('isotropic-air-friction',.000053)
    fixed = session.build()
    fixed.start(blocking=True)
    if not fixed.finished():
        raise RuntimeError('Contact solve did not finish. Check the solver output or other running sessions.')
    out = []
    for i in range(len(seam)):
        frame = fixed.get.vertex(i)
        if frame is None or frame[1]!=i:
            raise RuntimeError(f'Missing solved frame {i}')
        out.append(frame[0])
    return np.stack(out)


@contextmanager
def solver_slot(package):
    """The standalone Mac backend accepts only one session at a time.

    Lock the shared solver directory, leaving unrelated Blender and render
    work free to proceed. The OS drops the lock even on a failed worker.
    """
    from fcntl import flock, LOCK_EX
    fd = os.open(package,os.O_RDONLY)
    try:
        flock(fd,LOCK_EX)
        yield
    finally:
        os.close(fd)


def main(exchange):
    # Never clear an artist's solver project. Isolate the session including
    # the solver's own per-step checkpoint files in a fresh directory.
    App.set_backend('cpu')
    root = Path(App.get_data_dirpath())
    root.mkdir(parents=True,exist_ok=True)
    with TemporaryDirectory(dir=root,prefix='loom-') as scratch:
        app = App.create(Path(scratch).name)
        with np.load(exchange/'input.npz',allow_pickle=False) as source:
            positions = run(app,source)
        np.save(exchange/'points.npy',positions,allow_pickle=False)


if __name__=='__main__':
    exchange = Path(sys.argv[1])
    with solver_slot(exchange.parent):
        main(exchange)

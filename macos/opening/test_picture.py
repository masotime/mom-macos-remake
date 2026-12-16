"""Synthetic movie packaging checks. All sample bytes are invented."""
import io
from pathlib import Path
import tempfile
import unittest

if __package__:
    from . import picture, release
else:
    import picture
    import release


def box(name, payload):
    return (8+len(payload)).to_bytes(4, 'big')+name+payload


class Packaging(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        root = Path(work.name)
        self.reels = root/'rendered'
        self.reels.mkdir()
        self.ready = root/'release'
        self.ready.mkdir()
        self.movie = root/'joined.mp4'
        tag = box(b'ftyp', b'test')
        index = box(b'moov', b'mdat')
        samples = []
        for n, name in enumerate(picture.NAMES, 1):
            sample = bytes(range(n))+b'mdat'
            (self.reels/name).write_bytes(tag+box(b'mdat', sample)+index)
            samples.append(sample)
        self.movie.write_bytes(tag+index+box(b'mdat', b''.join(samples)))

    def test_release(self):
        release.prepare(self.movie, self.reels, self.ready)
        built = io.BytesIO()
        self.assertEqual(picture.assemble(self.ready, built), picture.picture_digest(self.movie))
        self.assertEqual(self.movie.read_bytes(), built.getvalue())
        reel = self.ready/picture.NAMES[-1]
        reel.write_bytes(reel.read_bytes()[:-1])
        with self.assertRaisesRegex(ValueError, 'Damaged'):
            picture.assemble(self.ready)

    def test_reordered_frames(self):
        a, b = (self.reels/name for name in picture.NAMES[:2])
        left, right = a.read_bytes(), b.read_bytes()
        a.write_bytes(right)
        b.write_bytes(left)
        with self.assertRaisesRegex(ValueError, 'assembly'):
            release.prepare(self.movie, self.reels, self.ready)

    def test_unexpected_boxes(self):
        media = box(b'mdat', b'x')
        for data in (b'', b'\0\0\0\0mdat', b'\0\0\0\1mdat', box(b'moov', b''),
                     media+media, media[:-1], media+b'x'):
            with self.subTest(data=data), self.assertRaises(ValueError):
                picture.samples(data)


if __name__ == '__main__':
    unittest.main()
